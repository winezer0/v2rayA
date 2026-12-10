package v2ray

import (
	"encoding/json"
	"testing"

	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/coreObj"
)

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
