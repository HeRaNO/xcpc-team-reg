//go:build e2e

package e2e

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

const (
	exp    = "export"
	gen    = "gen-account"
	notify = "send-account-email"
)

func (s *suite) objects(name string) []obj {
	s.t.Helper()
	var data []obj
	must(s.t, json.Unmarshal(read(s.t, name), &data))
	return data
}

func (s *suite) spreadsheet() [][]string {
	f, err := excelize.OpenFile("team_export.xlsx")
	must(s.t, err)
	defer func() { must(s.t, f.Close()) }()
	rows, err := f.GetRows("Sheet1")
	must(s.t, err)
	return rows
}

func (s *suite) exports() {
	code, _ := s.command(gen)
	s.record("GEN01", gen, "空队伍列表正常退出", "0", fmt.Sprint(code))
	n := len(s.box.all())
	code, _ = s.command(notify)
	s.yes("ACC01", notify, "空列表成功且未连接收件人", code == 0 && len(s.box.all()) == n)
	code, _ = s.command(exp, "-f", "json")
	s.yes("EXP01", exp, "无队伍时输出三个空数组和空 TSV", code == 0 && string(read(s.t, "organizations.json")) == "[]" && string(read(s.t, "teams.json")) == "[]" && string(read(s.t, "accounts.json")) == "[]" && len(read(s.t, "id_teamName.tsv")) == 0)
	code, _ = s.command(exp)
	rows := s.spreadsheet()
	s.yes("EXP02", exp, "默认导出 XLSX，空数据仅有 16 列表头", code == 0 && len(rows) == 1 && len(rows[0]) == 16)
	code, log := s.command(exp, "-f", "csv")
	s.yes("EXP03", exp, "未知格式以非零状态结束并给出错误", code != 0 && strings.Contains(log, "unexpected form"))

	year := time.Now().Year() - 1
	studentAddr := func(i int) string { return fmt.Sprintf("%04d%09d%s", year, i, suffix) }
	f1 := s.newUser(studentAddr(1), "新甲")
	f2 := s.newUser(studentAddr(2), "新乙")
	f3 := s.newUser(studentAddr(3), "新丙")
	f4 := s.newUser(studentAddr(4), "新丁")
	s.yes("STU12", profile, "13 位学号注册、登录并识别为校内用户", f1.call(profile, nil).data()["is_uestc_stu"] == float64(1))
	s.newUser("unassigned@example.invalid", "未组队")
	a := s.signedIn(mailA, changed)
	b := s.signedIn(student+suffix, changed)
	c := s.signedIn(mailB, pwd)
	d := s.signedIn("d@example.invalid", pwd)
	e := s.signedIn("e@example.invalid", pwd)
	for i, tc := range []struct {
		name, org string
		users     []*browser
	}{
		{"新生队初稿", "院一", []*browser{f1, f2}},
		{"校内队", "院二", []*browser{b, f3}},
		{"三人队🐼", "联合", []*browser{a, c, d}},
		{"混编队", "联合", []*browser{e, f4}},
	} {
		r := tc.users[0].call(create, teamReq(tc.name, tc.org))
		good := r.summary() == ok
		for _, u := range tc.users[1:] {
			good = good && u.call(join, r.data()).summary() == ok
		}
		s.yes(fmt.Sprintf("DATA%02d", i+1), create, tc.name+" 创建及成员加入", good)
	}
	s.consistency("DATA05", team, "4 队 9 名在队成员数据")
	s.record("DATA06", team, "在队成员数", "9", s.scalar("select count(*)::text from t_user where belong_team<>0"))
	s.accountWorkflow()
	info := f1.call(team, nil).data()
	s.yes("TEAM08", team, "账号生成后 API 字段与本队数据库记录一致", info["account"] == s.scalar("select team_account from t_team where team_name='新生队'") && info["password"] == s.scalar("select team_password from t_team where team_name='新生队'"))
	orgs := s.objects("organizations.json")
	teams := s.objects("teams.json")
	accounts := s.objects("accounts.json")
	orgNames := map[any]any{}
	good := len(orgs) == 2
	for _, org := range orgs {
		orgNames[org["id"]] = org["name"]
		good = good && org["country"] == "CHN" && org["name"] == org["formal_name"]
	}
	s.yes("EXP06", exp, "按组织去重，校内统一为 UESTC，外校保留原名，国家 CHN", good && orgNames["org_1"] == "UESTC" && orgNames["org_2"] == "联合")
	s.yes("EXP14", exp, "组织数组按首次出现的队伍顺序输出且与编号顺序一致",
		len(orgs) == 2 && orgs[0]["id"] == "org_1" && orgs[1]["id"] == "org_2")
	s.yes("EXP07", exp, "队伍和账号均为 4 条", len(teams) == 4 && len(accounts) == 4)
	names := []string{"新生队", "校内队", "三人队🐼", "混编队"}
	groups := []string{"freshmen", "participants", "observers", "observers"}
	members := []string{"新甲, 新乙", "甲, 新丙", "甲, 乙, 丁", "戊, 新丁"}
	var tsv strings.Builder
	for i, name := range names {
		if i >= len(teams) || i >= len(accounts) {
			break
		}
		t, acc := teams[i], accounts[i]
		org := "UESTC"
		if i >= 2 {
			org = "联合"
		}
		s.yes(fmt.Sprintf("JSON%02d", i+1), exp, name+" 的顺序、成员、组织及组别 "+groups[i], t["name"] == name && t["display_name"] == name && t["members"] == members[i] && orgNames[t["organization_id"]] == org && fmt.Sprint(t["group_ids"]) == "["+groups[i]+"]")
		s.yes(fmt.Sprintf("LINK%02d", i+1), exp, name+" 的队号、账号、密码和数据库对应", acc["id"] == fmt.Sprintf("account_%03d", i+1) && acc["type"] == "team" && acc["username"] == t["id"] && acc["team_id"] == t["id"] && acc["password"] == s.scalar("select team_password from t_team where team_name=$1", name) && t["id"] == s.scalar("select team_account from t_team where team_name=$1", name))
		fmt.Fprintf(&tsv, "%s\t%s\n", t["id"], name)
	}
	s.yes("EXP08", exp, "TSV 行序、账号与队名逐字匹配", string(read(s.t, "id_teamName.tsv")) == tsv.String())
	code, _ = s.command(exp, "-f", "xlsx")
	rows = s.spreadsheet()
	s.yes("EXP09", exp, "XLSX 可重新打开，表头及 4 行数据", code == 0 && len(rows) == 5 && rows[0][0] == "编号" && rows[0][15] == "队员 3 T 恤尺码")
	if len(rows) == 5 {
		s.yes("XLSX01", exp, "校内 13 位学号文本、学院名和尺码", slices.Equal(rows[1], []string{"1", "新生队", "UESTC", "是", "新甲", "计算机学院", strings.TrimSuffix(studentAddr(1), suffix), "M", "新乙", "计算机学院", strings.TrimSuffix(studentAddr(2), suffix), "M"}))
		s.yes("XLSX02", exp, "跨年级校内队，12 位学号保留", len(rows[2]) == 12 && rows[2][6] == student && rows[2][3] == "是")
		s.yes("XLSX03", exp, "外校满队 16 列，学院、未填学号和尺码正确", slices.Equal(rows[3], []string{"3", "三人队🐼", "联合", "否", "甲", "数学学院", "", "S", "乙", "计算机学院", "", "M", "丁", "计算机学院", "", "M"}))
		s.yes("XLSX04", exp, "混合队按外校导出", len(rows[4]) == 12 && rows[4][2] == "联合" && rows[4][3] == "否")
	}
	s.notifications()
	s.deliveryFailures()
	s.exportErrors(a)
	code, _ = s.command(gen)
	s.yes("GEN05", gen, "重复执行生成命令后 4 队仍各有一个非空账号", code == 0 && s.scalar("select count(distinct team_account)::text from t_team where team_account<>'' and team_password<>''") == "4")
}

func (s *suite) notifications() {
	n := len(s.box.all())
	code, log := s.command(notify, "-s", "测试通知")
	messages := s.box.all()[n:]
	s.yes("ACC03", notify, "自定义主题，正常退出且失败名单为空", code == 0 && strings.Contains(log, "failed id: []"))
	s.record("ACC04", notify, "仅给 9 名已组队选手生成模拟邮件", "9", fmt.Sprint(len(messages)))
	seen := map[string]bool{}
	good := true
	for _, m := range messages {
		if seen[m.to] || m.to == "unassigned@example.invalid" {
			good = false
			continue
		}
		seen[m.to] = true
		var name, account, pass string
		err := s.db.QueryRow(s.t.Context(), "select u.user_name, t.team_account, t.team_password from t_user u join t_team t on u.belong_team=t.team_id where u.email=$1", m.to).Scan(&name, &account, &pass)
		good = good && err == nil && m.subject == "测试通知" && strings.Contains(m.body, html.EscapeString(name)) && strings.Contains(m.body, regName) && strings.Contains(m.body, account) && strings.Contains(m.body, pass) && strings.Contains(m.body, "测试组")
	}
	s.yes("ACC05", notify, "每人恰好一次，收件人、称呼、赛事名、签名、账号、密码逐一匹配", good && len(seen) == 9)
	// Rate limiting precedes each dial. TLS and DATA processing can finish
	// out of order, so compare the earliest and latest accepted connections.
	var starts time.Duration
	if len(messages) > 1 {
		first, last := messages[0].connected, messages[0].connected
		for _, m := range messages[1:] {
			if m.connected.Before(first) {
				first = m.connected
			}
			if m.connected.After(last) {
				last = m.connected
			}
		}
		starts = last.Sub(first)
		completions := messages[len(messages)-1].received.Sub(messages[0].received)
		s.t.Logf("ACC06 模拟 SMTP 首尾连接间隔 %s，首尾收件间隔 %s", starts, completions)
	}
	s.yes("ACC06", notify, "9 封模拟邮件首尾连接间隔不少于 450ms（15 封/秒，允许调度误差）",
		len(messages) == 9 && starts >= 450*time.Millisecond)
}

func (s *suite) deliveryFailures() {
	s.box.reject(mailA)
	n := len(s.box.all())
	code, log := s.command(notify)
	s.box.reject("")
	uid := s.scalar("select user_id::text from t_user where email=$1", mailA)
	s.yes("ACC09", notify, "模拟 1 人被拒时其余 8 人成功，日志准确列出失败 ID", len(s.box.all())-n == 8 && strings.Contains(log, "failed id: ["+uid+"]"))
	s.yes("ACC10", notify, "未设置 -s 时提供非空默认主题", s.box.last().subject != "")
	s.record("ACC11", notify, "部分失败应返回非零退出状态", "非零", exitLabel(code), "B11")
	s.yes("ACC14", notify, "部分失败时汇总计数并给出定向重试参数",
		strings.Contains(log, "total: 9, succeeded: 8, failed: 1") && strings.Contains(log, "-retry-ids "+uid), "B11")
	n = len(s.box.all())
	code, log = s.command(notify, "-retry-ids", uid+","+uid)
	s.yes("ACC15", notify, "恢复后仅补发给失败用户且重复 ID 去重",
		code == 0 && len(s.box.all()) == n+1 && s.box.last().to == mailA && strings.Contains(log, "total: 1, succeeded: 1, failed: 0"), "B11")
	for i, value := range []string{"", uid + ",999999", uid + ",bad"} {
		before := s.box.envelopes()
		code, _ = s.command(notify, "-retry-ids", value)
		s.yes(fmt.Sprintf("RETRY%02d", i+1), notify, "空、未知或非法补发名单必须整批拒绝且不联系收件人",
			code > 0 && before == s.box.envelopes(), "B11")
	}
	s.box.reject("*")
	n = len(s.box.all())
	code, log = s.command(notify)
	s.box.reject("")
	s.yes("ACC12", notify, "全部拒收时零封入箱并记录 9 条失败", n == len(s.box.all()) && strings.Count(log, "send email error") == 9)
	s.record("ACC13", notify, "全部失败应返回非零退出状态", "非零", exitLabel(code), "B11")
	s.yes("ACC16", notify, "全部失败时记录准确的成功和失败人数",
		strings.Contains(log, "total: 9, succeeded: 0, failed: 9"), "B11")
}

func exitLabel(code int) string {
	if code != 0 {
		return "非零"
	}
	return "0"
}

func (s *suite) exportErrors(a *browser) {
	const special = "甲\t乙\n丙\"丁"
	a.expect("EXP13", rename, "带制表符、换行和引号的队名可保存", obj{"team_name": special}, ok)
	code, _ := s.command(exp, "-f", "json")
	tsv := csv.NewReader(strings.NewReader(string(read(s.t, "id_teamName.tsv"))))
	tsv.Comma = '\t'
	tsv.FieldsPerRecord = 2
	rows, err := tsv.ReadAll()
	s.yes("EXP10", exp, "TSV 按四条记录两列读回完整的特殊队名",
		code == 0 && err == nil && len(rows) == 4 && rows[2][1] == special, "B12")
	a.expect("EXP11", rename, "恢复队名", obj{"team_name": "三人队🐼"}, ok)
	s.sql("update t_team set member_cnt=2 where team_name='三人队🐼'")
	a.expect("DB01", team, "构造成员数不一致时拒绝返回误导数据", nil, "1000 database error")
	code, log := s.command(exp, "-f", "json")
	s.yes("DB02", exp, "数据库人数不一致时中止导出", code != 0 && strings.Contains(log, "member cnt mismatched"))
	s.sql("update t_team set member_cnt=3 where team_name='三人队🐼'")
	s.sql("insert into t_team(team_name,member_cnt) values ('空队',0)")
	code, log = s.command(exp)
	s.yes("DB03", exp, "发现空队时退出并说明原因", code != 0 && strings.Contains(log, "no user record"))
	s.sql("delete from t_team where team_name='空队'")
	s.sql("update t_user set belong_team=(select team_id from t_team where team_name='三人队🐼') where email='unassigned@example.invalid'")
	code, log = s.command(exp)
	s.yes("DB04", exp, "发现 4 人队时中止导出", code != 0 && strings.Contains(log, "exceeds limit"))
	a.expect("DB05", team, "4 人异常队伍查询返回错误", nil, "1000 database error")
	s.sql("update t_user set belong_team=0 where email='unassigned@example.invalid'")
	s.consistency("DB06", team, "撤销临时异常数据后")
	must(s.t, os.Remove("teams.json"))
	must(s.t, os.Mkdir("teams.json", 0o700))
	code, log = s.command(exp, "-f", "json")
	s.yes("EXP12", exp, "目标文件无法写入时非零退出并报告路径", code != 0 && strings.Contains(log, "teams.json"))
	must(s.t, os.Remove("teams.json"))
	must(s.t, os.Remove("team_export.xlsx"))
	must(s.t, os.Mkdir("team_export.xlsx", 0o700))
	code, log = s.command(exp)
	s.yes("XLSX05", exp, "审核表写入失败时命令以非零状态结束并报告路径", code > 0 && strings.Contains(log, "team_export.xlsx"))
	must(s.t, os.Remove("team_export.xlsx"))
}
