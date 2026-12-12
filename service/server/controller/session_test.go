package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/v2rayA/v2rayA/pkg/server/jwt"
)

func TestSessionEndpointsRequireAndUseSessionJWT(t *testing.T) {
	gin.SetMode(gin.TestMode)
	duration := time.Hour
	token, err := jwt.MakeJWT(map[string]string{"uname": "user"}, &duration)
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	auth := router.Group("/api", jwt.JWTAuth(false))
	auth.GET("/session", GetSession)
	auth.POST("/websocket-ticket", PostWebSocketTicket)

	unauthorized := httptest.NewRecorder()
	router.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/api/session", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("missing session status = %d, want %d", unauthorized.Code, http.StatusUnauthorized)
	}
	if unauthorized.Header().Get("WWW-Authenticate") != "" {
		t.Fatal("session failure unexpectedly started a Basic challenge")
	}

	sessionRequest := httptest.NewRequest(http.MethodGet, "/api/session", nil)
	sessionRequest.Header.Set("X-Session-Token", token)
	sessionResponse := httptest.NewRecorder()
	router.ServeHTTP(sessionResponse, sessionRequest)
	if sessionResponse.Code != http.StatusOK {
		t.Fatalf("valid session status = %d, want %d; body = %s", sessionResponse.Code, http.StatusOK, sessionResponse.Body.String())
	}

	ticketRequest := httptest.NewRequest(http.MethodPost, "/api/websocket-ticket", nil)
	ticketRequest.Header.Set("X-Session-Token", token)
	ticketResponse := httptest.NewRecorder()
	router.ServeHTTP(ticketResponse, ticketRequest)
	if ticketResponse.Code != http.StatusOK {
		t.Fatalf("ticket status = %d, want %d; body = %s", ticketResponse.Code, http.StatusOK, ticketResponse.Body.String())
	}
	var envelope struct {
		Data struct {
			Ticket string `json:"ticket"`
		} `json:"data"`
	}
	if err := json.Unmarshal(ticketResponse.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if !issuedTicketCanBeConsumed(envelope.Data.Ticket) {
		t.Fatal("issued websocket ticket could not be consumed")
	}
}

func issuedTicketCanBeConsumed(ticket string) bool {
	router := gin.New()
	router.GET("/api/message", jwt.WebSocketTicketAuth(), func(ctx *gin.Context) {
		ctx.Status(http.StatusNoContent)
	})
	request := httptest.NewRequest(http.MethodGet, "/api/message?ticket="+ticket, nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response.Code == http.StatusNoContent
}
