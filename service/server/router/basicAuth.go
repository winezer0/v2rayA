package router

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"net/http"

	"github.com/gin-gonic/gin"
)

func httpBasicAuth(enabled bool, username, password string) gin.HandlerFunc {
	expected := basicAuthDigest(username, password)
	return func(ctx *gin.Context) {
		if !enabled || ctx.Request.Method == http.MethodOptions {
			ctx.Next()
			return
		}

		providedUsername, providedPassword, ok := ctx.Request.BasicAuth()
		if ok {
			provided := basicAuthDigest(providedUsername, providedPassword)
			ok = subtle.ConstantTimeCompare(provided[:], expected[:]) == 1
		}
		if !ok {
			ctx.Header("WWW-Authenticate", `Basic realm="v2rayA", charset="UTF-8"`)
			ctx.Header("Cache-Control", "no-store")
			ctx.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		ctx.Next()
	}
}

func basicAuthDigest(username, password string) [sha256.Size]byte {
	credentials := make([]byte, 16+len(username)+len(password))
	binary.BigEndian.PutUint64(credentials[:8], uint64(len(username)))
	binary.BigEndian.PutUint64(credentials[8:16], uint64(len(password)))
	copy(credentials[16:], username)
	copy(credentials[16+len(username):], password)
	return sha256.Sum256(credentials)
}
