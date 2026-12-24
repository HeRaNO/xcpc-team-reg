package middleware

import (
	"time"

	"github.com/HeRaNO/xcpc-team-reg/internal"
	"github.com/HeRaNO/xcpc-team-reg/internal/utils"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/hertz-contrib/cors"
	"github.com/hertz-contrib/logger/accesslog"
	"github.com/hertz-contrib/sessions"
	"github.com/hertz-contrib/sessions/cookie"
)

func InitMw(h *server.Hertz, domain string) {
	h.Use(accesslog.New())
	h.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://" + domain, "https://" + domain},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Accept", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           5 * time.Minute,
	}))

	store := cookie.NewStore(utils.GenSecret(hashKeyLen), utils.GenSecret(blockKeyLen))
	store.Options(internal.CookieOptions(domain, int(internal.SessionTTL/time.Second)))
	h.Use(sessions.New(internal.SessionName, store))
}
