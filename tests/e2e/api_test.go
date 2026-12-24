//go:build e2e

package e2e

import (
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	send          = "POST /sendEmail"
	register      = "POST /register"
	login         = "POST /login"
	forgot        = "POST /forgot"
	logout        = "POST /logout"
	profile       = "GET /getUserInfo"
	team          = "GET /getTeamInfo"
	edit          = "POST /modifyUserInfo"
	rename        = "POST /modifyTeamInfo"
	create        = "POST /createTeam"
	join          = "POST /joinTeam"
	quit          = "POST /quitTeam"
	ok            = "0"
	badFormat     = "1002 wrong request format"
	noMethod      = "1002 should choose one method"
	noUser        = "1002 no such user"
	invalidID     = "1002 invalid student id"
	badAction     = "1002 invalid action"
	badCode       = "1002 invalid token"
	badSize       = "1002 invalid t-shirt size"
	badSchool     = "1002 invalid school id"
	badName       = "1002 name cannot be empty"
	longName      = "1002 name cannot exceed 50 characters"
	longEmail     = "1002 email cannot exceed 254 bytes"
	badEmail      = "1002 invalid email address"
	longPassword  = "1002 password cannot exceed 64 characters"
	emptyPassword = "1002 password cannot be empty"
	duplicateUser = "1002 email has already been registered"
	notMember     = "1002 user hasn't joined a team"
	inTeam        = "1002 user has already joined in a team"
	invalidName   = "1002 team name too long or too short"
	invalidOrg    = "1002 affiliation name too long or too short"
	duplicateTeam = "1002 team name has already been used"
	limited       = "1002 email request too frequent"
	mailA         = "a@example.invalid"
	mailB         = "b@example.invalid"
	student       = "202400000001"
	suffix        = "@std.uestc.edu.cn"
	pwd           = "Test-only-01"
	changed       = "Test-only-02"
)

var (
	teamWrites = []string{create, join, rename, quit}
	mailToken  = regexp.MustCompile(`^[0-9a-zA-Z]{8}$`)
)

func (s *suite) public() {
	b := s.browser()
	r := b.expect("PUB01", "GET /", "服务可用且响应为 JSON", nil, ok)
	s.yes("PUB02", "GET /", "服务标识 xcpc-team-reg", r.Data == "xcpc-team-reg")
	r = b.expect("PUB03", "GET /getIDSchool", "学院列表", nil, ok)
	s.yes("PUB04", "GET /getIDSchool", "编号从 1 开始且与配置顺序一致", len(r.data()) == 2 && r.data()["1"] == "计算机学院" && r.data()["2"] == "数学学院")
	r = b.expect("PUB05", "GET /getContestInfo", "赛事信息", nil, ok)
	d := r.data()
	s.yes("PUB06", "GET /getContestInfo", "名称、说明、起止时间和 6 档尺码", len(d) == 5 && d["name"] == regName && d["note"] == "仅测试" && d["start_time"] == openStart && d["end_time"] == openEnd && fmt.Sprint(d["tshirt_size"]) == "[S M L XL 2XL 3XL]")
	for i, target := range []string{profile, team, edit, create, join, quit, rename, logout} {
		b.expect(fmt.Sprintf("MW%02d", i+1), target, "未登录访问", nil, "1001 no session found")
	}
	for i, target := range []string{send, register, forgot, login} {
		b.expect(fmt.Sprintf("FMT%02d", i+1), target, "JSON 不完整", "{", badFormat)
	}
	for i, target := range []string{"GET /unknown", "POST /getContestInfo", "GET /login"} {
		r = b.call(target, nil)
		s.record(fmt.Sprintf("HTTP%02d", i+1), target, "未注册路由或错误方法", "404", fmt.Sprint(r.status))
	}
	for i, scheme := range []string{"http", "https"} {
		origin := scheme + "://" + domain
		r = b.call("OPTIONS /login", nil, "Origin", origin, "Access-Control-Request-Method", "POST", "Access-Control-Request-Headers", "Content-Type")
		h := r.header
		s.yes(fmt.Sprintf("CORS%02d", i+1), "OPTIONS /login", scheme+" 域预检允许 POST、Content-Type、携带凭据和 300 秒缓存", r.status == 204 && h.Get("Access-Control-Allow-Origin") == origin && h.Get("Access-Control-Allow-Credentials") == "true" && h.Get("Access-Control-Max-Age") == "300" && strings.Contains(h.Get("Access-Control-Allow-Methods"), "POST") && strings.Contains(strings.ToLower(h.Get("Access-Control-Allow-Headers")), "content-type"))
	}
	r = b.call("GET /", "", "Origin", "https://outside.invalid")
	s.yes("CORS03", "GET /", "非配置域未授予跨域权限", r.header.Get("Access-Control-Allow-Origin") == "")
}

func mailReq(email, action string) obj { return obj{"email": email, "type": action} }
func identity(addr string) obj {
	if strings.HasSuffix(addr, suffix) {
		return obj{"stuid": strings.TrimSuffix(addr, suffix)}
	}
	return obj{"email": addr}
}

func reg(addr, code string) obj {
	q := identity(addr)
	q["pwd_token"] = pwd
	q["email_token"] = code
	q["action"] = "register"
	q["name"] = "  甲  "
	q["school"] = 1
	q["tshirt"] = "M"
	return q
}

func credentials(addr, password string) obj { q := identity(addr); q["pwd_token"] = password; return q }

func reset(addr, code string) obj {
	q := credentials(addr, changed)
	q["email_token"] = code
	q["action"] = "reset"
	return q
}

func (s *suite) code(addr string) string {
	msg := s.box.last()
	token := s.key("EMAILTOKEN:" + addr)
	if msg.to != addr || !mailToken.MatchString(token) || !strings.Contains(msg.body, token) {
		s.t.Fatalf("收件人或验证码渲染不符合预期，目标 %s，实际 %s", addr, msg.to)
	}
	return token
}

func (s *suite) accounts() {
	b := s.browser()
	b.expect("MAIL01", send, "未指定学号或邮箱", obj{"type": "register"}, noMethod)
	b.expect("MAIL02", send, "无效操作类型", mailReq(mailA, "join"), badAction)
	b.expect("MAIL03", send, "未注册邮箱申请重置", mailReq(mailA, "reset"), "1002 email hasn't been registered")
	for i, id := range []string{"", "12345678901", "12345678901234", "12345678901a"} {
		b.expect(fmt.Sprintf("MAIL%02d", i+4), send, "学号非法，值为「"+id+"」", obj{"stuid": id, "type": "register"}, invalidID)
	}
	s.yes("MAIL08", send, "上述无效请求均未触发 SMTP", len(s.box.all()) == 0)
	b.expect("MAIL09", send, "邮箱申请注册验证码，模拟 STARTTLS", mailReq(mailA, "register"), ok)
	token := s.code(mailA)
	m := s.box.last()
	s.yes("MAIL10", send, "收发地址、主题、签名、8 位验证码和注册动作", strings.Contains(m.from, "qa@example.invalid") && m.subject != "" && strings.Contains(m.body, "测试组") && strings.Contains(m.body, token) && s.key("EMAILACTION:"+mailA) == "register")
	for i, k := range []string{"EMAILTOKEN:", "EMAILACTION:", "EMAILREQ:"} {
		ttl, err := s.cache.TTL(s.t.Context(), k+mailA).Result()
		must(s.t, err)
		want := []time.Duration{10 * time.Minute, 10 * time.Minute, 2 * time.Minute}[i]
		s.yes(fmt.Sprintf("MAIL%02d", i+11), send, fmt.Sprintf("%s 有效期 %s（允许 5 秒执行误差）", k, want), ttl >= (want-5*time.Second) && ttl <= want)
	}
	b.expect("MAIL14", send, "冷却期内重复申请", mailReq(mailA, "register"), limited)
	s.yes("MAIL15", send, "冷却期内未追加邮件或覆盖验证码", len(s.box.all()) == 1 && token == s.key("EMAILTOKEN:"+mailA))
	a := reg(mailA, token)
	for i, tc := range []struct {
		desc  string
		delta obj
		want  string
	}{
		{"未指定邮箱或学号", obj{"email": nil}, noMethod},
		{"学号长度不足", obj{"email": nil, "stuid": "123"}, invalidID},
		{"姓名仅含空白", obj{"name": "　 "}, badName},
		{"学院为 0", obj{"school": 0}, badSchool},
		{"学院超过配置范围", obj{"school": 3}, badSchool},
		{"不支持的尺码", obj{"tshirt": "4XL"}, badSize},
		{"学院字段类型错误", obj{"school": "学院"}, badFormat},
		{"验证码为空", obj{"email_token": ""}, badCode},
		{"操作类型不一致", obj{"action": "reset"}, badAction},
		{"缺少操作类型", obj{"action": nil}, badAction},
	} {
		q := maps.Clone(a)
		maps.Copy(q, tc.delta)
		b.expect(fmt.Sprintf("REG%02d", i+2), register, tc.desc, q, tc.want)
	}
	s.yes("REG12", register, "输入错误后无用户记录且原验证码仍有效", s.scalar("select count(*)::text from t_user") == "0" && s.key("EMAILTOKEN:"+mailA) == token)
	b.expect("REG01", register, "邮箱注册", a, ok)
	s.yes("REG13", register, "姓名去空白，用户和认证各一行、关联正确，密码经哈希存储", s.scalar("select count(*)::text from t_user u join t_auth a using(user_id,email) where email=$1 and user_name='甲' and length(pwd)=64 and pwd<>$2", mailA, pwd) == "1")
	s.yes("REG14", register, "成功后删除验证码和动作，保留冷却及 UID 缓存", s.key("EMAILTOKEN:"+mailA) == "" && s.key("EMAILACTION:"+mailA) == "" && s.key("EMAILREQ:"+mailA) != "" && s.key("UID:"+mailA) != "")
	b.expect("REG15", register, "同一邮箱重复注册", a, duplicateUser)
	b.expect("MAIL16", send, "已注册邮箱申请注册", mailReq(mailA, "register"), duplicateUser)
	b.expect("LOG03", login, "没有登录方式", obj{"pwd_token": pwd}, noMethod)
	b.expect("LOG04", login, "用户尚未注册", credentials(mailB, pwd), noUser)
	b.expect("LOG05", login, "测试用户密码输入有误", credentials(mailA, "mistyped"), "1002 wrong password")
	s.expire("UID:" + mailA)
	r := b.expect("LOG01", login, "邮箱正常登录", credentials(mailA, pwd), ok)
	cookies := (&http.Response{Header: r.header}).Cookies()
	s.yes("LOG02", login, "设置 HZ_SESSION，根路径、HttpOnly、Lax 和三天有效期", len(cookies) == 1 && cookies[0].Name == "HZ_SESSION" && cookies[0].Path == "/" && cookies[0].HttpOnly && cookies[0].SameSite == http.SameSiteLaxMode && cookies[0].MaxAge == 259200)
	s.yes("LOG06", login, "UID 缓存过期后从数据库回填", s.key("UID:"+mailA) == s.scalar("select user_id::text from t_user where email=$1", mailA))
	keys, err := s.cache.Keys(s.t.Context(), "SESSION:*").Result()
	must(s.t, err)
	if len(keys) != 1 {
		s.t.Fatalf("预期仅一个新会话，实际 %d", len(keys))
	}
	ttl, err := s.cache.TTL(s.t.Context(), keys[0]).Result()
	must(s.t, err)
	observed := "约 72 小时"
	if ttl < 72*time.Hour-10*time.Second || ttl > 72*time.Hour {
		observed = ttl.String()
		if ttl < 0 {
			observed = "无过期时间（TTL=-1）"
		}
	}
	s.record("LOG12", login, "Redis 会话过期时间与三天 Cookie 一致", "约 72 小时", observed, "B07")
	for i, target := range []string{login, register, forgot} {
		b.expect(fmt.Sprintf("MW%02d", i+9), target, "已登录再次调用游客接口", obj{}, "1001 login status hasn't expired")
	}
	r = b.expect("USR01", profile, "登录后读取资料", nil, ok)
	d := r.data()
	s.yes("USR02", profile, "外校用户 6 项资料及未组队状态", len(d) == 6 && d["name"] == "甲" && d["school"] == float64(1) && d["stuid"] == "" && d["teamid"] == float64(0) && d["is_uestc_stu"] == float64(0) && d["tshirt"] == "M")
	b.expect("USR03", edit, "非法 JSON", "{", badFormat)
	b.expect("USR04", edit, "非法尺码", obj{"tshirt": "xx"}, badSize)
	b.expect("USR05", edit, "负学院号", obj{"school": -1}, badSchool)
	b.expect("USR06", edit, "空白姓名", obj{"name": "　"}, badName)
	b.expect("USR07", edit, "同时修改 3 个字段", obj{"name": "  测试甲　", "school": 2, "tshirt": "3XL"}, ok)
	b.expect("USR08", edit, "仅改尺码", obj{"tshirt": "S"}, ok)
	d = b.call(profile, nil).data()
	s.yes("USR09", profile, "姓名去空白，部分更新保留其余字段", d["name"] == "测试甲" && d["school"] == float64(2) && d["tshirt"] == "S")
	b.expect("USR10", edit, "50 个中文字符的姓名", obj{"name": strings.Repeat("张", 50)}, ok)
	b.expect("USR11", edit, "姓名超出数据库上限（51 字符）", obj{"name": strings.Repeat("张", 51)}, longName, "B01")
	s.yes("USR12", profile, "修改失败保留 50 字符姓名", b.call(profile, nil).data()["name"] == strings.Repeat("张", 50))
	b.expect("USR13", edit, "恢复测试姓名", obj{"name": "甲"}, ok)
	remaining, err := s.cache.PTTL(s.t.Context(), keys[0]).Result()
	must(s.t, err)
	s.yes("LOG14", login, "读取和修改资料未延长会话到期时间", remaining > 0 && remaining < 72*time.Hour, "B07")
	r = b.expect("LOG07", logout, "正常退出", obj{}, ok)
	cookies = (&http.Response{Header: r.header}).Cookies()
	s.yes("LOG08", logout, "清除浏览器 Cookie", len(cookies) == 1 && (cookies[0].MaxAge < 0 || (!cookies[0].Expires.IsZero() && cookies[0].Expires.Before(time.Now()))))
	s.record("LOG13", logout, "退出后 Redis 会话记录数", "0", fmt.Sprint(len(s.cache.Keys(s.t.Context(), "SESSION:*").Val())))
	b.expect("LOG09", profile, "退出后无法读取资料", nil, "1001 no session found")
	b.expect("LOG10", login, "退出后可再次登录", credentials(mailA, pwd), ok)
	b.expect("LOG11", logout, "再次退出", nil, ok)
	s.passwords()
	s.mailFailures()
}

func (s *suite) passwords() {
	b := s.browser()
	b.expect("PWD01", forgot, "没有重置方式", obj{}, noMethod)
	b.expect("PWD02", forgot, "未注册用户", reset(mailB, ""), noUser)
	b.expect("PWD03", forgot, "未申请验证码", reset(mailA, ""), badAction)
	s.expire("EMAILREQ:" + mailA)
	b.expect("PWD04", send, "冷却结束后请求重置", mailReq(mailA, "reset"), ok)
	code := s.code(mailA)
	m := s.box.last()
	s.yes("PWD05", send, "重置邮件有主题，验证码和动作正确", m.subject != "" && strings.Contains(m.body, code) && s.key("EMAILACTION:"+mailA) == "reset")
	req := reset(mailA, code)
	req["action"] = "register"
	b.expect("PWD06", forgot, "错误操作", req, badAction)
	b.expect("PWD07", forgot, "验证码不符", reset(mailA, "wrong"), badCode)
	b.expect("PWD08", forgot, "邮箱重置成功", reset(mailA, code), ok)
	b.expect("PWD09", forgot, "成功后不可重复提交", reset(mailA, code), badAction)
	b.expect("PWD10", login, "重置后旧密码失效", credentials(mailA, pwd), "1002 wrong password")
	b.expect("PWD11", login, "重置后新密码生效", credentials(mailA, changed), ok)
	b.expect("PWD12", logout, "退出邮箱账户", nil, ok)
	addr := student + suffix
	q := identity(addr)
	q["type"] = "register"
	b.expect("STU01", send, "12 位学号申请注册验证码", q, ok)
	old := s.code(addr)
	s.expire("EMAILTOKEN:"+addr, "EMAILACTION:"+addr)
	b.expect("STU02", register, "验证码和动作过期", reg(addr, old), badAction)
	s.expire("EMAILREQ:" + addr)
	b.expect("STU03", send, "重新申请学号验证码", q, ok)
	b.expect("STU04", register, "学号注册", reg(addr, s.code(addr)), ok)
	b.expect("STU05", login, "学号登录", credentials(addr, pwd), ok)
	d := b.call(profile, nil).data()
	s.yes("STU06", profile, "学号及校内身份标记", d["stuid"] == student && d["is_uestc_stu"] == float64(1))
	b.expect("STU07", logout, "退出校内账户", nil, ok)
	s.expire("EMAILREQ:" + addr)
	q["type"] = "reset"
	b.expect("STU08", send, "学号请求重置", q, ok)
	b.expect("STU09", forgot, "学号重置", reset(addr, s.code(addr)), ok)
	b.expect("STU10", login, "学号使用新密码登录", credentials(addr, changed), ok)
	b.expect("STU11", logout, "重置后退出", nil, ok)
}

// 64 bytes before the @ and 189 after it. Each DNS label fits in 63 bytes.
func maxAddress() string {
	return strings.Repeat("a", 64) + "@" + strings.Repeat("d", 63) + "." +
		strings.Repeat("e", 63) + "." + strings.Repeat("f", 53) + ".invalid"
}

func (s *suite) mailFailures() {
	b := s.browser()
	bad := "not-an-email"
	tooLong := strings.Replace(maxAddress(), ".invalid", "g.invalid", 1)
	longLocal := strings.Repeat("a", 65) + "@example.invalid"
	before := s.box.envelopes()
	b.expect("MAIL17", send, "邮箱格式错误", mailReq(bad, "register"), badEmail, "B02")
	b.expect("MAIL18", send, "邮箱为空串", mailReq("", "register"), badEmail, "B02")
	b.expect("REG19", send, "申请时拒绝 255 字节邮箱", mailReq(tooLong, "register"), longEmail, "B06")
	b.expect("REG22", register, "注册时拒绝 255 字节邮箱", reg(tooLong, ""), longEmail, "B06")
	b.expect("PWD22", forgot, "重置时拒绝无效邮箱", reset(bad, ""), badEmail, "B02")
	b.expect("MAIL25", send, "拒绝超过 64 字节的邮箱本地部分", mailReq(longLocal, "register"), "1002 email local part cannot exceed 64 bytes", "B06")
	untouched := before == s.box.envelopes()
	for _, invalid := range []string{bad, "", tooLong, longLocal} {
		untouched = untouched && s.key("EMAILREQ:"+invalid) == "" &&
			s.key("EMAILTOKEN:"+invalid) == "" && s.key("EMAILACTION:"+invalid) == ""
	}
	s.yes("MAIL24", send, "无效地址未产生收件人、验证码、动作或冷却记录", untouched)
	addr := "reject@example.invalid"
	s.box.reject(addr)
	n := len(s.box.all())
	r := b.call(send, mailReq(addr, "register"))
	s.yes("MAIL19", send, "模拟 SMTP 550 时响应内部错误且收件箱未增加", r.Code == "1000" && strings.Contains(r.Msg, "550") && len(s.box.all()) == n)
	s.box.reject("")
	remaining, err := s.cache.Exists(s.t.Context(), "EMAILREQ:"+addr, "EMAILACTION:"+addr, "EMAILTOKEN:"+addr).Result()
	must(s.t, err)
	s.record("MAIL20", send, "SMTP 拒收后残留的冷却、验证码和动作键数量", "0", fmt.Sprint(remaining), "B03")
	b.expect("MAIL21", send, "模拟 SMTP 恢复后立即重试", mailReq(addr, "register"), ok, "B03")

	addr = "lost-response@example.invalid"
	s.box.Lock()
	s.box.dropNextReply = true
	s.box.Unlock()
	before = s.box.envelopes()
	r = b.call(send, mailReq(addr, "register"))
	s.yes("MAIL26", send, "提交后最终响应丢失，保留已收到的验证码与冷却",
		r.Code == "1000" && s.key("EMAILREQ:"+addr) != "" && s.code(addr) != "", "B03")
	b.expect("MAIL27", send, "投递状态不确定时立即重试受冷却限制", mailReq(addr, "register"), limited, "B03")
	s.yes("MAIL28", send, "最终响应丢失后没有重复提交收件人", s.box.envelopes() == before+1, "B03")

	for i, tc := range []struct{ desc, field, value, want, bug string }{
		{"姓名 51 个字符", "name", strings.Repeat("王", 51), longName, "B01"},
		{"密码字段 65 字符", "pwd_token", strings.Repeat("A", 65), longPassword, "B04"},
		{"缺少密码字段", "pwd_token", "", emptyPassword, "B05"},
	} {
		addr := fmt.Sprintf("limit%d@example.invalid", i)
		if r := b.call(send, mailReq(addr, "register")); r.summary() != ok {
			s.t.Fatalf("边界用例准备失败 %s", r.summary())
		}
		code := s.code(addr)
		data := reg(addr, code)
		if tc.value == "" {
			delete(data, tc.field)
		} else {
			data[tc.field] = tc.value
		}
		b.expect(fmt.Sprintf("REG%02d", 16+i), register, tc.desc, data, tc.want, tc.bug)
		s.yes(fmt.Sprintf("KEEP%02d", i+1), register, tc.desc+"，拒绝写入并保留验证码",
			s.scalar("select count(*)::text from t_user where email=$1", addr) == "0" &&
				s.key("EMAILTOKEN:"+addr) == code, tc.bug)
		b.expect([]string{"REG20", "REG23", "REG24"}[i], register, "修正输入后原验证码可继续使用", reg(addr, code), ok, tc.bug)
	}
	s.record("REG21", register, "注册失败后用户、认证表均不留半成品", "0", s.scalar("select count(*)::text from t_user full join t_auth using(user_id) where t_user.user_id is null or t_auth.user_id is null"))
	b.expect("PWD13", send, "过长密码重置前申请有效验证码", mailReq(mailA, "reset"), limited)
	s.expire("EMAILREQ:" + mailA)
	b.expect("PWD14", send, "过冷却期重新申请", mailReq(mailA, "reset"), ok)
	req := reset(mailA, s.code(mailA))
	req["pwd_token"] = strings.Repeat("甲", 65)
	b.expect("PWD15", forgot, "65 个中文字符超过上限", req, longPassword, "B04")
	b.expect("PWD16", login, "重置失败后原密码仍有效", credentials(mailA, changed), ok)
	b.expect("PWD17", logout, "正常退出", nil, ok)
	b.expect("PWD23", forgot, "修正超长密码后用原验证码重置", reset(mailA, s.code(mailA)), ok, "B04")
	s.expire("EMAILREQ:" + student + suffix)
	addr = student + suffix
	b.expect("PWD18", send, "学号再次请求重置", obj{"stuid": student, "type": "reset"}, ok)
	q := reset(addr, s.code(addr))
	delete(q, "pwd_token")
	b.expect("PWD19", forgot, "重置请求缺少新密码", q, emptyPassword, "B05")
	q["pwd_token"] = ""
	b.expect("PWD24", forgot, "重置请求密码为空", q, emptyPassword, "B05")
	b.expect("PWD25", forgot, "补充密码后同一验证码可用", reset(addr, s.code(addr)), ok, "B05")
	s.expire("EMAILREQ:" + addr)
	b.expect("PWD20", send, "重新申请重置验证码", obj{"stuid": student, "type": "reset"}, ok)
	b.expect("PWD21", forgot, "使用完整参数重新设置测试密码", reset(addr, s.code(addr)), ok)
}

// Exercise a double click, not a load test. Each pair uses a new synthetic
// address. Count accepted envelopes as well as HTTP responses.
func (s *suite) doubleClick() {
	const pairs = 10
	badPairs, duplicates := 0, 0
	for i := 0; i < pairs; i++ {
		addr := fmt.Sprintf("double%d@example.invalid", i)
		b := s.browser()
		before := len(s.box.all())
		op := operation{b, send, mailReq(addr, "register")}
		results := together(op, op)
		received := len(s.box.all()) - before
		if received > 1 {
			duplicates += received - 1
		}
		if results[0] != ok || results[1] != limited || received != 1 {
			badPairs++
		}
	}
	s.record("MAIL22", send, "10 组同邮箱双击，未满足一次成功一次冷却且仅收一封的组数", "0", fmt.Sprint(badPairs), "B16")
	s.record("MAIL23", send, "10 组同邮箱双击，超出每组 1 封的模拟收件数", "0", fmt.Sprint(duplicates), "B16")
}

func (s *suite) boundaries() {
	b := s.browser()
	addr := maxAddress()
	b.expect("EDGE01", send, "邮箱 254 字节可取得验证码", mailReq(addr, "register"), ok)
	q := reg(addr, s.code(addr))
	q["pwd_token"] = strings.Repeat("甲", 64)
	q["name"] = strings.Repeat("甲", 50)
	b.expect("EDGE02", register, "254 字节邮箱、50 字符姓名、64 个中文字符密码同时达到上限", q, ok)
	b.expect("EDGE20", login, "最后一个字符不同的 64 字符密码无法登录", credentials(addr, strings.Repeat("甲", 63)+"乙"), "1002 wrong password", "B04")
	b.expect("EDGE21", login, "登录也拒绝 65 个中文字符的密码", credentials(addr, strings.Repeat("甲", 65)), longPassword, "B04")
	b.expect("EDGE22", login, "登录拒绝空白密码", credentials(addr, "　 "), emptyPassword, "B05")
	b.expect("EDGE03", login, "边界长度账号可登录", credentials(addr, strings.Repeat("甲", 64)), ok)
	b.expect("EDGE04", logout, "边界账号正常退出", nil, ok)
	s.expire("EMAILREQ:" + addr)
	b.expect("EDGE14", send, "最长邮箱申请重置", mailReq(addr, "reset"), ok)
	next := reset(addr, s.code(addr))
	next["pwd_token"] = strings.Repeat("🐼", 64)
	b.expect("EDGE15", forgot, "64 个四字节字符可重置密码", next, ok)
	b.expect("EDGE16", login, "用 64 个四字节字符登录", credentials(addr, strings.Repeat("🐼", 64)), ok)
	b.expect("EDGE17", logout, "重置登录后退出", nil, ok)
	addr = strings.Repeat("a", 35) + "@example.invalid"
	b.expect("EDGE18", send, "原上限外的 51 字符邮箱可取得验证码", mailReq(addr, "register"), ok)
	b.expect("EDGE19", register, "51 字符邮箱可完成注册", reg(addr, s.code(addr)), ok, "B06")
	addr = "expiry@example.invalid"
	b.expect("EDGE05", send, "申请验证码后仅令验证码提前过期", mailReq(addr, "register"), ok)
	token := s.code(addr)
	s.expire("EMAILTOKEN:" + addr)
	b.expect("EDGE06", register, "动作尚在但验证码过期", reg(addr, token), badCode)
	s.expire("EMAILREQ:" + addr)
	b.expect("EDGE07", send, "冷却解除后重发", mailReq(addr, "register"), ok)
	s.expire("EMAILREQ:" + addr)
	b.expect("EDGE08", send, "同一动作再次重发", mailReq(addr, "register"), ok)
	b.expect("EDGE09", register, "使用最近一次收到的验证码注册", reg(addr, s.code(addr)), ok)
	s.expire("EMAILREQ:" + addr)
	b.expect("EDGE10", send, "请求邮箱重置，使用合法新密码", mailReq(addr, "reset"), ok)
	req := reset(addr, s.code(addr))
	s.sql("alter table t_auth add constraint qa_block_reset check(email<>'expiry@example.invalid') not valid")
	b.expect("EDGE11", forgot, "认证表无法写入时重置报告数据库错误", req, "1000 database error")
	s.sql("alter table t_auth drop constraint qa_block_reset")
	b.expect("EDGE12", login, "重置落库失败后原密码未变", credentials(addr, pwd), ok)
	b.expect("EDGE13", logout, "退出测试账户", nil, ok)
}
