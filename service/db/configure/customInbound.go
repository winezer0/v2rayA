package configure

import (
	"encoding/base64"
	"strings"

	"github.com/google/uuid"
	"github.com/v2rayA/v2rayA/db"
)

var ssInboundMethods = []string{
	"aes-256-gcm",
	"aes-128-gcm",
	"chacha20-ietf-poly1305",
	"2022-blake3-aes-128-gcm",
	"2022-blake3-aes-256-gcm",
	"2022-blake3-chacha20-poly1305",
}

func IsSupportedSSInboundMethod(method string) bool {
	for _, supported := range ssInboundMethods {
		if strings.EqualFold(method, supported) {
			return true
		}
	}
	return false
}

func IsValidSSInboundPassword(method, password string) bool {
	if strings.TrimSpace(password) == "" {
		return false
	}
	keyLength := 0
	switch strings.ToLower(method) {
	case "2022-blake3-aes-128-gcm":
		keyLength = 16
	case "2022-blake3-aes-256-gcm", "2022-blake3-chacha20-poly1305":
		keyLength = 32
	default:
		return true
	}
	key, err := base64.StdEncoding.DecodeString(password)
	return err == nil && len(key) == keyLength && base64.StdEncoding.EncodeToString(key) == password
}

func NewVMessInboundClientID() (string, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	return id.String(), nil
}

func IsValidVMessInboundClientID(value string) bool {
	id, err := uuid.Parse(value)
	return err == nil && id != uuid.Nil && id.String() == strings.ToLower(value)
}

// CustomInbound represents a user-defined inbound proxy port.
// Protocol must be "socks", "http", "shadowsocks" or "vmess".
// Tag must be unique and is used as the inbound tag in v2ray config.
// Outbound specifies the outbound group this inbound is bound to.
// OutboundType specifies the binding mode: "direct" or "routingA".
// RoutingARules contains the RoutingA rule text when OutboundType is "routingA".
type CustomInbound struct {
	Tag                  string `json:"tag"`
	Protocol             string `json:"protocol"` // "socks", "http", "shadowsocks" or "vmess"
	Port                 int    `json:"port"`
	Method               string `json:"method,omitempty"`               // Shadowsocks encryption method
	UDP                  bool   `json:"udp,omitempty"`                  // Whether Shadowsocks accepts UDP
	AllowLANConn         bool   `json:"allowLANConn,omitempty"`         // Per-inbound listener exposure to LAN clients
	AllowLocalHostAccess bool   `json:"allowLocalHostAccess,omitempty"` // Whether clients may reach services on this host
	Outbound             string `json:"outbound"`                       // bound outbound group name
	OutboundType         string `json:"outboundType"`                   // "direct" or "routingA"
	RoutingARules        string `json:"routingARules"`                  // RoutingA rules text (when outboundType="routingA")
	// SOCKS/HTTP require both credentials; Shadowsocks uses Password as its
	// cipher credential and does not use Username.
	Username string `json:"username"`
	Password string `json:"password"`
	ClientID string `json:"clientId,omitempty"`
}

// GetCustomInbounds returns all custom inbound configs stored in DB.
func GetCustomInbounds() []CustomInbound {
	var result []CustomInbound
	_ = db.Get("system", "customInbounds", &result)
	if result == nil {
		result = []CustomInbound{}
	}
	return result
}

// SetCustomInbounds persists the custom inbound list to DB.
func SetCustomInbounds(inbounds []CustomInbound) error {
	return db.Set("system", "customInbounds", inbounds)
}

// GetCustomInboundsByOutbound returns all custom inbounds bound to the given outbound group.
func GetCustomInboundsByOutbound(outbound string) []CustomInbound {
	all := GetCustomInbounds()
	var result []CustomInbound
	for _, ci := range all {
		if ci.Outbound == outbound {
			result = append(result, ci)
		}
	}
	return result
}
