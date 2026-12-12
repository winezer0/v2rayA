package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHTTPBasicAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	newRouter := func(enabled bool) *gin.Engine {
		router := gin.New()
		router.Use(httpBasicAuth(enabled, "user", "secret"))
		router.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })
		router.OPTIONS("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })
		return router
	}

	tests := []struct {
		name          string
		method        string
		remoteAddr    string
		username      string
		password      string
		authorization string
		enabled       bool
		want          int
		challenge     bool
	}{
		{name: "disabled", enabled: false, want: http.StatusNoContent},
		{name: "missing credentials from loopback are challenged", enabled: true, remoteAddr: "127.0.0.1:40000", want: http.StatusUnauthorized, challenge: true},
		{name: "invalid credentials from loopback are challenged", enabled: true, remoteAddr: "127.0.0.1:40000", username: "user", password: "wrong", want: http.StatusUnauthorized, challenge: true},
		{name: "bearer token is not Basic credentials", enabled: true, remoteAddr: "127.0.0.1:40000", authorization: "Bearer token", want: http.StatusUnauthorized, challenge: true},
		{name: "valid credentials from loopback pass", enabled: true, remoteAddr: "127.0.0.1:40000", username: "user", password: "secret", want: http.StatusNoContent},
		{name: "valid credentials from remote pass", enabled: true, remoteAddr: "192.0.2.4:40000", username: "user", password: "secret", want: http.StatusNoContent},
		{name: "options passes for cors preflight", method: http.MethodOptions, enabled: true, want: http.StatusNoContent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			method := tt.method
			if method == "" {
				method = http.MethodGet
			}
			request := httptest.NewRequest(method, "/", nil)
			request.RemoteAddr = tt.remoteAddr
			if tt.authorization != "" {
				request.Header.Set("Authorization", tt.authorization)
			} else if tt.username != "" || tt.password != "" {
				request.SetBasicAuth(tt.username, tt.password)
			}
			response := httptest.NewRecorder()
			newRouter(tt.enabled).ServeHTTP(response, request)
			if response.Code != tt.want {
				t.Fatalf("status = %d, want %d", response.Code, tt.want)
			}
			if got := response.Header().Get("WWW-Authenticate"); (got != "") != tt.challenge {
				t.Fatalf("WWW-Authenticate = %q, challenge = %v", got, tt.challenge)
			}
			if tt.challenge && response.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("challenge response is cacheable")
			}
		})
	}
}
