package conf

import (
	"testing"

	"github.com/stevenroose/gonfig"
)

func TestLocalAuthBypassConfigParsing(t *testing.T) {
	type localAuthParams struct {
		LocalAuthBypass bool `id:"local-auth-bypass" default:"false"`
	}
	load := func(envEnabled bool) (localAuthParams, error) {
		params := localAuthParams{}
		err := gonfig.Load(&params, gonfig.Conf{
			FileDisable: true,
			FlagDisable: true,
			EnvDisable:  !envEnabled,
			EnvPrefix:   "V2RAYA_",
		})
		return params, err
	}

	t.Run("default off", func(t *testing.T) {
		t.Setenv("V2RAYA_LOCAL_AUTH_BYPASS", "")
		params, err := load(false)
		if err != nil || params.LocalAuthBypass {
			t.Fatalf("default config = %#v, error = %v", params, err)
		}
	})
	t.Run("true and false are parsed", func(t *testing.T) {
		for _, value := range []struct {
			raw  string
			want bool
		}{{"true", true}, {"false", false}} {
			t.Setenv("V2RAYA_LOCAL_AUTH_BYPASS", value.raw)
			params, err := load(true)
			if err != nil || params.LocalAuthBypass != value.want {
				t.Fatalf("value %q parsed as %#v, error = %v", value.raw, params, err)
			}
		}
	})
	t.Run("invalid value returns a config error", func(t *testing.T) {
		t.Setenv("V2RAYA_LOCAL_AUTH_BYPASS", "sometimes")
		if _, err := load(true); err == nil {
			t.Fatal("invalid boolean was accepted")
		}
	})
}

func TestNormalizeLocalAuthConfigBindsToIPv4Loopback(t *testing.T) {
	tests := []struct {
		name    string
		address string
		want    string
	}{
		{"already loopback", "127.0.0.1:2017", "127.0.0.1:2017"},
		{"wildcard", "0.0.0.0:2017", "127.0.0.1:2017"},
		{"IPv6 loopback", "[::1]:2017", "127.0.0.1:2017"},
		{"hostname", "localhost:2017", "127.0.0.1:2017"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := Params{Address: tt.address, LocalAuthBypass: true}
			changed, err := normalizeLocalAuthConfig(&params)
			if err != nil {
				t.Fatal(err)
			}
			if params.Address != tt.want {
				t.Fatalf("address = %q, want %q", params.Address, tt.want)
			}
			if changed != (tt.address != tt.want) {
				t.Fatalf("changed = %v, want %v", changed, tt.address != tt.want)
			}
		})
	}
}

func TestNormalizeLocalAuthConfigRejectsUnixSocket(t *testing.T) {
	params := Params{Address: "0.0.0.0:2017", Socket: "/tmp/v2raya.sock", LocalAuthBypass: true}
	if _, err := normalizeLocalAuthConfig(&params); err == nil {
		t.Fatal("local auth with a Unix socket was accepted")
	}
}
