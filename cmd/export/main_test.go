package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
)

func TestFreshmanRule(t *testing.T) {
	year := time.Now().Year()
	for input, want := range map[string]bool{
		fmt.Sprintf("%d000000001", year-1): true,
		fmt.Sprintf("%d00000001", year-1):  false,
		fmt.Sprintf("%d000000001", year-2): false,
		fmt.Sprintf("%d000000001", year):   false,
		"":                                 false,
	} {
		if isFreshman(input) != want {
			t.Errorf("unexpected classification for %q", input)
		}
	}
}

func TestExportFormatters(t *testing.T) {
	if makeCellPos(0, 0) != "A1" || makeCellPos(9, 15) != "P10" {
		t.Error("incorrect spreadsheet coordinates")
	}
	if makeMembers(nil) != "" || makeMembers([]model.UserInfo{{Name: "甲"}, {Name: "乙"}}) != "甲, 乙" {
		t.Error("incorrect member list")
	}
}
