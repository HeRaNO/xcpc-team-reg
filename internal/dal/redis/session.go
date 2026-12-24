package redis

import (
	"context"
	"time"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

func GetSession(ctx context.Context, sid string) (int64, berrors.Berror) {
	return getUserID(ctx, makeSessionKey(sid))
}

func SetSession(ctx context.Context, sid string, uid int64, ttl time.Duration) berrors.Berror {
	if err := redisClient.Set(ctx, makeSessionKey(sid), uid, ttl).Err(); err != nil {
		hlog.Errorf("save session: %v", err)
		return errRedis
	}
	return nil
}

func DelSession(ctx context.Context, sid string) berrors.Berror {
	n, err := redisClient.Del(ctx, makeSessionKey(sid)).Result()
	if err != nil {
		hlog.Errorf("delete session: %v", err)
		return errRedis
	}
	if n == 0 {
		return errRedis
	}
	return nil
}
