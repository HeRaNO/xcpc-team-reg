package handlers

import (
	"context"

	"github.com/HeRaNO/xcpc-team-reg/internal/email"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/app"
)

func SendValidationEmail(ctx context.Context, c *app.RequestContext) {
	var req model.EmailVerificationReq
	if !bindRequest(c, &req) {
		return
	}
	mailbox, err := resolveEmail(req.StuID, req.Email)
	if err != nil {
		fail(c, err)
		return
	}
	respond(c, "ok", email.SendEmailWithToken(ctx, &mailbox, &req.Type))
}
