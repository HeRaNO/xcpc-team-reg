package internal

import (
	"net/http"
	"time"

	"github.com/hertz-contrib/sessions"
)

const (
	SessionTTL  = 72 * time.Hour
	SessionName = "HZ_SESSION"
	UserIDKey   = "uid"
)

// CookieOptions keeps the cookie scope identical when signing in and out.
func CookieOptions(domain string, maxAge int) sessions.Options {
	return sessions.Options{
		Path:     "/",
		Domain:   domain,
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}
