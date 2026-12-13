package v2ray

import (
	"encoding/json"
	"testing"

	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/coreObj"
)

func TestBuiltinInboundsUseSharedAuthentication(t *testing.T) {
	previousPorts := *configure.GetPortsNotNil()
	previousCustom := configure.GetCustomInbounds()
	t.Cleanup(func() {
		if err := configure.SetPorts(&previousPorts); err != nil {
			t.Errorf("restore ports: %v", err)
		}
		if err := configure.SetCustomInbounds(previousCustom); err != nil {
			t.Errorf("restore custom inbounds: %v", err)
		}
	})

	ports := configure.DefaultPorts()
	ports.Socks5 = 28420
	ports.Http = 28421
	ports.Socks5WithPac = 28422
	ports.HttpWithPac = 28423
	ports.LocalAuthentication = configure.LocalAuthentication{
		Enabled: true, Username: "shared-user", Password: "shared-password",
	}
	if err := configure.SetPorts(&ports); err != nil {
		t.Fatal(err)
	}
	if err := configure.SetCustomInbounds(nil); err != nil {
		t.Fatal(err)
	}

	for _, portSharing := range []bool{false, true} {
		t.Run(map[bool]string{false: "loopback", true: "lan"}[portSharing], func(t *testing.T) {
			setting := configure.NewSetting()
			setting.PortSharing = portSharing
			tmpl := baseTemplate(t, setting)
			if err := tmpl.setInbound(setting); err != nil {
				t.Fatal(err)
			}
			if len(tmpl.Inbounds) != 4 {
				t.Fatalf("generated %d built-in inbounds, want 4: %+v", len(tmpl.Inbounds), tmpl.Inbounds)
			}

			wantListen := "127.0.0.1"
			if portSharing {
				wantListen = "0.0.0.0"
			}
			wantPorts := map[string]int{"socks": 28420, "http": 28421, "rule-socks": 28422, "rule-http": 28423}
			for i := range tmpl.Inbounds {
				inbound := &tmpl.Inbounds[i]
				if wantPorts[inbound.Tag] != inbound.Port || inbound.Listen != wantListen {
					t.Errorf("inbound %q has port/listener %d/%q", inbound.Tag, inbound.Port, inbound.Listen)
				}
				if inbound.Settings == nil || inbound.Settings.Auth != "password" || len(inbound.Settings.Accounts) != 1 || inbound.Settings.Accounts[0] != (coreObj.Account{User: "shared-user", Pass: "shared-password"}) {
					t.Errorf("inbound %q authentication = %+v", inbound.Tag, inbound.Settings)
				}
				if inbound.Protocol == "socks" && (inbound.Settings == nil || !inbound.Settings.UDP) {
					t.Errorf("SOCKS inbound %q lost UDP support", inbound.Tag)
				}
			}
		})
	}
}

func TestBuiltinInboundsKeepLegacyAuthenticationDefaults(t *testing.T) {
	inbounds := builtinProxyInbounds(configure.DefaultPorts(), "127.0.0.1")
	for i := range inbounds {
		inbound := &inbounds[i]
		if inbound.Protocol == "socks" {
			if inbound.Settings == nil || inbound.Settings.Auth != "noauth" || !inbound.Settings.UDP || len(inbound.Settings.Accounts) != 0 {
				t.Errorf("SOCKS inbound %q defaults = %+v", inbound.Tag, inbound.Settings)
			}
		}
		if inbound.Protocol == "http" && inbound.Settings != nil {
			t.Errorf("HTTP inbound %q unexpectedly has settings: %+v", inbound.Tag, inbound.Settings)
		}
		if len(inbound.Sniffing.DestOverride) != 2 || inbound.Sniffing.DestOverride[0] != "http" || inbound.Sniffing.DestOverride[1] != "tls" {
			t.Errorf("inbound %q sniffing = %+v", inbound.Tag, inbound.Sniffing)
		}
	}
}

func TestBuiltinInboundsStayOnLoopbackWhenLANIsEnabledWithoutAuthentication(t *testing.T) {
	previousPorts := *configure.GetPortsNotNil()
	previousCustom := configure.GetCustomInbounds()
	t.Cleanup(func() {
		if err := configure.SetPorts(&previousPorts); err != nil {
			t.Errorf("restore ports: %v", err)
		}
		if err := configure.SetCustomInbounds(previousCustom); err != nil {
			t.Errorf("restore custom inbounds: %v", err)
		}
	})

	ports := configure.DefaultPorts()
	ports.LocalAuthentication = configure.LocalAuthentication{}
	if err := configure.SetPorts(&ports); err != nil {
		t.Fatal(err)
	}
	if err := configure.SetCustomInbounds(nil); err != nil {
		t.Fatal(err)
	}
	setting := configure.NewSetting()
	setting.PortSharing = true
	tmpl := baseTemplate(t, setting)
	if err := tmpl.setInbound(setting); err != nil {
		t.Fatal(err)
	}
	for _, inbound := range tmpl.Inbounds {
		if inbound.Listen != "127.0.0.1" {
			t.Errorf("built-in inbound %q listens on %q without authentication", inbound.Tag, inbound.Listen)
		}
	}
}

func TestBuiltinLocalHostAccessToggleCoversEnabledTags(t *testing.T) {
	previousPorts := *configure.GetPortsNotNil()
	previousCustom := configure.GetCustomInbounds()
	t.Cleanup(func() {
		if err := configure.SetPorts(&previousPorts); err != nil {
			t.Errorf("restore ports: %v", err)
		}
		if err := configure.SetCustomInbounds(previousCustom); err != nil {
			t.Errorf("restore custom inbounds: %v", err)
		}
	})

	ports := configure.DefaultPorts()
	ports.Socks5, ports.Http, ports.Socks5WithPac, ports.HttpWithPac = 28430, 28431, 28432, 28433
	ports.AllowLocalHostAccess = false
	if err := configure.SetPorts(&ports); err != nil {
		t.Fatal(err)
	}
	if err := configure.SetCustomInbounds(nil); err != nil {
		t.Fatal(err)
	}
	setting := configure.NewSetting()
	tmpl := baseTemplate(t, setting)
	if err := tmpl.setInbound(setting); err != nil {
		t.Fatal(err)
	}
	if err := tmpl.setLocalHostAccessRules(); err != nil {
		t.Fatal(err)
	}
	if len(tmpl.Routing.Rules) == 0 {
		t.Fatal("no local-host block rule was generated")
	}
	wantTags := []string{"socks", "http", "rule-socks", "rule-http"}
	gotTags := tmpl.Routing.Rules[0].InboundTag
	if len(gotTags) != len(wantTags) {
		t.Fatalf("blocked tags = %v, want %v", gotTags, wantTags)
	}
	for i, want := range wantTags {
		if gotTags[i] != want {
			t.Fatalf("blocked tags = %v, want %v", gotTags, wantTags)
		}
	}
}

func TestCustomShadowsocksInboundUsesItsOwnLANAndUDPSettings(t *testing.T) {
	previous := configure.GetCustomInbounds()
	t.Cleanup(func() {
		if err := configure.SetCustomInbounds(previous); err != nil {
			t.Errorf("restore custom inbounds: %v", err)
		}
	})

	tests := []struct {
		name        string
		portSharing bool
		allowLAN    bool
		udp         bool
		wantListen  string
		wantNetwork string
	}{
		{name: "loopback remains private when global port sharing is enabled", portSharing: true, allowLAN: false, udp: true, wantListen: "127.0.0.1", wantNetwork: "tcp,udp"},
		{name: "explicit LAN binding works when global port sharing is disabled", allowLAN: true, wantListen: "0.0.0.0", wantNetwork: "tcp"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := configure.SetCustomInbounds([]configure.CustomInbound{{
				Tag: "test-ss", Protocol: "shadowsocks", Port: 28389,
				Method: "aes-256-gcm", Password: "a sufficiently long password",
				UDP: tt.udp, AllowLANConn: tt.allowLAN,
				Outbound: "proxy", OutboundType: "direct",
			}}); err != nil {
				t.Fatal(err)
			}
			setting := configure.NewSetting()
			setting.PortSharing = tt.portSharing
			tmpl := baseTemplate(t, setting)
			if err := tmpl.setInbound(setting); err != nil {
				t.Fatal(err)
			}

			var ss *coreObj.Inbound
			for i := range tmpl.Inbounds {
				if tmpl.Inbounds[i].Tag == "test-ss" {
					ss = &tmpl.Inbounds[i]
					break
				}
			}
			if ss == nil {
				t.Fatal("custom Shadowsocks inbound was not generated")
			}
			if ss.Listen != tt.wantListen {
				t.Fatalf("listen = %q, want %q", ss.Listen, tt.wantListen)
			}
			if ss.Settings == nil || ss.Settings.Method != "aes-256-gcm" || ss.Settings.Password != "a sufficiently long password" || ss.Settings.Network != tt.wantNetwork {
				t.Fatalf("Shadowsocks settings = %+v", ss.Settings)
			}
			encodedSettings, err := json.Marshal(ss.Settings)
			if err != nil {
				t.Fatal(err)
			}
			var serialized map[string]any
			if err := json.Unmarshal(encodedSettings, &serialized); err != nil {
				t.Fatal(err)
			}
			if serialized["method"] != "aes-256-gcm" || serialized["password"] != "a sufficiently long password" || serialized["network"] != tt.wantNetwork {
				t.Fatalf("serialized Shadowsocks settings = %s", encodedSettings)
			}
			if len(tmpl.Routing.Rules) == 0 || tmpl.Routing.Rules[len(tmpl.Routing.Rules)-1].InboundTag[0] != "test-ss" {
				t.Fatalf("custom route was not bound to the Shadowsocks tag: %+v", tmpl.Routing.Rules)
			}
		})
	}
}
