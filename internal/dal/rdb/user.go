package rdb

import (
	"context"
	"errors"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/redis"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"gorm.io/gorm"
)

func CreateNewUser(ctx context.Context, req *UserRegInfo) berrors.Berror {
	user := model.User{
		Name:       req.Name,
		Email:      req.Email,
		School:     req.School,
		StuID:      req.StuID,
		IsUESTCStu: req.IsUESTCStu,
		Tshirt:     req.Tshirt,
	}
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(tableUserInfo).Create(&user).Error; err != nil {
			return err
		}
		auth := model.Auth{UserID: user.UserID, Email: user.Email, Pwd: req.PasswordHash}
		return tx.Table(tableAuthInfo).Create(&auth).Error
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return errDuplicatedUser
	}
	if err != nil {
		return databaseError("create user", err)
	}

	// Only publish a committed user. A cache miss falls back to PostgreSQL.
	cacheUserID(ctx, user.UserID, user.Email)
	return nil
}

func GetUserIDByEmail(ctx context.Context, email string) (int64, berrors.Berror) {
	if uid, err := redis.GetUserIDByEmail(ctx, email); err == nil && uid != 0 {
		return uid, nil
	}

	var user model.User
	err := db.WithContext(ctx).Table(tableUserInfo).
		Select("user_id").Where("email = ?", email).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, databaseError("look up user ID", err)
	}
	cacheUserID(ctx, user.UserID, email)
	return user.UserID, nil
}

func cacheUserID(ctx context.Context, uid int64, email string) {
	if err := redis.SetEmailUserID(ctx, uid, email); err != nil {
		hlog.Warnf("cannot cache user ID %d: %v", uid, err)
	}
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
