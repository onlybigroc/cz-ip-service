package metrics

import (
	"context"
	"cz-ip-service/src/utils"
	"encoding/json"
	"errors"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	// 请求计数
	totalRequests   uint64
	successRequests uint64
	failedRequests  uint64

	// 响应时间统计
	totalResponseTime uint64
	minResponseTime   uint64 = ^uint64(0)
	maxResponseTime   uint64

	// 查询缓存统计。当前内存查询模式不会更新，保留给历史指标和未来磁盘查询缓存。
	cacheHits   uint64
	cacheMisses uint64

	// Metrics API display options
	exposeTopIPs uint32

	// IP查询统计
	ipQueryCount     = make(map[string]uint64)
	ipQueryCountLock sync.RWMutex

	// Redis客户端
	redisClient     *redis.Client
	redisClientLock sync.RWMutex
)

// 常量定义
const (
	MetricsRedisKey = "ip_service:metrics" // 存储metrics的Redis键
	maxIPQueryCount = 10000                // IP查询统计map最大容量
)

// InitRedisClient 初始化Redis客户端用于metrics永久存储
func InitRedisClient(_redisClient *redis.Client) error {
	if _redisClient == nil {
		return errors.New("metrics redis client is nil")
	}
	redisClientLock.Lock()
	redisClient = _redisClient
	redisClientLock.Unlock()
	// 尝试加载现有数据
	return LoadMetricsFromRedis()
}

func getRedisClient() *redis.Client {
	redisClientLock.RLock()
	defer redisClientLock.RUnlock()
	return redisClient
}

func HasRedisStorage() bool {
	return getRedisClient() != nil
}

func SetExposeTopIPs(expose bool) {
	if expose {
		atomic.StoreUint32(&exposeTopIPs, 1)
		return
	}
	atomic.StoreUint32(&exposeTopIPs, 0)
}

func shouldExposeTopIPs() bool {
	return atomic.LoadUint32(&exposeTopIPs) == 1
}

// LoadMetricsFromRedis 从Redis加载metrics统计数据
func LoadMetricsFromRedis() error {
	client := getRedisClient()
	if client == nil {
		return nil
	}

	data, err := client.Get(context.Background(), MetricsRedisKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			// 键不存在，不是错误
			return nil
		}
		return err
	}

	var metrics map[string]interface{}
	err = json.Unmarshal([]byte(data), &metrics)
	if err != nil {
		return err
	}

	// 恢复计数数据
	if total, ok := metrics["total_requests"].(float64); ok {
		atomic.StoreUint64(&totalRequests, uint64(total))
	}
	if success, ok := metrics["success_requests"].(float64); ok {
		atomic.StoreUint64(&successRequests, uint64(success))
	}
	if failed, ok := metrics["failed_requests"].(float64); ok {
		atomic.StoreUint64(&failedRequests, uint64(failed))
	}

	// 恢复响应时间统计
	if total, ok := metrics["totalResponseTime"].(float64); ok {
		atomic.StoreUint64(&totalResponseTime, uint64(total))
	}
	if _min, ok := metrics["min_response_time_ms"].(float64); ok && _min != 0 {
		atomic.StoreUint64(&minResponseTime, uint64(_min))
	}
	if _max, ok := metrics["max_response_time_ms"].(float64); ok {
		atomic.StoreUint64(&maxResponseTime, uint64(_max))
	}

	// 恢复缓存统计
	if hits, ok := metrics["cache_hits"].(float64); ok {
		atomic.StoreUint64(&cacheHits, uint64(hits))
	}
	if misses, ok := metrics["cache_misses"].(float64); ok {
		atomic.StoreUint64(&cacheMisses, uint64(misses))
	}

	// 恢复IP查询统计
	if topIPs, ok := metrics["top_queried_ips"].(map[string]interface{}); ok {
		ipQueryCountLock.Lock()
		for ip, count := range topIPs {
			if countVal, ok := count.(float64); ok {
				ipQueryCount[ip] = uint64(countVal)
			}
		}
		ipQueryCountLock.Unlock()
	}

	return nil
}

// SaveMetricsToRedis 将当前metrics数据保存到Redis
func SaveMetricsToRedis() error {
	client := getRedisClient()
	if client == nil {
		return nil
	}

	metrics := GetMetricsForStorage()
	data, err := json.Marshal(metrics)
	if err != nil {
		return err
	}

	return client.Set(context.Background(), MetricsRedisKey, data, 0).Err() // 0表示永不过期
}

// RecordRequest 记录请求
func RecordRequest(success bool) {
	atomic.AddUint64(&totalRequests, 1)
	if success {
		atomic.AddUint64(&successRequests, 1)
	} else {
		atomic.AddUint64(&failedRequests, 1)
	}
}

// RecordResponseTime 记录响应时间
func RecordResponseTime(duration time.Duration) {
	durationMs := uint64(duration.Milliseconds())
	atomic.AddUint64(&totalResponseTime, durationMs)

	// 更新最小响应时间
	for {
		current := atomic.LoadUint64(&minResponseTime)
		if durationMs >= current {
			break
		}
		if atomic.CompareAndSwapUint64(&minResponseTime, current, durationMs) {
			break
		}
	}

	// 更新最大响应时间
	for {
		current := atomic.LoadUint64(&maxResponseTime)
		if durationMs <= current {
			break
		}
		if atomic.CompareAndSwapUint64(&maxResponseTime, current, durationMs) {
			break
		}
	}
}

// RecordIPQuery 记录IP查询
func RecordIPQuery(ip string) {
	ipQueryCountLock.Lock()
	defer ipQueryCountLock.Unlock()
	ipQueryCount[ip]++

	// 如果map过大，清理查询次数最少的IP
	if len(ipQueryCount) > maxIPQueryCount {
		cleanupIPQueryCount()
	}
}

// cleanupIPQueryCount 保留查询次数最多的前一半IP
func cleanupIPQueryCount() {
	type ipCount struct {
		ip    string
		count uint64
	}
	entries := make([]ipCount, 0, len(ipQueryCount))
	for ip, count := range ipQueryCount {
		entries = append(entries, ipCount{ip, count})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].count > entries[j].count
	})
	keep := maxIPQueryCount / 2
	if keep > len(entries) {
		keep = len(entries)
	}
	ipQueryCount = make(map[string]uint64, keep)
	for i := 0; i < keep; i++ {
		ipQueryCount[entries[i].ip] = entries[i].count
	}
}

// RecordCacheHit 记录缓存命中
func RecordCacheHit() {
	atomic.AddUint64(&cacheHits, 1)
}

// RecordCacheMiss 记录缓存未命中
func RecordCacheMiss() {
	atomic.AddUint64(&cacheMisses, 1)
}

// GetMetrics 获取所有指标(用于API显示)
func GetMetrics() map[string]interface{} {
	metrics := make(map[string]interface{})

	// 请求统计
	metrics["total_requests"] = atomic.LoadUint64(&totalRequests)
	metrics["success_requests"] = atomic.LoadUint64(&successRequests)
	metrics["failed_requests"] = atomic.LoadUint64(&failedRequests)

	// 响应时间统计
	total := atomic.LoadUint64(&totalResponseTime)
	count := atomic.LoadUint64(&totalRequests)
	if count > 0 {
		metrics["avg_response_time_ms"] = total / count
	}

	// 最小响应时间：无请求时返回0
	minRT := atomic.LoadUint64(&minResponseTime)
	if minRT == ^uint64(0) {
		minRT = 0
	}
	metrics["min_response_time_ms"] = minRT
	metrics["max_response_time_ms"] = atomic.LoadUint64(&maxResponseTime)

	// 缓存统计
	hits := atomic.LoadUint64(&cacheHits)
	misses := atomic.LoadUint64(&cacheMisses)
	metrics["cache_hits"] = hits
	metrics["cache_misses"] = misses
	totalCache := hits + misses
	if totalCache > 0 {
		metrics["cache_hit_ratio"] = float64(hits) / float64(totalCache)
	} else {
		metrics["cache_hit_ratio"] = 0.0
	}

	// IP查询统计。默认只暴露数量，避免公网指标接口泄露查询过的IP。
	exposeTopIPDetails := shouldExposeTopIPs()
	ipQueryCountLock.RLock()
	trackedIPCount := len(ipQueryCount)
	var topIPs map[string]uint64
	if exposeTopIPDetails {
		topIPs = make(map[string]uint64, len(ipQueryCount))
		for ip, count := range ipQueryCount {
			topIPs[ip] = count
		}
	}
	ipQueryCountLock.RUnlock()
	metrics["tracked_ip_count"] = trackedIPCount
	if exposeTopIPDetails {
		metrics["top_queried_ips"] = topIPs
	}

	return metrics
}

// GetMetricsForStorage 获取要存储的所有指标(用于Redis存储)
func GetMetricsForStorage() map[string]interface{} {
	metrics := GetMetrics()
	// 添加一些额外需要存储的原始数据
	metrics["totalResponseTime"] = atomic.LoadUint64(&totalResponseTime)
	metrics["top_queried_ips"] = snapshotIPQueryCount()
	return metrics
}

func snapshotIPQueryCount() map[string]uint64 {
	ipQueryCountLock.RLock()
	defer ipQueryCountLock.RUnlock()
	topIPs := make(map[string]uint64, len(ipQueryCount))
	for ip, count := range ipQueryCount {
		topIPs[ip] = count
	}
	return topIPs
}

// ScheduleMetricsPersistence 定期将metrics数据保存到Redis
func ScheduleMetricsPersistence(ctx context.Context, interval time.Duration) {
	if getRedisClient() == nil {
		return
	}

	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				err := SaveMetricsToRedis()
				if err != nil {
					// 记录错误但不中断服务
					utils.Log.Error(err)
				}
			}
		}
	}()
}

// CloseRedisClient 保存metrics并解除对共享Redis客户端的引用。
func CloseRedisClient() error {
	client := getRedisClient()
	if client != nil {
		err := SaveMetricsToRedis()
		redisClientLock.Lock()
		redisClient = nil
		redisClientLock.Unlock()
		return err
	}
	return nil
}
