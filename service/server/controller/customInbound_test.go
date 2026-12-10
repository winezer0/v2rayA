package controller

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPostCustomInboundRejectsInvalidShadowsocksSettings(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "unsupported method",
			body: `{"tag":"ss-invalid-method","protocol":"shadowsocks","port":28388,"method":"rc4-md5","password":"secret","outbound":"proxy","outboundType":"direct"}`,
		},
		{
			name: "invalid SS2022 key length",
			body: `{"tag":"ss-invalid-key","protocol":"shadowsocks","port":28389,"method":"2022-blake3-aes-128-gcm","password":"not-a-key","outbound":"proxy","outboundType":"direct"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest(http.MethodPost, "/customInbound", strings.NewReader(tt.body))
			ctx.Request.Header.Set("Content-Type", "application/json")
			PostCustomInbound(ctx)
			_, errorCode := codeOf(t, recorder)
			if errorCode != "CUSTOM_INBOUND_INVALID" {
				t.Fatalf("error code = %q, response = %s", errorCode, recorder.Body.String())
			}
		})
	}
}
