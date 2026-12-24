package handlers

import (
	"context"

	"github.com/HeRaNO/xcpc-team-reg/internal/account"
	"github.com/HeRaNO/xcpc-team-reg/internal/email"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/app"
)

func SendValidationEmail(sender *email.Sender) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		var req model.EmailVerificationReq
		if bindRequest(c, &req) {
			respond(c, "ok", account.SendVerification(ctx, sender, &req))
		}
	}
}
