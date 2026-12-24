package main

import (
	"flag"
	"fmt"
	"html/template"

	"github.com/HeRaNO/xcpc-team-reg/internal/config"
	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/rdb"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/redis"
	"github.com/HeRaNO/xcpc-team-reg/internal/email"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

func main() {
	path := flag.String("c", "./configs/conf.yaml", "path to the configuration file")
	flag.Parse()
	if err := run(*path); err != nil {
		hlog.Fatal(err)
	}
}

func run(path string) error {
	conf, err := config.Load(path)
	if err != nil {
		return err
	}
	if conf.Srv == nil {
		return fmt.Errorf("missing Server configuration")
	}
	if err := contest.Init(conf.Contest); err != nil {
		return err
	}
	tmpl, err := template.ParseFiles("./configs/email-verification.tmpl")
	if err != nil {
		return fmt.Errorf("parse email template failed: %w", err)
	}
	sender, err := email.NewSender(conf.Email, tmpl)
	if err != nil {
		return err
	}
	if err := rdb.Init(conf.RDB); err != nil {
		return err
	}
	if err := redis.Init(conf.Redis); err != nil {
		return err
	}

	h := server.Default(server.WithHostPorts(fmt.Sprintf(":%d", conf.Srv.Port)))
	registerRouter(h, conf.Srv.Domain, sender)
	h.Spin()
	return nil
}
