package handlers

import (
	"context"
	"strings"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/rdb"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/redis"
	"github.com/HeRaNO/xcpc-team-reg/internal/utils"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

func Register(ctx context.Context, c *app.RequestContext) {
	var req model.UserRegisterReq
	if !bindRequest(c, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if !contest.IsValidTshirtSize(&req.Tshirt) {
		fail(c, errInvalidTshirtSiz)
		return
	}
	if !contest.IsValidSchool(req.School) {
		fail(c, errInvalidSchoolID)
		return
	}
	if err := validateUserName(req.Name); err != nil {
		fail(c, err)
		return
	}

	mailbox, uid, err := lookupAccount(ctx, req.StuID, req.Email, req.PwdToken)
	if err != nil {
		fail(c, err)
		return
	}
	if uid != 0 {
		fail(c, errAlreadyRegistered)
		return
	}
	hash, err := verifiedPasswordHash(ctx, mailbox, req.EmailToken, req.Action, req.PwdToken)
	if err != nil {
		fail(c, err)
		return
	}

	user := rdb.UserRegInfo{
		Name:         req.Name,
		School:       req.School,
		Email:        mailbox,
		Tshirt:       req.Tshirt,
		PasswordHash: *hash,
	}
	if req.StuID != nil {
		user.StuID = *req.StuID
		user.IsUESTCStu = 1
	}
	respond(c, "ok", rdb.CreateNewUser(ctx, &user))
}

func ForgotPwd(ctx context.Context, c *app.RequestContext) {
	var req model.UserResetPwdReq
	if !bindRequest(c, &req) {
		return
	}
	mailbox, uid, err := lookupAccount(ctx, req.StuID, req.Email, req.PwdToken)
	if err != nil {
		fail(c, err)
		return
	}
	if uid == 0 {
		fail(c, errNoUserRec)
		return
	}
	hash, err := verifiedPasswordHash(ctx, mailbox, req.EmailToken, req.Action, req.PwdToken)
	if err != nil {
		fail(c, err)
		return
	}
	respond(c, "ok", rdb.ResetUserPwd(ctx, uid, hash))
}

// All correctable input errors must be handled before consuming the code.
func verifiedPasswordHash(ctx context.Context, mailbox, token, action, password string) (*string, berrors.Berror) {
	if err := redis.ConsumeEmailToken(ctx, mailbox, token, action); err != nil {
		return nil, err
	}
	hash, err := utils.HashPassword(&password)
	if err != nil {
		hlog.Errorf("hash password: %v", err)
		return nil, errInternal
	}
	return hash, nil
}
