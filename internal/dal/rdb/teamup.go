package rdb

import (
	"context"
	"errors"
	"fmt"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/internal/contest"
	"github.com/HeRaNO/xcpc-team-reg/internal/utils"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func CreateNewTeam(ctx context.Context, uid int64, req *model.TeamInfoModifyReq) (int64, string, berrors.Berror) {
	token, tokenErr := utils.GenToken(contest.UserTokenLength)
	if tokenErr != nil {
		return 0, "", tokenErr
	}
	team := model.Team{
		TeamName:        *req.TeamName,
		TeamAffiliation: *req.TeamAffiliation,
		MemberCnt:       1,
		InviteToken:     token,
	}
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(tableTeamInfo).Create(&team).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return errDuplicatedName
			}
			return err
		}
		return assignTeam(tx, uid, team.TeamID)
	})
	if err != nil {
		return 0, "", databaseError("create team", err)
	}
	return team.TeamID, token, nil
}

// A conditional write serializes competing joins and team creations for a
// single user. Only a failed assignment needs a lookup to explain the conflict.
func assignTeam(tx *gorm.DB, uid, tid int64) error {
	result := tx.Table(tableUserInfo).Where("user_id = ? AND belong_team = 0", uid).
		UpdateColumn("belong_team", tid)
	if result.Error != nil || result.RowsAffected == 1 {
		return result.Error
	}
	if _, err := userTeamID(tx, uid); err != nil {
		return err
	}
	return errAlreadyInTeam
}

func GetUserTeamID(ctx context.Context, uid int64) (int64, berrors.Berror) {
	tid, err := userTeamID(db.WithContext(ctx), uid)
	return tid, databaseError("get user team", err)
}

func userTeamID(query *gorm.DB, uid int64) (int64, error) {
	var user model.User
	err := query.Table(tableUserInfo).Select("belong_team").Where("user_id = ?", uid).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, errNoUserRecord
	}
	return user.BelongTeam, err
}

func UserJoinTeam(ctx context.Context, uid, tid int64) berrors.Berror {
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Always update the user before an existing team, including on quit.
		if err := assignTeam(tx, uid, tid); err != nil {
			return err
		}
		result := tx.Table(tableTeamInfo).
			Where("team_id = ? AND member_cnt < ?", tid, contest.MaxTeamMember).
			UpdateColumn("member_cnt", gorm.Expr("member_cnt + 1"))
		if result.Error != nil || result.RowsAffected == 1 {
			return result.Error
		}
		var team model.Team
		err := tx.Table(tableTeamInfo).Select("team_id").Where("team_id = ?", tid).Take(&team).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errNoTeamRecord
		}
		if err != nil {
			return err
		}
		return errTeamFull
	})
	return databaseError("join team", err)
}

func UserQuitTeam(ctx context.Context, uid int64) berrors.Berror {
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock the user to keep the old team ID until membership is cleared.
		lock := clause.Locking{Strength: clause.LockingStrengthUpdate}
		tid, err := userTeamID(tx.Clauses(lock), uid)
		if err != nil {
			return err
		}
		if tid == 0 {
			return errNotInATeam
		}
		if err := tx.Table(tableUserInfo).Where("user_id = ?", uid).UpdateColumn("belong_team", 0).Error; err != nil {
			return err
		}
		return removeTeamMember(tx, tid)
	})
	return databaseError("quit team", err)
}

// UPDATE holds the team row until commit. No concurrent join can see a
// zero-member team between the decrement and deletion.
func removeTeamMember(tx *gorm.DB, tid int64) error {
	var team model.Team
	result := tx.Table(tableTeamInfo).Model(&team).
		Clauses(clause.Returning{Columns: []clause.Column{{Name: "member_cnt"}}}).
		Where("team_id = ?", tid).
		UpdateColumn("member_cnt", gorm.Expr("COALESCE(member_cnt, 0) - 1"))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errNoTeamRecord
	}
	if team.MemberCnt < 0 {
		return fmt.Errorf("invalid member count for team %d", tid)
	}
	if team.MemberCnt == 0 {
		return tx.Table(tableTeamInfo).Where("team_id = ?", tid).Delete(&model.Team{}).Error
	}
	return nil
}
