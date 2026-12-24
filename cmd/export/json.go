package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"strings"

	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/bytedance/sonic"
)

type organization struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	FormalName string `json:"formal_name"`
	Country    string `json:"country"`
}

type teamRecord struct {
	ID           string   `json:"id"`
	GroupIDs     []string `json:"group_ids"`
	Name         string   `json:"name"`
	DisplayName  string   `json:"display_name"`
	Members      string   `json:"members"`
	Organization string   `json:"organization_id"`
}

type accountRecord struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
	Type     string `json:"type"`
	TeamID   string `json:"team_id"`
}

func makeMembers(info []model.UserInfo) string {
	names := make([]string, 0, len(info))
	for _, member := range info {
		names = append(names, member.Name)
	}
	return strings.Join(names, ", ")
}

func convertToJSON(info []exportTeam) error {
	orgs := make([]organization, 0)
	teams := make([]teamRecord, 0, len(info))
	accounts := make([]accountRecord, 0, len(info))
	var buf bytes.Buffer
	tsv := csv.NewWriter(&buf)
	tsv.Comma = '\t'

	orgIDs := make(map[string]string)
	var validator contest.TeamAccountValidator
	for i, team := range info {
		if err := validator.Add(team.TeamID, team.TeamAccount, team.TeamPassword); err != nil {
			return err
		}
		// Order organizations by their first team, just like their IDs.
		name := team.TeamAffiliation
		orgID, ok := orgIDs[name]
		if !ok {
			orgID = fmt.Sprintf("org_%d", len(orgs)+1)
			orgIDs[name] = orgID
			orgs = append(orgs, organization{
				ID: orgID, Name: name, FormalName: name, Country: "CHN",
			})
		}
		teams = append(teams, teamRecord{
			ID:           team.TeamAccount,
			GroupIDs:     []string{team.groupID},
			Name:         team.TeamName,
			DisplayName:  team.TeamName,
			Members:      makeMembers(team.TeamMember),
			Organization: orgID,
		})
		accounts = append(accounts, accountRecord{
			ID:       fmt.Sprintf("account_%03d", i+1),
			Username: team.TeamAccount,
			Password: team.TeamPassword,
			Type:     "team",
			TeamID:   team.TeamAccount,
		})
		if err := tsv.Write([]string{team.TeamAccount, team.TeamName}); err != nil {
			return err
		}
	}
	tsv.Flush()
	if err := tsv.Error(); err != nil {
		return err
	}

	// Finish validating the whole batch before replacing any files.
	if err := writeJSON("organizations.json", orgs); err != nil {
		return err
	}
	if err := writeJSON("teams.json", teams); err != nil {
		return err
	}
	if err := writeJSON("accounts.json", accounts); err != nil {
		return err
	}
	return os.WriteFile("id_teamName.tsv", buf.Bytes(), 0o644)
}

func writeJSON(path string, value any) error {
	data, err := sonic.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	return os.WriteFile(path, data, 0o644)
}
