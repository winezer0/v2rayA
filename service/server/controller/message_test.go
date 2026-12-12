package controller

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/v2rayA/v2rayA/conf"
	"github.com/v2rayA/v2rayA/pkg/server/jwt"
)

func TestWebSocketUsesLocalSessionRequestRestrictions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previous := *conf.GetEnvironmentConfig()
	t.Cleanup(func() { conf.SetConfig(previous) })
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	conf.SetConfig(conf.Params{Address: listener.Addr().String(), LocalAuthBypass: true})
	token, err := jwt.MakeLocalSessionJWT()
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.Use(jwt.JWTAuth(false))
	router.GET("/api/message", WsMessage)
	server := httptest.NewUnstartedServer(router)
	server.Listener = listener
	server.Start()
	defer server.Close()

	wsURL := "ws" + server.URL[len("http"):] + "/api/message?Authorization=" + url.QueryEscape(token)
	header := http.Header{"Origin": []string{server.URL}}
	conn, response, err := websocket.DefaultDialer.Dial(wsURL, header)
	if err != nil {
		if response != nil {
			t.Fatalf("local websocket handshake failed with status %d: %v", response.StatusCode, err)
		}
		t.Fatal(err)
	}
	_ = conn.Close()

	request := httptest.NewRequest(http.MethodGet, "/api/message?Authorization="+url.QueryEscape(token), nil)
	request.Host = listener.Addr().String()
	request.RemoteAddr = "192.0.2.10:40000"
	request.Header.Set("Upgrade", "websocket")
	request.Header.Set("Connection", "Upgrade")
	request.Header.Set("Origin", server.URL)
	denied := httptest.NewRecorder()
	router.ServeHTTP(denied, request)
	if denied.Code != http.StatusUnauthorized {
		t.Fatalf("remote websocket status = %d, want %d", denied.Code, http.StatusUnauthorized)
	}
}
