//go:build e2e

package e2e

import (
	"bytes"
	"fmt"
	"strings"
)

// The focused run starts with a closed contest and a populated registration
// database. The full run creates the same four teams through the HTTP API.
func (s *suite) seedReviewedTeams() {
	s.sql(`insert into t_team (team_id, team_name, member_cnt, team_affiliation) values
		(1, '新生队初稿', 2, '院一'), (2, '校内队', 2, '院二'),
		(3, '三人队🐼', 3, '联合'), (4, '混编队', 2, '联合')`)
	s.sql(`insert into t_user(user_name, email, school, belong_team, tshirt)
		select '测试' || i, case when i = 1 then $1 else 'user' || i || '@example.invalid' end,
		1, case when i<=2 then 1 when i<=4 then 2 when i<=7 then 3 else 4 end, 'M'
		from generate_series(1,9) i`, mailA)
}

func (s *suite) accountWorkflow() {
	s.writeConfig(configuration(openStart, "2001-01-01 00:00:00"))
	code, _ := s.command(exp, "-f", "xlsx")
	rows := s.spreadsheet()
	s.yes("REVIEW01", exp, "报名结束后无账号也可导出 4 队的审核表",
		code == 0 && len(rows) == 5 && len(rows[1]) > 1 && rows[1][1] == "新生队初稿")
	// Model a manual edit in the registration database after XLSX review.
	s.sql("update t_team set team_name='新生队' where team_name='新生队初稿'")
	code, log := s.command(exp, "-f", "json")
	s.yes("EXP04", exp, "全部账号缺失时拒绝生成 JSON 并报告原因",
		code > 0 && strings.Contains(log, "missing account"), "B08")
	before := s.box.envelopes()
	code, log = s.command(notify)
	s.yes("ACC02", notify, "全部账号缺失时非零退出且零个 SMTP 收件人",
		code > 0 && strings.Contains(log, "missing account") && before == s.box.envelopes(), "B09")

	code, _ = s.command(gen)
	s.record("GEN02", gen, "生成四队账号退出码", "0", fmt.Sprint(code))
	s.record("GEN03", gen, "账号编号唯一且范围为 team001 至 team004", "4", s.scalar("select count(distinct team_account)::text from t_team where team_account ~ '^team00[1-4]$'"))
	s.record("GEN04", gen, "4 个密码均为 8 位字母数字", "4", s.scalar("select count(*)::text from t_team where team_password ~ '^[A-Za-z0-9]{8}$'"))
	code, _ = s.command(exp, "-f", "json")
	s.record("EXP05", exp, "有数据时 JSON 导出退出码", "0", fmt.Sprint(code))
	teams := s.objects("teams.json")
	s.yes("REVIEW02", exp, "JSON 使用人工修改后的队名且账号与数据库一致",
		len(teams) == 4 && teams[0]["name"] == "新生队" && teams[0]["id"] == s.scalar("select team_account from t_team where team_name='新生队'"))
	files := map[string][]byte{}
	for _, name := range []string{"organizations.json", "teams.json", "accounts.json", "id_teamName.tsv"} {
		files[name] = read(s.t, name)
	}
	const where = " where team_name='混编队'"
	account := s.scalar("select team_account from t_team" + where)
	password := s.scalar("select team_password from t_team" + where)
	for i, tc := range []struct{ label, change, reason string }{
		{"单队账号缺失", "team_account=NULL", "missing account"},
		{"单队密码缺失", "team_password=NULL", "missing password"},
		{"单队账号仅空白", "team_account='  '", "missing account"},
		{"单队密码仅空白", "team_password='  '", "missing password"},
		{"队伍账号重复", "team_account=(select team_account from t_team where team_name='新生队')", "duplicate account"},
	} {
		s.sql("update t_team set " + tc.change + where)
		code, log = s.command(exp, "-f", "json")
		unchanged := true
		for name, data := range files {
			unchanged = unchanged && bytes.Equal(read(s.t, name), data)
		}
		s.yes(fmt.Sprintf("PREJSON%02d", i+1), exp, tc.label+"，拒绝导出并保留原有四份文件",
			code > 0 && strings.Contains(log, tc.reason) && unchanged, "B08")
		before = s.box.envelopes()
		code, log = s.command(notify)
		s.yes(fmt.Sprintf("PREMAIL%02d", i+1), notify, tc.label+"，拒绝整批且零个 SMTP 收件人",
			code > 0 && strings.Contains(log, tc.reason) && s.box.envelopes() == before, "B09")
		s.sql("update t_team set team_account=$1, team_password=$2"+where, account, password)
	}
	n := len(s.box.all())
	code, log = s.command(notify)
	messages := s.box.all()[n:]
	s.yes("REVIEW03", notify, "恢复后整批通知成功，汇总 9 名选手且无失败",
		code == 0 && len(messages) == 9 && strings.Contains(log, "total: 9, succeeded: 9, failed: 0"))

	// Verify each recipient against the JSON intended for the contest platform.
	passwords := make(map[string]string)
	for _, row := range s.objects("accounts.json") {
		passwords[row["username"].(string)] = row["password"].(string)
	}
	seen := make(map[string]bool)
	matched := len(passwords) == 4
	for _, msg := range messages {
		username := s.scalar("select t.team_account from t_user u join t_team t on u.belong_team=t.team_id where u.email=$1", msg.to)
		matched = matched && !seen[msg.to] && passwords[username] != "" &&
			strings.Contains(msg.body, username) && strings.Contains(msg.body, passwords[username])
		seen[msg.to] = true
	}
	s.yes("REVIEW04", notify, "9 位选手各收一封且账号密码与各自队伍的 JSON 一致",
		matched && len(seen) == 9, "B09")
}
