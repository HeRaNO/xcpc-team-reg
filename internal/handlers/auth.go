package handlers

import (
	"context"
	"uuid"

	"github.com/HeRaNO/xcpc-team-reg/internal"
	"github.com/HeRaNO/xcpc-team-reg/internal/account"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/redis"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/hertz-contrib/sessions"
)

func Login(ctx context.Context, c *app.RequestContext) {
	var req model.UserLoginReq
	if !bindRequest(c, &req) {
		return
	}
	uid, err := account.Authenticate(ctx, &req)
	if err != nil {
		fail(c, err)
		return
	}

	sid := uuid.New().String()
	if err := redis.SetSession(ctx, sid, uid, internal.SessionTTL); err != nil {
		fail(c, err)
		return
	}
	session := sessions.Default(c)
	session.Set(internal.SessionName, sid)
	saveSession(c, session)
}

func Logout(domain string) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		session := sessions.Default(c)
		sid, ok := session.Get(internal.SessionName).(string)
		if !ok {
			fail(c, errInvalidCookies)
			return
		}
		if err := redis.DelSession(ctx, sid); err != nil {
			fail(c, err)
			return
		}
		session.Clear()
		session.Options(internal.CookieOptions(domain, -1))
		saveSession(c, session)
	}
}

func saveSession(c *app.RequestContext, session sessions.Session) {
	if err := session.Save(); err != nil {
		hlog.Errorf("save session: %v", err)
		fail(c, errInternal)
		return
	}
	respond(c, "ok", nil)
}
