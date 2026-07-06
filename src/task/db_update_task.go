package task

import (
	"context"
	"cz-ip-service/src/service"
	"cz-ip-service/src/utils"
	"time"
)

// ScheduleDBUpdate 定时检查并更新数据库
// interval: 检查间隔时间
// searchService: 搜索服务实例，用于执行更新操作
func ScheduleDBUpdate(ctx context.Context, interval time.Duration, searchService *service.SearchService) {
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				utils.Log.Info("DB update task stopped")
				return
			case <-ticker.C:
				utils.Log.Info("Starting scheduled database update check...")
				log, err := searchService.UpdateDBFile()
				if err != nil {
					utils.Log.Errorf("Scheduled database update failed: %v", err)
				} else {
					utils.Log.Infof("Scheduled database update completed: %s", log)
				}
			}
		}
	}()
}
