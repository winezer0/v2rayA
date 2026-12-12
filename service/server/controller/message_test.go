package controller

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/v2rayA/v2rayA/pkg/server/jwt"
)

func TestWebSocketUsesOneTimeSessionTicket(t *testing.T) {
	gin.SetMode(gin.TestMode)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ticket, err := jwt.IssueWebSocketTicket()
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.GET("/api/message", jwt.WebSocketTicketAuth(), WsMessage)
	server := httptest.NewUnstartedServer(router)
	server.Listener = listener
	server.Start()
	defer server.Close()

	wsURL := "ws" + server.URL[len("http"):] + "/api/message?ticket=" + ticket
	header := http.Header{"Origin": []string{server.URL}}
	conn, response, err := websocket.DefaultDialer.Dial(wsURL, header)
	if err != nil {
		if response != nil {
			t.Fatalf("local websocket handshake failed with status %d: %v", response.StatusCode, err)
		}
		t.Fatal(err)
	}
	_ = conn.Close()

	replayURL := "ws" + server.URL[len("http"):] + "/api/message?ticket=" + ticket
	_, replayResponse, err := websocket.DefaultDialer.Dial(replayURL, header)
	if err == nil {
		t.Fatal("replayed websocket ticket was accepted")
	}
	if replayResponse == nil || replayResponse.StatusCode != http.StatusUnauthorized {
		t.Fatalf("replay response = %#v, want HTTP %d", replayResponse, http.StatusUnauthorized)
	}

	request := httptest.NewRequest(http.MethodGet, "/api/message?Authorization=ignored", nil)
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
