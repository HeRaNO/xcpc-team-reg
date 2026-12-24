package redis

import (
	"context"
	"errors"
	"time"

	"github.com/HeRaNO/xcpc-team-reg/internal/berrors"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/redis/go-redis/v9"
)

// WATCH prevents a concurrent request from replacing the cooldown owner
// between the read and the transaction. SMTP runs outside this callback.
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

func ReserveEmailRequest(ctx context.Context, email, id, token, action string, cooldown, lifetime time.Duration) berrors.Berror {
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
		hlog.Errorf("reserve email request: %v", err)
		return errRedis
	}
	return nil
}

func CancelEmailRequest(ctx context.Context, email, id string) berrors.Berror {
	key := makeEmailRequestKey(email)
	err := updateEmailRequest(ctx, key, id, func(pipe redis.Pipeliner) {
		pipe.Del(ctx, key, makeEmailTokenKey(email), makeEmailActionKey(email))
	})
	// A late rejection must leave a newer request alone.
	if err != nil && !errors.Is(err, redis.TxFailedErr) {
		hlog.Errorf("cancel email request: %v", err)
		return errRedis
	}
	return nil
}

// ConsumeEmailToken removes a matching code and action exactly once. A
// concurrent replacement invalidates this attempt without deleting the new code.
func ConsumeEmailToken(ctx context.Context, email, token, action string) berrors.Berror {
	actionKey, tokenKey := makeEmailActionKey(email), makeEmailTokenKey(email)
	err := redisClient.Watch(ctx, func(tx *redis.Tx) error {
		values, err := tx.MGet(ctx, actionKey, tokenKey).Result()
		if err != nil {
			return err
		}
		if action == "" || values[0] != action {
			return errInvalidAction
		}
		if token == "" || values[1] != token {
			return errInvalidToken
		}
		pipe := tx.TxPipeline()
		pipe.Del(ctx, actionKey, tokenKey)
		_, err = pipe.Exec(ctx)
		return err
	}, actionKey, tokenKey)
	if err == nil {
		return nil
	}
	if errors.Is(err, redis.TxFailedErr) {
		return errInvalidToken
	}
	if businessErr, ok := errors.AsType[berrors.Berror](err); ok {
		return businessErr
	}
	hlog.Errorf("consume email token: %v", err)
	return errRedis
}
