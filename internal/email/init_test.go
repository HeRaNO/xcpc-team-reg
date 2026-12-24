package email

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/HeRaNO/xcpc-team-reg/internal/config"
	"github.com/wneessen/go-mail"
	"go.yaml.in/yaml/v4"
)

// Construct the client without dialing. The isolated SMTP suite checks the
// actual handshake and port with loopback listeners.
func TestSMTPClientPort(t *testing.T) {
	for _, tc := range []struct {
		method string
		port   *int
		want   int
	}{
		{"plain", nil, 25},
		{" PLAIN ", new(2526), 2526},
		{"plain", new(465), 465},
		{"plain", new(587), 587},
		{"ssl", nil, 465},
		{"tls", nil, 587},
		{" SSL ", new(2465), 2465},
		{"TLS", new(2587), 2587},
		{"ssl", new(25), 25},
		{"tls", new(25), 25},
		{"ssl", new(587), 587},
		{"tls", new(465), 465},
		{"ssl", new(1), 1},
		{"tls", new(65535), 65535},
	} {
		t.Run(fmt.Sprintf("%s/%d", tc.method, tc.want), func(t *testing.T) {
			c, err := newSMTPClient(&config.EmailConfig{
				SMTPAddr: "smtp.example.invalid", SMTPEncMethod: tc.method, SMTPPort: tc.port,
			})
			if err != nil {
				t.Fatal(err)
			}
			if want := fmt.Sprintf("smtp.example.invalid:%d", tc.want); c.ServerAddr() != want {
				t.Errorf("server = %q, want %q", c.ServerAddr(), want)
			}
			method := strings.TrimSpace(tc.method)
			if strings.EqualFold(method, "plain") && c.TLSPolicy() != mail.NoTLS.String() {
				t.Errorf("plain policy = %q, want NoTLS", c.TLSPolicy())
			}
			if strings.EqualFold(method, "tls") && c.TLSPolicy() != mail.TLSMandatory.String() {
				t.Errorf("STARTTLS policy = %q, want mandatory", c.TLSPolicy())
			}
		})
	}
}

func TestSMTPConfigErrors(t *testing.T) {
	for _, tc := range []struct{ settings, want string }{
		{"SMTPPort: 465", "SMTPEncMethod is required"},
		{"SMTPEncMethod: ''", "SMTPEncMethod is required"},
		{"SMTPEncMethod: '  '", "SMTPEncMethod is required"},
		{"SMTPPort: 25", "SMTPEncMethod is required"},
		{"SMTPEncMethod: unknown, SMTPPort: 587", "SMTPEncMethod must be plain, ssl or tls"},
		{"SMTPEncMethod: plain, SMTPPort: 0", "SMTPPort"},
		{"SMTPEncMethod: ssl, SMTPPort: 0", "SMTPPort"},
		{"SMTPEncMethod: tls, SMTPPort: -1", "SMTPPort"},
		{"SMTPEncMethod: ssl, SMTPPort: 65536", "SMTPPort"},
	} {
		t.Run(tc.settings, func(t *testing.T) {
			var conf config.EmailConfig
			if err := yaml.Load([]byte("{"+tc.settings+"}"), &conf); err != nil {
				t.Fatal(err)
			}
			c, err := newSMTPClient(&conf)
			if c != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("expected no client and error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestExampleSMTPConfig(t *testing.T) {
	data, err := os.ReadFile("../../configs/conf-example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var conf config.Configure
	if err := yaml.Load(data, &conf); err != nil {
		t.Fatal(err)
	}
	if conf.Email == nil || conf.Email.SMTPPort != nil {
		t.Fatal("example must demonstrate an omitted SMTPPort")
	}
	c, err := newSMTPClient(conf.Email)
	if err != nil {
		t.Fatal(err)
	}
	if c.ServerAddr() != "smtp.example.com:465" {
		t.Errorf("unexpected example server %q", c.ServerAddr())
	}
}
