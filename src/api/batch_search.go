package api

import (
	"context"
	"cz-ip-service/src/constant"
	"cz-ip-service/src/metrics"
	"cz-ip-service/src/vo"
	"errors"
	"sync"
)

const maxBatchIPCount = 100

type ipSearchService interface {
	Search(ctx context.Context, ip string) (*vo.IPInfo, error)
}

func runBatchSearch(ctx context.Context, searchService ipSearchService, ips []string) ([]*vo.IPInfo, error) {
	if searchService == nil {
		return nil, errors.New("search service is not initialized")
	}

	semaphore := make(chan struct{}, constant.MaxConcurrent)
	var wg sync.WaitGroup
	data := make([]*vo.IPInfo, len(ips))
	errChan := make(chan error, len(ips))

	for i, ip := range ips {
		wg.Add(1)
		go func(index int, ipAddr string) {
			defer wg.Done()
			select {
			case semaphore <- struct{}{}:
				defer func() { <-semaphore }()
			case <-ctx.Done():
				errChan <- ctx.Err()
				return
			}

			ipInfo, err := searchService.Search(ctx, ipAddr)
			if err != nil {
				errChan <- err
				return
			}
			data[index] = ipInfo
			metrics.RecordIPQuery(ipAddr)
		}(i, ip)
	}

	wg.Wait()
	close(errChan)
	for err := range errChan {
		return nil, err
	}
	return data, nil
}
