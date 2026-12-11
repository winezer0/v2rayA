package v2ray

import (
	"testing"

	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/coreObj"
)

func TestCustomVMessInboundsHaveStableIDsIndependentLANAndRouting(t *testing.T) {
	previous := configure.GetCustomInbounds()
	t.Cleanup(func() {
		if err := configure.SetCustomInbounds(previous); err != nil {
			t.Errorf("restore custom inbounds: %v", err)
		}
	})

	items := []configure.CustomInbound{
		{
			Tag: "vmess-private", Protocol: "vmess", Port: 28390,
			ClientID: "26a59650-f7e4-4466-a63d-64737de720b0",
			Outbound: "proxy", OutboundType: "direct",
		},
		{
			Tag: "vmess-lan", Protocol: "vmess", Port: 28391,
			ClientID: "3f1410d8-0aef-4dd1-81c8-5bedef3b1528", AllowLANConn: true,
			Outbound: "direct", OutboundType: "direct",
		},
	}
	if err := configure.SetCustomInbounds(items); err != nil {
		t.Fatal(err)
	}
	setting := configure.NewSetting()
	setting.PortSharing = true
	tmpl := baseTemplate(t, setting)
	if err := tmpl.setInbound(setting); err != nil {
		t.Fatal(err)
	}

	for _, item := range items {
		var actual *coreObj.Inbound
		for i := range tmpl.Inbounds {
			if tmpl.Inbounds[i].Tag == item.Tag {
				actual = &tmpl.Inbounds[i]
				break
			}
		}
		if actual == nil {
			t.Fatalf("custom VMess inbound %q was not generated", item.Tag)
		}
		wantListen := "127.0.0.1"
		if item.AllowLANConn {
			wantListen = "0.0.0.0"
		}
		if actual.Listen != wantListen {
			t.Errorf("%s listen = %q, want %q", item.Tag, actual.Listen, wantListen)
		}
		if actual.Protocol != "vmess" || actual.Port != item.Port || actual.Settings == nil {
			t.Fatalf("unexpected inbound generated for %s: %+v", item.Tag, actual)
		}
		clients, ok := actual.Settings.Clients.([]coreObj.VlessClient)
		if !ok || len(clients) != 1 || clients[0].Id != item.ClientID {
			t.Fatalf("%s client settings = %#v", item.Tag, actual.Settings.Clients)
		}
		foundRoute := false
		for _, rule := range tmpl.Routing.Rules {
			if len(rule.InboundTag) == 1 && rule.InboundTag[0] == item.Tag && rule.OutboundTag == item.Outbound {
				foundRoute = true
				break
			}
		}
		if !foundRoute {
			t.Errorf("missing outbound route for %s", item.Tag)
		}
	}
}
