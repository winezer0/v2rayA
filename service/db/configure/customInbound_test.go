package configure

import (
	"encoding/base64"
	"testing"
)

func TestSSInboundMethodAndPasswordValidation(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		password string
		valid    bool
	}{
		{name: "classic method accepts a non-empty password", method: "aes-256-gcm", password: "a sufficiently long password", valid: true},
		{name: "unknown method", method: "chacha20", password: "password", valid: false},
		{name: "empty password", method: "aes-128-gcm", password: " ", valid: false},
		{name: "SS2022 128-bit key", method: "2022-blake3-aes-128-gcm", password: base64.StdEncoding.EncodeToString(make([]byte, 16)), valid: true},
		{name: "SS2022 rejects wrong key length", method: "2022-blake3-aes-128-gcm", password: base64.StdEncoding.EncodeToString(make([]byte, 32)), valid: false},
		{name: "SS2022 rejects non-canonical base64", method: "2022-blake3-aes-256-gcm", password: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", valid: false},
		{name: "SS2022 256-bit key", method: "2022-blake3-chacha20-poly1305", password: base64.StdEncoding.EncodeToString(make([]byte, 32)), valid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsSupportedSSInboundMethod(tt.method) && IsValidSSInboundPassword(tt.method, tt.password); got != tt.valid {
				t.Fatalf("valid = %v, want %v", got, tt.valid)
			}
		})
	}
}
