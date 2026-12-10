package reqmeta

import (
	"net/http/httptest"
	"testing"
)

func TestClientIPIgnoresSpoofedForwardedHeaderFromUntrustedPeer(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "198.51.100.10:1234"
	r.Header.Set("X-Forwarded-For", "203.0.113.99")
	if got := ClientIPFromRequest(r, true, []string{"10.0.0.0/8"}); got != "198.51.100.10" {
		t.Fatalf("got %q", got)
	}
}

func TestClientIPUsesRightmostUntrustedHop(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.2:1234"
	r.Header.Set("X-Forwarded-For", "198.51.100.10, 10.0.0.3")
	if got := ClientIPFromRequest(r, true, []string{"10.0.0.0/8"}); got != "198.51.100.10" {
		t.Fatalf("got %q", got)
	}
}
