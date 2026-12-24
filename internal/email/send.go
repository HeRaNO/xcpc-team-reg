package email

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/wneessen/go-mail"
)

type Account struct {
	Name         string
	ContestName  string
	TeamAccount  string
	TeamPassword string
}

func (s *Sender) render(data any) (string, error) {
	var content strings.Builder
	if err := s.tmpl.Execute(&content, data); err != nil {
		return "", err
	}
	return content.String(), nil
}

func (s *Sender) RenderVerification(action, token string) (string, error) {
	return s.render(struct {
		Action string
		Time   string
		Token  string
		Sign   string
	}{
		Action: action,
		Time:   time.Now().Format(time.DateTime),
		Token:  token,
		Sign:   s.sign,
	})
}

func (s *Sender) renderAccount(account Account) (string, error) {
	return s.render(struct {
		Account
		Sign string
	}{account, s.sign})
}

func (s *Sender) SendAccount(ctx context.Context, to, subject string, account Account) error {
	body, err := s.renderAccount(account)
	if err != nil {
		return err
	}
	return s.Send(ctx, to, subject, body)
}

func (s *Sender) Send(ctx context.Context, to, subject, body string) error {
	message := mail.NewMsg()
	if err := message.From(s.from); err != nil {
		return err
	}
	if err := message.To(to); err != nil {
		return err
	}
	message.Subject(subject)
	message.SetBodyString(mail.TypeTextHTML, body)
	return s.client.DialAndSendWithContext(ctx, message)
}

// Rejected excludes transport errors and failures after SMTP accepted DATA.
func Rejected(err error) bool {
	smtpErr, ok := errors.AsType[*mail.SendError](err)
	return ok && smtpErr.Reason != mail.ErrSMTPReset &&
		smtpErr.ErrorCode() >= 400 && smtpErr.ErrorCode() < 600
}
