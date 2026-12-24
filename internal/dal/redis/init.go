package redis

import (
	"context"
	"fmt"

	"github.com/HeRaNO/xcpc-team-reg/internal/config"
	"github.com/redis/go-redis/v9"
)

var redisClient *redis.Client

func Init(conf *config.RedisConfig) error {
	if conf == nil {
		return fmt.Errorf("missing Redis configuration")
	}
	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", conf.Host, conf.Port),
		Password:     conf.Password,
		MaxIdleConns: maxIdle,
	})
	if err := client.Ping(context.Background()).Err(); err != nil {
		_ = client.Close()
		return fmt.Errorf("ping redis failed: %w", err)
	}
	redisClient = client
	return nil
}
