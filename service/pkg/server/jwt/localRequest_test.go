package jwt

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newLocalBrowserRequest(method, target string) *http.Request {
	request := httptest.NewRequest(method, target, nil)
	request.URL.Scheme = ""
	request.URL.Host = ""
	return request
}

func TestIsLocalBrowserRequestAllowsSameOriginLoopback(t *testing.T) {
	tests := []struct {
		name       string
		host       string
		remoteAddr string
		origin     string
		fetchSite  string
	}{
		{"localhost", "localhost:2017", "127.0.0.1:40000", "http://localhost:2017", "same-origin"},
		{"ipv4", "127.0.0.1:2017", "127.0.0.1:40000", "http://127.0.0.1:2017", "same-origin"},
		{"default port", "localhost", "127.0.0.1:40000", "http://localhost:80", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := newLocalBrowserRequest(http.MethodGet, "http://"+tt.host+"/api/account")
			req.RemoteAddr = tt.remoteAddr
			req.Header.Set("Origin", tt.origin)
			if tt.fetchSite != "" {
				req.Header.Set("Sec-Fetch-Site", tt.fetchSite)
			}
			if !IsLocalBrowserRequest(req, false) {
				t.Fatal("same-origin loopback request was rejected")
			}
		})
	}
}

func TestIsLocalBrowserRequestRequiresOriginForLoginAndWebSocket(t *testing.T) {
	request := newLocalBrowserRequest(http.MethodPost, "http://localhost:2017/api/local-login")
	request.RemoteAddr = "127.0.0.1:40000"
	request.Header.Set("Referer", "http://localhost:2017/")
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	if IsLocalBrowserRequest(request, true) {
		t.Fatal("referer must not replace Origin for local login")
	}
	request.Header.Set("Origin", "http://localhost:2017")
	if !IsLocalBrowserRequest(request, true) {
		t.Fatal("valid same-origin local login request was rejected")
	}
	request.Method = "GET"
	request.URL.Path = "/api/message"
	request.Header.Set("Upgrade", "websocket")
	request.Header.Del("Origin")
	if IsLocalBrowserRequest(request, false) {
		t.Fatal("websocket request without Origin was accepted")
	}
}

func TestIsLocalBrowserRequestRejectsUntrustedSourceAndHeaders(t *testing.T) {
	tests := []struct {
		name       string
		host       string
		remoteAddr string
		origin     string
		fetchSite  string
		forwarded  string
	}{
		{"remote peer", "localhost:2017", "192.0.2.8:40000", "http://localhost:2017", "same-origin", ""},
		{"other loopback address", "localhost:2017", "127.0.0.2:40000", "http://localhost:2017", "same-origin", ""},
		{"IPv6 loopback peer", "[::1]:2017", "[::1]:40000", "http://[::1]:2017", "same-origin", ""},
		{"mapped loopback", "localhost:2017", "[::ffff:127.0.0.1]:40000", "http://localhost:2017", "same-origin", ""},
		{"spoofed host", "attacker.example:2017", "127.0.0.1:40000", "http://attacker.example:2017", "same-origin", ""},
		{"spoofed origin", "localhost:2017", "127.0.0.1:40000", "http://attacker.example:2017", "same-origin", ""},
		{"cross-site fetch", "localhost:2017", "127.0.0.1:40000", "http://localhost:2017", "cross-site", ""},
		{"forwarded for", "localhost:2017", "127.0.0.1:40000", "http://localhost:2017", "same-origin", "X-Forwarded-For"},
		{"forwarded host", "localhost:2017", "127.0.0.1:40000", "http://localhost:2017", "same-origin", "Forwarded"},
		{"original forwarded for", "localhost:2017", "127.0.0.1:40000", "http://localhost:2017", "same-origin", "X-Original-Forwarded-For"},
		{"via", "localhost:2017", "127.0.0.1:40000", "http://localhost:2017", "same-origin", "Via"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := newLocalBrowserRequest(http.MethodGet, "http://"+tt.host+"/api/touch")
			req.RemoteAddr = tt.remoteAddr
			req.Header.Set("Origin", tt.origin)
			req.Header.Set("Sec-Fetch-Site", tt.fetchSite)
			if tt.forwarded != "" {
				req.Header.Set(tt.forwarded, "127.0.0.1")
			}
			if IsLocalBrowserRequest(req, false) {
				t.Fatal("untrusted request was accepted")
			}
		})
	}
}

func TestIsLocalBrowserRequestRejectsMismatchedSchemeAndOriginShape(t *testing.T) {
	tests := []struct {
		name   string
		origin string
	}{
		{"wrong scheme", "https://localhost:2017"},
		{"origin path", "http://localhost:2017/"},
		{"null origin", "null"},
		{"invalid authority", "http://localhost:invalid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := newLocalBrowserRequest(http.MethodGet, "http://localhost:2017/api/account")
			req.RemoteAddr = "127.0.0.1:40000"
			req.Header.Set("Origin", tt.origin)
			if IsLocalBrowserRequest(req, false) {
				t.Fatal("mismatched origin was accepted")
			}
		})
	}
	request := newLocalBrowserRequest(http.MethodGet, "https://localhost:2017/api/account")
	request.RemoteAddr = "127.0.0.1:40000"
	request.TLS = &tls.ConnectionState{}
	request.Header.Set("Origin", "https://localhost:2017")
	if !IsLocalBrowserRequest(request, false) {
		t.Fatal("same-origin HTTPS loopback request was rejected")
	}
}

func TestIsLocalBrowserRequestRejectsAbsoluteProxyTarget(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:2017/api/account", nil)
	request.RemoteAddr = "127.0.0.1:40000"
	request.Header.Set("Origin", "http://localhost:2017")
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	if IsLocalBrowserRequest(request, false) {
		t.Fatal("absolute-form proxy request was accepted")
	}
}
