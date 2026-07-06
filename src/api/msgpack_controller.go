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
	"github.com/gin-gonic/gin/binding"
)

func NewMsgPackController(searchService ipSearchService) *MsgPackController {
	return &MsgPackController{
		SearchService: searchService,
	}
}

type MsgPackController struct {
	SearchService ipSearchService
}

func InitApiMsgPack(group *gin.RouterGroup, searchService *service.SearchService) {
	controller := NewMsgPackController(searchService)
	{ // {} 是一个代码块，用于限定变量的作用域
		group.GET("", controller.Search)            // 单个IP查询
		group.POST("batch", controller.BatchSearch) // 批量IP查询
	}
}

func (c *MsgPackController) Search(ctx *gin.Context) {
	startTime := time.Now()
	ctx.Header("Content-Type", binding.MIMEMSGPACK2)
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
		ctx.Data(http.StatusBadRequest, binding.MIMEMSGPACK2, res.ErrorMsgpackCode(http.StatusBadRequest, fmt.Errorf("invalid ip format: %s", ip)))
		return
	}
	ipInfo, err := c.SearchService.Search(ctx.Request.Context(), ip)
	if err != nil {
		ctx.Data(http.StatusInternalServerError, binding.MIMEMSGPACK2, res.ErrorMsgpack(err))
		return
	}
	success = true
	metrics.RecordIPQuery(ip)
	ctx.Data(http.StatusOK, binding.MIMEMSGPACK2, res.SuccessMsgpack(ipInfo))
}

func (c *MsgPackController) BatchSearch(ctx *gin.Context) {
	startTime := time.Now()
	ctx.Header("Content-Type", binding.MIMEMSGPACK2)
	res := vo.Result[[]*vo.IPInfo]{}
	success := false
	defer func() {
		metrics.RecordRequest(success)
		metrics.RecordResponseTime(time.Since(startTime))
	}()

	req := vo.Reqs{}
	if err := ctx.ShouldBind(&req); err != nil {
		ctx.Data(http.StatusBadRequest, binding.MIMEMSGPACK2, res.ErrorMsgpackCode(http.StatusBadRequest, err))
		return
	}

	valid, errMsg := utils.ValidateIPList(req.IPs, maxBatchIPCount)
	if !valid {
		ctx.Data(http.StatusBadRequest, binding.MIMEMSGPACK2, res.ErrorMsgpackCode(http.StatusBadRequest, errors.New(errMsg)))
		return
	}

	data, err := runBatchSearch(ctx.Request.Context(), c.SearchService, req.IPs)
	if err != nil {
		ctx.Data(http.StatusInternalServerError, binding.MIMEMSGPACK2, res.ErrorMsgpack(err))
		return
	}

	success = true
	ctx.Data(http.StatusOK, binding.MIMEMSGPACK2, res.SuccessMsgpack(data))
}
