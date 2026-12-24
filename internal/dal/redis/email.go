package redis

import (
	"context"
	"errors"
	"time"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/redis/go-redis/v9"
)

func GetEmailToken(ctx context.Context, email *string) (string, berrors.Berror) {
	key := makeEmailTokenKey(email)
	ret, err := redisClient.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		hlog.Infof("GetEmailToken(): key is nil, email: %s", *email)
		return "", nil
	} else if err != nil {
		hlog.Errorf("GetEmailToken(): redis query error, err: %+v", err)
		return "", errRedis
	}
	return ret, nil
}

func DelEmailToken(ctx context.Context, email *string) berrors.Berror {
	key := makeEmailTokenKey(email)
	err := redisClient.Del(ctx, key).Err()
	if err != nil {
		hlog.Errorf("DelEmailToken(): redis del error, err: %+v", err)
		return errRedis
	}
	return nil
}

// Only publish or remove a token while the cooldown still belongs to the
// expected request. WATCH detects a competing write between GET and EXEC.
func updateEmailRequest(ctx context.Context, key, expectedID string, update func(redis.Pipeliner)) error {
	return redisClient.Watch(ctx, func(tx *redis.Tx) error {
		id, err := tx.Get(ctx, key).Result()
		if err != nil && !errors.Is(err, redis.Nil) {
			return err
		}
		if id != expectedID {
			return redis.TxFailedErr
		}
		pipe := tx.TxPipeline()
		update(pipe)
		_, err = pipe.Exec(ctx)
		return err
	}, key)
}

func ReserveEmailRequest(ctx context.Context, email *string, id, token, action string, cooldown, lifetime time.Duration) berrors.Berror {
	key := makeEmailRequestKey(email)
	err := updateEmailRequest(ctx, key, "", func(pipe redis.Pipeliner) {
		pipe.Set(ctx, key, id, cooldown)
		pipe.Set(ctx, makeEmailTokenKey(email), token, lifetime)
		pipe.Set(ctx, makeEmailActionKey(email), action, lifetime)
	})
	if errors.Is(err, redis.TxFailedErr) {
		return errTooFrequent
	}
	if err != nil {
		hlog.Errorf("ReserveEmailRequest(): redis error: %v", err)
		return errRedis
	}
	return nil
}

func CancelEmailRequest(ctx context.Context, email *string, id string) berrors.Berror {
	key := makeEmailRequestKey(email)
	err := updateEmailRequest(ctx, key, id, func(pipe redis.Pipeliner) {
		pipe.Del(ctx, key, makeEmailTokenKey(email), makeEmailActionKey(email))
	})
	// A late rejection must leave a newer request alone.
	if err != nil && !errors.Is(err, redis.TxFailedErr) {
		hlog.Errorf("CancelEmailRequest(): redis error: %v", err)
		return errRedis
	}
	return nil
}

func GetEmailAction(ctx context.Context, email *string) (string, berrors.Berror) {
	key := makeEmailActionKey(email)
	ret, err := redisClient.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	} else if err != nil {
		hlog.Errorf("GetEmailAction(): redis query error, err: %+v", err)
		return "", errRedis
	}
	return ret, nil
}

func DelEmailAction(ctx context.Context, email *string) berrors.Berror {
	key := makeEmailActionKey(email)
	err := redisClient.Del(ctx, key).Err()
	if err != nil {
		hlog.Errorf("DelEmailAction(): redis del error, err: %+v", err)
		return errRedis
	}
	return nil
}
