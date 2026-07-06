package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"cz-ip-service/src/metrics"

	"github.com/gin-gonic/gin"
)

func TestSaveMetricsReturnsUnavailableWithoutRedisStorage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	_ = metrics.CloseRedisClient()

	router := gin.New()
	router.GET("/metrics/save", SaveMetrics)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/metrics/save", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d, body: %s", recorder.Code, http.StatusServiceUnavailable, recorder.Body.String())
	}
}
