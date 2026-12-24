package handlers

import (
	"context"

	"github.com/HeRaNO/xcpc-team-reg/internal/account"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/app"
)

func Register(ctx context.Context, c *app.RequestContext) {
	var req model.UserRegisterReq
	if bindRequest(c, &req) {
		respond(c, "ok", account.Register(ctx, &req))
	}
}

func ForgotPwd(ctx context.Context, c *app.RequestContext) {
	var req model.UserResetPwdReq
	if bindRequest(c, &req) {
		respond(c, "ok", account.ResetPassword(ctx, &req))
	}
}
