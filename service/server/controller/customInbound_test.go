package controller

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/v2rayA/v2rayA/db/configure"
)

func TestValidateCustomInboundAllowsTheEditedInboundToKeepItsPort(t *testing.T) {
	previous := configure.CustomInbound{
		Tag: "socks-home", Protocol: "socks", Port: 28395,
		Username: "alice", Password: "secret", Outbound: "proxy", OutboundType: "direct",
	}
	updated := previous
	updated.Port = 28396
	if err := validateCustomInbound(&updated, []configure.CustomInbound{previous}, previous.Tag); err != nil {
		t.Fatalf("valid edit was rejected: %v", err)
	}

	updated = previous
	if err := validateCustomInbound(&updated, []configure.CustomInbound{
		previous,
		{Tag: "other", Protocol: "http", Port: previous.Port},
	}, previous.Tag); err == nil || !strings.Contains(err.Error(), "already in use by 'other'") {
		t.Fatalf("edit did not detect another inbound using the port: %v", err)
	}
}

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

func TestPostCustomInboundAllowsPerInboundLANSettingForSocksAndHTTP(t *testing.T) {
	tests := []struct {
		protocol string
		port     int
	}{
		{protocol: "socks", port: 28390},
		{protocol: "http", port: 28391},
	}
	for _, tt := range tests {
		t.Run(tt.protocol, func(t *testing.T) {
			body := `{"tag":"lan-test","protocol":"` + tt.protocol + `","port":` +
				strconv.Itoa(tt.port) + `,"allowLANConn":true,"username":"alice"}`
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest(http.MethodPost, "/customInbound", strings.NewReader(body))
			ctx.Request.Header.Set("Content-Type", "application/json")
			PostCustomInbound(ctx)

			_, errorCode := codeOf(t, recorder)
			if errorCode != "CUSTOM_INBOUND_INVALID" {
				t.Fatalf("error code = %q, response = %s", errorCode, recorder.Body.String())
			}
			if !strings.Contains(recorder.Body.String(), "needs both a username and a password") {
				t.Fatalf("LAN setting was rejected as protocol-specific: %s", recorder.Body.String())
			}
		})
	}
}
