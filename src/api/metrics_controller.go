package api

import (
	"cz-ip-service/src/metrics"
	"cz-ip-service/src/utils"
	"cz-ip-service/src/vo"
	"net/http"

	"github.com/gin-gonic/gin"
)

func InitApiMetrics(group *gin.RouterGroup) {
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

	err := metrics.SaveMetricsToRedis()
	if err != nil {
		utils.Log.Errorf("Failed to save metrics to Redis: %v", err)
		ctx.JSON(http.StatusInternalServerError, res.Error(err))
		return
	}

	ctx.JSON(http.StatusOK, res.Success("指标数据已成功保存到Redis"))
}
