package jwt

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func newAuthRequest(method, target string) *http.Request {
	return httptest.NewRequest(method, target, nil)
}

func TestJWTAuthReadsOnlyTheSessionHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	duration := time.Hour
	token, err := MakeJWT(map[string]string{"uname": "admin"}, &duration)
	if err != nil {
		t.Fatal(err)
	}
	expiredDuration := -time.Hour
	expiredToken, err := MakeJWT(map[string]string{"uname": "admin"}, &expiredDuration)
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
		name     string
		target   string
		header   string
		value    string
		want     int
		wantBody string
	}{
		{name: "session header", target: "/", header: "X-Session-Token", value: token, want: http.StatusOK, wantBody: "admin"},
		{name: "authorization header is not a session", target: "/", header: "Authorization", value: "Bearer " + token, want: http.StatusUnauthorized},
		{name: "authorization query is not a session", target: "/?Authorization=" + token, want: http.StatusUnauthorized},
		{name: "missing session", target: "/", want: http.StatusUnauthorized},
		{name: "invalid session", target: "/", header: "X-Session-Token", value: "invalid", want: http.StatusUnauthorized},
		{name: "expired session", target: "/", header: "X-Session-Token", value: expiredToken, want: http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := newAuthRequest(http.MethodGet, tt.target)
			if tt.header != "" {
				request.Header.Set(tt.header, tt.value)
			}
			response := httptest.NewRecorder()
			newRouter().ServeHTTP(response, request)
			if response.Code != tt.want {
				t.Fatalf("status = %d, want %d; body = %s", response.Code, tt.want, response.Body.String())
			}
			if tt.wantBody != "" && response.Body.String() != tt.wantBody {
				t.Fatalf("body = %q, want %q", response.Body.String(), tt.wantBody)
			}
			if response.Header().Get("WWW-Authenticate") != "" {
				t.Fatal("session failure unexpectedly started a Basic challenge")
			}
		})
	}
}

func TestJWTAuthReturnsForbiddenForMissingAdminRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	duration := time.Hour
	token, err := MakeJWT(map[string]string{"uname": "user"}, &duration)
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.Use(JWTAuth(true))
	router.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("X-Session-Token", token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusForbidden, response.Body.String())
	}
}
