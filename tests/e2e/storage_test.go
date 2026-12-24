//go:build e2e

package e2e

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/HeRaNO/xcpc-team-reg/internal/account"
	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/internal/config"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/rdb"
	cache "github.com/HeRaNO/xcpc-team-reg/internal/dal/redis"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
)

// These helpers also exercise exported DAL operations not called by a route.
func (s *suite) storage() {
	conf, loadErr := config.Load("qa.yaml")
	must(s.t, loadErr)
	must(s.t, rdb.Init(conf.RDB))
	must(s.t, cache.Init(conf.Redis))
	ctx := s.t.Context()
	addr := "dal@example.invalid"
	rec := &model.Auth{UserID: 90001, Email: addr, Pwd: "test-only"}
	s.yes("DAL01", "AddAuthInfo", "新增认证记录并同步缓存", account.AddAuthInfo(ctx, rec) == nil && s.key("UID:"+addr) == "90001")
	err := account.AddAuthInfo(ctx, rec)
	s.yes("DAL02", "AddAuthInfo", "重复写入返回业务错误", err != nil && err.Code() == "1002")
	s.yes("DAL03", "DelEmailUserID", "删除临时 UID 映射", cache.DelEmailUserID(ctx, addr) == nil && s.key("UID:"+addr) == "")
	err = account.CreateNewUser(ctx, &model.User{Name: "回滚测试", Email: addr, Tshirt: "L", School: 1}, "test-only")
	s.yes("DAL04", "CreateNewUser", "认证表唯一冲突时用户表回滚且不回填 UID", err != nil && err.Code() == "1002" && s.scalar("select count(*)::text from t_user where email=$1", addr) == "0" && s.key("UID:"+addr) == "")
	s.sql("delete from t_auth where user_id=90001")
	var tid int64
	must(s.t, s.db.QueryRow(ctx, "select team_id from t_team where team_name='三人队🐼'").Scan(&tid))
	usrs, err := rdb.GetUserInfosByTeamID(ctx, tid)
	s.yes("DAL05", "GetUserInfosByTeamID", "读取 3 名成员", err == nil && len(usrs) == 3)
	_, err = rdb.GetUserInfosByTeamID(ctx, 999999)
	s.yes("DAL06", "GetUserInfosByTeamID", "没有成员时返回错误", err != nil)
	_, err = rdb.GetTeamInfoByTeamID(ctx, 999999)
	s.yes("DAL07", "GetTeamInfoByTeamID", "不存在的队伍", err != nil && err.Error() == "no team record")
	_, err = rdb.GetUserInfoByID(ctx, 999999)
	s.yes("DAL08", "GetUserInfoByID", "不存在的选手", err != nil && err.Error() == "no user record")
	_, err = rdb.GetAuthInfo(ctx, 999999)
	s.yes("DAL09", "GetAuthInfo", "缺少认证记录时返回错误", err != nil)
	name, org := "测试队", "学院"
	_, _, err = rdb.CreateNewTeam(ctx, 999999, &model.TeamInfoModifyReq{TeamName: &name, TeamAffiliation: &org})
	s.yes("DAL10", "CreateNewTeam", "未找到建队者时回滚", err != nil && err.Error() == "no user record")
	err = rdb.UserJoinTeam(ctx, 999999, tid)
	s.yes("DAL11", "UserJoinTeam", "未找到入队者时回滚", err != nil && err.Error() == "no user record")
	err = rdb.UserQuitTeam(ctx, 999999)
	s.yes("DAL12", "UserQuitTeam", "未找到退队者时回滚", err != nil && err.Error() == "no user record")
	var free, member int64
	must(s.t, s.db.QueryRow(ctx, "select user_id from t_user where email='unassigned@example.invalid'").Scan(&free))
	must(s.t, s.db.QueryRow(ctx, "select user_id from t_user where email=$1", mailA).Scan(&member))
	err = rdb.UserJoinTeam(ctx, free, 999999)
	s.yes("DAL13", "UserJoinTeam", "目标队消失时返回未找到", err != nil && err.Error() == "no team record")
	err = rdb.UserJoinTeam(ctx, member, tid)
	s.yes("DAL14", "UserJoinTeam", "事务内拒绝重复入队", err != nil && err.Code() == "1002")
	_, _, err = rdb.CreateNewTeam(ctx, member, &model.TeamInfoModifyReq{TeamName: &name, TeamAffiliation: &org})
	s.yes("DAL15", "CreateNewTeam", "事务内拒绝重复建队", err != nil && err.Code() == "1002")
	s.sql("update t_team set member_cnt=0 where team_id=$1", tid)
	err = rdb.UserQuitTeam(ctx, member)
	s.yes("DAL16", "UserQuitTeam", "异常人数 0 时拒绝减员", err != nil && err.Code() == "1000")
	s.sql("update t_team set member_cnt=NULL where team_id=$1", tid)
	err = rdb.UserQuitTeam(ctx, member)
	s.yes("DAL19", "UserQuitTeam", "数据库人数为空时拒绝退队，保留成员和队伍",
		err != nil && err.Code() == "1000" && s.scalar(`select count(*)::text from t_user u
			join t_team t on u.belong_team=t.team_id where u.user_id=$1 and t.team_id=$2 and t.member_cnt is null`, member, tid) == "1")
	s.sql("update t_team set member_cnt=3 where team_id=$1", tid)
	s.sql("update t_user set belong_team=999999 where user_id=$1", free)
	err = rdb.UserQuitTeam(ctx, free)
	s.yes("DAL17", "UserQuitTeam", "失去队伍记录时返回错误", err != nil && err.Error() == "no team record")
	s.sql("update t_user set belong_team=0 where user_id=$1", free)
	s.consistency("DAL18", "PostgreSQL", "数据层异常测试后")
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	// Simulate a timed-out caller. Each cancelled operation must report an
	// error and roll back. No database shutdown or host-wide fault injection.
	_, _, createErr := rdb.CreateNewTeam(cancelled, free, &model.TeamInfoModifyReq{TeamName: &name, TeamAffiliation: &org})
	joinErr := rdb.UserJoinTeam(cancelled, free, tid)
	_, getTeamErr := rdb.GetTeamInfoByTeamID(cancelled, tid)
	_, lookupErr := account.GetUserIDByEmail(cancelled, addr)
	_, authErr := rdb.GetAuthInfo(cancelled, member)
	_, inviteErr := rdb.GetTeamInviteTokenByTeamID(cancelled, tid)
	for i, tc := range []struct {
		target string
		err    berrors.Berror
	}{
		{"CreateNewTeam", createErr},
		{"UserJoinTeam", joinErr},
		{"UserQuitTeam", rdb.UserQuitTeam(cancelled, member)},
		{"GetTeamInfoByTeamID", getTeamErr},
		{"GetUserIDByEmail", lookupErr},
		{"GetAuthInfo", authErr},
		{"GetTeamInviteTokenByTeamID", inviteErr},
		{"ResetUserPwd", rdb.ResetUserPwd(cancelled, free, name)},
		{"ModifyTeamInfoByTeamID", rdb.ModifyTeamInfoByTeamID(cancelled, tid, &model.TeamInfoModifyReq{TeamName: &name})},
		{"AddAuthInfo", account.AddAuthInfo(cancelled, rec)},
	} {
		s.yes(fmt.Sprintf("CANCEL%02d", i+1), tc.target, "调用方取消后返回错误", tc.err != nil && tc.err.Code() == "1000")
	}
	_, e := rdb.GetAllTeamInfos(cancelled)
	s.yes("CANCEL11", "GetAllTeamInfos", "取消批量读取后返回错误", e != nil)
	_, err = rdb.GetUserInfoByID(cancelled, member)
	s.yes("CANCEL12", "GetUserInfoByID", "与同组查询一致，响应调用方取消", err != nil && err.Code() == "1000", "B14")
	s.consistency("CANCEL13", "PostgreSQL", "取消操作后")
}

func (s *suite) cacheErrors() {
	ctx := s.t.Context()
	addr := "cancel@example.invalid"
	err := cache.ConsumeEmailToken(ctx, addr, "one", "register")
	s.yes("CACHE01", "ConsumeEmailToken", "无验证码记录视为未申请", err != nil && err.Error() == "invalid action")
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	s.yes("CACHE06", "ReserveEmailRequest", "同一邮箱只有首个申请成功且验证码未被覆盖",
		cache.ReserveEmailRequest(ctx, addr, "first", "one", "register", time.Minute, time.Hour) == nil &&
			cache.ReserveEmailRequest(ctx, addr, "second", "two", "reset", time.Minute, time.Hour) != nil &&
			s.key("EMAILTOKEN:"+addr) == "one" && s.key("EMAILACTION:"+addr) == "register", "B16")
	s.expire("EMAILREQ:" + addr)
	s.yes("CACHE07", "CancelEmailRequest", "旧请求迟到的拒收不会清除新申请",
		cache.ReserveEmailRequest(ctx, addr, "second", "two", "reset", time.Minute, time.Hour) == nil &&
			cache.CancelEmailRequest(ctx, addr, "first") == nil && s.key("EMAILREQ:"+addr) == "second" &&
			s.key("EMAILTOKEN:"+addr) == "two" && s.key("EMAILACTION:"+addr) == "reset", "B03")
	err = cache.ConsumeEmailToken(ctx, addr, "two", "register")
	s.yes("CACHE02", "ConsumeEmailToken", "错误动作不会消费验证码", err != nil && err.Error() == "invalid action")
	err = cache.ConsumeEmailToken(ctx, addr, "one", "reset")
	s.yes("CACHE03", "ConsumeEmailToken", "旧验证码不能消费新申请", err != nil && err.Error() == "invalid token")
	err = cache.ConsumeEmailToken(cancelled, addr, "two", "reset")
	s.yes("CACHE08", "ConsumeEmailToken", "取消消费操作时报告缓存错误", err != nil && err.Code() == "1000")
	s.yes("CACHE09", "ConsumeEmailToken", "失败和取消均保留原验证码与动作",
		s.key("EMAILTOKEN:"+addr) == "two" && s.key("EMAILACTION:"+addr) == "reset")

	start := make(chan struct{})
	results := make(chan berrors.Berror, 2)
	for range 2 {
		go func() {
			<-start
			results <- cache.ConsumeEmailToken(ctx, addr, "two", "reset")
		}()
	}
	close(start)
	var success, rejected int
	for range 2 {
		if err := <-results; err == nil {
			success++
		} else if err.Code() == "1002" {
			rejected++
		}
	}
	s.yes("CACHE13", "ConsumeEmailToken", "并发消费同一申请只有一次成功", success == 1 && rejected == 1, "B18")
	s.yes("CACHE14", "ConsumeEmailToken", "成功后同时清理验证码与动作，冷却仍生效",
		s.key("EMAILTOKEN:"+addr) == "" && s.key("EMAILACTION:"+addr) == "" && s.key("EMAILREQ:"+addr) == "second", "B18")
	if err := cache.CancelEmailRequest(ctx, addr, "second"); err != nil {
		s.t.Fatal("failed to clean up test email request")
	}
	for _, tc := range []struct {
		id, target string
		err        berrors.Berror
	}{
		{"CACHE04", "ReserveEmailRequest", cache.ReserveEmailRequest(cancelled, addr, "other", "test", "reset", time.Minute, time.Hour)},
		{"CACHE05", "CancelEmailRequest", cache.CancelEmailRequest(cancelled, addr, "other")},
		{"CACHE10", "SetEmailUserID", cache.SetEmailUserID(cancelled, 90001, addr)},
		{"CACHE11", "DelEmailUserID", cache.DelEmailUserID(cancelled, addr)},
	} {
		s.yes(tc.id, tc.target, "取消 Redis 操作返回缓存错误", tc.err != nil && tc.err.Code() == "1000")
	}
	s.yes("CACHE12", "Redis", "取消写操作未产生记录", s.key("UID:"+addr) == "" && s.key("EMAILTOKEN:"+addr) == "" && s.key("EMAILREQ:"+addr) == "" && s.key("EMAILACTION:"+addr) == "")
}

// Only called in the disposable schema created by this test. Each simulated
// dependency failure is reversed before the following scenario starts.
func (s *suite) dependencyFailures() {
	member := s.signedIn(mailA, changed)
	other := s.signedIn("unassigned@example.invalid", pwd)
	anon := s.browser()
	s.sql("alter table t_user rename to qa_unavailable_user")
	for i, tc := range []struct {
		b      *browser
		target string
		data   any
	}{
		{member, profile, nil},
		{member, team, nil},
		{member, edit, obj{"name": "甲"}},
		{member, rename, teamReq("甲", "校")},
		{other, create, teamReq("乙", "校")},
		{other, join, obj{}},
		{member, quit, nil},
		{anon, send, mailReq("absent@example.invalid", "register")},
		{anon, register, reg("absent@example.invalid", "")},
		{anon, login, credentials("absent@example.invalid", pwd)},
		{anon, forgot, reset("absent@example.invalid", "")},
	} {
		tc.b.expect(fmt.Sprintf("DEP%02d", i+1), tc.target, "用户表不可用时报告数据库错误", tc.data, "1000 database error")
	}
	code, log := s.command(notify)
	s.yes("DEP12", notify, "无法读取收件人时非零退出", code > 0 && strings.Contains(log, "cannot get all users"))
	code, log = s.command(exp)
	s.yes("DEP13", exp, "无法读取队员时非零退出", code > 0 && strings.Contains(log, "cannot get all team infos"))
	s.sql("alter table qa_unavailable_user rename to t_user")
	s.sql("alter table t_team rename to qa_unavailable_team")
	member.expect("DEP14", team, "队伍表不可用", nil, "1000 database error")
	member.expect("DEP15", quit, "队伍表不可用时回滚", nil, "1000 database error")
	other.expect("DEP16", create, "队伍表不可用时建队失败", teamReq("乙", "校"), "1000 database error")
	for i, bin := range []string{notify, gen, exp} {
		code, log = s.command(bin)
		s.yes(fmt.Sprintf("DEP%02d", i+17), bin, "队伍表不可用时非零退出", code > 0 && strings.Contains(log, "cannot get all team"))
	}
	s.sql("alter table qa_unavailable_team rename to t_team")
	s.sql("alter table t_auth rename to qa_unavailable_auth")
	anon.expect("DEP20", login, "认证表不可用", credentials(mailA, changed), "1000 database error")
	s.sql("alter table qa_unavailable_auth rename to t_auth")
	member.expect("DEP21", profile, "恢复后用户查询正常", nil, ok)
	member.expect("DEP22", team, "恢复后队伍查询正常", nil, ok)
	s.consistency("DEP23", "PostgreSQL", "故障恢复后")
}

func (s *suite) partialBatch() {
	// Fail precisely the second write in an otherwise empty account batch.
	s.sql("update t_team set team_account='', team_password=''")
	s.sql("alter table t_team add constraint qa_second_item check(team_account<>'team002')")
	code, log := s.command(gen)
	s.yes("GEN06", gen, "第二队写入失败时非零退出", code > 0 && strings.Contains(log, "update failed"))
	// Partial results are allowed, but neither downstream command may proceed.
	code, log = s.command(exp, "-f", "json")
	s.yes("GEN09", exp, "生成中断后拒绝导出不完整账号", code > 0 && strings.Contains(log, "missing account"), "B08")
	before := s.box.envelopes()
	code, log = s.command(notify)
	s.yes("GEN10", notify, "生成中断后拒绝批量通知，零个收件人",
		code > 0 && strings.Contains(log, "missing account") && before == s.box.envelopes(), "B09")
	s.sql("alter table t_team drop constraint qa_second_item")
	code, _ = s.command(gen)
	s.yes("GEN08", gen, "撤销故障后重跑成功，4 个账号完整", code == 0 && s.scalar("select count(*)::text from t_team where team_account<>'' and team_password<>''") == "4")
}
