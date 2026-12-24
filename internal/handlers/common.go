package handlers

import (
	"context"

	"github.com/HeRaNO/xcpc-team-reg/internal"
	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
	"github.com/HeRaNO/xcpc-team-reg/internal/utils"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

func Ping(ctx context.Context, c *app.RequestContext) {
	respond(c, "xcpc-team-reg", nil)
}

func GetIDSchool(ctx context.Context, c *app.RequestContext) {
	respond(c, contest.GetIDSchoolMap(), nil)
}

func getUID(c *app.RequestContext) (int64, berrors.Berror) {
	value, _ := c.Get(internal.UserIDKey)
	uid, ok := value.(int64)
	if !ok {
		return 0, errInvalidCookies
	}
	return uid, nil
}

func bindRequest(c *app.RequestContext, req any) bool {
	if err := c.BindAndValidate(req); err != nil {
		fail(c, errWrongReqFmt)
		return false
	}
	return true
}

func fail(c *app.RequestContext, err berrors.Berror) {
	c.JSON(consts.StatusOK, utils.ErrorResp(err))
}

func respond(c *app.RequestContext, data any, err berrors.Berror) {
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(consts.StatusOK, utils.SuccessResp(data))
}
