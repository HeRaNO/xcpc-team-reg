package main

import (
	"context"
	"flag"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/HeRaNO/xcpc-team-reg/internal/config"
	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/rdb"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

const (
	observers    = "observers"
	participants = "participants"
	freshmen     = "freshmen"
)

type exportTeam struct {
	model.TeamInfo
	groupID string
}

// Only all-UESTC teams participate. Every member must be a freshman
// for the team to qualify for the freshman group.
func classifyTeam(team model.TeamInfo, freshmanYear string) exportTeam {
	group := freshmen
	for _, member := range team.TeamMember {
		if member.IsUESTCStu != 1 {
			return exportTeam{team, observers}
		}
		if len(member.StuID) != 13 || !strings.HasPrefix(member.StuID, freshmanYear) {
			group = participants
		}
	}
	team.TeamAffiliation = "UESTC"
	return exportTeam{team, group}
}

func main() {
	path := flag.String("c", "./configs/conf.yaml", "path to the configuration file")
	format := flag.String("f", "xlsx", "export format (xlsx or json)")
	flag.Parse()

	if err := run(*path, *format); err != nil {
		hlog.Fatal(err)
	}
	hlog.Info("export file(s) successfully")
}

func run(path, format string) error {
	conf, err := config.Load(path)
	if err != nil {
		return err
	}
	if err := contest.Init(conf.Contest); err != nil {
		return err
	}
	if err := rdb.Init(conf.RDB); err != nil {
		return err
	}

	roster, err := rdb.GetAllTeamInfos(context.Background())
	if err != nil {
		return fmt.Errorf("cannot get all team infos: %w", err)
	}
	year := strconv.Itoa(time.Now().Year() - 1)
	teams := make([]exportTeam, len(roster))
	for i, team := range roster {
		teams[i] = classifyTeam(team, year)
	}

	switch format {
	case "xlsx":
		return convertToXLSX(teams, contest.GetIDSchoolMap())
	case "json":
		return convertToJSON(teams)
	default:
		return fmt.Errorf("unexpected form: %s", format)
	}
}
