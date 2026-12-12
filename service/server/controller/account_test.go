package controller

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/v2rayA/v2rayA/conf"
	"github.com/v2rayA/v2rayA/db"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/server/service"
)

func accountTestRequest(method, target string) *http.Request {
	request := httptest.NewRequest(method, target, nil)
	request.URL.Scheme = ""
	request.URL.Host = ""
	return request
}

func TestPostLoginBindsBodyBeforeTakingSemaphore(t *testing.T) {
	previous := loginSessions
	loginSessions = make(chan interface{}, 1)
	t.Cleanup(func() { loginSessions = previous })
	loginSessions <- nil

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/login", nil)
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Request.ContentLength = 10
	done := make(chan struct{})
	go func() {
		PostLogin(ctx)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		<-loginSessions
		select {
		case <-done:
		case <-time.After(time.Second):
		}
		t.Fatal("invalid body waited for the login semaphore")
	}
	if recorder.Code < 400 || recorder.Code >= 500 {
		t.Fatalf("status = %d, want 4xx", recorder.Code)
	}
	select {
	case <-loginSessions:
	default:
		t.Fatal("invalid body acquired the login semaphore")
	}
	select {
	case loginSessions <- nil:
		<-loginSessions
	default:
		t.Fatal("login semaphore is not free")
	}
}

func TestLocalLoginRequiresEligibleRequestAndIssuesStandardSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	username := "local-auth-bypass-test"
	if _, err := service.Register(username, "test-password"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Delete("accounts", username) })
	previous := *conf.GetEnvironmentConfig()
	conf.SetConfig(conf.Params{Address: "127.0.0.1:2017", LocalAuthBypass: true})
	t.Cleanup(func() { conf.SetConfig(previous) })

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = accountTestRequest(http.MethodGet, "http://localhost:2017/api/account")
	ctx.Request.RemoteAddr = "127.0.0.1:40000"
	ctx.Request.Header.Set("Origin", "http://localhost:2017")
	ctx.Request.Header.Set("Sec-Fetch-Site", "same-origin")
	GetAccount(ctx)
	var accountResponse struct {
		Data struct {
			HasAnyAccounts     bool `json:"hasAnyAccounts"`
			LocalAuthAvailable bool `json:"localAuthAvailable"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &accountResponse); err != nil {
		t.Fatal(err)
	}
	if !accountResponse.Data.HasAnyAccounts || !accountResponse.Data.LocalAuthAvailable {
		t.Fatalf("account response = %s", recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	ctx, _ = gin.CreateTestContext(recorder)
	ctx.Request = accountTestRequest(http.MethodPost, "http://localhost:2017/api/local-login")
	ctx.Request.RemoteAddr = "127.0.0.1:40000"
	ctx.Request.Header.Set("Origin", "http://localhost:2017")
	ctx.Request.Header.Set("Sec-Fetch-Site", "same-origin")
	PostLocalLogin(ctx)
	if recorder.Code != http.StatusOK {
		t.Fatalf("local login status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var loginResponse struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &loginResponse); err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(loginResponse.Data.Token, ".")
	if len(parts) != 3 {
		t.Fatalf("local login returned an invalid token: %q", loginResponse.Data.Token)
	}
	claimsJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	var claims map[string]interface{}
	if err := json.Unmarshal(claimsJSON, &claims); err != nil {
		t.Fatal(err)
	}
	accounts, err := configure.GetAccounts()
	if err != nil || len(accounts) == 0 {
		t.Fatalf("configured accounts = %v, error = %v", accounts, err)
	}
	if claims["uname"] != accounts[0][0] {
		t.Fatalf("session username = %#v, want first configured account %q", claims["uname"], accounts[0][0])
	}
	if _, exists := claims["local_session"]; exists {
		t.Fatal("local login issued a special session claim")
	}
}

func TestLocalLoginRejectsRemoteAndForwardedRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	username := "local-auth-bypass-deny-test"
	if _, err := service.Register(username, "test-password"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Delete("accounts", username) })
	previous := *conf.GetEnvironmentConfig()
	conf.SetConfig(conf.Params{Address: "127.0.0.1:2017", LocalAuthBypass: true})
	t.Cleanup(func() { conf.SetConfig(previous) })

	for _, test := range []struct {
		name       string
		remoteAddr string
		host       string
		origin     string
		forwarded  bool
	}{
		{"remote peer", "192.0.2.5:40000", "localhost:2017", "http://localhost:2017", false},
		{"spoofed host", "127.0.0.1:40000", "attacker.example:2017", "http://attacker.example:2017", false},
		{"forwarded request", "127.0.0.1:40000", "localhost:2017", "http://localhost:2017", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = accountTestRequest(http.MethodPost, "http://"+test.host+"/api/local-login")
			ctx.Request.RemoteAddr = test.remoteAddr
			ctx.Request.Header.Set("Origin", test.origin)
			ctx.Request.Header.Set("Sec-Fetch-Site", "same-origin")
			if test.forwarded {
				ctx.Request.Header.Set("X-Forwarded-For", "127.0.0.1")
			}
			PostLocalLogin(ctx)
			if recorder.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d; body = %s", recorder.Code, http.StatusUnauthorized, recorder.Body.String())
			}
		})
	}
}

func TestPostLoginStillRequiresManagementPassword(t *testing.T) {
	gin.SetMode(gin.TestMode)
	username := "password-login-regression-test"
	if _, err := service.Register(username, "test-password"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Delete("accounts", username) })
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"username":"password-login-regression-test","password":"test-password"}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	PostLogin(ctx)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"token"`) {
		t.Fatalf("password login response = %d %s", recorder.Code, recorder.Body.String())
	}
}
