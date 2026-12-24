package main

import (
	"testing"

	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
)

func TestFreshmanRule(t *testing.T) {
	for input, want := range map[string]string{
		"2025000000001": freshmen,
		"202500000001":  participants,
		"2024000000001": participants,
		"2026000000001": participants,
		"":              participants,
	} {
		team := model.TeamInfo{TeamMember: []model.UserInfo{{StuID: input, IsUESTCStu: 1}}}
		got := classifyTeam(team, "2025")
		if got.groupID != want || got.TeamAffiliation != "UESTC" {
			t.Errorf("student %q classified as %s at %s", input, got.groupID, got.TeamAffiliation)
		}
	}
}

func TestExportFormatters(t *testing.T) {
	if makeMembers(nil) != "" || makeMembers([]model.UserInfo{{Name: "甲"}, {Name: "乙"}}) != "甲, 乙" {
		t.Error("incorrect member list")
	}
}
