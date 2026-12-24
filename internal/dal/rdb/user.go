package rdb

import (
	"context"
	"errors"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"gorm.io/gorm"
)

func CreateNewUser(ctx context.Context, user *model.User, passwordHash string) berrors.Berror {
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(tableUserInfo).Create(user).Error; err != nil {
			return err
		}
		auth := model.Auth{UserID: user.UserID, Email: user.Email, Pwd: passwordHash}
		return tx.Table(tableAuthInfo).Create(&auth).Error
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return errDuplicatedUser
	}
	return databaseError("create user", err)
}

func GetUserIDByEmail(ctx context.Context, email string) (int64, berrors.Berror) {
	var user model.User
	err := db.WithContext(ctx).Table(tableUserInfo).
		Select("user_id").Where("email = ?", email).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, databaseError("look up user ID", err)
	}
	return user.UserID, nil
}

func GetUserInfoByID(ctx context.Context, uid int64) (*model.UserInfo, berrors.Berror) {
	var user model.UserInfo
	err := db.WithContext(ctx).Table(tableUserInfo).Where("user_id = ?", uid).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errNoUserRecord
	}
	if err != nil {
		return nil, databaseError("get user profile", err)
	}
	return &user, nil
}

func ModifyUserInfoByID(ctx context.Context, uid int64, info *model.UserInfoModifyReq) berrors.Berror {
	err := db.WithContext(ctx).Table(tableUserInfo).Where("user_id = ?", uid).Updates(info).Error
	return databaseError("update user profile", err)
}

func GetAllUsersInTeam() ([]model.User, error) {
	var users []model.User
	err := db.Table(tableUserInfo).Where("belong_team <> 0").Order("user_id").Find(&users).Error
	return users, err
}
