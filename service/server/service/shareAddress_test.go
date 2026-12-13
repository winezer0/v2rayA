package service

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

type shareAddressRoundTripper func(*http.Request) (*http.Response, error)

func (roundTrip shareAddressRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return roundTrip(req)
}

func TestFetchCustomInboundPublicIPStartsAtRandomProviderAndFallsBackInRing(t *testing.T) {
	providers := []publicIPProvider{
		{name: "ipify", url: "https://ipify.test/ip", ipField: "ip"},
		{name: "seeip", url: "https://seeip.test/ip", ipField: "ip"},
		{name: "ipconfig", url: "https://ipconfig.test/ip", ipField: "ip"},
	}
	var calls []string
	client := &http.Client{Transport: shareAddressRoundTripper(func(req *http.Request) (*http.Response, error) {
		calls = append(calls, req.URL.Host)
		switch req.URL.Host {
		case "seeip.test":
			return shareAddressResponse(http.StatusServiceUnavailable, `{"ip":"8.8.8.8"}`), nil
		case "ipconfig.test":
			return shareAddressResponse(http.StatusOK, `{"ip":"10.0.0.1"}`), nil
		default:
			return shareAddressResponse(http.StatusOK, `{"ip":"8.8.8.8"}`), nil
		}
	})}
	startCalls := 0
	got, err := fetchCustomInboundPublicIP(context.Background(), client, providers, func(count int) int {
		startCalls++
		if count != len(providers) {
			t.Fatalf("random start received provider count %d, want %d", count, len(providers))
		}
		return 1
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != "8.8.8.8" {
		t.Fatalf("public IP = %q, want 8.8.8.8", got)
	}
	if startCalls != 1 {
		t.Fatalf("random start called %d times, want once", startCalls)
	}
	wantCalls := []string{"seeip.test", "ipconfig.test", "ipify.test"}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Fatalf("provider calls = %v, want %v", calls, wantCalls)
	}
}

func TestFetchCustomInboundPublicIPStopsAtFirstValidProvider(t *testing.T) {
	providers := []publicIPProvider{
		{name: "ipify", url: "https://ipify.test/ip", ipField: "ip"},
		{name: "seeip", url: "https://seeip.test/ip", ipField: "ip"},
	}
	var calls []string
	client := &http.Client{Transport: shareAddressRoundTripper(func(req *http.Request) (*http.Response, error) {
		calls = append(calls, req.URL.Host)
		return shareAddressResponse(http.StatusOK, `{"ip":"1.1.1.1"}`), nil
	})}
	_, err := fetchCustomInboundPublicIP(context.Background(), client, providers, func(int) int { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{"seeip.test"}) {
		t.Fatalf("provider calls = %v, want only the selected starting provider", calls)
	}
}

func TestFetchCustomInboundPublicIPTriesEachProviderAtMostOnce(t *testing.T) {
	providers := []publicIPProvider{
		{name: "ipify", url: "https://ipify.test/ip", ipField: "ip"},
		{name: "seeip", url: "https://seeip.test/ip", ipField: "ip"},
		{name: "ipconfig", url: "https://ipconfig.test/ip", ipField: "ip"},
	}
	var calls []string
	client := &http.Client{Transport: shareAddressRoundTripper(func(req *http.Request) (*http.Response, error) {
		calls = append(calls, req.URL.Host)
		return shareAddressResponse(http.StatusOK, `{"ip":"not-an-ip"}`), nil
	})}
	_, err := fetchCustomInboundPublicIP(context.Background(), client, providers, func(int) int { return 2 })
	if err == nil {
		t.Fatal("expected all invalid providers to fail")
	}
	wantCalls := []string{"ipconfig.test", "ipify.test", "seeip.test"}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Fatalf("provider calls = %v, want %v", calls, wantCalls)
	}
}

func TestIsPublicIPv4(t *testing.T) {
	for _, tt := range []struct {
		ip      string
		isValid bool
	}{
		{ip: "8.8.8.8", isValid: true},
		{ip: "1.1.1.1", isValid: true},
		{ip: "192.168.1.1"},
		{ip: "100.64.1.1"},
		{ip: "127.0.0.1"},
		{ip: "169.254.1.1"},
		{ip: "192.0.2.1"},
		{ip: "198.18.0.1"},
		{ip: "224.0.0.1"},
		{ip: "240.0.0.1"},
		{ip: "255.255.255.255"},
		{ip: "2001:4860:4860::8888"},
		{ip: "not-an-ip"},
	} {
		t.Run(tt.ip, func(t *testing.T) {
			if got := isPublicIPv4(tt.ip); got != tt.isValid {
				t.Fatalf("isPublicIPv4(%q) = %v, want %v", tt.ip, got, tt.isValid)
			}
		})
	}
}

func TestDirectPublicIPHTTPClientDoesNotUseHTTPProxy(t *testing.T) {
	client := directPublicIPHTTPClient(false)
	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("transport has type %T, want *http.Transport", client.Transport)
	}
	if transport.Proxy != nil {
		t.Fatal("direct public IP client must not use environment or system HTTP proxies")
	}
	if transport.DialContext == nil {
		t.Fatal("direct public IP client must use the direct dialer")
	}
}

func TestCollectCustomInboundShareAddressesFiltersAndSortsAddresses(t *testing.T) {
	addr := func(value string) net.Addr {
		ip, network, err := net.ParseCIDR(value)
		if err != nil {
			t.Fatalf("parse test network %q: %v", value, err)
		}
		network.IP = ip
		return network
	}
	interfaces := []net.Interface{
		{Name: "eth0", Index: 1, Flags: net.FlagUp},
		{Name: "lo", Index: 2, Flags: net.FlagUp | net.FlagLoopback},
		{Name: "down0", Index: 3},
		{Name: "wlan0", Index: 4, Flags: net.FlagUp},
	}
	byIndex := map[int][]net.Addr{
		1: {addr("192.168.1.20/24"), addr("192.168.1.20/24"), addr("169.254.1.2/16")},
		2: {addr("127.0.0.1/8")},
		3: {addr("192.168.1.30/24")},
		4: {addr("192.168.1.10/24")},
	}
	got := collectCustomInboundShareAddresses(interfaces, func(iface net.Interface) ([]net.Addr, error) {
		return byIndex[iface.Index], nil
	})
	want := []CustomInboundShareAddress{
		{InterfaceName: "eth0", IP: "192.168.1.20"},
		{InterfaceName: "wlan0", IP: "192.168.1.10"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("share addresses = %+v, want %+v", got, want)
	}
}

func shareAddressResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}
