package jwt

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/v2rayA/v2rayA/common"
)

const webSocketTicketLifetime = 30 * time.Second

type webSocketTickets struct {
	mu       sync.Mutex
	values   map[[sha256.Size]byte]time.Time
	lifetime time.Duration
	now      func() time.Time
}

func newWebSocketTickets(lifetime time.Duration, now func() time.Time) *webSocketTickets {
	return &webSocketTickets{
		values:   make(map[[sha256.Size]byte]time.Time),
		lifetime: lifetime,
		now:      now,
	}
}

func (tickets *webSocketTickets) issue() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	digest := sha256.Sum256(value)
	now := tickets.now()
	tickets.mu.Lock()
	for key, expiry := range tickets.values {
		if !now.Before(expiry) {
			delete(tickets.values, key)
		}
	}
	tickets.values[digest] = now.Add(tickets.lifetime)
	tickets.mu.Unlock()
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func (tickets *webSocketTickets) consume(value string) bool {
	decoded, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || len(decoded) != 32 {
		return false
	}
	digest := sha256.Sum256(decoded)
	now := tickets.now()
	tickets.mu.Lock()
	defer tickets.mu.Unlock()
	expiry, ok := tickets.values[digest]
	if !ok {
		return false
	}
	delete(tickets.values, digest)
	return now.Before(expiry)
}

var issuedWebSocketTickets = newWebSocketTickets(webSocketTicketLifetime, time.Now)

func IssueWebSocketTicket() (string, error) {
	return issuedWebSocketTickets.issue()
}

func WebSocketTicketAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !issuedWebSocketTickets.consume(ctx.Query("ticket")) {
			common.Response(ctx, common.UNAUTHORIZED, common.Coded("SESSION_INVALID", errors.New("websocket ticket is invalid or expired"), nil))
			ctx.Abort()
			return
		}
		ctx.Set("JWTAuthenticated", true)
	}
}
