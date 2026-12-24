package account

import (
	"context"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/rdb"
	"github.com/HeRaNO/xcpc-team-reg/internal/dal/redis"
	"github.com/HeRaNO/xcpc-team-reg/pkg/model"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

// CreateNewUser publishes the ID only after PostgreSQL commits both rows.
func CreateNewUser(ctx context.Context, user *model.User, passwordHash string) berrors.Berror {
	if err := rdb.CreateNewUser(ctx, user, passwordHash); err != nil {
		return err
	}
	cacheUserID(ctx, user.UserID, user.Email)
	return nil
}

func AddAuthInfo(ctx context.Context, auth *model.Auth) berrors.Berror {
	if err := rdb.AddAuthInfo(ctx, auth); err != nil {
		return err
	}
	cacheUserID(ctx, auth.UserID, auth.Email)
	return nil
}

func GetUserIDByEmail(ctx context.Context, email string) (int64, berrors.Berror) {
	if uid, err := redis.GetUserIDByEmail(ctx, email); err == nil && uid != 0 {
		return uid, nil
	}
	uid, err := rdb.GetUserIDByEmail(ctx, email)
	if err == nil && uid != 0 {
		cacheUserID(ctx, uid, email)
	}
	return uid, err
}

func cacheUserID(ctx context.Context, uid int64, email string) {
	if err := redis.SetEmailUserID(ctx, uid, email); err != nil {
		hlog.Warnf("cannot cache user ID %d: %v", uid, err)
	}
}
