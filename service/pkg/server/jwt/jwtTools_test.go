package jwt

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/v2rayA/v2rayA/conf"
	"github.com/v2rayA/v2rayA/db"
)

func newAuthRequest(method, target string) *http.Request {
	request := httptest.NewRequest(method, target, nil)
	request.URL.Scheme = ""
	request.URL.Host = ""
	return request
}

func setLocalAuthConfig(t *testing.T, enabled bool) {
	t.Helper()
	previous := *conf.GetEnvironmentConfig()
	conf.SetConfig(conf.Params{
		Address:         "127.0.0.1:2017",
		Config:          t.TempDir(),
		LocalAuthBypass: enabled,
	})
	t.Cleanup(func() {
		_ = db.Close()
		conf.SetConfig(previous)
	})
}

func TestJWTAuthRestrictsLocalSessionOnEveryRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setLocalAuthConfig(t, true)
	token, err := MakeLocalSessionJWT()
	if err != nil {
		t.Fatal(err)
	}

	newRouter := func() *gin.Engine {
		router := gin.New()
		router.Use(JWTAuth(false))
		router.GET("/", func(ctx *gin.Context) {
			ctx.String(http.StatusOK, map[bool]string{true: "local", false: "normal"}[IsLocalSession(ctx)])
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
		{"remote source", "localhost:2017", "192.0.2.10:40000", "http://localhost:2017", false, http.StatusUnauthorized},
		{"spoofed host", "attacker.example:2017", "127.0.0.1:40000", "http://attacker.example:2017", false, http.StatusUnauthorized},
		{"spoofed origin", "localhost:2017", "127.0.0.1:40000", "http://attacker.example:2017", false, http.StatusUnauthorized},
		{"forwarded request", "localhost:2017", "127.0.0.1:40000", "http://localhost:2017", true, http.StatusUnauthorized},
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
			if tt.want == http.StatusOK && response.Body.String() != "local" {
				t.Fatalf("identity = %q, want local session", response.Body.String())
			}
		})
	}
}

func TestJWTAuthInvalidatesLocalSessionWhenDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setLocalAuthConfig(t, true)
	token, err := MakeLocalSessionJWT()
	if err != nil {
		t.Fatal(err)
	}
	conf.SetConfig(conf.Params{Address: "127.0.0.1:2017", LocalAuthBypass: false})
	router := gin.New()
	router.Use(JWTAuth(false))
	router.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusOK) })
	request := newAuthRequest(http.MethodGet, "http://localhost:2017/")
	request.RemoteAddr = "127.0.0.1:40000"
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Origin", "http://localhost:2017")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

func TestJWTAuthKeepsPasswordSessionBehavior(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setLocalAuthConfig(t, false)
	duration := time.Hour
	token, err := MakeJWT(map[string]string{"uname": "admin"}, &duration)
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.Use(JWTAuth(false))
	router.GET("/", func(ctx *gin.Context) { ctx.String(http.StatusOK, ctx.GetString("Name")) })
	request := newAuthRequest(http.MethodGet, "http://management.example/")
	request.RemoteAddr = "192.0.2.10:40000"
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Body.String() != "admin" {
		t.Fatalf("password session response = %d %q", response.Code, response.Body.String())
	}
}
