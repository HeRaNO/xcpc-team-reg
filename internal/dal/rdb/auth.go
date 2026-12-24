package rdb

import (
	"context"
	"errors"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"gorm.io/gorm"
)

func AddAuthInfo(ctx context.Context, info *model.Auth) berrors.Berror {
	err := db.WithContext(ctx).Table(tableAuthInfo).Create(info).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return errDuplicatedUser
	}
	if err != nil {
		return databaseError("create auth record", err)
	}
	cacheUserID(ctx, info.UserID, info.Email)
	return nil
}

func GetAuthInfo(ctx context.Context, uid int64) (*model.Auth, berrors.Berror) {
	var auth model.Auth
	err := db.WithContext(ctx).Table(tableAuthInfo).Where("user_id = ?", uid).Take(&auth).Error
	if err != nil {
		return nil, databaseError("get auth record", err)
	}
	return &auth, nil
}

func ResetUserPwd(ctx context.Context, uid int64, pwdToken *string) berrors.Berror {
	err := db.WithContext(ctx).Table(tableAuthInfo).Where("user_id = ?", uid).Update("pwd", *pwdToken).Error
	return databaseError("reset password", err)
}
