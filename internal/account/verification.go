package account

import (
	"context"
	"time"
	"uuid"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/redis"
	"github.com/HeRaNO/xcpc-team-reg/internal/email"
	"github.com/HeRaNO/xcpc-team-reg/internal/utils"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

const (
	registerAction = "register"
	resetAction    = "reset"
	emailCooldown  = 2 * time.Minute
	tokenLifetime  = 10 * time.Minute
	cleanupTimeout = 3 * time.Second
)

var verificationActions = map[string]string{
	registerAction: "注册账户",
	resetAction:    "重置密码",
}

func SendVerification(ctx context.Context, sender *email.Sender, req *model.EmailVerificationReq) berrors.Berror {
	address, err := resolveEmail(req.StuID, req.Email)
	if err != nil {
		return err
	}
	action, ok := verificationActions[req.Type]
	if !ok {
		return errInvalidAction
	}
	uid, err := GetUserIDByEmail(ctx, address)
	if err != nil {
		return err
	}
	if req.Type == registerAction && uid != 0 {
		return errAlreadyRegistered
	}
	if req.Type == resetAction && uid == 0 {
		return errNoRegisterRecord
	}

	token, err := utils.GenToken(contest.UserTokenLength)
	if err != nil {
		return err
	}
	body, renderErr := sender.RenderVerification(action, token)
	if renderErr != nil {
		hlog.Errorf("render verification email: %v", renderErr)
		return errInternal
	}

	requestID := uuid.New().String()
	if err := redis.ReserveEmailRequest(ctx, address, requestID, token, req.Type, emailCooldown, tokenLifetime); err != nil {
		return err
	}
	if err := sender.Send(ctx, address, "邮箱验证邮件 - "+action, body); err != nil {
		// Retain the code and cooldown when delivery is uncertain.
		if email.Rejected(err) {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
			defer cancel()
			if cacheErr := redis.CancelEmailRequest(cleanup, address, requestID); cacheErr != nil {
				return cacheErr
			}
		}
		return berrors.New(berrors.ErrInternal, err.Error())
	}
	return nil
}
