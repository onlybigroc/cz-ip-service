package service

import (
	"context"
	"cz-ip-service/src/vo"

	"github.com/redis/go-redis/v9"
)

// NewRedisClient creates a Redis client for optional service integrations such as metrics persistence.
func NewRedisClient(config *vo.Config) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     config.RedisAddr,
		Password: config.RedisPassword,
		DB:       config.RedisDB,
	})
	if _, err := client.Ping(context.Background()).Result(); err != nil {
		_ = client.Close()
		return nil, err
	}
	return client, nil
}
