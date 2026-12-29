package main

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsLocalHostHeader(t *testing.T) {
	local := []string{"localhost", "localhost:8080", "127.0.0.1", "127.0.0.1:4321", "[::1]:9000", "[::1]"}
	remote := []string{"", "evil.com", "evil.com:8080", "localhost.evil.com", "127.0.0.1.evil.com", "192.168.1.5:80", "example.com"}
	for _, h := range local {
		if !isLocalHostHeader(h) {
			t.Errorf("%q should be local", h)
		}
	}
	for _, h := range remote {
		if isLocalHostHeader(h) {
			t.Errorf("%q should not be local", h)
		}
	}
}

func TestIsLocalOrigin(t *testing.T) {
	if !isLocalOrigin("http://localhost:3000") || !isLocalOrigin("http://127.0.0.1") {
		t.Error("loopback origins should be accepted")
	}
	for _, o := range []string{"https://evil.com", "http://localhost.evil.com", "null", "://bad"} {
		if isLocalOrigin(o) {
			t.Errorf("origin %q should be rejected", o)
		}
	}
}

func TestLocalAuthMiddleware(t *testing.T) {
	old := networkAccessEnabled
	defer func() { networkAccessEnabled = old }()

	handler := localAuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	do := func(host, origin string) int {
		req := httptest.NewRequest(http.MethodGet, "/config", nil)
		req.Host = host
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w.Code
	}

	networkAccessEnabled = false
	cases := []struct {
		name         string
		host, origin string
		want         int
	}{
		{"local host, no origin", "localhost:8080", "", http.StatusOK},
		{"local host, local origin", "127.0.0.1:8080", "http://localhost:8080", http.StatusOK},
		{"dns rebinding: foreign host", "evil.com:8080", "", http.StatusForbidden},
		{"cross-site request", "localhost:8080", "https://evil.com", http.StatusForbidden},
	}
	for _, c := range cases {
		if got := do(c.host, c.origin); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}

	// With network access on, the host may be any LAN name, but cross-site browser requests are
	// still refused: loopback clients skip the password gate.
	networkAccessEnabled = true
	networkCases := []struct {
		name         string
		host, origin string
		want         int
	}{
		{"LAN host, no origin", "shiloh:8080", "", http.StatusOK},
		{"LAN host, same-host origin", "shiloh:8080", "http://shiloh:8080", http.StatusOK},
		{"local host, local origin", "localhost:8080", "http://localhost:8080", http.StatusOK},
		{"cross-site request to localhost", "localhost:8080", "https://evil.com", http.StatusForbidden},
		{"cross-site request to LAN host", "shiloh:8080", "https://evil.com", http.StatusForbidden},
		{"same host, other port", "shiloh:8080", "http://shiloh:3000", http.StatusForbidden},
	}
	for _, c := range networkCases {
		if got := do(c.host, c.origin); got != c.want {
			t.Errorf("network mode, %s: got %d, want %d", c.name, got, c.want)
		}
	}
}

func TestWebsocketCheckOrigin(t *testing.T) {
	old := networkAccessEnabled
	defer func() { networkAccessEnabled = old }()

	cases := []struct {
		name          string
		network       bool
		host, fwdHost string
		origin        string
		want          bool
	}{
		{"no origin (non-browser client)", false, "localhost:8080", "", "", true},
		{"local origin, loopback mode", false, "localhost:8080", "", "http://localhost:8080", true},
		{"foreign origin, loopback mode", false, "localhost:8080", "", "https://evil.com", false},
		{"same host, network mode", true, "shiloh:8080", "", "http://shiloh:8080", true},
		{"same host other case, network mode", true, "Shiloh:8080", "", "http://shiloh:8080", true},
		{"forwarded host, network mode", true, "127.0.0.1:8080", "invoke.example.ts.net", "https://invoke.example.ts.net", true},
		{"other port on same host, network mode", true, "shiloh:8080", "", "http://shiloh:3000", false},
		{"foreign origin, network mode", true, "shiloh:8080", "", "https://evil.com", false},
		{"same host, loopback mode", false, "shiloh:8080", "", "http://shiloh:8080", false},
		{"malformed origin", true, "shiloh:8080", "", "://bad", false},
		{"opaque origin", true, "shiloh:8080", "", "null", false},
	}
	for _, c := range cases {
		networkAccessEnabled = c.network
		req := httptest.NewRequest(http.MethodGet, "/ws", nil)
		req.Host = c.host
		if c.fwdHost != "" {
			req.Header.Set("X-Forwarded-Host", c.fwdHost)
		}
		if c.origin != "" {
			req.Header.Set("Origin", c.origin)
		}
		if got := wsUpgrader.CheckOrigin(req); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestIsHTTPS(t *testing.T) {
	plain := httptest.NewRequest(http.MethodGet, "/", nil)
	direct := httptest.NewRequest(http.MethodGet, "/", nil)
	direct.TLS = &tls.ConnectionState{}
	proxied := httptest.NewRequest(http.MethodGet, "/", nil)
	proxied.Header.Set("X-Forwarded-Proto", "https")
	proxiedHTTP := httptest.NewRequest(http.MethodGet, "/", nil)
	proxiedHTTP.Header.Set("X-Forwarded-Proto", "http")

	cases := []struct {
		name string
		req  *http.Request
		want bool
	}{
		{"plain http", plain, false},
		{"direct tls", direct, true},
		{"tls-terminating proxy", proxied, true},
		{"plain http proxy", proxiedHTTP, false},
	}
	for _, c := range cases {
		if got := isHTTPS(c.req); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
