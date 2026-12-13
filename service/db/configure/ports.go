package configure

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

type Ports struct {
	Socks5               int                 `json:"socks5"`
	Http                 int                 `json:"http"`
	Socks5WithPac        int                 `json:"socks5WithPac"`
	HttpWithPac          int                 `json:"httpWithPac"`
	Api                  ApiPort             `json:"api"`
	LocalAuthentication  LocalAuthentication `json:"localAuthentication"`
	AllowLocalHostAccess bool                `json:"allowLocalHostAccess"`
}

type LocalAuthentication struct {
	Enabled  bool   `json:"enabled"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

func DefaultPorts() Ports {
	return Ports{
		Socks5:               20170,
		Http:                 20171,
		Socks5WithPac:        0,
		HttpWithPac:          20172,
		AllowLocalHostAccess: true,
	}
}

// Older port records allowed access to this host. Preserve that behavior when
// loading a record written before the per-inbound setting existed.
func (p *Ports) UnmarshalJSON(data []byte) error {
	var stored struct {
		Socks5               int                 `json:"socks5"`
		Http                 int                 `json:"http"`
		Socks5WithPac        int                 `json:"socks5WithPac"`
		HttpWithPac          int                 `json:"httpWithPac"`
		Api                  ApiPort             `json:"api"`
		LocalAuthentication  LocalAuthentication `json:"localAuthentication"`
		AllowLocalHostAccess *bool               `json:"allowLocalHostAccess"`
	}
	if err := json.Unmarshal(data, &stored); err != nil {
		return err
	}
	*p = Ports{
		Socks5:               stored.Socks5,
		Http:                 stored.Http,
		Socks5WithPac:        stored.Socks5WithPac,
		HttpWithPac:          stored.HttpWithPac,
		Api:                  stored.Api,
		LocalAuthentication:  stored.LocalAuthentication,
		AllowLocalHostAccess: stored.AllowLocalHostAccess == nil || *stored.AllowLocalHostAccess,
	}
	return nil
}

func ValidateLocalAuthentication(username, password string) error {
	if strings.TrimSpace(username) == "" || strings.ContainsAny(username, ":\x00") || len([]byte(username)) > 255 {
		return fmt.Errorf("username must be non-empty, contain no colon, and fit in 255 UTF-8 bytes")
	}
	if strings.TrimSpace(password) == "" || strings.ContainsRune(password, '\x00') || len([]byte(password)) > 255 {
		return fmt.Errorf("password must be non-empty and fit in 255 UTF-8 bytes")
	}
	return nil
}

func HasValidLocalAuthentication(auth LocalAuthentication) bool {
	return auth.Enabled && ValidateLocalAuthentication(auth.Username, auth.Password) == nil
}

func (p Ports) Socks5ProxyURL() string {
	return p.localProxyURL("socks5", p.Socks5)
}

func (p Ports) HttpWithPacProxyURL() string {
	return p.localProxyURL("http", p.HttpWithPac)
}

func (p Ports) localProxyURL(scheme string, port int) string {
	u := url.URL{
		Scheme: scheme,
		Host:   net.JoinHostPort("127.0.0.1", strconv.Itoa(port)),
	}
	if p.LocalAuthentication.Enabled {
		u.User = url.UserPassword(p.LocalAuthentication.Username, p.LocalAuthentication.Password)
	}
	return u.String()
}

type ApiPort struct {
	Port     int      `json:"port"`
	Services []string `json:"services"`
}
