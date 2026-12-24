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

type Organizations struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	FormalName string `json:"formal_name"`
	Country    string `json:"country"`
}

type Teams struct {
	ID           string   `json:"id"`
	GroupIDs     []string `json:"group_ids"`
	Name         string   `json:"name"`
	DisplayName  string   `json:"display_name"`
	Members      string   `json:"members"`
	Organization string   `json:"organization_id"`
}

type Accounts struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
	Type     string `json:"type"`
	TeamID   string `json:"team_id"`
}

func makeMembers(info []model.UserInfo) string {
	names := make([]string, 0)
	for _, member := range info {
		names = append(names, member.Name)
	}
	return strings.Join(names, ", ")
}

func convertToJSON(info []FullTeamInfo) error {
	orgs := make([]Organizations, 0)
	teams := make([]Teams, 0)
	accounts := make([]Accounts, 0)
	var buf bytes.Buffer
	tsv := csv.NewWriter(&buf)
	tsv.Comma = '\t'

	orgCnt := 1
	orgMap := make(map[string]string, 0)

	var validator contest.TeamAccountValidator
	for _, team := range info {
		if err := validator.Add(team.TeamID, team.TeamAccount, team.TeamPassword); err != nil {
			return err
		}
		_, ok := orgMap[team.TeamAffiliation]
		if !ok {
			orgMap[team.TeamAffiliation] = fmt.Sprintf("org_%d", orgCnt)
			orgCnt++
		}
	}

	for orgName, orgID := range orgMap {
		orgs = append(orgs, Organizations{
			ID:         orgID,
			Name:       orgName,
			FormalName: orgName,
			Country:    "CHN",
		})
	}

	for i, team := range info {
		groupID := "participants"
		if !team.IsParticipant {
			groupID = "observers"
		} else if team.IsFreshman {
			groupID = "freshmen"
		}
		teams = append(teams, Teams{
			ID:           team.TeamAccount,
			GroupIDs:     []string{groupID},
			Name:         team.TeamName,
			DisplayName:  team.TeamName,
			Members:      makeMembers(team.TeamMember),
			Organization: orgMap[team.TeamAffiliation],
		})
		accounts = append(accounts, Accounts{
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

	orgb, err := sonic.Marshal(orgs)
	if err != nil {
		return err
	}
	err = os.WriteFile("organizations.json", orgb, 0o644)
	if err != nil {
		return err
	}

	teamb, err := sonic.Marshal(teams)
	if err != nil {
		return err
	}
	err = os.WriteFile("teams.json", teamb, 0o644)
	if err != nil {
		return err
	}

	accountb, err := sonic.Marshal(accounts)
	if err != nil {
		return err
	}
	err = os.WriteFile("accounts.json", accountb, 0o644)
	if err != nil {
		return err
	}

	return os.WriteFile("id_teamName.tsv", buf.Bytes(), 0o644)
}
