package common_test

import (
	"testing"

	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/db/configure"
)

func TestUrlEncoded(t *testing.T) {
	str := `试试1+就试试!`
	t.Log(common.UrlEncoded(str))
}

func TestVersionGreaterEqual(t *testing.T) {
	tests := []struct {
		name string
		v1   string
		v2   string
		want bool
		fail bool
	}{
		{name: "newer beta", v1: "v2.5.18-beta.2", v2: "v2.5.18-beta.1", want: true},
		{name: "stable after beta", v1: "v2.5.18", v2: "v2.5.18-beta.9", want: true},
		{name: "beta before stable", v1: "v2.5.18-beta.9", v2: "v2.5.18", want: false},
		{name: "legacy fourth component", v1: "2.2.7.1", v2: "2.2.7", want: true},
		{name: "debug is always newer", v1: "debug", v2: "v2.5.18", want: true},
		{name: "invalid version", v1: "v2.5.x", v2: "v2.5.1", fail: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := common.VersionGreaterEqual(test.v1, test.v2)
			if test.fail {
				if err == nil {
					t.Fatal("expected invalid version error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("VersionGreaterEqual(%q, %q) = %v, want %v", test.v1, test.v2, got, test.want)
			}
		})
	}
}

func TestFillEmpty(t *testing.T) {
	setting := &configure.Setting{
		RulePortMode:                       "1",
		ProxyModeWhenSubscribe:             "2",
		GFWListAutoUpdateMode:              "3",
		GFWListAutoUpdateIntervalHour:      4,
		SubscriptionAutoUpdateMode:         "5",
		SubscriptionAutoUpdateIntervalHour: 6,
		TcpFastOpen:                        "7",
		MuxOn:                              "8",
		Mux:                                9,
		Transparent:                        "10",
		IpForward:                          false,
		PortSharing:                        false,
		TransparentType:                    "",
	}
	if err := common.FillEmpty(setting, configure.NewSetting()); err != nil {
		t.Fatal(err)
	}
	if setting.Transparent != "10" || setting.Mux != 9 {
		t.Fatalf("FillEmpty overwrote set fields: %+v", setting)
	}
	emptySetting := &configure.Setting{}
	if err := common.FillEmpty(emptySetting, configure.NewSetting()); err != nil {
		t.Fatal(err)
	}
	// bool fields are left alone on purpose (see db/configure/migrate_dns.go)
	defaults := configure.NewSetting()
	if emptySetting.Transparent != defaults.Transparent || emptySetting.Mux != defaults.Mux || emptySetting.MuxOn != defaults.MuxOn {
		t.Fatalf("FillEmpty left defaults unset: %+v", emptySetting)
	}
}
