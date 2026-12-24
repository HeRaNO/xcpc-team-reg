package email

import (
	"bytes"
	"context"
	"errors"
	"html/template"
	"time"
	"uuid"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/rdb"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/redis"
	"github.com/HeRaNO/xcpc-team-reg/internal/utils"
	"github.com/wneessen/go-mail"
)

func makeTokenEmail(tmpl *template.Template, token, method *string) ([]byte, error) {
	content := new(bytes.Buffer)
	err := tmpl.Execute(content, struct {
		Action string
		Time   string
		Token  string
		Sign   string
	}{
		Action: emailActionMap[*method],
		Time:   time.Now().Format("2006-01-02 15:04:05"),
		Token:  *token,
		Sign:   emailSign,
	})
	if err != nil {
		return nil, err
	}
	return content.Bytes(), nil
}

func makeTeamAccountEmail(tmpl *template.Template, name, contestName, account, password *string) ([]byte, error) {
	content := new(bytes.Buffer)
	err := tmpl.Execute(content, struct {
		Name         string
		ContestName  string
		TeamAccount  string
		TeamPassword string
		Sign         string
	}{
		Name:         *name,
		ContestName:  *contestName,
		TeamAccount:  *account,
		TeamPassword: *password,
		Sign:         emailSign,
	})
	if err != nil {
		return nil, err
	}
	return content.Bytes(), nil
}

func sendEmail(emailRecv, subject *string, content []byte) error {
	message := mail.NewMsg()
	if err := message.From(emailFrom); err != nil {
		return err
	}
	if err := message.To(*emailRecv); err != nil {
		return err
	}
	message.Subject(*subject)
	message.SetBodyString(mail.TypeTextHTML, string(content))

	return client.DialAndSend(message)
}

func SendEmailWithToken(ctx context.Context, email, emailType *string) berrors.Berror {
	if _, ok := emailActionMap[*emailType]; !ok {
		return errInvalidType
	}
	uid, err := rdb.GetUserIDByEmail(ctx, *email)
	if err != nil {
		return err
	}
	if *emailType == "register" {
		if uid != 0 {
			return errAlreadyRegistered
		}
	} else {
		if uid == 0 {
			return errNoRegisterRecord
		}
	}

	token, err := utils.GenToken(contest.UserTokenLength)
	if err != nil {
		return err
	}
	content, erro := makeTokenEmail(emailTemplate, &token, emailType)
	if erro != nil {
		return berrors.New(berrors.ErrInternal, erro.Error())
	}

	id := uuid.New().String()
	if err := redis.ReserveEmailRequest(ctx, *email, id, token, *emailType, emailSendGapTime, emailTokenExpireTime); err != nil {
		return err
	}
	subject := emailSubjectMap[*emailType]
	if err := sendEmail(email, &subject, content); err != nil {
		// Keep the cooldown if delivery is uncertain or only RSET/QUIT failed.
		var smtpErr *mail.SendError
		if errors.As(err, &smtpErr) && smtpErr.Reason != mail.ErrSMTPReset &&
			smtpErr.ErrorCode() >= 400 && smtpErr.ErrorCode() < 600 {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
			defer cancel()
			if cacheErr := redis.CancelEmailRequest(cleanup, *email, id); cacheErr != nil {
				return cacheErr
			}
		}
		return berrors.New(berrors.ErrInternal, err.Error())
	}
	return nil
}

func SendTeamAccountEmail(tmpl *template.Template, name, contestName, account, password, usrEmail, subject *string) error {
	content, err := makeTeamAccountEmail(tmpl, name, contestName, account, password)
	if err != nil {
		return err
	}
	return sendEmail(usrEmail, subject, content)
}
