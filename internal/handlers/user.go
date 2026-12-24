package handlers

import (
	"context"
	"strings"

	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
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
	if req.Tshirt != nil && !contest.IsValidTshirtSize(req.Tshirt) {
		fail(c, errInvalidTshirtSiz)
		return
	}
	if req.School != nil && !contest.IsValidSchool(*req.School) {
		fail(c, errInvalidSchoolID)
		return
	}
	if req.Name != nil {
		*req.Name = strings.TrimSpace(*req.Name)
		if err := validateUserName(*req.Name); err != nil {
			fail(c, err)
			return
		}
	}
	respond(c, "ok", rdb.ModifyUserInfoByID(ctx, uid, &req))
}
