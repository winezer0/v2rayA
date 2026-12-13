package v2ray

import (
	"encoding/json"
	"testing"

	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/coreObj"
)

func TestCustomInboundLANBindingIsPerInboundAndIndependentOfPortSharing(t *testing.T) {
	for _, portSharing := range []bool{false, true} {
		t.Run(map[bool]string{false: "port-sharing-off", true: "port-sharing-on"}[portSharing], func(t *testing.T) {
			previous := configure.GetCustomInbounds()
			t.Cleanup(func() {
				if err := configure.SetCustomInbounds(previous); err != nil {
					t.Errorf("restore custom inbounds: %v", err)
				}
			})
			items := []configure.CustomInbound{
				{Tag: "socks", Protocol: "socks", Port: 28401, Username: "socks-user", Password: "socks-pass", Outbound: "direct", OutboundType: "direct"},
				{Tag: "http", Protocol: "http", Port: 28402, AllowLANConn: true, Username: "http-user", Password: "http-pass", Outbound: "direct", OutboundType: "direct"},
				{Tag: "ss", Protocol: "shadowsocks", Port: 28403, Method: "aes-256-gcm", Password: "test-password", Outbound: "direct", OutboundType: "direct"},
				{Tag: "vmess", Protocol: "vmess", Port: 28404, ClientID: "26a59650-f7e4-4466-a63d-64737de720b0", AllowLANConn: true, Outbound: "direct", OutboundType: "direct"},
			}
			if !portSharing {
				items[0].AllowLANConn = true
				items[1].AllowLANConn = false
				items[2].AllowLANConn = true
				items[3].AllowLANConn = false
			}
			if err := configure.SetCustomInbounds(items); err != nil {
				t.Fatal(err)
			}
			setting := configure.NewSetting()
			setting.PortSharing = portSharing
			tmpl := baseTemplate(t, setting)
			if err := tmpl.setInbound(setting); err != nil {
				t.Fatal(err)
			}

			for _, item := range items {
				wantListen := "127.0.0.1"
				if item.AllowLANConn {
					wantListen = "0.0.0.0"
				}
				inbound := findCustomInbound(t, tmpl, item.Tag)
				if inbound.Listen != wantListen {
					t.Errorf("%s listen = %q, want %q (global port sharing %v)", item.Tag, inbound.Listen, wantListen, portSharing)
				}
			}
		})
	}
}

func TestCustomSocksAndHTTPRequireCompleteCredentialsForLAN(t *testing.T) {
	previous := configure.GetCustomInbounds()
	t.Cleanup(func() {
		if err := configure.SetCustomInbounds(previous); err != nil {
			t.Errorf("restore custom inbounds: %v", err)
		}
	})
	tests := []struct {
		name     string
		protocol string
		username string
		password string
		wantAuth bool
	}{
		{name: "socks-no-credentials", protocol: "socks"},
		{name: "socks-username-only", protocol: "socks", username: "partial-user"},
		{name: "socks-password-only", protocol: "socks", password: "partial-password"},
		{name: "socks-complete-credentials", protocol: "socks", username: "socks-user", password: "socks-password", wantAuth: true},
		{name: "http-no-credentials", protocol: "http"},
		{name: "http-username-only", protocol: "http", username: "partial-user"},
		{name: "http-password-only", protocol: "http", password: "partial-password"},
		{name: "http-complete-credentials", protocol: "http", username: "http-user", password: "http-password", wantAuth: true},
	}
	items := make([]configure.CustomInbound, 0, len(tests))
	for i, tt := range tests {
		items = append(items, configure.CustomInbound{
			Tag: tt.name, Protocol: tt.protocol, Port: 28405 + i,
			Username: tt.username, Password: tt.password, AllowLANConn: true,
		})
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
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inbound := findCustomInbound(t, tmpl, tt.name)
			wantListen := "127.0.0.1"
			if tt.wantAuth {
				wantListen = "0.0.0.0"
			}
			if inbound.Listen != wantListen {
				t.Errorf("listen = %q, want %q", inbound.Listen, wantListen)
			}
			if tt.wantAuth {
				if inbound.Settings == nil || inbound.Settings.Auth != "password" || len(inbound.Settings.Accounts) != 1 || inbound.Settings.Accounts[0] != (coreObj.Account{User: tt.username, Pass: tt.password}) {
					t.Errorf("authentication = %+v, want complete credentials", inbound.Settings)
				}
			} else if inbound.Settings != nil && (inbound.Settings.Auth == "password" || len(inbound.Settings.Accounts) != 0) {
				t.Errorf("incomplete credentials were retained: %+v", inbound.Settings)
			}
		})
	}
}

func TestCustomInboundLocalHostAccessRulesRemainInboundScoped(t *testing.T) {
	previous := configure.GetCustomInbounds()
	t.Cleanup(func() {
		if err := configure.SetCustomInbounds(previous); err != nil {
			t.Errorf("restore custom inbounds: %v", err)
		}
	})
	items := []configure.CustomInbound{
		{Tag: "host-blocked", Protocol: "socks", Port: 28411, Outbound: "proxy", OutboundType: "direct"},
		{Tag: "host-allowed", Protocol: "http", Port: 28412, AllowLocalHostAccess: true, Outbound: "proxy", OutboundType: "direct"},
	}
	if err := configure.SetCustomInbounds(items); err != nil {
		t.Fatal(err)
	}
	setting := configure.NewSetting()
	tmpl := baseTemplate(t, setting)
	if err := tmpl.setInbound(setting); err != nil {
		t.Fatal(err)
	}
	whitelistRule := coreObj.RoutingRule{
		Type:        "field",
		OutboundTag: "direct",
		IP:          []string{"192.0.2.1/32"},
	}
	tmpl.Routing.Rules = append([]coreObj.RoutingRule{whitelistRule}, tmpl.Routing.Rules...)
	if err := tmpl.setLocalHostAccessRules(); err != nil {
		t.Fatal(err)
	}
	wantIPs, err := localHostDestinationIPs()
	if err != nil {
		t.Fatal(err)
	}
	blockedRule := findInboundRoute(t, tmpl.Routing.Rules, "host-blocked", "block")
	if blockedRule == nil {
		t.Fatal("inbound without local-host access has no block rule")
	}
	if len(blockedRule.IP) != len(wantIPs) {
		t.Fatalf("local-host targets = %v, want %v", blockedRule.IP, wantIPs)
	}
	for i := range wantIPs {
		if blockedRule.IP[i] != wantIPs[i] {
			t.Fatalf("local-host targets = %v, want %v", blockedRule.IP, wantIPs)
		}
	}
	if findInboundRoute(t, tmpl.Routing.Rules, "host-allowed", "block") != nil {
		t.Fatal("inbound with local-host access still has a block rule")
	}
	blockIndex := inboundRouteIndex(tmpl.Routing.Rules, "host-blocked", "block")
	boundIndex := inboundRouteIndex(tmpl.Routing.Rules, "host-blocked", "proxy")
	whitelistIndex := -1
	for i, rule := range tmpl.Routing.Rules {
		if rule.OutboundTag == "direct" && containsString(t, rule.IP, "192.0.2.1/32") {
			whitelistIndex = i
			break
		}
	}
	if blockIndex != 0 || blockIndex >= whitelistIndex || blockIndex >= boundIndex {
		t.Fatalf("local-host block rule must precede whitelist and bound routes: block=%d whitelist=%d bound=%d", blockIndex, whitelistIndex, boundIndex)
	}
}

func TestDirectOutboundAllowsPrivateDestinations(t *testing.T) {
	tmpl := &Template{}
	if _, _, err := tmpl.resolveOutbounds(NewServerData(nil)); err != nil {
		t.Fatal(err)
	}
	var direct *coreObj.OutboundObject
	for i := range tmpl.Outbounds {
		if tmpl.Outbounds[i].Tag == "direct" {
			direct = &tmpl.Outbounds[i]
			break
		}
	}
	if direct == nil {
		t.Fatal("direct outbound was not generated")
	}
	if len(direct.Settings.FinalRules) != 1 || direct.Settings.FinalRules[0].Action != "allow" {
		t.Fatalf("direct final rules = %+v", direct.Settings.FinalRules)
	}
	ips := direct.Settings.FinalRules[0].IP
	for _, want := range []string{"geoip:private", "127.0.0.0/8", "::1/128"} {
		if !containsString(t, ips, want) {
			t.Errorf("direct private allow rule lacks %q: %v", want, ips)
		}
	}
	encoded, err := json.Marshal(direct)
	if err != nil {
		t.Fatal(err)
	}
	var serialized struct {
		Settings struct {
			FinalRules []coreObj.FreedomFinalRule `json:"finalRules"`
		} `json:"settings"`
	}
	if err := json.Unmarshal(encoded, &serialized); err != nil {
		t.Fatal(err)
	}
	if len(serialized.Settings.FinalRules) != 1 || serialized.Settings.FinalRules[0].Action != "allow" {
		t.Fatalf("serialized direct settings = %s", encoded)
	}
}

func findCustomInbound(t *testing.T, tmpl *Template, tag string) *coreObj.Inbound {
	t.Helper()
	for i := range tmpl.Inbounds {
		if tmpl.Inbounds[i].Tag == tag {
			return &tmpl.Inbounds[i]
		}
	}
	t.Fatalf("custom inbound %q was not generated", tag)
	return nil
}

func findInboundRoute(t *testing.T, rules []coreObj.RoutingRule, inbound, outbound string) *coreObj.RoutingRule {
	t.Helper()
	for i := range rules {
		if ruleHasInbound(rules[i], inbound) && rules[i].OutboundTag == outbound {
			return &rules[i]
		}
	}
	return nil
}

func inboundRouteIndex(rules []coreObj.RoutingRule, inbound, outbound string) int {
	for i := range rules {
		if ruleHasInbound(rules[i], inbound) && rules[i].OutboundTag == outbound {
			return i
		}
	}
	return -1
}

func ruleHasInbound(rule coreObj.RoutingRule, inbound string) bool {
	for _, tag := range rule.InboundTag {
		if tag == inbound {
			return true
		}
	}
	return false
}

func containsString(t *testing.T, values []string, want string) bool {
	t.Helper()
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
