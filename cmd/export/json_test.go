package main

import (
	"os"
	"testing"

	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
)

func TestInvalidBatchPreservesExports(t *testing.T) {
	t.Chdir(t.TempDir())
	names := []string{"organizations.json", "teams.json", "accounts.json", "id_teamName.tsv"}
	teams := []exportTeam{
		{TeamInfo: model.TeamInfo{TeamID: 3, TeamAccount: "team001", TeamPassword: "test-a"}},
		{TeamInfo: model.TeamInfo{TeamID: 7, TeamAccount: "team002"}},
	}
	if err := convertToJSON(teams); err == nil {
		t.Fatal("expected missing password error")
	}
	entries, err := os.ReadDir(".")
	if err != nil || len(entries) != 0 {
		t.Fatal("invalid batch created output files")
	}
	for _, name := range names {
		if err := os.WriteFile(name, []byte("previous"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	teams[1].TeamAccount, teams[1].TeamPassword = "team001", "test-b"
	if err := convertToJSON(teams); err == nil {
		t.Fatal("expected duplicate account error")
	}
	for _, name := range names {
		data, err := os.ReadFile(name)
		if err != nil || string(data) != "previous" {
			t.Errorf("previous %s not preserved", name)
		}
	}
}
