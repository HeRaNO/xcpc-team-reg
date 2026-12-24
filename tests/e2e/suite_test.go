//go:build e2e

package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

type (
	obj   = map[string]any
	check struct {
		ID, Target, Scenario, Expected, Actual, Bug string
		Pass                                        bool
	}
)

type suite struct {
	t       *testing.T
	db      *pgx.Conn
	cache   *redis.Client
	box     mailbox
	results []check
	base    string
	races   int
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(name)
	must(t, err)
	return b
}

func (s *suite) record(id, target, scenario, want, got string, bug ...string) {
	s.t.Helper()
	ok := got == want
	item := check{id, target, scenario, want, got, "", ok}
	if len(bug) > 0 {
		item.Bug = bug[0]
	}
	s.results = append(s.results, item)
	s.t.Run(id, func(t *testing.T) {
		if !ok {
			t.Errorf("%s %s | 预期 %s | 实际 %s", target, scenario, want, got)
		}
	})
}

func (s *suite) yes(id, target, scenario string, ok bool, bug ...string) {
	s.t.Helper()
	s.record(id, target, scenario, "符合", map[bool]string{true: "符合", false: "不符"}[ok], bug...)
}

func (s *suite) sql(query string, args ...any) {
	s.t.Helper()
	_, err := s.db.Exec(s.t.Context(), query, args...)
	must(s.t, err)
}

func (s *suite) scalar(query string, args ...any) string {
	s.t.Helper()
	var v string
	must(s.t, s.db.QueryRow(s.t.Context(), query, args...).Scan(&v))
	return v
}

func (s *suite) key(key string) string {
	v, err := s.cache.Get(s.t.Context(), key).Result()
	if errors.Is(err, redis.Nil) {
		return ""
	}
	must(s.t, err)
	return v
}

func (s *suite) expire(keys ...string) {
	// Move expiry forward on the disposable Redis instance only.
	for _, k := range keys {
		must(s.t, s.cache.PExpire(s.t.Context(), k, 0).Err())
	}
}

const (
	openStart = "2000-01-01 00:00:00"
	openEnd   = "2099-12-31 23:59:59"
	regName   = "QA 校赛"
	domain    = "127.0.0.1"
	qaSMTP    = "SMTPEncMethod: tls\n  SMTPPort: 2525"
)

func configuration(start, end string) string {
	return fmt.Sprintf(`RDB: {Host: 127.0.0.1, Port: 5432, Username: postgres, Password: qa_local}
Redis: {Host: 127.0.0.1, Port: 6379}
Server: {Domain: "%s", Port: 18080}
Email:
  SMTPAddr: "127.0.0.1"
  %s
  EmailAlias: "QA"
  EmailAddr: "qa@example.invalid"
  EmailPassword: "fake"
  EmailSign: "测试组"
Contest:
  Name: "%s"
  StartTime: "%s"
  EndTime: "%s"
  Note: "仅测试"
  ValidTshirtSize: ["S", "M", "L", "XL", "2XL", "3XL"]
  SchoolName: ["计算机学院", "数学学院"]
`, domain, qaSMTP, regName, start, end)
}

func (s *suite) writeConfig(config string) {
	must(s.t, os.WriteFile("qa.yaml", []byte(config), 0o600))
}

func (s *suite) command(bin string, args ...string) (int, string) {
	s.t.Helper()
	ctx, cancel := context.WithTimeout(s.t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "./"+bin, append([]string{"-c", "qa.yaml"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil && cmd.ProcessState == nil {
		s.t.Fatal(err)
	}
	s.inspectRace(bin, out)
	return cmd.ProcessState.ExitCode(), string(out)
}

func (s *suite) inspectRace(bin string, out []byte) {
	if !bytes.Contains(out, []byte("WARNING: DATA RACE")) {
		return
	}
	s.races++
	for _, block := range bytes.Split(out, []byte("==================")) {
		if bytes.Contains(block, []byte("WARNING: DATA RACE")) {
			s.t.Logf("%s %s", bin, block)
		}
	}
}

func (s *suite) start(conf string) func() {
	s.t.Helper()
	s.writeConfig(conf)
	var log bytes.Buffer
	cmd := exec.Command("./xcpc-team-reg", "-c", "qa.yaml")
	cmd.Stdout = &log
	cmd.Stderr = &log
	must(s.t, cmd.Start())
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	stop := sync.OnceFunc(func() {
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
			s.t.Errorf("停止服务失败 %v", err)
		}
		select {
		case err := <-done:
			s.inspectRace("xcpc-team-reg", log.Bytes())
			if err != nil {
				s.t.Errorf("服务异常退出 %v", err)
			}
		case <-time.After(12 * time.Second):
			_ = cmd.Process.Kill()
			s.t.Errorf("服务退出超时 %v", <-done)
		}
	})
	for i := 0; i < 160; i++ {
		select {
		case err := <-done:
			s.t.Fatalf("启动失败 %v %s", err, log.String())
		default:
		}
		conn, err := net.DialTimeout("tcp", "127.0.0.1:18080", 100*time.Millisecond)
		if err == nil {
			must(s.t, conn.Close())
			s.t.Cleanup(stop)
			return stop
		}
		time.Sleep(50 * time.Millisecond)
	}
	stop()
	s.t.Fatal("服务启动超时")
	return stop
}

type reply struct {
	Code   string `json:"code"`
	Msg    string `json:"msg"`
	Data   any    `json:"data"`
	status int
	header http.Header
	err    error
}

func (r reply) data() obj { x, _ := r.Data.(obj); return x }
func (r reply) summary() string {
	if r.err != nil {
		return r.err.Error()
	}
	if r.status != 200 || !strings.Contains(r.header.Get("Content-Type"), "application/json") {
		return fmt.Sprintf("HTTP %d", r.status)
	}
	if r.Code == "0" && r.Msg == "success" && r.Data != nil {
		if v, ok := r.Data.(string); ok && v != "ok" && v != "xcpc-team-reg" {
			return "成功数据异常"
		}
		return "0"
	}
	return r.Code + " " + r.Msg
}

type browser struct {
	client *http.Client
	s      *suite
}

func (s *suite) browser() *browser {
	jar, err := cookiejar.New(nil)
	must(s.t, err)
	return &browser{&http.Client{Jar: jar, Timeout: 12 * time.Second}, s}
}

func (b *browser) call(target string, value any, headers ...string) reply {
	method, path, _ := strings.Cut(target, " ")
	var body []byte
	switch v := value.(type) {
	case nil:
	case string:
		body = []byte(v)
	default:
		body, _ = json.Marshal(value)
	}
	req, err := http.NewRequest(method, b.s.base+path, bytes.NewReader(body))
	if err != nil {
		return reply{err: err}
	}
	if method == "POST" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := b.client.Do(req)
	if err != nil {
		return reply{err: err}
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	r := reply{status: res.StatusCode, header: res.Header, err: err}
	if r.status == 200 && err == nil {
		r.err = json.Unmarshal(raw, &r)
	}
	return r
}

func (b *browser) expect(id, target, desc string, body any, want string, bug ...string) reply {
	r := b.call(target, body)
	b.s.record(id, target, desc, want, r.summary(), bug...)
	return r
}

func (s *suite) run() {
	conf := configuration(openStart, openEnd)
	stop := s.start(conf)
	s.public()
	s.accounts()
	s.boundaries()
	s.doubleClick()
	s.teams()
	s.exports()
	s.storage()
	s.cacheErrors()
	s.dependencyFailures()
	s.partialBatch()
	stop()
	s.windows()
	s.settings()
}

func TestRegistrationSystem(t *testing.T) {
	// The suite mutates its own database. Refuse any host or shared network.
	if os.Getenv("XCPC_ISOLATED_QA") != "yes" {
		t.Skip("use tests/e2e/run.sh")
	}
	ifaces, err := net.Interfaces()
	must(t, err)
	if len(ifaces) != 1 || ifaces[0].Flags&net.FlagLoopback == 0 {
		t.Fatal("requires a loopback-only network")
	}
	ctx := t.Context()
	db, err := pgx.Connect(ctx, "postgres://postgres:qa_local@127.0.0.1:5432/xcpc_team_reg?sslmode=disable")
	must(t, err)
	defer func() { must(t, db.Close(context.Background())) }()
	cache := redis.NewClient(&redis.Options{Addr: "127.0.0.1:6379"})
	defer func() { must(t, cache.Close()) }()
	must(t, cache.Ping(ctx).Err())
	s := &suite{t: t, db: db, cache: cache, base: "http://127.0.0.1:18080"}
	s.sql(string(read(t, "init.sql")))
	s.box.listen(t, 2525, startTLS)
	defer func() {
		cases, err := json.MarshalIndent(s.results, "", "  ")
		must(t, err)
		must(t, os.WriteFile("checks.json", cases, 0o600))
		t.Logf("检查 %d 项，模拟 SMTP 信封 %d 个，内存收件 %d 封，竞态告警进程 %d 个", len(s.results), s.box.envelopes(), len(s.box.all()), s.races)
	}()
	switch os.Getenv("QA_SUITE") {
	case "accounts":
		s.seedReviewedTeams()
		s.accountWorkflow()
		s.notifications()
		s.deliveryFailures()
	case "smtp":
		s.sql(`insert into t_team (team_id, team_name, member_cnt, team_account, team_password)
			values (1, '模拟队', 1, 'team001', 'fixture')`)
		s.sql("insert into t_user(user_name, email, belong_team) values ('测试', $1, 1)", mailA)
		s.smtpSettings()
	default:
		s.run()
	}
	if s.races != 0 {
		t.Errorf("检测到 %d 个进程报告竞态", s.races)
	}
}
