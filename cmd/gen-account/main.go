package main

import (
	"flag"
	"fmt"

	"github.com/HeRaNO/xcpc-team-reg/internal/config"
	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/rdb"
	"github.com/HeRaNO/xcpc-team-reg/internal/utils"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

func main() {
	path := flag.String("c", "./configs/conf.yaml", "path to the configuration file")
	flag.Parse()
	conf, err := config.Load(*path)
	if err != nil {
		hlog.Fatal(err)
	}
	if err := rdb.Init(conf.RDB); err != nil {
		hlog.Fatal(err)
	}

	teams, err := rdb.GetAllTeams()
	if err != nil {
		hlog.Fatalf("cannot get all teams, err: %s", err.Error())
	}

	for i, team := range teams {
		account := fmt.Sprintf("team%03d", i+1)
		teamPwd, err := utils.GenToken(contest.UserTokenLength)
		if err != nil {
			hlog.Fatalf("cannot gen password, err: %s", err.Error())
		}
		if err := rdb.SetTeamAccPwdByID(team.TeamID, account, teamPwd); err != nil {
			hlog.Fatalf("update failed, err: %s", err)
		}
	}

	hlog.Info("gen account finished successfully")
}
