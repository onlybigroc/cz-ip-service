package metrics

import "testing"

func TestGetMetricsHidesTopIPsByDefault(t *testing.T) {
	SetExposeTopIPs(false)
	RecordIPQuery("1.1.1.1")

	got := GetMetrics()
	if _, ok := got["top_queried_ips"]; ok {
		t.Fatal("top_queried_ips should be hidden by default")
	}
	if _, ok := got["tracked_ip_count"]; !ok {
		t.Fatal("tracked_ip_count should be exposed")
	}
}

func TestGetMetricsCanExposeTopIPs(t *testing.T) {
	SetExposeTopIPs(true)
	defer SetExposeTopIPs(false)
	RecordIPQuery("8.8.8.8")

	got := GetMetrics()
	topIPs, ok := got["top_queried_ips"].(map[string]uint64)
	if !ok {
		t.Fatalf("top_queried_ips missing or wrong type: %#v", got["top_queried_ips"])
	}
	if topIPs["8.8.8.8"] == 0 {
		t.Fatalf("top_queried_ips = %#v, want 8.8.8.8 count", topIPs)
	}
}
