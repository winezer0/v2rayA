package conf

import (
	"os"
	"testing"

	"github.com/stevenroose/gonfig"
)

func TestParametersFollowTheStructTags(t *testing.T) {
	params := Parameters()
	byFlag := map[string]Param{}
	for _, p := range params {
		byFlag[p.Flag] = p
	}
	address, ok := byFlag["--address"]
	if !ok {
		t.Fatal("--address missing")
	}
	if address.Short != "a" || address.Env != "V2RAYA_ADDRESS" || address.Default != "0.0.0.0:2017" {
		t.Errorf("--address = %+v", address)
	}
	if p, ok := byFlag["--local-auth-bypass"]; !ok || p.Env != "V2RAYA_LOCAL_AUTH_BYPASS" || p.Default != "false" {
		t.Errorf("--local-auth-bypass = %+v, present %v", p, ok)
	}
	if p, ok := byFlag["--core-startup-timeout"]; !ok || p.Env != "V2RAYA_CORE_STARTUP_TIMEOUT" {
		t.Errorf("--core-startup-timeout = %+v, present %v", p, ok)
	}
	if p, ok := byFlag["--https"]; !ok || p.Env != "V2RAYA_HTTPS" || p.Default != "false" {
		t.Errorf("--https = %+v, present %v", p, ok)
	}
	if p, ok := byFlag["--tls-cert-file"]; !ok || p.Env != "V2RAYA_TLS_CERT_FILE" {
		t.Errorf("--tls-cert-file = %+v, present %v", p, ok)
	}
	// hidden switches without a description are not documented
	if _, ok := byFlag["--reset-password"]; ok {
		t.Error("--reset-password has no desc and must not be listed")
	}
	for _, p := range params {
		if p.Desc == "" {
			t.Errorf("%s has no description", p.Flag)
		}
	}
}

func TestValidateTLSConfig(t *testing.T) {
	tests := []struct {
		name    string
		params  Params
		wantErr bool
	}{
		{name: "HTTP remains the default"},
		{name: "HTTPS with generated certificate", params: Params{HTTPS: true}},
		{name: "custom self-signed certificate pair", params: Params{HTTPS: true, TLSCertFile: "server.crt", TLSKeyFile: "server.key"}},
		{name: "certificate without key", params: Params{HTTPS: true, TLSCertFile: "server.crt"}, wantErr: true},
		{name: "key without certificate", params: Params{HTTPS: true, TLSKeyFile: "server.key"}, wantErr: true},
		{name: "certificate paths require HTTPS", params: Params{TLSCertFile: "server.crt", TLSKeyFile: "server.key"}, wantErr: true},
		{name: "HTTPS cannot use Unix socket", params: Params{HTTPS: true, Socket: "v2raya.sock"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTLSConfig(&tt.params)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestHTTPSParametersLoadFromFlagsAndEnvironment(t *testing.T) {
	t.Run("command line", func(t *testing.T) {
		originalArgs := os.Args
		os.Args = []string{"v2raya", "--https", "--tls-cert-file=cert.pem", "--tls-key-file=key.pem"}
		t.Cleanup(func() { os.Args = originalArgs })

		params := Params{}
		if err := gonfig.Load(&params, gonfig.Conf{FileDisable: true, EnvDisable: true, EnvPrefix: "V2RAYA_"}); err != nil {
			t.Fatal(err)
		}
		if !params.HTTPS || params.TLSCertFile != "cert.pem" || params.TLSKeyFile != "key.pem" {
			t.Fatalf("HTTPS options = enabled %v, cert %q, key %q", params.HTTPS, params.TLSCertFile, params.TLSKeyFile)
		}
	})

	t.Run("environment", func(t *testing.T) {
		originalArgs := os.Args
		os.Args = []string{"v2raya"}
		t.Cleanup(func() { os.Args = originalArgs })
		t.Setenv("V2RAYA_HTTPS", "true")
		t.Setenv("V2RAYA_TLS_CERT_FILE", "cert.pem")
		t.Setenv("V2RAYA_TLS_KEY_FILE", "key.pem")

		params := Params{}
		if err := gonfig.Load(&params, gonfig.Conf{FileDisable: true, FlagDisable: true, EnvPrefix: "V2RAYA_"}); err != nil {
			t.Fatal(err)
		}
		if !params.HTTPS || params.TLSCertFile != "cert.pem" || params.TLSKeyFile != "key.pem" {
			t.Fatalf("HTTPS options = enabled %v, cert %q, key %q", params.HTTPS, params.TLSCertFile, params.TLSKeyFile)
		}
	})
}
