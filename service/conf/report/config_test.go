package report

import (
	"strings"
	"testing"

	"github.com/v2rayA/v2rayA/conf"
)

func TestConfigReportHidesBasicAuthCredentials(t *testing.T) {
	params := conf.GetEnvironmentConfig()
	original := *params
	t.Cleanup(func() { conf.SetConfig(original) })

	conf.SetConfig(conf.Params{
		BasicAuthEnable:   true,
		BasicAuthUsername: "report-user-secret",
		BasicAuthPassword: "report-password-secret",
	})

	output := ConfigReport(nil)
	if strings.Contains(output, "report-user-secret") || strings.Contains(output, "report-password-secret") {
		t.Fatalf("config report exposed Basic auth credentials:\n%s", output)
	}
	if !strings.Contains(output, "V2RAYA_BASIC_AUTH_ENABLE=true") {
		t.Fatalf("config report omitted the non-secret Basic auth setting:\n%s", output)
	}
}
