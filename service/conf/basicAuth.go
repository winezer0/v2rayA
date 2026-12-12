package conf

import (
	"fmt"
	"strings"
)

func validateBasicAuthConfig(params *Params) error {
	if !params.BasicAuthEnable {
		return nil
	}
	if strings.TrimSpace(params.BasicAuthUsername) == "" {
		return fmt.Errorf("username must not be empty when HTTP Basic authentication is enabled")
	}
	if strings.Contains(params.BasicAuthUsername, ":") {
		return fmt.Errorf("username must not contain ':'")
	}
	if strings.TrimSpace(params.BasicAuthPassword) == "" {
		return fmt.Errorf("password must not be empty when HTTP Basic authentication is enabled")
	}
	return nil
}
