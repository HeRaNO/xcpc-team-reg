//go:build e2e

package e2e

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
)

func (s *suite) signedIn(addr, pass string) *browser {
	s.t.Helper()
	b := s.browser()
	if r := b.call(login, credentials(addr, pass)); r.summary() != ok {
		s.t.Fatalf("登录准备失败 %s", r.summary())
	}
	return b
}

// Every participant in the normal workflows registers through the API.
func (s *suite) newUser(addr, name string) *browser {
	s.t.Helper()
	request := identity(addr)
	request["type"] = "register"
	b := s.browser()
	if r := b.call(send, request); r.summary() != ok {
		s.t.Fatalf("准备测试收件箱失败 %s", r.summary())
	}
	q := reg(addr, s.code(addr))
	q["name"] = name
	if r := b.call(register, q); r.summary() != ok {
		s.t.Fatalf("准备参赛人失败 %s", r.summary())
	}
	return s.signedIn(addr, pwd)
}

func teamReq(name, org string) obj { return obj{"team_name": name, "team_affiliation": org} }
func (s *suite) consistency(id, target, desc string) {
	// Check both directions: no orphan memberships, no empty/overfull team,
	// and the stored counter must match the actual members of every team.
	count := s.scalar(`select count(*)::text from (
        select t.team_id from t_team t left join t_user u on u.belong_team=t.team_id
        group by t.team_id having count(u.user_id)<>t.member_cnt or count(u.user_id) not between 1 and 3
        union all
        select u.belong_team from t_user u left join t_team t on u.belong_team=t.team_id
        where u.belong_team<>0 and t.team_id is null
    ) broken`)
	s.record(id, target, desc+"，异常队伍或孤立成员数", "0", count)
}

type operation struct {
	b      *browser
	target string
	req    any
}

func together(ops ...operation) []string {
	start := make(chan struct{})
	results := make([]string, len(ops))
	var wg sync.WaitGroup
	for i, op := range ops {
		wg.Go(func() {
			<-start
			results[i] = op.b.call(op.target, op.req).summary()
		})
	}
	close(start)
	wg.Wait()
	sort.Strings(results)
	return results
}

func (s *suite) teams() {
	a := s.signedIn(mailA, changed)
	b := s.signedIn(student+suffix, changed)
	c := s.newUser(mailB, "乙")
	d := s.newUser("d@example.invalid", "丁")
	e := s.newUser("e@example.invalid", "戊")
	a.expect("TEAM01", team, "未组队查询", nil, notMember)
	a.expect("TEAM02", rename, "未组队修改队伍", teamReq("甲队", "组织"), notMember)
	a.expect("TEAM03", quit, "未组队退出", nil, "1002 user is not in a team")
	for i, tc := range []struct {
		label string
		body  any
		want  string
	}{
		{"JSON 损坏", "{", badFormat},
		{"没有队名", obj{}, "1002 team name should not be empty"},
		{"没有组织", obj{"team_name": "甲"}, "1002 affiliation name should not be empty"},
		{"全空白队名", teamReq("　 ", "学院"), invalidName},
		{"全空白组织", teamReq("甲", "  "), invalidOrg},
		{"26 个中文字符队名", teamReq(strings.Repeat("甲", 26), "学院"), invalidName},
		{"26 个字符组织", teamReq("甲", strings.Repeat("校", 26)), invalidOrg},
	} {
		a.expect(fmt.Sprintf("CRT%02d", i+1), create, tc.label, tc.body, tc.want)
	}
	s.sql("alter table t_user add constraint qa_fail_write check(belong_team=0) not valid")
	a.expect("TX01", create, "模拟插入队伍后用户更新失败", teamReq("回滚", "学院"), "1000 database error")
	s.sql("alter table t_user drop constraint qa_fail_write")
	s.record("TX02", create, "事务回滚后无空队残留", "0", s.scalar("select count(*)::text from t_team"))
	name, org := strings.Repeat("队", 25), strings.Repeat("院", 25)
	invite := a.expect("CRT08", create, "25 字符队名和组织，含首尾空白", teamReq("  "+name+"　", " "+org+" "), ok).data()
	tid, _ := invite["team_id"].(string)
	token, _ := invite["invite_token"].(string)
	s.yes("CRT09", create, "返回字符串队号和 8 位邀请标识", regexp.MustCompile(`^[1-9][0-9]*$`).MatchString(tid) && regexp.MustCompile(`^[0-9a-zA-Z]{8}$`).MatchString(token))
	a.expect("CRT10", create, "重复建队", teamReq("新队", "学校"), inTeam)
	b.expect("CRT11", create, "同名队伍", teamReq(name, org), duplicateTeam)
	info := a.expect("TEAM04", team, "查询刚创建的队伍", nil, ok).data()
	s.yes("TEAM05", team, "队号、队名、组织、邀请码、成员数及未生成的账号字段", fmt.Sprint(info["team_id"]) == tid && info["team_name"] == name && info["affiliation"] == org && info["invite_token"] == token && info["mem_cnt"] == float64(1) && info["account"] == "" && info["password"] == "")
	a.expect("EDT01", rename, "JSON 错误", "{", badFormat)
	a.expect("EDT02", rename, "队名空白", obj{"team_name": " "}, invalidName)
	a.expect("EDT03", rename, "组织名空白", obj{"team_affiliation": " "}, invalidOrg)
	a.expect("EDT04", rename, "队名 26 字符", obj{"team_name": name + "队"}, invalidName)
	a.expect("EDT05", rename, "组织 26 字符", obj{"team_affiliation": org + "院"}, invalidOrg)
	a.expect("EDT06", rename, "仅改队名为单字", obj{"team_name": " 甲 "}, ok)
	a.expect("EDT07", rename, "仅改组织为单字", obj{"team_affiliation": "　校 "}, ok)
	info = a.call(team, nil).data()
	s.yes("EDT08", team, "两次部分修改均保留，首尾空白已去掉", info["team_name"] == "甲" && info["affiliation"] == "校")
	other := e.expect("CRT12", create, "不同用户创建另一支队", teamReq("乙", "校"), ok).data()
	a.expect("EDT09", rename, "修改成另一队的名字", teamReq("乙", "变更"), duplicateTeam)
	info = a.call(team, nil).data()
	s.yes("EDT10", team, "冲突后队名及组织均未变化", info["team_name"] == "甲" && info["affiliation"] == "校")
	a.expect("JOIN01", join, "在队用户再次加入", other, inTeam)
	for i, tc := range []struct {
		label string
		body  any
		want  string
	}{
		{"JSON 错误", "{", badFormat},
		{"未传队号", obj{}, "1002 invalid team id"},
		{"非数字队号", obj{"team_id": "abc"}, "1002 invalid team id"},
		{"队号溢出", obj{"team_id": "9223372036854775808"}, "1002 invalid team id"},
		{"无此队伍", obj{"team_id": "999999"}, "1002 no team record"},
		{"未填写邀请标识", obj{"team_id": tid}, "1002 invalid invite token"},
		{"邀请标识不匹配", obj{"team_id": tid, "invite_token": "wrong"}, "1002 invalid invite token"},
	} {
		b.expect(fmt.Sprintf("JOIN%02d", i+2), join, tc.label, tc.body, tc.want)
	}
	s.sql("alter table t_user add constraint qa_fail_write check(belong_team=0) not valid")
	b.expect("TX03", join, "用户归属写入失败", invite, "1000 database error")
	s.sql("alter table t_user drop constraint qa_fail_write")
	s.consistency("TX04", join, "入队事务回滚")
	s.sql("alter table t_team add constraint qa_fail_join_count check(member_cnt<>2) not valid")
	b.expect("TX07", join, "归属已写入但人数自增失败", invite, "1000 database error")
	s.sql("alter table t_team drop constraint qa_fail_join_count")
	s.yes("TX08", join, "第二步失败后申请者仍未入队且人数仍为 1",
		b.call(profile, nil).data()["teamid"] == float64(0) && a.call(team, nil).data()["mem_cnt"] == float64(1))
	b.expect("JOIN09", join, "使用建队响应入队", invite, ok)
	b.expect("EDT11", rename, "队员同时修改队名和组织", teamReq("混合队", "混合校"), ok)
	info = a.expect("TEAM06", team, "另一成员查询变更", nil, ok).data()
	members, _ := info["member"].([]any)
	s.yes("TEAM07", team, "两名成员及最新队名与组织", len(members) == 2 && info["mem_cnt"] == float64(2) && info["team_name"] == "混合队" && info["affiliation"] == "混合校")
	got := together(operation{c, join, invite}, operation{d, join, invite})
	s.record("CON01", join, "两人并发竞争第 3 个名额", "0 / 1002 cannot join in the team", strings.Join(got, " / "))
	s.consistency("CON02", join, "并发入队后")
	if c.call(profile, nil).data()["teamid"] == float64(0) {
		c, d = d, c
	}
	d.expect("JOIN10", join, "满 3 人后不能再加入", invite, "1002 cannot join in the team")
	s.sql("alter table t_team add constraint qa_fail_count check(member_cnt<>2) not valid")
	c.expect("TX05", quit, "用户已更新但队伍减员失败", nil, "1000 database error")
	s.sql("alter table t_team drop constraint qa_fail_count")
	s.consistency("TX06", quit, "退队事务回滚")
	c.expect("QUIT01", quit, "从满队退出一人", nil, ok)
	c.expect("QUIT02", profile, "退队后读取用户", nil, ok)
	s.yes("QUIT03", profile, "退队后队号归零", c.call(profile, nil).data()["teamid"] == float64(0))
	got = together(operation{c, join, invite}, operation{c, join, other})
	s.record("CON03", join, "同一人同时申请两队", "0 / "+inTeam, strings.Join(got, " / "))
	s.consistency("CON04", join, "一人双请求后")
	c.expect("QUIT04", quit, "退出并发加入的队伍", nil, ok)
	got = together(operation{a, quit, nil}, operation{b, quit, nil})
	s.record("CON05", quit, "最后两人并发退队", "0 / 0", strings.Join(got, " / "))
	s.consistency("CON06", quit, "并发退队后")
	c.expect("QUIT05", join, "已解散队伍不再可加入", invite, "1002 no team record")
	s.sql("create table qa_keep_team (team_id bigint references t_team(team_id))")
	s.sql("insert into qa_keep_team select team_id from t_team")
	e.expect("TX09", quit, "最后一人退出时模拟队伍删除失败", nil, "1000 database error")
	s.yes("TX10", quit, "删除失败后用户归属与队伍人数均已回滚", e.call(team, nil).data()["mem_cnt"] == float64(1))
	s.sql("drop table qa_keep_team")
	e.expect("QUIT06", quit, "单成员退出删除队伍", nil, ok)
	s.record("QUIT07", quit, "所有队伍已解散", "0", s.scalar("select count(*)::text from t_team"))
	got = together(operation{a, create, teamReq("并发1", "校")}, operation{a, create, teamReq("并发2", "校")})
	s.record("CON07", create, "同一人并发建队", "0 / "+inTeam, strings.Join(got, " / "))
	s.consistency("CON08", create, "并发建队后")
	got = together(operation{a, quit, nil}, operation{a, quit, nil})
	s.record("QUIT08", quit, "同一成员并发退队只成功一次", "0 / 1002 user is not in a team", strings.Join(got, " / "))

	invite = a.expect("CON09", create, "创建并发建队与入队的目标队伍", teamReq("目标队", "校"), ok).data()
	got = together(operation{b, create, teamReq("另一个队", "校")}, operation{b, join, invite})
	s.record("CON10", join, "同一用户同时建队与入队，只有一项成功", "0 / "+inTeam, strings.Join(got, " / "))
	s.consistency("CON11", team, "建队与入队竞争后")
	b.expect("CON12", quit, "成功加入或建队的用户可正常退出", nil, ok)

	got = together(operation{a, quit, nil}, operation{c, join, invite})
	s.yes("CON13", join, "最后一名队员退出时有新成员加入，结果符合任一执行顺序",
		got[0] == ok && (got[1] == ok || got[1] == "1002 no team record"))
	s.consistency("CON14", team, "解散与入队竞争后")
	if got[1] == ok && c.call(quit, nil).summary() != ok {
		s.t.Fatal("无法清理最后加入的成员")
	}
	s.record("CON15", quit, "并发操作及清理后没有遗留队伍", "0", s.scalar("select count(*)::text from t_team"))
}
