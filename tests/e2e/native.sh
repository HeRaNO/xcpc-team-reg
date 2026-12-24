#!/usr/bin/env bash
# Called by run.sh as the original user inside a loopback-only network.
set -euo pipefail
cd "$1"
shift
[[ $(ip -o link show | cut -d: -f2) == " lo" ]] || exit 1
export PGDATA="$PWD/pgdata" PGHOST=127.0.0.1 PGPORT=5432 PGUSER=postgres
initdb -U postgres -A trust --no-locale -E UTF8 >/dev/null
pg_ctl -l "$PWD/postgres.log" -o "-h 127.0.0.1 -k '$PWD' -p 5432" -w start
cache=
cleanup() {
  if [[ -n "$cache" ]]; then
    kill "$cache" 2>/dev/null || true
    wait "$cache" || true
  fi
  pg_ctl -m fast -w stop
}
trap cleanup EXIT
createdb xcpc_team_reg
redis-server --bind 127.0.0.1 --save '' --appendonly no >redis.log 2>&1 &
cache=$!
for i in {1..60}; do
  if redis-cli ping 2>/dev/null | grep -q PONG; then break; fi
  sleep 0.1
done
"$@"
