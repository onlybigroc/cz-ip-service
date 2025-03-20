package main

import (
	"context"
	"cz-ip-service/src/api"
	"cz-ip-service/src/metrics"
	"cz-ip-service/src/service"
	"cz-ip-service/src/utils"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

var Router *gin.Engine
var SearchService *service.SearchService

func main() {
	utils.InitLogger()
	gin.SetMode(gin.DebugMode)
	r := gin.Default()
	if Router == nil {
		Router = r
	}
	if SearchService == nil {
		SearchService = service.NewSearchService()
	}

	// 初始化Metrics Redis存储
	if SearchService.Config.MetricsRedisEnabled {
		err := metrics.InitRedisClient(
			SearchService.Config.RedisAddr,
			SearchService.Config.RedisPassword,
			SearchService.Config.RedisDB,
		)
		if err != nil {
			utils.Log.Warnf("Failed to initialize metrics Redis storage: %v", err)
		} else {
			utils.Log.Info("Metrics Redis storage initialized")
			// 启动定期保存
			interval := time.Duration(SearchService.Config.MetricsSaveInterval) * time.Second
			metrics.ScheduleMetricsPersistence(interval)
			utils.Log.Infof("Metrics will be saved every %v", interval)
		}
	}

	host := "0.0.0.0"
	port := "80"
	if os.Getenv("HOST") != "" {
		host = os.Getenv("HOST")
	}
	if os.Getenv("PORT") != "" {
		port = os.Getenv("PORT")
	}
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", host, port),
		Handler: r,
	}
	Router.LoadHTMLGlob("templates/*")
	Router.Static("/static", "./static")
	// 注册api
	api.InitApiHome(Router.Group("/"), SearchService)
	api.InitApiJson(Router.Group("/json"), SearchService)
	api.InitApiMsgPack(Router.Group("/msgpack"), SearchService)
	api.InitApiMetrics(Router.Group("/metrics"))

	// 启动服务
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			utils.Log.Infof("listen: %v\n", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with
	// a timeout of 5 seconds.
	quit := make(chan os.Signal)
	// kill (no param) default send syscall.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is syscall.SIGKILL but can't be catch, so don't need add it
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	utils.Log.Info("Shutting down server...")

	// 关闭服务连接
	utils.Log.Info("Closing service connections...")
	if SearchService != nil {
		SearchService.Close()
	}

	// 关闭Metrics Redis连接
	metrics.CloseRedisClient()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		utils.Log.Errorf("Server forced to shutdown:%v", err)
	}
	utils.Log.Info("Server exiting!")
}
