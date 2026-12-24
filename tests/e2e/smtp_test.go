//go:build e2e

package e2e

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/textproto"
	"strings"
	"sync"
	"testing"
	"time"
)

// A terminal sink. It only accepts loopback connections, never dials out, and
// keeps decoded messages in memory solely for assertions. No forwarding.
type message struct {
	to, subject, body, from string
	port                    int
	connected, received     time.Time
}
type mailbox struct {
	sync.Mutex
	messages      []message
	rejected      string
	attempts      int
	dropNextReply bool
}

type smtpMode int

const (
	startTLS smtpMode = iota
	implicitTLS
	plainSMTP
	plainRelay
)

func (b *mailbox) listen(t *testing.T, port int, mode smtpMode) net.Listener {
	pair, err := tls.LoadX509KeyPair("cert.pem", "key.pem")
	must(t, err)
	config := &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12}
	l, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	must(t, err)
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go b.accept(conn, config, port, mode, time.Now())
		}
	}()
	return l
}

func (b *mailbox) accept(conn net.Conn, config *tls.Config, port int, mode smtpMode, connected time.Time) {
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(12 * time.Second)); err != nil {
		return
	}
	encrypted := mode == implicitTLS
	if encrypted {
		conn = tls.Server(conn, config)
	}
	smtp := textproto.NewConn(conn)
	// A failed reply ends the dialogue. The next read will return immediately.
	reply := func(line string) {
		if err := smtp.PrintfLine("%s", line); err != nil {
			_ = conn.Close()
		}
	}
	reply("220 localhost QA")
	var to string
	authed := false
	for {
		line, err := smtp.ReadLine()
		if err != nil {
			return
		}
		verb, arg, _ := strings.Cut(line, " ")
		switch strings.ToUpper(verb) {
		case "EHLO", "HELO":
			if mode == plainRelay {
				reply("250 localhost")
				continue
			}
			reply("250-localhost")
			if !encrypted && mode == startTLS {
				reply("250-STARTTLS")
			}
			reply("250 AUTH PLAIN")
		case "STARTTLS":
			if encrypted || mode != startTLS {
				return
			}
			reply("220 ready")
			smtp = textproto.NewConn(tls.Server(conn, config))
			encrypted = true
		case "AUTH":
			if (!encrypted && mode != plainSMTP) || !strings.HasPrefix(arg, "PLAIN") {
				return
			}
			authed = true
			reply("235 OK")
		case "MAIL":
			if !authed && mode != plainRelay {
				return
			}
			reply("250 OK")
		case "RCPT":
			_, addr, _ := strings.Cut(arg, ":")
			to = strings.Trim(strings.TrimSpace(addr), "<>")
			b.Lock()
			b.attempts++
			reject := b.rejected == to || b.rejected == "*"
			b.Unlock()
			if reject {
				reply("550 QA rejected")
			} else {
				reply("250 OK")
			}
		case "DATA":
			reply("354 go")
			payload, err := smtp.ReadDotBytes()
			if err != nil {
				return
			}
			m, err := mail.ReadMessage(bytes.NewReader(payload))
			if err != nil {
				return
			}
			subject, err := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject"))
			if err != nil {
				return
			}
			body := m.Body
			switch strings.ToLower(m.Header.Get("Content-Transfer-Encoding")) {
			case "quoted-printable":
				body = quotedprintable.NewReader(body)
			case "base64":
				body = base64.NewDecoder(base64.StdEncoding, body)
			}
			data, err := io.ReadAll(body)
			if err != nil {
				return
			}
			b.Lock()
			b.messages = append(b.messages, message{
				to: to, subject: subject, body: string(data), from: m.Header.Get("From"),
				port: port, connected: connected, received: time.Now(),
			})
			drop := b.dropNextReply
			b.dropNextReply = false
			b.Unlock()
			if drop {
				return // Simulate a lost final acknowledgement after accepting DATA.
			}
			reply("250 stored in memory")
		case "NOOP", "RSET":
			reply("250 OK")
		case "QUIT":
			reply("221 bye")
			return
		default:
			reply("502 unsupported")
		}
	}
}

func (b *mailbox) reject(to string) { b.Lock(); defer b.Unlock(); b.rejected = to }
func (b *mailbox) all() []message {
	b.Lock()
	defer b.Unlock()
	return append([]message(nil), b.messages...)
}

func (b *mailbox) last() message {
	msgs := b.all()
	if len(msgs) == 0 {
		return message{}
	}
	return msgs[len(msgs)-1]
}

func (b *mailbox) envelopes() int {
	b.Lock()
	defer b.Unlock()
	return b.attempts
}
