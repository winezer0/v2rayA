package service

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/v2rayA/v2rayA/db/configure"
)

func TestUpdatePortsPreservesOptionsForOlderClientsAndMasksPassword(t *testing.T) {
	previous := *configure.GetPortsNotNil()
	initial := configure.Ports{
		LocalAuthentication: configure.LocalAuthentication{
			Enabled:  true,
			Username: "local-client",
			Password: "secret-that-must-not-be-returned",
		},
		AllowLocalHostAccess: false,
	}
	if err := configure.SetPorts(&initial); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := configure.SetPorts(&previous); err != nil {
			t.Errorf("restore port settings: %v", err)
		}
	})

	// This request has the port fields sent by an older UI but no new options.
	if err := UpdatePorts(PortsUpdate{}); err != nil {
		t.Fatal(err)
	}
	got := GetPorts()
	if got.LocalAuthentication != initial.LocalAuthentication || got.AllowLocalHostAccess != initial.AllowLocalHostAccess {
		t.Fatalf("omitted local options changed: %+v", got)
	}

	encoded, err := json.Marshal(GetPortsView())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), initial.LocalAuthentication.Password) {
		t.Fatalf("ports view exposed the stored password: %s", encoded)
	}
	if !strings.Contains(string(encoded), `"passwordConfigured":true`) {
		t.Fatalf("ports view did not report the saved password: %s", encoded)
	}
}

func TestGetPortsViewReportsAuthenticatedLANListenerScope(t *testing.T) {
	previousPorts := *configure.GetPortsNotNil()
	previous := *configure.GetSettingNotNil()
	ports := previousPorts
	ports.LocalAuthentication = configure.LocalAuthentication{
		Enabled: true, Username: "lan-user", Password: "lan-password",
	}
	if err := configure.SetPorts(&ports); err != nil {
		t.Fatal(err)
	}
	setting := previous
	setting.PortSharing = true
	if err := configure.SetSetting(&setting); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := configure.SetPorts(&previousPorts); err != nil {
			t.Errorf("restore ports: %v", err)
		}
		if err := configure.SetSetting(&previous); err != nil {
			t.Errorf("restore setting: %v", err)
		}
	})

	view := GetPortsView()
	if !view.AllowLANConn {
		t.Fatal("ports view did not expose the saved LAN listener scope")
	}
	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"allowLANConn":true`) {
		t.Fatalf("ports view omitted the listener scope: %s", encoded)
	}
}

func TestGetPortsViewHidesLANProxyScopeWithoutAuthentication(t *testing.T) {
	previousPorts := *configure.GetPortsNotNil()
	previousSetting := *configure.GetSettingNotNil()
	ports := previousPorts
	ports.LocalAuthentication = configure.LocalAuthentication{}
	if err := configure.SetPorts(&ports); err != nil {
		t.Fatal(err)
	}
	setting := previousSetting
	setting.PortSharing = true
	if err := configure.SetSetting(&setting); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := configure.SetPorts(&previousPorts); err != nil {
			t.Errorf("restore ports: %v", err)
		}
		if err := configure.SetSetting(&previousSetting); err != nil {
			t.Errorf("restore setting: %v", err)
		}
	})

	if GetPortsView().AllowLANConn {
		t.Fatal("ports view reported LAN proxy access without authentication")
	}
}

func TestUpdatePortsRetainsAndClearsStoredPasswordExplicitly(t *testing.T) {
	previous := *configure.GetPortsNotNil()
	initial := configure.Ports{}
	if err := configure.SetPorts(&initial); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := configure.SetPorts(&previous); err != nil {
			t.Errorf("restore port settings: %v", err)
		}
	})

	enabled := true
	username := "local-client"
	password := "first-secret"
	if err := UpdatePorts(PortsUpdate{LocalAuthentication: &LocalAuthenticationUpdate{
		Enabled: &enabled, Username: &username, Password: &password,
	}}); err != nil {
		t.Fatal(err)
	}

	if err := UpdatePorts(PortsUpdate{LocalAuthentication: &LocalAuthenticationUpdate{
		Enabled: &enabled, Username: &username, Password: new(string),
	}}); err != nil {
		t.Fatal(err)
	}
	if got := GetPorts().LocalAuthentication.Password; got != password {
		t.Fatalf("blank password replaced the saved value with %q", got)
	}

	disabled := false
	if err := UpdatePorts(PortsUpdate{LocalAuthentication: &LocalAuthenticationUpdate{
		Enabled: &disabled, ClearPassword: true,
	}}); err != nil {
		t.Fatal(err)
	}
	got := GetPorts().LocalAuthentication
	if got.Enabled || got.Password != "" {
		t.Fatalf("explicit credential removal left settings %+v", got)
	}
}

func TestUpdatePortsRequiresCredentialsWhenAuthenticationIsEnabled(t *testing.T) {
	previous := *configure.GetPortsNotNil()
	initial := configure.Ports{}
	if err := configure.SetPorts(&initial); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := configure.SetPorts(&previous); err != nil {
			t.Errorf("restore port settings: %v", err)
		}
	})

	enabled := true
	username := "client"
	if err := UpdatePorts(PortsUpdate{LocalAuthentication: &LocalAuthenticationUpdate{
		Enabled: &enabled, Username: &username,
	}}); err == nil {
		t.Fatal("authentication without a password was accepted")
	}
	if got := GetPorts(); got.LocalAuthentication.Enabled || got.LocalAuthentication.Username != "" {
		t.Fatalf("invalid credentials were stored: %+v", got.LocalAuthentication)
	}
}
