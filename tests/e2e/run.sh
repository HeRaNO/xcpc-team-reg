#!/usr/bin/env bash
# Compile locally, then run *all* applications inside one loopback-only network.
set -euo pipefail
cd "$(dirname "$0")/../.."
out=${1:-builds/qa}
suite=${QA_SUITE:-all}
case "$suite" in
  all|accounts|smtp) ;;
  *) echo "Unknown QA_SUITE (expected all, accounts or smtp)" >&2; exit 2 ;;
esac
work=$(mktemp -d)
pg=
cache=
cleanup() {
  if [[ -n "$cache" ]]; then dock rm -fv "$cache" >/dev/null || true; fi
  if [[ -n "$pg" ]]; then dock rm -fv "$pg" >/dev/null || true; fi
  rm -rf -- "$work"
}
trap cleanup EXIT
mkdir -p "$out" "$work/configs" "$work/cov"
cp scripts/init.sql "$work/"
cp configs/email-{account,verification}.tmpl "$work/configs/"
openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=localhost \
  -addext 'subjectAltName=IP:127.0.0.1' -keyout "$work/key.pem" -out "$work/cert.pem" 2>/dev/null
flags=(-cover -covermode=atomic)
if [[ ${QA_RACE:-0} == 1 ]]; then flags+=(-race); fi
go build "${flags[@]}" -o "$work/" ./cmd/...
go test -c "${flags[@]}" -coverpkg=./internal/... -tags=e2e -o "$work/check.test" ./tests/e2e
if [[ ${QA_NATIVE:-0} == 1 ]]; then
  if ! command -v initdb >/dev/null; then
    pg_bin=$(ls -d /usr/lib/postgresql/*/bin | sort -V | tail -1)
    export PATH="$pg_bin:$PATH"
  fi
  # Allow low SMTP ports only inside this fresh network namespace. Drop
  # privileges before executing any database, test or application code.
  runner=(sudo -n unshare --net bash -euc '
    ip link set lo up
    sysctl -qw net.ipv4.ip_unprivileged_port_start=0
    exec setpriv --reuid="$SUDO_UID" --regid="$SUDO_GID" --init-groups -- "$@"
  ' qa env PATH="$PATH" bash "$PWD/tests/e2e/native.sh" "$work")
else
  pg_image=${QA_PG_IMAGE:-postgres:latest}
  redis_image=${QA_REDIS_IMAGE:-redis:latest}
  docker_cmd=(docker)
  if ! docker info >/dev/null 2>&1; then docker_cmd=(sudo -n docker); fi
  dock() { "${docker_cmd[@]}" "$@"; }
  dock image inspect "$pg_image" "$redis_image" >/dev/null
  pg=$(dock run -d --pull never --network none -e POSTGRES_DB=xcpc_team_reg \
    -e POSTGRES_PASSWORD=qa_local -v "$work:/qa" "$pg_image")
  cache=$(dock run -d --pull never --network "container:$pg" "$redis_image" \
    redis-server --bind 127.0.0.1 --save '' --appendonly no)
  [[ $(dock inspect -f '{{.HostConfig.NetworkMode}}' "$pg") == none ]]
  for i in {1..60}; do
    if dock exec "$pg" pg_isready -q -h 127.0.0.1 -U postgres &&
       dock exec "$cache" redis-cli ping | grep -q PONG; then break; fi
    sleep 0.5
  done
  runner=("${docker_cmd[@]}" exec -w /qa -u "$(id -u):$(id -g)" "$pg")
fi
{
  date -u +%FT%TZ
  go version
  if [[ ${QA_NATIVE:-0} == 1 ]]; then
    postgres --version
    redis-server --version
  else
    dock exec "$pg" postgres --version
    dock exec "$cache" redis-server --version
    dock image inspect "$pg_image" "$redis_image" --format '{{.Id}}'
  fi
  echo "network=loopback race=${QA_RACE:-0} suite=$suite"
} | tee "$out/environment.txt"
status=0
"${runner[@]}" env TZ=Asia/Shanghai SSL_CERT_FILE=./cert.pem GOCOVERDIR=./cov \
  GORACE=atexit_sleep_ms=10 XCPC_ISOLATED_QA=yes QA_SUITE="$suite" \
  ./check.test -test.gocoverdir=./cov -test.v -test.timeout=4m 2>&1 | tee "$out/run.log" || status=$?
cp "$work/checks.json" "$out/"
go tool covdata textfmt -i="$work/cov" -o="$out/profile.cov"
go tool cover -func="$out/profile.cov" >"$out/coverage.txt"
tail -1 "$out/coverage.txt"
go tool covdata percent -i="$work/cov" | tee "$out/packages.txt"
exit "$status"
