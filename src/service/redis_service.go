package service

import (
	"context"
	"cz-ip-service/src/metrics"
	"cz-ip-service/src/vo"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCacheService Redis缓存服务
type RedisCacheService struct {
	Client     *redis.Client
	config     *vo.Config
	expiration time.Duration
	enabled    bool
}

// NewRedisCacheService 创建Redis缓存服务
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

func NewRedisCacheService(config *vo.Config) (*RedisCacheService, error) {
	service := &RedisCacheService{
		config:     config,
		enabled:    config.RedisEnabled,
		expiration: time.Duration(config.RedisCacheTime) * time.Second,
	}

	if !service.enabled {
		return service, nil
	}

	client, err := NewRedisClient(config)
	if err != nil {
		return nil, err
	}
	service.Client = client
	return service, nil
}

// Get 获取缓存的IP信息
func (r *RedisCacheService) Get(ctx context.Context, ip string) (*vo.IPInfo, bool) {
	if !r.enabled || r.Client == nil {
		return nil, false
	}

	key := "ip:" + ip
	val, err := r.Client.Get(ctx, key).Result()
	if err != nil {
		metrics.RecordCacheMiss()
		return nil, false
	}

	var ipInfo vo.IPInfo
	err = json.Unmarshal([]byte(val), &ipInfo)
	if err != nil {
		metrics.RecordCacheMiss()
		return nil, false
	}

	metrics.RecordCacheHit()
	return &ipInfo, true
}

// Set 设置IP信息缓存
func (r *RedisCacheService) Set(ctx context.Context, ip string, info *vo.IPInfo) error {
	if !r.enabled || r.Client == nil {
		return nil
	}

	key := "ip:" + ip
	data, err := json.Marshal(info)
	if err != nil {
		return err
	}

	return r.Client.Set(ctx, key, data, r.expiration).Err()
}

// Close 关闭Redis连接
func (r *RedisCacheService) Close() {
	if r.enabled && r.Client != nil {
		r.Client.Close()
	}
}
