package jwt

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func newAuthRequest(method, target string) *http.Request {
	request := httptest.NewRequest(method, target, nil)
	request.URL.Scheme = ""
	request.URL.Host = ""
	return request
}

func TestJWTAuthUsesTheSameRulesForAllValidSessions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	duration := time.Hour
	token, err := MakeJWT(map[string]string{"uname": "admin"}, &duration)
	if err != nil {
		t.Fatal(err)
	}

	newRouter := func() *gin.Engine {
		router := gin.New()
		router.Use(JWTAuth(false))
		router.GET("/", func(ctx *gin.Context) {
			ctx.String(http.StatusOK, ctx.GetString("Name"))
		})
		return router
	}

	tests := []struct {
		name       string
		host       string
		remoteAddr string
		origin     string
		forwarded  bool
		want       int
	}{
		{"same-origin loopback", "localhost:2017", "127.0.0.1:40000", "http://localhost:2017", false, http.StatusOK},
		{"remote source", "localhost:2017", "192.0.2.10:40000", "http://localhost:2017", false, http.StatusOK},
		{"spoofed host", "attacker.example:2017", "127.0.0.1:40000", "http://attacker.example:2017", false, http.StatusOK},
		{"spoofed origin", "localhost:2017", "127.0.0.1:40000", "http://attacker.example:2017", false, http.StatusOK},
		{"forwarded request", "localhost:2017", "127.0.0.1:40000", "http://localhost:2017", true, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := newAuthRequest(http.MethodGet, "http://"+tt.host+"/")
			request.RemoteAddr = tt.remoteAddr
			request.Header.Set("Authorization", "Bearer "+token)
			request.Header.Set("Origin", tt.origin)
			request.Header.Set("Sec-Fetch-Site", "same-origin")
			if tt.forwarded {
				request.Header.Set("X-Forwarded-For", "127.0.0.1")
			}
			response := httptest.NewRecorder()
			newRouter().ServeHTTP(response, request)
			if response.Code != tt.want {
				t.Fatalf("status = %d, want %d; body = %s", response.Code, tt.want, response.Body.String())
			}
			if tt.want == http.StatusOK && response.Body.String() != "admin" {
				t.Fatalf("identity = %q, want standard session identity", response.Body.String())
			}
		})
	}
}
