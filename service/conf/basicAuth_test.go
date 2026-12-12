package conf

import (
	"os"
	"testing"

	"github.com/stevenroose/gonfig"
)

func TestBasicAuthConfigParsing(t *testing.T) {
	t.Run("default is off", func(t *testing.T) {
		params := Params{}
		if err := gonfig.Load(&params, gonfig.Conf{
			FileDisable: true,
			FlagDisable: true,
			EnvDisable:  true,
			EnvPrefix:   "V2RAYA_",
		}); err != nil {
			t.Fatal(err)
		}
		if params.BasicAuthEnable {
			t.Fatal("HTTP Basic authentication is enabled by default")
		}
	})

	t.Run("environment variable enables it explicitly", func(t *testing.T) {
		t.Setenv("V2RAYA_BASIC_AUTH_ENABLE", "true")
		t.Setenv("V2RAYA_BASIC_AUTH_USERNAME", "env-user")
		t.Setenv("V2RAYA_BASIC_AUTH_PASSWORD", "env-secret")
		params := Params{}
		if err := gonfig.Load(&params, gonfig.Conf{
			FileDisable: true,
			FlagDisable: true,
			EnvPrefix:   "V2RAYA_",
		}); err != nil {
			t.Fatal(err)
		}
		if !params.BasicAuthEnable {
			t.Fatal("HTTP Basic authentication was not enabled")
		}
		if params.BasicAuthUsername != "env-user" || params.BasicAuthPassword != "env-secret" {
			t.Fatalf("environment credentials = %q / %q", params.BasicAuthUsername, params.BasicAuthPassword)
		}
	})

	t.Run("false keeps it disabled", func(t *testing.T) {
		t.Setenv("V2RAYA_BASIC_AUTH_ENABLE", "false")
		params := Params{}
		if err := gonfig.Load(&params, gonfig.Conf{
			FileDisable: true,
			FlagDisable: true,
			EnvPrefix:   "V2RAYA_",
		}); err != nil {
			t.Fatal(err)
		}
		if params.BasicAuthEnable {
			t.Fatal("explicit false enabled HTTP Basic authentication")
		}
	})

	t.Run("command-line flag enables it explicitly", func(t *testing.T) {
		originalArgs := os.Args
		os.Args = []string{
			"v2raya",
			"--basic-auth-enable=true",
			"--basic-auth-username=cli-user",
			"--basic-auth-password=cli-secret",
		}
		t.Cleanup(func() { os.Args = originalArgs })
		params := Params{}
		if err := gonfig.Load(&params, gonfig.Conf{
			FileDisable: true,
			EnvDisable:  true,
			EnvPrefix:   "V2RAYA_",
		}); err != nil {
			t.Fatal(err)
		}
		if !params.BasicAuthEnable {
			t.Fatal("HTTP Basic authentication was not enabled")
		}
		if params.BasicAuthUsername != "cli-user" || params.BasicAuthPassword != "cli-secret" {
			t.Fatalf("command-line credentials = %q / %q", params.BasicAuthUsername, params.BasicAuthPassword)
		}
	})

	t.Run("invalid environment value is rejected by gonfig", func(t *testing.T) {
		t.Setenv("V2RAYA_BASIC_AUTH_ENABLE", "sometimes")
		params := Params{}
		if err := gonfig.Load(&params, gonfig.Conf{
			FileDisable: true,
			FlagDisable: true,
			EnvPrefix:   "V2RAYA_",
		}); err == nil {
			t.Fatal("invalid boolean was accepted")
		}
	})
}

func TestValidateBasicAuthConfig(t *testing.T) {
	tests := []struct {
		name    string
		params  Params
		wantErr bool
	}{
		{name: "disabled by default"},
		{name: "disabled credentials do not enable it", params: Params{BasicAuthUsername: "user", BasicAuthPassword: "secret"}},
		{name: "valid credentials", params: Params{BasicAuthEnable: true, BasicAuthUsername: "user", BasicAuthPassword: "secret"}},
		{name: "missing username", params: Params{BasicAuthEnable: true, BasicAuthPassword: "secret"}, wantErr: true},
		{name: "blank username", params: Params{BasicAuthEnable: true, BasicAuthUsername: "  ", BasicAuthPassword: "secret"}, wantErr: true},
		{name: "colon in username", params: Params{BasicAuthEnable: true, BasicAuthUsername: "user:name", BasicAuthPassword: "secret"}, wantErr: true},
		{name: "missing password", params: Params{BasicAuthEnable: true, BasicAuthUsername: "user"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateBasicAuthConfig(&tt.params)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
