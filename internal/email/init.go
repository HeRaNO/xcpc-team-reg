package email

import (
	"fmt"
	"html/template"
	"strings"

	"github.com/HeRaNO/xcpc-team-reg/internal/config"
	"github.com/wneessen/go-mail"
)

func newSMTPClient(conf *config.EmailConfig) (*mail.Client, error) {
	var transport mail.Option
	var port int
	auth := mail.SMTPAuthPlain
	switch strings.ToLower(strings.TrimSpace(conf.SMTPEncMethod)) {
	case "plain":
		transport, port = mail.WithTLSPolicy(mail.NoTLS), mail.DefaultPort
		// Trusted SMTP relays often accept mail without AUTH. When a password
		// is supplied, keep go-mail's protection against remote plaintext AUTH.
		if conf.EmailPassword == "" {
			auth = mail.SMTPAuthNoAuth
		}
	case "ssl":
		transport, port = mail.WithSSL(), mail.DefaultPortSSL
	case "tls":
		transport, port = mail.WithTLSPolicy(mail.TLSMandatory), mail.DefaultPortTLS
	case "":
		return nil, fmt.Errorf("Email.SMTPEncMethod is required (plain, ssl or tls)")
	default:
		return nil, fmt.Errorf("Email.SMTPEncMethod must be plain, ssl or tls")
	}
	if conf.SMTPPort != nil {
		port = *conf.SMTPPort
		if port < 1 || port > 65535 {
			return nil, fmt.Errorf("Email.SMTPPort must be between 1 and 65535, got %d", port)
		}
	}

	return mail.NewClient(conf.SMTPAddr,
		transport,
		mail.WithPort(port),
		mail.WithSMTPAuth(auth),
		mail.WithUsername(conf.EmailAddr),
		mail.WithPassword(conf.EmailPassword),
	)
}

// Sender owns one SMTP configuration and the template for its command.
type Sender struct {
	client *mail.Client
	tmpl   *template.Template
	from   string
	sign   string
}

func NewSender(conf *config.EmailConfig, tmpl *template.Template) (*Sender, error) {
	if conf == nil {
		return nil, fmt.Errorf("missing Email configuration")
	}
	client, err := newSMTPClient(conf)
	if err != nil {
		return nil, fmt.Errorf("create email client failed: %w", err)
	}
	return &Sender{
		client: client,
		tmpl:   tmpl,
		from:   fmt.Sprintf("%s <%s>", conf.EmailAlias, conf.EmailAddr),
		sign:   conf.EmailSign,
	}, nil
}
