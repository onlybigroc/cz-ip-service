package api

import (
	"cz-ip-service/src/metrics"
	"cz-ip-service/src/service"
	"cz-ip-service/src/utils"
	"cz-ip-service/src/vo"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func NewSearchController(searchService ipSearchService) *SearchController {
	return &SearchController{
		SearchService: searchService,
	}
}

type SearchController struct {
	SearchService ipSearchService
}

func InitApiJson(group *gin.RouterGroup, searchService *service.SearchService) {
	controller := NewSearchController(searchService)
	{ // {} 是一个代码块，用于限定变量的作用域
		group.GET("", controller.Search)            // 单个IP查询
		group.POST("batch", controller.BatchSearch) // 批量IP查询
	}
}

func (c *SearchController) Search(ctx *gin.Context) {
	startTime := time.Now()
	res := vo.Result[*vo.IPInfo]{}
	success := false
	defer func() {
		metrics.RecordRequest(success)
		metrics.RecordResponseTime(time.Since(startTime))
	}()

	ip := ctx.Query("ip")
	if ip == "" {
		ip = ctx.ClientIP()
	}
	if !utils.IsValidIP(ip) {
		ctx.JSON(http.StatusBadRequest, res.ErrorCode(http.StatusBadRequest, fmt.Errorf("invalid ip format: %s", ip)))
		return
	}
	ipInfo, err := c.SearchService.Search(ctx.Request.Context(), ip)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, res.Error(err))
		return
	}
	success = true
	metrics.RecordIPQuery(ip)
	ctx.JSON(http.StatusOK, res.Success(ipInfo))
}

func (c *SearchController) BatchSearch(ctx *gin.Context) {
	startTime := time.Now()
	res := vo.Result[[]*vo.IPInfo]{}
	success := false
	defer func() {
		metrics.RecordRequest(success)
		metrics.RecordResponseTime(time.Since(startTime))
	}()

	req := vo.Reqs{}
	if err := ctx.ShouldBind(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, res.ErrorCode(http.StatusBadRequest, err))
		return
	}

	valid, errMsg := utils.ValidateIPList(req.IPs, maxBatchIPCount)
	if !valid {
		ctx.JSON(http.StatusBadRequest, res.ErrorCode(http.StatusBadRequest, errors.New(errMsg)))
		return
	}

	data, err := runBatchSearch(ctx.Request.Context(), c.SearchService, req.IPs)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, res.Error(err))
		return
	}

	success = true
	res = *res.Success(data)
	ctx.JSON(http.StatusOK, res)
}
