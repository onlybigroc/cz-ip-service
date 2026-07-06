package api

import (
	"context"
	"errors"
	"testing"

	"cz-ip-service/src/vo"
)

type fakeIPSearchService struct {
	failIP string
}

func (f fakeIPSearchService) Search(_ context.Context, ip string) (*vo.IPInfo, error) {
	if ip == f.failIP {
		return nil, errors.New("search failed")
	}
	return &vo.IPInfo{IP: ip}, nil
}

func TestRunBatchSearchPreservesInputOrder(t *testing.T) {
	ips := []string{"1.1.1.1", "8.8.8.8", "114.114.114.114"}

	data, err := runBatchSearch(context.Background(), fakeIPSearchService{}, ips)
	if err != nil {
		t.Fatalf("runBatchSearch failed: %v", err)
	}
	if len(data) != len(ips) {
		t.Fatalf("result length = %d, want %d", len(data), len(ips))
	}
	for i, ip := range ips {
		if data[i] == nil || data[i].IP != ip {
			t.Fatalf("data[%d] = %#v, want ip %q", i, data[i], ip)
		}
	}
}

func TestRunBatchSearchReturnsError(t *testing.T) {
	_, err := runBatchSearch(context.Background(), fakeIPSearchService{failIP: "8.8.8.8"}, []string{"1.1.1.1", "8.8.8.8"})
	if err == nil {
		t.Fatal("runBatchSearch should return search error")
	}
}
