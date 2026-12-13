package v2ray

import (
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/coreObj"
	"github.com/v2rayA/v2rayA/kernel/iptables"
	"github.com/v2rayA/v2rayA/pkg/util/log"
)

func FilterIPs(ips []string) []string {
	var ret []string
	for _, ip := range ips {
		if net.ParseIP(ip).To4() != nil {
			ret = append(ret, ip)
		}
	}
	if !iptables.IsIPv6Supported() {
		return ret
	}
	for _, ip := range ips {
		if net.ParseIP(ip).To4() == nil {
			ret = append(ret, ip)
		}
	}
	return ret
}
func GetBestLocalIP(preferIPv6 bool) (net.IP, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	var bestIP net.IP

	for _, iface := range interfaces {
		// Skip interfaces that are down
		if iface.Flags&net.FlagUp == 0 {
			continue
		}

		// Skip TUN interfaces (typically named tun0, utun0, etc.)
		ifName := strings.ToLower(iface.Name)
		if strings.Contains(ifName, "tun") || strings.Contains(ifName, "tap") {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipnet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}

			ip := ipnet.IP

			// Skip loopback
			if ip.IsLoopback() {
				continue
			}

			// Skip APIPA (169.254.x.x)
			if ip.To4() != nil && ip.To4()[0] == 169 && ip.To4()[1] == 254 {
				continue
			}

			if preferIPv6 {
				if ip.To4() == nil && ip.To16() != nil {
					// IPv6 address
					// Skip link-local for now (fe80::), prefer global
					if !ip.IsLinkLocalUnicast() {
						return ip, nil
					}
					if bestIP == nil {
						bestIP = ip
					}
				}
			} else {
				if ip.To4() != nil {
					// IPv4 address
					return ip, nil
				}
			}
		}
	}

	if bestIP != nil {
		return bestIP, nil
	}

	if preferIPv6 {
		return nil, errors.New("no suitable IPv6 address found")
	}
	return nil, errors.New("no suitable IPv4 address found")
}

// GetLinkLocalIPv6 returns a link-local IPv6 address as fallback
func GetLinkLocalIPv6() (net.IP, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}

		// Skip TUN interfaces
		ifName := strings.ToLower(iface.Name)
		if strings.Contains(ifName, "tun") || strings.Contains(ifName, "tap") {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipnet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}

			ip := ipnet.IP
			if ip.To4() == nil && ip.To16() != nil && ip.IsLinkLocalUnicast() {
				return ip, nil
			}
		}
	}

	return nil, errors.New("no link-local IPv6 address found")
}

func (t *Template) setInbound(setting *configure.Setting) error {
	ports := configure.GetPortsNotNil()
	if ports.LocalAuthentication.Enabled {
		if err := configure.ValidateLocalAuthentication(ports.LocalAuthentication.Username, ports.LocalAuthentication.Password); err != nil {
			return fmt.Errorf("invalid local inbound authentication: %w", err)
		}
	}
	allowLAN := setting != nil && setting.PortSharing && configure.HasValidLocalAuthentication(ports.LocalAuthentication)
	if setting != nil && setting.PortSharing && !configure.HasValidLocalAuthentication(ports.LocalAuthentication) {
		log.Warn("built-in proxy inbounds have LAN access enabled without valid authentication; keeping them on loopback")
	}
	listenAddr := "127.0.0.1"
	if allowLAN {
		listenAddr = "0.0.0.0"
	}
	t.Inbounds = builtinProxyInbounds(*ports, listenAddr)

	// Custom inbound listeners have per-inbound LAN binding, independent of the
	// global Port Sharing setting.
	customInbounds := configure.GetCustomInbounds()
	for _, ci := range customInbounds {
		if ci.Port <= 0 || (ci.Protocol != "socks" && ci.Protocol != "http" && ci.Protocol != "shadowsocks" && ci.Protocol != "vmess") {
			continue
		}
		if ci.Protocol == "shadowsocks" && (!configure.IsSupportedSSInboundMethod(ci.Method) || !configure.IsValidSSInboundPassword(ci.Method, ci.Password)) {
			return fmt.Errorf("custom Shadowsocks inbound %q has an invalid method or password", ci.Tag)
		}
		if ci.Protocol == "vmess" && !configure.IsValidVMessInboundClientID(ci.ClientID) {
			return fmt.Errorf("custom VMess inbound %q has an invalid client ID", ci.Tag)
		}
		hasSocksHTTPAuthentication := strings.TrimSpace(ci.Username) != "" && strings.TrimSpace(ci.Password) != ""
		if (ci.Protocol == "socks" || ci.Protocol == "http") && !hasSocksHTTPAuthentication && (ci.Username != "" || ci.Password != "") {
			log.Warn("custom inbound %q has incomplete SOCKS/HTTP credentials; ignoring them", ci.Tag)
		}
		listenAddr := "127.0.0.1"
		if ci.AllowLANConn && ((ci.Protocol != "socks" && ci.Protocol != "http") || hasSocksHTTPAuthentication) {
			listenAddr = "0.0.0.0"
		} else if ci.AllowLANConn {
			log.Warn("custom SOCKS/HTTP inbound %q has LAN access enabled without both credentials; keeping it on loopback", ci.Tag)
		}
		ib := newInbound(ci.Protocol, ci.Tag, ci.Port, listenAddr, nil)
		switch ci.Protocol {
		case "socks":
			ib.Settings = &coreObj.InboundSettings{UDP: true}
		case "shadowsocks":
			network := "tcp"
			if ci.UDP {
				network = "tcp,udp"
			}
			ib.Settings = &coreObj.InboundSettings{Network: network, Method: strings.ToLower(strings.TrimSpace(ci.Method)), Password: ci.Password}
		case "vmess":
			ib.Settings = &coreObj.InboundSettings{Clients: []coreObj.VlessClient{{Id: ci.ClientID}}}
		}
		if (ci.Protocol == "socks" || ci.Protocol == "http") && hasSocksHTTPAuthentication {
			setInboundAuthentication(&ib, configure.LocalAuthentication{
				Enabled:  true,
				Username: ci.Username,
				Password: ci.Password,
			})
		}
		t.Inbounds = append(t.Inbounds, ib)

		// Generate per-inbound routing rules based on the bound outbound group
		if ci.Outbound != "" && ci.OutboundType != "" {
			switch ci.OutboundType {
			case "direct":
				// Direct single outbound: route all traffic from this inbound to the bound outbound group
				t.Routing.Rules = append(t.Routing.Rules, coreObj.RoutingRule{
					Type:        "field",
					OutboundTag: ci.Outbound,
					InboundTag:  []string{ci.Tag},
				})
			case "routingA":
				// RoutingA rules: parse and apply with InboundTag filter
				if ci.RoutingARules != "" {
					rules, err := parseRoutingARules(ci.RoutingARules, ci.Tag)
					if err != nil {
						log.Warn("setInbound: failed to parse RoutingA rules for inbound %s: %v", ci.Tag, err)
					} else {
						t.Routing.Rules = append(t.Routing.Rules, rules...)
					}
				}
			}
		}
	}
	if IsTransparentOn(t.Setting) {
		switch t.Setting.TransparentType {
		case configure.TransparentTproxy, configure.TransparentRedirect:
			t.AppendDokodemoTProxy(string(t.Setting.TransparentType), 52345, "transparent")
		case configure.TransparentSystemProxy:
			t.Inbounds = append(t.Inbounds, coreObj.Inbound{
				Port:     52345,
				Protocol: "http",
				Listen:   "127.0.0.1",
				Tag:      "transparent",
			}, coreObj.Inbound{
				Port:     52306,
				Protocol: "socks",
				Listen:   "127.0.0.1",
				Settings: &coreObj.InboundSettings{
					UDP: true,
				},
				Tag: "transparent-socks",
			})
		case configure.TransparentTun:
			// The built-in TUN: the core opens the device; there is no port.
			t.Inbounds = append(t.Inbounds, coreObj.Inbound{
				Protocol: "tun-mips",
				Settings: tunInboundSettings(t.Setting),
				Tag:      "transparent",
			})
		}

	}
	if ShouldLocalDnsListen() {
		log.Trace("DNS module handles DNS on port 52353, no dns-in needed")
	}

	// Set up domain sniffing
	if setting.InboundSniffing != configure.InboundSniffingDisable && setting.InboundSniffing != "" {
		enableSniffingRouteOnly := configure.GetSettingNotNil().RouteOnly
		domainsExcluded := splitNonEmptyLines(configure.GetDomainsExcluded())
		for i := len(t.Inbounds) - 1; i >= 0; i-- {
			if setting.InboundSniffing == configure.InboundSniffingHttpTLS {
				t.Inbounds[i].Sniffing.DestOverride = []string{"http", "tls"}
			} else {
				t.Inbounds[i].Sniffing.DestOverride = []string{"http", "tls", "quic"}
			}
			t.Inbounds[i].Sniffing.DomainsExcluded = domainsExcluded
			t.Inbounds[i].Sniffing.Enabled = true
			t.Inbounds[i].Sniffing.RouteOnly = enableSniffingRouteOnly
		}

	}
	return nil
}

func builtinProxyInbounds(ports configure.Ports, listenAddr string) []coreObj.Inbound {
	inbounds := make([]coreObj.Inbound, 0, 4)
	for _, item := range builtinProxyInboundSpecs(ports) {
		if item.port == 0 {
			continue
		}
		var settings *coreObj.InboundSettings
		if item.protocol == "socks" {
			settings = &coreObj.InboundSettings{Auth: "noauth", UDP: true}
		}
		inbound := newInbound(item.protocol, item.tag, item.port, listenAddr, settings)
		inbound.Sniffing.DestOverride = []string{"http", "tls"}
		setInboundAuthentication(&inbound, ports.LocalAuthentication)
		inbounds = append(inbounds, inbound)
	}
	return inbounds
}

type builtinProxyInboundSpec struct {
	tag      string
	protocol string
	port     int
}

func builtinProxyInboundSpecs(ports configure.Ports) []builtinProxyInboundSpec {
	return []builtinProxyInboundSpec{
		{tag: "socks", protocol: "socks", port: ports.Socks5},
		{tag: "http", protocol: "http", port: ports.Http},
		{tag: "rule-socks", protocol: "socks", port: ports.Socks5WithPac},
		{tag: "rule-http", protocol: "http", port: ports.HttpWithPac},
	}
}

func newInbound(protocol, tag string, port int, listen string, settings *coreObj.InboundSettings) coreObj.Inbound {
	return coreObj.Inbound{
		Port:           port,
		Protocol:       protocol,
		Listen:         listen,
		Settings:       settings,
		StreamSettings: nil,
		Tag:            tag,
	}
}

func setInboundAuthentication(inbound *coreObj.Inbound, auth configure.LocalAuthentication) {
	if !auth.Enabled {
		return
	}
	if inbound.Settings == nil {
		inbound.Settings = &coreObj.InboundSettings{}
	}
	inbound.Settings.Auth = "password"
	inbound.Settings.Accounts = []coreObj.Account{{User: auth.Username, Pass: auth.Password}}
}

// setLocalHostAccessRules prepends blocks after all other rules are assembled,
// so whitelists and the fallback route cannot bypass an inbound's policy.
func (t *Template) setLocalHostAccessRules() error {
	var inboundTags []string
	ports := configure.GetPortsNotNil()
	if !ports.AllowLocalHostAccess {
		for _, inbound := range builtinProxyInboundSpecs(*ports) {
			if inbound.port > 0 {
				inboundTags = append(inboundTags, inbound.tag)
			}
		}
	}
	for _, ci := range configure.GetCustomInbounds() {
		if ci.Port <= 0 || ci.AllowLocalHostAccess || !isCustomInboundProtocol(ci.Protocol) {
			continue
		}
		inboundTags = append(inboundTags, ci.Tag)
	}
	if len(inboundTags) == 0 {
		return nil
	}
	localHostIPs, err := localHostDestinationIPs()
	if err != nil {
		return fmt.Errorf("cannot determine local host addresses for inbound access rules: %w", err)
	}
	t.Routing.Rules = append([]coreObj.RoutingRule{{
		Type:        "field",
		OutboundTag: "block",
		InboundTag:  inboundTags,
		IP:          localHostIPs,
	}}, t.Routing.Rules...)
	return nil
}

func isCustomInboundProtocol(protocol string) bool {
	switch protocol {
	case "socks", "http", "shadowsocks", "vmess":
		return true
	default:
		return false
	}
}

func localHostDestinationIPs() ([]string, error) {
	addresses, err := iptables.GetLocalHostIPCIDRs()
	if err != nil {
		return nil, err
	}
	result := []string{"127.0.0.0/8", "::1/128"}
	result = append(result, addresses...)
	return result, nil
}

func splitNonEmptyLines(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}
