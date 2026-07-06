package entity

import (
	"bytes"
	"testing"

	"github.com/vmihailenco/msgpack/v5"
)

func TestGetRegionWithErrorReturnsBoundsError(t *testing.T) {
	var region bytes.Buffer
	encoder := msgpack.NewEncoder(&region)
	if err := encoder.Encode(int64(5<<24 | 10)); err != nil {
		t.Fatalf("encode geoPosMixSize failed: %v", err)
	}
	if err := encoder.Encode("isp"); err != nil {
		t.Fatalf("encode other data failed: %v", err)
	}

	block := NewDataBlock(region.Bytes(), 0)
	if _, err := block.GetRegionWithError([]byte("tiny"), 1); err == nil {
		t.Fatal("expected bounds error")
	}
}
