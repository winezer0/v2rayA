package service

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	jwtv5 "github.com/golang-jwt/jwt/v5"
	"github.com/v2rayA/v2rayA/db"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/pkg/server/jwt"
)

func TestLoginTokenSuppliesIdentity(t *testing.T) {
	token, err := Register("claim-test", "test-password")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Delete("accounts", "claim-test")
	r := gin.New()
	r.Use(jwt.JWTAuth(false))
	r.GET("/", func(c *gin.Context) { c.String(http.StatusOK, c.GetString("Name")) })
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	r.ServeHTTP(response, req)
	if response.Code != http.StatusOK || response.Body.String() != "claim-test" {
		t.Fatalf("identity response: %d %q", response.Code, response.Body.String())
	}
}

func TestLoginLocallyUsesFirstConfiguredAccountAndStandardClaims(t *testing.T) {
	names := []string{"local-login-z-user", "local-login-a-user"}
	for _, name := range names {
		if _, err := Register(name, "test-password"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Delete("accounts", name) })
	}

	accounts, err := configure.GetAccounts()
	if err != nil || len(accounts) < len(names) {
		t.Fatalf("configured accounts = %v, error = %v", accounts, err)
	}

	token, err := LoginLocally()
	if err != nil {
		t.Fatal(err)
	}
	parsed, _, err := jwtv5.NewParser().ParseUnverified(token, jwtv5.MapClaims{})
	if err != nil {
		t.Fatal(err)
	}
	claims := parsed.Claims.(jwtv5.MapClaims)
	if got := claims["uname"]; got != accounts[0][0] {
		t.Fatalf("local session username = %#v, want first configured account %q", got, accounts[0][0])
	}
	if _, exists := claims["local_session"]; exists {
		t.Fatal("local login issued a special session claim")
	}
	if len(strings.Split(token, ".")) != 3 {
		t.Fatal("local login did not issue a standard JWT")
	}
}
