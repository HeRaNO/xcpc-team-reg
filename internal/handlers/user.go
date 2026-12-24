package handlers

import (
	"context"

	"github.com/HeRaNO/xcpc-team-reg/internal/account"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/rdb"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/app"
)

func GetUserInfo(ctx context.Context, c *app.RequestContext) {
	uid, err := getUID(c)
	if err != nil {
		fail(c, errInternal)
		return
	}
	info, err := rdb.GetUserInfoByID(ctx, uid)
	respond(c, info, err)
}

func ModifyUserInfo(ctx context.Context, c *app.RequestContext) {
	uid, err := getUID(c)
	if err != nil {
		fail(c, errInternal)
		return
	}
	var req model.UserInfoModifyReq
	if !bindRequest(c, &req) {
		return
	}
	respond(c, "ok", account.UpdateProfile(ctx, uid, &req))
}
