package handlers

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/HeRaNO/xcpc-team-reg/internal"
	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/rdb"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/redis"
	"github.com/HeRaNO/xcpc-team-reg/internal/utils"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/hertz-contrib/sessions"
)

// Registration, login and password reset share the same input contract.
// A zero user ID means the address is available for registration.
func lookupAccount(ctx context.Context, stuID, address *string, password string) (string, int64, berrors.Berror) {
	mailbox, err := resolveEmail(stuID, address)
	if err != nil {
		return "", 0, err
	}
	if err := validatePassword(password); err != nil {
		return "", 0, err
	}
	uid, err := rdb.GetUserIDByEmail(ctx, mailbox)
	return mailbox, uid, err
}

func authenticate(ctx context.Context, req *model.UserLoginReq) (int64, berrors.Berror) {
	mailbox, uid, err := lookupAccount(ctx, req.StuID, req.Email, req.PwdToken)
	if err != nil {
		return 0, err
	}
	if uid == 0 {
		return 0, errNoUserRec
	}
	info, err := rdb.GetAuthInfo(ctx, uid)
	if err != nil {
		return 0, err
	}
	if info.Email != mailbox {
		hlog.Errorf("user ID %d does not match the cached account", uid)
		return 0, errDataInconsistent
	}
	if !utils.ValidatePassword(&info.Pwd, &req.PwdToken) {
		return 0, errWrongPasswd
	}
	return uid, nil
}

func Login(ctx context.Context, c *app.RequestContext) {
	var req model.UserLoginReq
	if !bindRequest(c, &req) {
		return
	}
	uid, err := authenticate(ctx, &req)
	if err != nil {
		fail(c, err)
		return
	}

	sid := uuid.New().String()
	if err := redis.SetSession(ctx, sid, uid, internal.LoginExpireTime*time.Second); err != nil {
		fail(c, err)
		return
	}
	session := sessions.Default(c)
	session.Set(internal.SessionName, sid)
	saveSession(c, session)
}

func Logout(ctx context.Context, c *app.RequestContext) {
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
	session.Options(sessions.Options{
		Path:     "/",
		Domain:   internal.Domain,
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	saveSession(c, session)
}

func saveSession(c *app.RequestContext, session sessions.Session) {
	if err := session.Save(); err != nil {
		hlog.Errorf("save session: %v", err)
		fail(c, errInternal)
		return
	}
	respond(c, "ok", nil)
}
