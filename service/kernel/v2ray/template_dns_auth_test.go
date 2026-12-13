package v2ray

import (
	"encoding/json"
	"net/url"
	"testing"

	"github.com/v2rayA/v2rayA/db/configure"
)

func TestDnsProxyMapIncludesBuiltinSocksCredentials(t *testing.T) {
	previousPorts := *configure.GetPortsNotNil()
	previousRules := configure.GetDnsRulesNotNil()
	t.Cleanup(func() {
		if err := configure.SetPorts(&previousPorts); err != nil {
			t.Errorf("restore ports: %v", err)
		}
		if err := configure.SetDnsRules(previousRules); err != nil {
			t.Errorf("restore DNS rules: %v", err)
		}
	})

	ports := configure.DefaultPorts()
	ports.Socks5 = 28440
	ports.LocalAuthentication = configure.LocalAuthentication{
		Enabled: true, Username: "dns-user", Password: "dns-pass",
	}
	if err := configure.SetPorts(&ports); err != nil {
		t.Fatal(err)
	}
	if err := configure.SetDnsRules([]configure.DnsRule{{Server: "1.1.1.1", Outbound: "proxy"}}); err != nil {
		t.Fatal(err)
	}

	tmpl := baseTemplate(t, configure.NewSetting())
	if err := tmpl.generateDnsModuleConfig(nil); err != nil {
		t.Fatal(err)
	}
	var generated struct {
		ProxyMap map[string]string `json:"proxy_map"`
	}
	if err := json.Unmarshal(tmpl.DnsModuleConfig, &generated); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(generated.ProxyMap["proxy"])
	if err != nil {
		t.Fatal(err)
	}
	if u.Scheme != "socks5" || u.Host != "127.0.0.1:28440" || u.User == nil || u.User.Username() != "dns-user" {
		t.Fatalf("proxy map entry = %q", generated.ProxyMap["proxy"])
	}
	if password, ok := u.User.Password(); !ok || password != "dns-pass" {
		t.Fatalf("proxy map password = %q, present=%v", password, ok)
	}
}
