package main

import "testing"

func TestParseTrustedProxies(t *testing.T) {
	got := parseTrustedProxies(" 10.0.0.0/8, 192.168.0.1 ,,")
	want := []string{"10.0.0.0/8", "192.168.0.1"}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestParseTrustedProxiesEmpty(t *testing.T) {
	if got := parseTrustedProxies(" , "); got != nil {
		t.Fatalf("empty trusted proxies = %#v, want nil", got)
	}
}
