package api

import (
	"cz-ip-service/src/metrics"
	"cz-ip-service/src/utils"
	"cz-ip-service/src/vo"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// MetricsAuthMiddleware 监控接口鉴权中间件
func MetricsAuthMiddleware(apiKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if apiKey == "" {
			c.Next()
			return
		}
		key := c.GetHeader("X-API-Key")
		if key == "" {
			key = c.Query("key")
		}
		if key != apiKey {
			c.JSON(http.StatusUnauthorized, vo.Result[any]{
				Code:    401,
				Message: "unauthorized",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

func InitApiMetrics(group *gin.RouterGroup, metricsAPIKey string) {
	if metricsAPIKey != "" {
		group.Use(MetricsAuthMiddleware(metricsAPIKey))
	}
	group.GET("", GetMetrics)
	group.GET("/save", SaveMetrics)
}

func GetMetrics(ctx *gin.Context) {
	res := vo.Result[map[string]interface{}]{}
	_metrics := metrics.GetMetrics()
	ctx.JSON(http.StatusOK, res.Success(_metrics))
}

// SaveMetrics 手动保存metrics数据到Redis
func SaveMetrics(ctx *gin.Context) {
	res := vo.Result[string]{}

	if !metrics.HasRedisStorage() {
		ctx.JSON(http.StatusServiceUnavailable, res.ErrorCode(http.StatusServiceUnavailable, errors.New("metrics redis storage is not enabled")))
		return
	}

	err := metrics.SaveMetricsToRedis()
	if err != nil {
		utils.Log.Errorf("Failed to save metrics to Redis: %v", err)
		ctx.JSON(http.StatusInternalServerError, res.Error(err))
		return
	}

	ctx.JSON(http.StatusOK, res.Success("指标数据已成功保存到Redis"))
}
