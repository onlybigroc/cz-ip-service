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
	client     *redis.Client
	config     *vo.Config
	expiration time.Duration
	enabled    bool
	ctx        context.Context
}

// NewRedisCacheService 创建Redis缓存服务
func NewRedisCacheService(config *vo.Config) *RedisCacheService {
	service := &RedisCacheService{
		config:     config,
		enabled:    config.RedisEnabled,
		expiration: time.Duration(config.RedisCacheTime) * time.Second,
		ctx:        context.Background(),
	}

	if !service.enabled {
		return service
	}

	service.client = redis.NewClient(&redis.Options{
		Addr:     config.RedisAddr,
		Password: config.RedisPassword,
		DB:       config.RedisDB,
	})

	// 测试连接
	_, err := service.client.Ping(service.ctx).Result()
	if err != nil {
		service.enabled = false
	}

	return service
}

// Get 获取缓存的IP信息
func (r *RedisCacheService) Get(ip string) (*vo.IPInfo, bool) {
	if !r.enabled || r.client == nil {
		return nil, false
	}

	key := "ip:" + ip
	val, err := r.client.Get(r.ctx, key).Result()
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
func (r *RedisCacheService) Set(ip string, info *vo.IPInfo) error {
	if !r.enabled || r.client == nil {
		return nil
	}

	key := "ip:" + ip
	data, err := json.Marshal(info)
	if err != nil {
		return err
	}

	return r.client.Set(r.ctx, key, data, r.expiration).Err()
}

// Close 关闭Redis连接
func (r *RedisCacheService) Close() {
	if r.enabled && r.client != nil {
		r.client.Close()
	}
}
