package main

import (
	"testing"

	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
)

func TestRetryIDs(t *testing.T) {
	for _, arg := range []string{"", "  ", ",", "3,", "0", "-1", "1,x", "9223372036854775808"} {
		if _, err := parseRetryIDs(arg); err == nil {
			t.Errorf("accepted invalid retry list %q", arg)
		}
	}
	ids, err := parseRetryIDs(" 4,2,4 ")
	if err != nil || len(ids) != 2 || !ids[2] || !ids[4] {
		t.Fatalf("invalid retry selection %v, %v", ids, err)
	}
}

func TestPrepareNotifications(t *testing.T) {
	users := []model.User{{UserID: 1, BelongTeam: 8}, {UserID: 2, BelongTeam: 9}}
	teams := []model.Team{
		{TeamID: 9, TeamAccount: "team001", TeamPassword: "demo-a"},
		{TeamID: 8, TeamAccount: "team002", TeamPassword: "demo-b"},
	}
	jobs, err := prepareNotifications(users, teams, nil)
	if err != nil || len(jobs) != 2 || jobs[0].team != &teams[1] || jobs[1].team != &teams[0] {
		t.Fatal("batch should match users to their team IDs")
	}
	jobs, err = prepareNotifications(users, teams, map[int64]bool{2: true})
	if err != nil || len(jobs) != 1 || jobs[0].user.UserID != 2 || jobs[0].team.TeamID != 9 {
		t.Fatal("expected only the selected user")
	}
	if jobs, err = prepareNotifications(users, teams, map[int64]bool{1: true, 3: true}); err == nil || len(jobs) != 0 {
		t.Fatal("unknown retry ID should abort the whole selection")
	}
	if jobs, err = prepareNotifications(users, teams[1:], nil); err == nil || len(jobs) != 0 {
		t.Fatal("missing team should abort the whole batch")
	}
	teams[1].TeamPassword = " "
	if jobs, err = prepareNotifications(users, teams, nil); err == nil || len(jobs) != 0 {
		t.Fatal("blank password should abort the whole batch")
	}
}
