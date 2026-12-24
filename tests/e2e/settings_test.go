//go:build e2e

package e2e

import (
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v4"
)

// The route groups allow profile changes before opening. Team writes have
// both guards. Public information, login and reads stay available.
func (s *suite) windows() {
	for i, tc := range []struct{ label, start, end, editWant, teamWant string }{
		{"开放前", "2099-01-01 00:00:00", openEnd, ok, "1003 registration has not started yet"},
		{"截止后", openStart, "2001-01-01 00:00:00", "1003 registration has ended", "1003 registration has ended"},
	} {
		stop := s.start(configuration(tc.start, tc.end))
		prefix := fmt.Sprintf("TIME%d", i+1)
		b := s.browser()
		r := b.expect(prefix+"A", "GET /getContestInfo", tc.label+"仍可查赛事", nil, ok)
		s.yes(prefix+"B", "GET /getContestInfo", tc.label+"返回当前配置的起止时间", r.data()["start_time"] == tc.start && r.data()["end_time"] == tc.end)
		b.expect(prefix+"C", login, tc.label+"允许登录", credentials(mailA, changed), ok)
		b.expect(prefix+"D", profile, tc.label+"允许查个人资料", nil, ok)
		b.expect(prefix+"E", team, tc.label+"允许查队伍", nil, ok)
		b.expect(prefix+"F", edit, tc.label+"修改个人资料", obj{"name": tc.label}, tc.editWant)
		for j, target := range teamWrites {
			b.expect(fmt.Sprintf("%sG%d", prefix, j+1), target, tc.label+"拦截队伍写操作", teamReq("新队", "新组织"), tc.teamWant)
		}
		s.yes(prefix+"H", profile, tc.label+"检查实际写入结果及队伍未变化", b.call(profile, nil).data()["name"] == "开放前" && b.call(team, nil).data()["team_name"] == "三人队🐼")
		b.expect(prefix+"I", logout, tc.label+"允许退出", nil, ok)
		stop()
	}
}

func (s *suite) settings() {
	conf := configuration(openStart, openEnd)
	for i, tc := range []struct{ label, from, to, err string }{
		{"损坏的 YAML", conf, "invalid: [", "load yaml file failed"},
		{"缺少 RDB 配置", "RDB:", "unused:", "missing RDB configuration"},
		{"缺少 Redis 配置", "Redis:", "unused:", "missing Redis configuration"},
		{"缺少 Email 配置", "Email:", "unused:", "missing Email configuration"},
		{"缺少 Contest 配置", "Contest:", "unused:", "missing Contest configuration"},
		{"缺少 Server 配置", "Server:", "unused:", "missing Server configuration"},
		{"开始时间格式错误", openStart, "bad", "cannot parse start time"},
		{"结束时间格式错误", openEnd, "2099-02-30 00:00:00", "cannot parse end time"},
		{"开始等于结束", openStart, openEnd, "not before contest end time"},
		{"开始晚于结束", openEnd, "1999-01-01 00:00:00", "not before contest end time"},
		{"PostgreSQL 不可用", "5432", "25432", "init RDB failed"},
		{"Redis 不可用", "6379", "26379", "ping redis failed"},
		{"SMTP 端口过大", "2525", "65536", "create email client failed"},
	} {
		s.writeConfig(strings.Replace(conf, tc.from, tc.to, 1))
		code, log := s.command("xcpc-team-reg")
		s.yes(fmt.Sprintf("CFG%02d", i+1), "InitConfig", tc.label+"阻止启动并说明原因", code > 0 && strings.Contains(log, tc.err))
	}
	must(s.t, os.Remove("qa.yaml"))
	code, log := s.command(exp)
	s.yes("CFG14", "InitConfig", "配置路径不存在时非零退出", code > 0 && strings.Contains(log, "read config file failed"))
	s.writeConfig(conf)
	for i, tc := range []struct{ template, bin, err string }{
		{"verification", "xcpc-team-reg", "parse email template failed"},
		{"account", notify, "cannot parse email template file"},
	} {
		path := "configs/email-" + tc.template + ".tmpl"
		must(s.t, os.Rename(path, path+".bak"))
		code, log = s.command(tc.bin)
		must(s.t, os.Rename(path+".bak", path))
		s.yes(fmt.Sprintf("CFG%02d", 15+i), tc.bin, "缺少 "+tc.template+" 模板时退出", code > 0 && strings.Contains(log, tc.err))
	}
	s.offlineCommands(conf)
	// Keep one recipient for port selection checks. Every listener is in
	// the network namespace with the loopback interface only.
	s.sql("update t_user set belong_team=0 where email<>$1", mailA)
	s.sql("delete from t_team where team_id not in (select belong_team from t_user)")
	s.sql("update t_team set member_cnt=1")
	s.smtpSettings()
}

// No offline command depends on the verification template or a Redis server.
func (s *suite) offlineCommands(conf string) {
	const path = "configs/email-verification.tmpl"
	must(s.t, os.Rename(path, path+".bak"))
	defer func() { must(s.t, os.Rename(path+".bak", path)) }()

	var sections obj
	must(s.t, yaml.Load([]byte(conf), &sections))
	writeSections := func(names ...string) {
		selected := obj{}
		for _, name := range names {
			selected[name] = sections[name]
		}
		data, err := yaml.Dump(selected)
		must(s.t, err)
		s.writeConfig(string(data))
	}

	before := s.box.envelopes()
	writeSections("RDB")
	code, _ := s.command(gen)
	s.yes("CFG17", gen, "只有 PostgreSQL 配置时仍能生成四队账号",
		code == 0 && s.scalar("select count(distinct team_account)::text from t_team where team_password<>''") == "4")
	writeSections("RDB", "Contest")
	code, _ = s.command(exp)
	s.yes("CFG18", exp, "只配置数据库与比赛时可以导出审核表", code == 0 && len(s.spreadsheet()) == 5)
	code, _ = s.command(exp, "-f", "json")
	s.yes("CFG19", exp, "导出四队 JSON 无需邮件配置且未触发 SMTP",
		code == 0 && len(s.objects("accounts.json")) == 4 && before == s.box.envelopes())

	writeSections("RDB", "Contest", "Email")
	uid := s.scalar("select user_id::text from t_user where email=$1", mailA)
	code, _ = s.command(notify, "-retry-ids", uid)
	s.yes("CFG20", notify, "无需 Redis、Server 或验证码模板即可定向模拟通知",
		code == 0 && s.box.envelopes() == before+1 && s.box.last().to == mailA)
	s.writeConfig(conf)
}

func (s *suite) smtpSettings() {
	conf := configuration(openStart, openEnd)
	withSMTP := func(settings string) {
		s.writeConfig(strings.Replace(conf, qaSMTP, settings, 1))
	}
	ssl := s.box.listen(s.t, 465, implicitTLS)
	tls := s.box.listen(s.t, 587, startTLS)
	s.box.listen(s.t, 2465, implicitTLS)
	s.box.listen(s.t, 2587, startTLS)
	port25 := s.box.listen(s.t, 25, startTLS)
	s.box.listen(s.t, 2526, plainSMTP)

	checkPort := func(id, method, port string, want int) {
		settings := "SMTPEncMethod: " + method
		if port != "" {
			settings += "\n  SMTPPort: " + port
		} else {
			port = "省略"
		}
		withSMTP(settings)
		n, attempts := len(s.box.all()), s.box.envelopes()
		code, _ := s.command(notify)
		got := fmt.Sprintf("退出码 %d，模拟收件 %d 封", code, len(s.box.all())-n)
		if code == 0 && s.box.envelopes() == attempts+1 && len(s.box.all()) == n+1 && s.box.last().to == mailA {
			got = fmt.Sprint(s.box.last().port)
		}
		s.record(id, notify, fmt.Sprintf("SMTPEncMethod=%s，SMTPPort=%s，成功且仅收一封的端口", method, port), fmt.Sprint(want), got, "B13")
	}
	checkPort("SMTP01", "ssl", "465", 465)
	checkPort("SMTP02", "tls", "587", 587)
	checkPort("SMTP03", "ssl", "2465", 2465)
	checkPort("SMTP04", "tls", "2587", 2587)

	for i, tc := range []struct{ label, settings, reason string }{
		{"未知加密方式", "SMTPEncMethod: unknown\n  SMTPPort: 587", "SMTPEncMethod must be plain, ssl or tls"},
		{"仅指定 465", "SMTPPort: 465", "SMTPEncMethod is required"},
		{"空白加密方式", "SMTPEncMethod: '  '", "SMTPEncMethod is required"},
		{"仅指定 25", "SMTPPort: 25", "SMTPEncMethod is required"},
		{"端口为 0", "SMTPEncMethod: ssl\n  SMTPPort: 0", "SMTPPort must be between 1 and 65535"},
		{"负数端口", "SMTPEncMethod: tls\n  SMTPPort: -1", "SMTPPort must be between 1 and 65535"},
		{"端口为 65536", "SMTPEncMethod: ssl\n  SMTPPort: 65536", "SMTPPort must be between 1 and 65535"},
	} {
		withSMTP(tc.settings)
		before := s.box.envelopes()
		code, log := s.command(notify)
		s.yes(fmt.Sprintf("SMTP%02d", i+5), "InitConfig", tc.label+"，启动失败并指出错误字段，零个收件人请求",
			code > 0 && strings.Contains(log, tc.reason) && s.box.envelopes() == before, "B13")
	}

	checkPort("SMTP12", "ssl", "", 465)
	checkPort("SMTP13", "tls", "", 587)
	checkPort("SMTP14", "tls", "25", 25)

	// Reverse the protocols on the standard ports to detect mode inference.
	must(s.t, ssl.Close())
	must(s.t, tls.Close())
	s.box.listen(s.t, 465, startTLS)
	s.box.listen(s.t, 587, implicitTLS)
	checkPort("SMTP15", "tls", "465", 465)
	checkPort("SMTP16", "ssl", "587", 587)

	withSMTP("SMTPEncMethod: tls\n  SMTPPort: 2526")
	before := s.box.envelopes()
	code, log := s.command(notify)
	s.yes("SMTP17", notify, "服务端未提供 STARTTLS 时连接失败，零个收件人请求",
		code > 0 && strings.Contains(log, "does not support STARTTLS") && s.box.envelopes() == before, "B13")

	// Port 25 now accepts only plain SMTP. The loopback listener requires AUTH.
	must(s.t, port25.Close())
	port25 = s.box.listen(s.t, 25, plainSMTP)
	checkPort("SMTP18", "plain", "", 25)
	checkPort("SMTP19", "plain", "25", 25)
	checkPort("SMTP20", "plain", "2526", 2526)

	// A relay without AUTH should work only when no password was configured.
	must(s.t, port25.Close())
	s.box.listen(s.t, 25, plainRelay)
	plain := strings.Replace(conf, qaSMTP, "SMTPEncMethod: plain", 1)
	s.writeConfig(plain)
	before = s.box.envelopes()
	code, log = s.command(notify)
	s.yes("SMTP21", notify, "plain 配有密码，服务端不提供 AUTH 时停止并且零个收件人请求",
		code > 0 && strings.Contains(log, "does not support SMTP AUTH") && s.box.envelopes() == before, "B13")
	s.writeConfig(strings.Replace(plain, `EmailPassword: "fake"`, `EmailPassword: ""`, 1))
	n := len(s.box.all())
	code, _ = s.command(notify)
	s.yes("SMTP22", notify, "plain 空密码连接免认证中继，默认 25 端口收到一封",
		code == 0 && s.box.envelopes() == before+1 && len(s.box.all()) == n+1 &&
			s.box.last().port == 25 && s.box.last().to == mailA, "B13")
	s.writeConfig(conf)
}
