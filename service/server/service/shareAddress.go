package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/netip"
	"sort"
	"strings"
	"time"

	"github.com/v2rayA/v2rayA/common/httpClient"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/v2ray"
)

type CustomInboundShareAddress struct {
	InterfaceName string `json:"interfaceName"`
	IP            string `json:"ip"`
}

type publicIPProvider struct {
	name    string
	url     string
	ipField string
}

var publicIPProviders = []publicIPProvider{
	{name: "ipify", url: "https://api.ipify.org?format=json", ipField: "ip"},
	{name: "seeip", url: "https://api.seeip.org/jsonip", ipField: "ip"},
	{name: "ipconfig", url: "https://ipconfig.io/json", ipField: "ip"},
}

var nonPublicIPv4Prefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
}

const (
	publicIPRequestTimeout = 4 * time.Second
	publicIPLookupTimeout  = 12 * time.Second
	maxPublicIPResponse    = 64 * 1024
)

func GetCustomInboundShareAddresses() ([]CustomInboundShareAddress, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("list network interfaces: %w", err)
	}
	return collectCustomInboundShareAddresses(interfaces, func(iface net.Interface) ([]net.Addr, error) {
		return iface.Addrs()
	}), nil
}

func collectCustomInboundShareAddresses(
	interfaces []net.Interface,
	addresses func(net.Interface) ([]net.Addr, error),
) []CustomInboundShareAddress {
	result := make([]CustomInboundShareAddress, 0)
	seen := make(map[string]struct{})
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := addresses(iface)
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ip := shareAddressIP(addr)
			if !eligibleShareAddressIP(ip) {
				continue
			}
			value := ip.String()
			key := iface.Name + "\x00" + value
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			result = append(result, CustomInboundShareAddress{
				InterfaceName: iface.Name,
				IP:            value,
			})
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].InterfaceName != result[j].InterfaceName {
			return result[i].InterfaceName < result[j].InterfaceName
		}
		return result[i].IP < result[j].IP
	})
	return result
}

func shareAddressIP(addr net.Addr) net.IP {
	switch value := addr.(type) {
	case *net.IPNet:
		return value.IP
	case *net.IPAddr:
		return value.IP
	default:
		return nil
	}
}

func eligibleShareAddressIP(ip net.IP) bool {
	return ip != nil && ip.IsGlobalUnicast() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast()
}

func GetCustomInboundPublicIP(ctx context.Context) (string, error) {
	lookupCtx, cancel := context.WithTimeout(ctx, publicIPLookupTimeout)
	defer cancel()

	client := directPublicIPHTTPClient(v2ray.IsTransparentOn(configure.GetSettingNotNil()))
	defer client.CloseIdleConnections()
	return fetchCustomInboundPublicIP(lookupCtx, client, publicIPProviders, rand.Intn)
}

func directPublicIPHTTPClient(bypassTransparentProxy bool) *http.Client {
	dialer := httpClient.DirectDialer(publicIPRequestTimeout, bypassTransparentProxy)
	return &http.Client{
		Transport: &http.Transport{
			// A nil proxy ignores HTTP_PROXY; the dialer bypasses v2rayA interception.
			Proxy:                 nil,
			DialContext:           dialer.DialContext,
			TLSHandshakeTimeout:   publicIPRequestTimeout,
			ResponseHeaderTimeout: publicIPRequestTimeout,
			DisableKeepAlives:     true,
		},
		Timeout: publicIPRequestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func fetchCustomInboundPublicIP(
	ctx context.Context,
	client *http.Client,
	providers []publicIPProvider,
	chooseStart func(int) int,
) (string, error) {
	if len(providers) == 0 {
		return "", fmt.Errorf("no public IP providers are configured")
	}
	start := chooseStart(len(providers))
	if start < 0 || start >= len(providers) {
		return "", fmt.Errorf("public IP provider selector returned an invalid index")
	}
	failures := make([]string, 0, len(providers))
	for offset := range len(providers) {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		provider := providers[(start+offset)%len(providers)]
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, provider.url, nil)
		if err != nil {
			failures = append(failures, provider.name+": invalid endpoint")
			continue
		}
		req.Header.Set("Accept", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			failures = append(failures, provider.name+": request failed")
			continue
		}
		ip, responseErr := parseCustomInboundPublicIP(resp, provider.ipField)
		_ = resp.Body.Close()
		if responseErr != nil {
			failures = append(failures, provider.name+": invalid response")
			continue
		}
		return ip, nil
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("could not obtain a public IP from any provider (%s)", strings.Join(failures, ", "))
}

func parseCustomInboundPublicIP(resp *http.Response, field string) (string, error) {
	if resp == nil || resp.Body == nil {
		return "", fmt.Errorf("provider returned no response")
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("provider returned %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPublicIPResponse+1))
	if err != nil {
		return "", err
	}
	if len(body) > maxPublicIPResponse {
		return "", fmt.Errorf("provider response is too large")
	}
	var values map[string]json.RawMessage
	if err := json.Unmarshal(body, &values); err != nil {
		return "", err
	}
	var value string
	if err := json.Unmarshal(values[field], &value); err != nil {
		return "", err
	}
	if !isPublicIPv4(value) {
		return "", fmt.Errorf("provider returned an invalid public IP")
	}
	return net.ParseIP(strings.TrimSpace(value)).To4().String(), nil
}

func isPublicIPv4(value string) bool {
	ip := net.ParseIP(strings.TrimSpace(value))
	if ip == nil || ip.To4() == nil {
		return false
	}
	addr, ok := netip.AddrFromSlice(ip.To4())
	if !ok || !addr.IsGlobalUnicast() || addr.IsPrivate() || addr.IsLoopback() ||
		addr.IsLinkLocalUnicast() || addr.IsMulticast() || addr.IsUnspecified() {
		return false
	}
	for _, prefix := range nonPublicIPv4Prefixes {
		if prefix.Contains(addr) {
			return false
		}
	}
	return true
}
