package configure

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
)

func TestPortsUnmarshalKeepsLegacyLocalHostAccess(t *testing.T) {
	var legacy Ports
	if err := json.Unmarshal([]byte(`{"socks5":20170,"http":20171}`), &legacy); err != nil {
		t.Fatal(err)
	}
	if !legacy.AllowLocalHostAccess {
		t.Fatal("legacy port settings should retain local-host access")
	}

	var explicitlyDisabled Ports
	if err := json.Unmarshal([]byte(`{"allowLocalHostAccess":false}`), &explicitlyDisabled); err != nil {
		t.Fatal(err)
	}
	if explicitlyDisabled.AllowLocalHostAccess {
		t.Fatal("explicitly disabled local-host access was enabled")
	}
}

func TestBuiltinProxyURLsCarryEscapedCredentials(t *testing.T) {
	ports := Ports{
		Socks5:      20170,
		HttpWithPac: 20172,
		LocalAuthentication: LocalAuthentication{
			Enabled:  true,
			Username: "user@example",
			Password: "p:a ss?",
		},
	}
	for name, raw := range map[string]string{
		"socks5": ports.Socks5ProxyURL(),
		"http":   ports.HttpWithPacProxyURL(),
	} {
		t.Run(name, func(t *testing.T) {
			u, err := url.Parse(raw)
			if err != nil {
				t.Fatal(err)
			}
			if u.User == nil || u.User.Username() != "user@example" {
				t.Fatalf("proxy URL user = %v", u.User)
			}
			password, ok := u.User.Password()
			if !ok || password != "p:a ss?" {
				t.Fatalf("proxy URL password = %q, present=%v", password, ok)
			}
			if u.Hostname() != "127.0.0.1" {
				t.Fatalf("proxy URL host = %q", u.Host)
			}
		})
	}
}

func TestValidateLocalAuthentication(t *testing.T) {
	for _, tt := range []struct {
		name     string
		username string
		password string
		wantErr  bool
	}{
		{name: "valid", username: "client", password: "secret"},
		{name: "empty username", username: " ", password: "secret", wantErr: true},
		{name: "colon in username", username: "client:name", password: "secret", wantErr: true},
		{name: "empty password", username: "client", password: " ", wantErr: true},
		{name: "oversized password", username: "client", password: strings.Repeat("a", 256), wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateLocalAuthentication(tt.username, tt.password)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateLocalAuthentication() error = %v, want error %v", err, tt.wantErr)
			}
		})
	}
}
