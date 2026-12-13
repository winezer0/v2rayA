package controller

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/serverObj"
)

func TestBuildVMessCustomInboundShareLinkUsesCanonicalClientFormat(t *testing.T) {
	inbound := configure.CustomInbound{
		Tag:          "vmess-home",
		Protocol:     "vmess",
		Port:         10809,
		ClientID:     "26a59650-f7e4-4466-a63d-64737de720b0",
		AllowLANConn: true,
	}
	link, err := buildCustomInboundShareLink(inbound, "[2001:db8::1]", "家里的 VMess")
	if err != nil {
		t.Fatal(err)
	}
	encoded := strings.TrimPrefix(link, "vmess://")
	if encoded == link {
		t.Fatalf("link has no VMess scheme: %q", link)
	}
	data, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("decode VMess JSON: %v", err)
	}
	var exported serverObj.V2Ray
	if err := json.Unmarshal(data, &exported); err != nil {
		t.Fatalf("parse VMess JSON: %v", err)
	}
	if exported.Protocol != "vmess" || exported.V != "2" || exported.Add != "2001:db8::1" ||
		exported.Port != "10809" || exported.ID != inbound.ClientID || exported.Ps != "家里的 VMess" {
		t.Fatalf("unexpected VMess link payload: %+v", exported)
	}
	if exported.Aid != "0" || exported.Net != "tcp" || exported.Security != "" || exported.Type != "" || exported.TLS != "" {
		t.Fatalf("VMess share fields differ from the existing v2rayA link format: %+v", exported)
	}
}

func TestBuildShadowsocksCustomInboundShareLinkUsesCanonicalClientFormat(t *testing.T) {
	inbound := configure.CustomInbound{
		Tag:          "ss-home",
		Protocol:     "shadowsocks",
		Port:         8388,
		Method:       "aes-256-gcm",
		Password:     "test-password",
		AllowLANConn: true,
	}
	link, err := buildCustomInboundShareLink(inbound, "proxy.example.com", "home network")
	if err != nil {
		t.Fatal(err)
	}
	exported, err := serverObj.ParseSSURL(link)
	if err != nil {
		t.Fatalf("parse Shadowsocks share link: %v", err)
	}
	if exported.Server != "proxy.example.com" || exported.Port != inbound.Port ||
		exported.Cipher != inbound.Method || exported.Password != inbound.Password || exported.Name != "home network" {
		t.Fatalf("unexpected Shadowsocks share payload: %+v", exported)
	}
}

func TestBuildCustomInboundShareLinkSupportsSocksAndHTTP(t *testing.T) {
	tests := []struct {
		name     string
		protocol string
		parse    func(string) (string, string, string, error)
	}{
		{
			name:     "SOCKS5",
			protocol: "socks",
			parse: func(link string) (string, string, string, error) {
				value, err := serverObj.ParseSocksURL(link)
				if err != nil {
					return "", "", "", err
				}
				return value.Protocol, value.Username, value.Password, nil
			},
		},
		{
			name:     "HTTP proxy",
			protocol: "http",
			parse: func(link string) (string, string, string, error) {
				value, err := serverObj.ParseHttpURL(link)
				if err != nil {
					return "", "", "", err
				}
				return value.Protocol, value.Username, value.Password, nil
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inbound := configure.CustomInbound{
				Tag: tt.name, Protocol: tt.protocol, Port: 28390,
				Username: "user:name", Password: "p@ss:word",
				AllowLANConn: true,
			}
			link, err := buildCustomInboundShareLink(inbound, "proxy.example.com", "custom proxy")
			if err != nil {
				t.Fatal(err)
			}
			wantProtocol := "socks5"
			if tt.protocol == "http" {
				wantProtocol = "http"
				if !strings.HasPrefix(link, "http-proxy://") {
					t.Fatalf("HTTP share link must use the unambiguous http-proxy scheme: %q", link)
				}
			}
			protocol, username, password, err := tt.parse(link)
			if err != nil {
				t.Fatalf("parse generated link %q: %v", link, err)
			}
			if protocol != wantProtocol || username != inbound.Username || password != inbound.Password {
				t.Fatalf("generated credentials or protocol differ: %q %q %q", protocol, username, password)
			}
		})
	}
}

func TestBuildLocalInboundShareLinkUsesSavedAuthenticationAndEnabledPorts(t *testing.T) {
	ports := configure.Ports{
		Socks5:        28391,
		Http:          28392,
		Socks5WithPac: 28393,
		HttpWithPac:   28394,
		LocalAuthentication: configure.LocalAuthentication{
			Enabled: true, Username: "local-user", Password: "local-password",
		},
	}
	tests := []struct {
		target   string
		prefix   string
		port     int
		protocol string
	}{
		{target: "socks5", prefix: "socks5://", port: ports.Socks5, protocol: "socks5"},
		{target: "http", prefix: "http-proxy://", port: ports.Http, protocol: "http"},
		{target: "socks5WithPac", prefix: "socks5://", port: ports.Socks5WithPac, protocol: "socks5"},
		{target: "httpWithPac", prefix: "http-proxy://", port: ports.HttpWithPac, protocol: "http"},
	}
	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			link, err := buildLocalInboundShareLink(ports, true, tt.target, "proxy.example.com", "local proxy")
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(link, tt.prefix) {
				t.Fatalf("link %q does not use scheme %q", link, tt.prefix)
			}
			if tt.protocol == "socks5" {
				parsed, err := serverObj.ParseSocksURL(link)
				if err != nil {
					t.Fatalf("parse generated link: %v", err)
				}
				if parsed.Port != tt.port || parsed.Username != "local-user" || parsed.Password != "local-password" {
					t.Fatalf("wrong local SOCKS share payload: %+v", parsed)
				}
			} else {
				parsed, err := serverObj.ParseHttpURL(link)
				if err != nil {
					t.Fatalf("parse generated link: %v", err)
				}
				if parsed.Port != tt.port || parsed.Username != "local-user" || parsed.Password != "local-password" {
					t.Fatalf("wrong local HTTP share payload: %+v", parsed)
				}
			}
		})
	}

	ports.LocalAuthentication.Enabled = false
	if _, err := buildLocalInboundShareLink(ports, true, "socks5", "proxy.example.com", ""); err == nil {
		t.Fatal("built-in inbound without authentication unexpectedly produced a network share link")
	}
	link, err := buildLocalInboundShareLink(ports, false, "socks5", "localhost", "")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := serverObj.ParseSocksURL(link)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Username != "" || parsed.Password != "" {
		t.Fatalf("disabled local authentication was included in link: %+v", parsed)
	}

	ports.Socks5 = 0
	if _, err := buildLocalInboundShareLink(ports, true, "socks5", "proxy.example.com", ""); err == nil {
		t.Fatal("disabled local inbound unexpectedly produced a link")
	}
}

func TestPostLocalInboundShareUsesStoredPortAndCredentials(t *testing.T) {
	previous := *configure.GetPortsNotNil()
	previousSetting := *configure.GetSettingNotNil()
	ports := configure.Ports{
		Socks5: 28397,
		LocalAuthentication: configure.LocalAuthentication{
			Enabled: true, Username: "stored-user", Password: "stored-password",
		},
	}
	if err := configure.SetPorts(&ports); err != nil {
		t.Fatal(err)
	}
	setting := previousSetting
	setting.PortSharing = true
	if err := configure.SetSetting(&setting); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := configure.SetPorts(&previous); err != nil {
			t.Errorf("restore ports: %v", err)
		}
		if err := configure.SetSetting(&previousSetting); err != nil {
			t.Errorf("restore setting: %v", err)
		}
	})

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/ports/share", strings.NewReader(
		`{"target":"socks5","address":"proxy.example.com","remarks":"local proxy"}`,
	))
	ctx.Request.Header.Set("Content-Type", "application/json")
	PostLocalInboundShare(ctx)

	var response struct {
		Code string `json:"code"`
		Data struct {
			Link string `json:"link"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, recorder.Body.String())
	}
	if response.Code != "SUCCESS" || !strings.HasPrefix(response.Data.Link, "socks5://") {
		t.Fatalf("unexpected share response: %s", recorder.Body.String())
	}
	parsed, err := serverObj.ParseSocksURL(response.Data.Link)
	if err != nil {
		t.Fatalf("parse generated link: %v", err)
	}
	if parsed.Port != ports.Socks5 || parsed.Username != "stored-user" || parsed.Password != "stored-password" {
		t.Fatalf("handler did not use saved port credentials: %+v", parsed)
	}
}

func TestBuildCustomInboundShareLinkRejectsInvalidShadowsocksSettings(t *testing.T) {
	valid := configure.CustomInbound{
		Tag: "ss-home", Protocol: "shadowsocks", Port: 8388,
		Method: "aes-256-gcm", Password: "test-password", AllowLANConn: true,
	}
	for _, inbound := range []configure.CustomInbound{
		{Tag: valid.Tag, Protocol: valid.Protocol, Port: valid.Port, Method: "unsupported", Password: valid.Password, AllowLANConn: true},
		{Tag: valid.Tag, Protocol: valid.Protocol, Port: valid.Port, Method: "2022-blake3-aes-128-gcm", Password: "not-a-key", AllowLANConn: true},
	} {
		if _, err := buildCustomInboundShareLink(inbound, "proxy.example.com", ""); err == nil {
			t.Errorf("invalid Shadowsocks settings were accepted: %+v", inbound)
		}
	}
}

func TestBuildCustomInboundShareRespectsListenerScope(t *testing.T) {
	inbound := configure.CustomInbound{
		Tag: "local-socks", Protocol: "socks", Port: 28390,
		Username: "user", Password: "secret",
	}
	if _, err := buildCustomInboundShareLink(inbound, "proxy.example.com", ""); err == nil {
		t.Fatal("loopback-only inbound unexpectedly produced a network share link")
	}
	if _, err := buildCustomInboundShareLink(inbound, "localhost", ""); err != nil {
		t.Fatalf("loopback share was rejected: %v", err)
	}
	inbound.AllowLANConn = true
	if _, err := buildCustomInboundShareLink(inbound, "proxy.example.com", ""); err != nil {
		t.Fatalf("LAN share with credentials was rejected: %v", err)
	}
}

func TestNormalizeCustomInboundShareAddress(t *testing.T) {
	tests := []struct {
		input string
		want  string
		valid bool
	}{
		{input: " proxy.example.com ", want: "proxy.example.com", valid: true},
		{input: "proxy.example.com.", want: "proxy.example.com", valid: true},
		{input: "192.168.1.10", want: "192.168.1.10", valid: true},
		{input: "[2001:db8::1]", want: "2001:db8::1", valid: true},
		{input: "https://proxy.example.com", valid: false},
		{input: "proxy.example.com:443", valid: false},
		{input: "bad..example", valid: false},
		{input: "bad_host.example", valid: false},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := normalizeCustomInboundShareAddress(tt.input)
			if tt.valid && err != nil {
				t.Fatalf("normalize valid address: %v", err)
			}
			if !tt.valid && err == nil {
				t.Fatalf("invalid address normalized to %q", got)
			}
			if tt.valid && got != tt.want {
				t.Fatalf("normalized address = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPostCustomInboundShareSupportsShadowsocksAndVMess(t *testing.T) {
	previous := configure.GetCustomInbounds()
	t.Cleanup(func() {
		if err := configure.SetCustomInbounds(previous); err != nil {
			t.Errorf("restore custom inbounds: %v", err)
		}
	})

	tests := []struct {
		name     string
		inbound  configure.CustomInbound
		protocol string
	}{
		{
			name: "Shadowsocks",
			inbound: configure.CustomInbound{
				Tag: "ss-share", Protocol: "shadowsocks", Port: 28388,
				Method: "aes-256-gcm", Password: "test-password",
				AllowLANConn: true,
			},
			protocol: "ss://",
		},
		{
			name: "VMess",
			inbound: configure.CustomInbound{
				Tag: "vmess-share", Protocol: "vmess", Port: 28389,
				ClientID:     "26a59650-f7e4-4466-a63d-64737de720b0",
				AllowLANConn: true,
			},
			protocol: "vmess://",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := configure.SetCustomInbounds([]configure.CustomInbound{tt.inbound}); err != nil {
				t.Fatal(err)
			}
			body, err := json.Marshal(customInboundShareRequest{
				Tag: tt.inbound.Tag, Address: "proxy.example.com", Remarks: tt.name,
			})
			if err != nil {
				t.Fatal(err)
			}
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest(http.MethodPost, "/customInbound/share", strings.NewReader(string(body)))
			ctx.Request.Header.Set("Content-Type", "application/json")
			PostCustomInboundShare(ctx)

			var response struct {
				Code string `json:"code"`
				Data struct {
					Link string `json:"link"`
				} `json:"data"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatalf("decode response: %v; body: %s", err, recorder.Body.String())
			}
			if response.Code != "SUCCESS" || !strings.HasPrefix(response.Data.Link, tt.protocol) {
				t.Fatalf("unexpected share response: %s", recorder.Body.String())
			}
		})
	}
}
