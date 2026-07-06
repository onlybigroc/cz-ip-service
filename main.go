package main

import (
	"context"
	"cz-ip-service/src/api"
	"cz-ip-service/src/metrics"
	"cz-ip-service/src/service"
	"cz-ip-service/src/task"
	"cz-ip-service/src/utils"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	utils.InitLogger()
	searchService := service.NewSearchService()

	gin.SetMode(searchService.Config.GinMode)
	metrics.SetExposeTopIPs(searchService.Config.MetricsExposeTopIPs)
	r := gin.Default()
	trustedProxies := parseTrustedProxies(searchService.Config.TrustedProxies)
	if err := r.SetTrustedProxies(trustedProxies); err != nil {
		utils.Log.Fatalf("failed to configure trusted proxies: %v", err)
	}
	if len(trustedProxies) > 0 {
		utils.Log.Infof("trusted proxies configured: %v", trustedProxies)
	}

	// 初始化Metrics Redis存储
	metricsCtx, metricsCancel := context.WithCancel(context.Background())
	defer metricsCancel()
	var closeMetricsRedisClient func()
	if searchService.Config.MetricsRedisEnabled {
		var err error
		if searchService.RedisCache != nil && searchService.RedisCache.Client != nil {
			err = metrics.InitRedisClient(searchService.RedisCache.Client)
		} else {
			metricsRedisClient, clientErr := service.NewRedisClient(searchService.Config)
			if clientErr != nil {
				err = clientErr
			} else {
				err = metrics.InitRedisClient(metricsRedisClient)
				if err != nil {
					_ = metricsRedisClient.Close()
				} else {
					closeMetricsRedisClient = func() {
						_ = metricsRedisClient.Close()
					}
				}
			}
		}
		if err != nil {
			utils.Log.Warnf("Failed to initialize metrics Redis storage: %v", err)
		} else {
			utils.Log.Info("Metrics Redis storage initialized")
			// 启动定期保存
			interval := time.Duration(searchService.Config.MetricsSaveInterval) * time.Second
			metrics.ScheduleMetricsPersistence(metricsCtx, interval)
			utils.Log.Infof("Metrics will be saved every %v", interval)
		}
	}

	// 初始化数据库定时更新任务
	dbUpdateCtx, dbUpdateCancel := context.WithCancel(context.Background())
	defer dbUpdateCancel()
	if searchService.Config.DbUpdateEnabled {
		interval := time.Duration(searchService.Config.DbUpdateInterval) * time.Second
		task.ScheduleDBUpdate(dbUpdateCtx, interval, searchService)
		utils.Log.Infof("Database update check will run every %v", interval)
	} else {
		utils.Log.Info("Database auto-update is disabled")
	}

	host := searchService.Config.Host
	port := searchService.Config.Port
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", host, port),
		Handler: r,
	}
	r.LoadHTMLGlob("templates/*")
	r.Static("/static", "./static")
	// 注册api
	api.InitApiHome(r.Group("/"), searchService)
	api.InitApiJson(r.Group("/json"), searchService)
	api.InitApiMsgPack(r.Group("/msgpack"), searchService)
	api.InitApiMetrics(r.Group("/metrics"), searchService.Config.MetricsAPIKey)

	// 启动服务
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			utils.Log.Infof("listen: %v\n", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with
	// a timeout of 5 seconds.
	quit := make(chan os.Signal, 1)
	// kill (no param) default send syscall.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is syscall.SIGKILL but can't be catch, so don't need add it
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	utils.Log.Info("Shutting down server...")

	// 停止定时任务
	metricsCancel()
	dbUpdateCancel()

	// 关闭服务连接
	utils.Log.Info("Closing service connections...")
	if err := metrics.CloseRedisClient(); err != nil {
		utils.Log.Warnf("Failed to save metrics before shutdown: %v", err)
	}
	if closeMetricsRedisClient != nil {
		closeMetricsRedisClient()
	}
	searchService.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		utils.Log.Errorf("Server forced to shutdown:%v", err)
	}
	utils.Log.Info("Server exiting!")
}

func parseTrustedProxies(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	proxies := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			proxies = append(proxies, part)
		}
	}
	if len(proxies) == 0 {
		return nil
	}
	return proxies
}
