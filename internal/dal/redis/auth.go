package redis

import (
	"context"
	"errors"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/redis/go-redis/v9"
)

// Both session and email lookups use zero for a missing user ID.
func getUserID(ctx context.Context, key string) (int64, berrors.Berror) {
	uid, err := redisClient.Get(ctx, key).Int64()
	if errors.Is(err, redis.Nil) {
		return 0, nil
	}
	if err != nil {
		hlog.Errorf("get cached user ID: %v", err)
		return 0, errRedis
	}
	return uid, nil
}

func GetUserIDByEmail(ctx context.Context, email string) (int64, berrors.Berror) {
	return getUserID(ctx, makeEmailUserIDKey(email))
}

func SetEmailUserID(ctx context.Context, uid int64, email string) berrors.Berror {
	if err := redisClient.Set(ctx, makeEmailUserIDKey(email), uid, 0).Err(); err != nil {
		hlog.Errorf("cache user ID: %v", err)
		return errRedis
	}
	return nil
}

func DelEmailUserID(ctx context.Context, email string) berrors.Berror {
	if err := redisClient.Del(ctx, makeEmailUserIDKey(email)).Err(); err != nil {
		hlog.Errorf("delete cached user ID: %v", err)
		return errRedis
	}
	return nil
}
