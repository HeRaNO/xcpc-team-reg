package rdb

import (
	"context"
	"errors"
	"fmt"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"gorm.io/gorm"
)

func GetTeamInfoByTeamID(ctx context.Context, tid int64) (*model.TeamInfo, berrors.Berror) {
	teams, err := loadTeams(db.WithContext(ctx).Where("t.team_id = ?", tid))
	if err != nil {
		return nil, databaseError("get team", err)
	}
	if len(teams) == 0 {
		return nil, errNoTeamRecord
	}
	return &teams[0], nil
}

func GetAllTeamInfos(ctx context.Context) ([]model.TeamInfo, error) {
	return loadTeams(db.WithContext(ctx))
}

type teamMemberRow struct {
	model.Team
	MemberID *int64
	Member   model.UserInfo `gorm:"embedded"`
}

// One statement reads teams and members from the same PostgreSQL snapshot.
// LEFT JOIN keeps empty teams visible so a corrupt roster fails validation.
func loadTeams(query *gorm.DB) ([]model.TeamInfo, error) {
	var rows []teamMemberRow
	err := query.Table(tableTeamInfo + " AS t").
		Select("t.*, u.user_id AS member_id, u.user_name, u.school, u.stu_id, u.belong_team, u.tshirt, u.is_uestc_stu").
		Joins("LEFT JOIN " + tableUserInfo + " AS u ON u.belong_team = t.team_id").
		Order("t.team_id, u.user_id").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return assembleTeams(rows)
}

// Rows are ordered by team ID and then user ID, including in exported files.
func assembleTeams(rows []teamMemberRow) ([]model.TeamInfo, error) {
	teams := make([]model.TeamInfo, 0)
	for len(rows) > 0 {
		team := rows[0].Team
		members := make([]model.UserInfo, 0, contest.MaxTeamMember)
		for len(rows) > 0 && rows[0].TeamID == team.TeamID {
			if rows[0].MemberID != nil {
				members = append(members, rows[0].Member)
			}
			rows = rows[1:]
		}
		if err := validateRecordedTeamMembers(team.TeamID, team.MemberCnt, len(members)); err != nil {
			return nil, err
		}
		teams = append(teams, model.TeamInfo{
			TeamID:          team.TeamID,
			TeamName:        team.TeamName,
			TeamAccount:     team.TeamAccount,
			TeamPassword:    team.TeamPassword,
			InviteToken:     team.InviteToken,
			TeamMember:      members,
			MemberCnt:       team.MemberCnt,
			TeamAffiliation: team.TeamAffiliation,
		})
	}
	return teams, nil
}

func GetUserInfosByTeamID(ctx context.Context, tid int64) ([]model.UserInfo, berrors.Berror) {
	var users []model.UserInfo
	err := db.WithContext(ctx).Table(tableUserInfo).Where("belong_team = ?", tid).Order("user_id").Find(&users).Error
	if err != nil {
		return nil, databaseError("get team members", err)
	}
	if err := validateActualTeamMembers(tid, len(users)); err != nil {
		return nil, databaseError("get team members", err)
	}
	return users, nil
}

func validateActualTeamMembers(tid int64, actualCnt int) error {
	if actualCnt == 0 {
		return fmt.Errorf("team has no user record, tid: %d", tid)
	}
	if actualCnt > contest.MaxTeamMember {
		return fmt.Errorf("team member cnt exceeds limit, tid: %d, actual: %d", tid, actualCnt)
	}
	return nil
}

func validateRecordedTeamMembers(tid int64, recordedCnt, actualCnt int) error {
	if err := validateActualTeamMembers(tid, actualCnt); err != nil {
		return err
	}
	if recordedCnt != actualCnt {
		return fmt.Errorf("team member cnt mismatched, tid: %d, recorded: %d, actual: %d", tid, recordedCnt, actualCnt)
	}
	return nil
}

func GetTeamInviteTokenByTeamID(ctx context.Context, tid int64) (string, berrors.Berror) {
	var team model.Team
	err := db.WithContext(ctx).Table(tableTeamInfo).Select("invite_token").Where("team_id = ?", tid).Take(&team).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", errNoTeamRecord
	}
	if err != nil {
		return "", databaseError("get team invitation", err)
	}
	return team.InviteToken, nil
}

func ModifyTeamInfoByTeamID(ctx context.Context, tid int64, team *model.TeamInfoModifyReq) berrors.Berror {
	err := db.WithContext(ctx).Table(tableTeamInfo).Where("team_id = ?", tid).Updates(team).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return errDuplicatedName
	}
	return databaseError("update team", err)
}

func GetAllTeams() ([]model.Team, error) {
	var teams []model.Team
	err := db.Table(tableTeamInfo).Order("team_id").Find(&teams).Error
	return teams, err
}

func SetTeamAccPwdByID(tid int64, account, password string) error {
	credentials := model.Team{TeamAccount: account, TeamPassword: password}
	return db.Table(tableTeamInfo).Where("team_id = ?", tid).Updates(&credentials).Error
}
