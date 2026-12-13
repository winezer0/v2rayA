package service

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

type shareAddressRoundTripper func(*http.Request) (*http.Response, error)

func (roundTrip shareAddressRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return roundTrip(req)
}

func TestFetchCustomInboundPublicIPQueriesProvidersConcurrentlyAndCancelsLosers(t *testing.T) {
	if publicIPRequestTimeout != 10*time.Second {
		t.Fatalf("provider timeout = %v, want 10s", publicIPRequestTimeout)
	}
	providers := []publicIPProvider{
		{name: "invalid", url: "https://invalid.test/ip", ipField: "ip"},
		{name: "winner", url: "https://winner.test/ip", ipField: "ip"},
		{name: "slow", url: "https://slow.test/ip", ipField: "ip"},
	}
	type providerStart struct {
		host        string
		hasDeadline bool
		deadline    time.Time
	}
	started := make(chan providerStart, len(providers))
	invalidReturned := make(chan struct{}, 1)
	releaseWinner := make(chan struct{})
	var releaseOnce sync.Once
	releaseWinnerRequest := func() { releaseOnce.Do(func() { close(releaseWinner) }) }
	t.Cleanup(releaseWinnerRequest)
	cancelled := make(chan string, len(providers))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client := &http.Client{Transport: shareAddressRoundTripper(func(req *http.Request) (*http.Response, error) {
		deadline, hasDeadline := req.Context().Deadline()
		started <- providerStart{host: req.URL.Host, hasDeadline: hasDeadline, deadline: deadline}
		switch req.URL.Host {
		case "invalid.test":
			invalidReturned <- struct{}{}
			return shareAddressResponse(http.StatusOK, `{"ip":"10.0.0.1"}`), nil
		case "winner.test":
			select {
			case <-releaseWinner:
				return shareAddressResponse(http.StatusOK, `{"ip":"8.8.8.8"}`), nil
			case <-req.Context().Done():
				cancelled <- req.URL.Host
				return nil, req.Context().Err()
			}
		default:
			<-req.Context().Done()
			cancelled <- req.URL.Host
			return nil, req.Context().Err()
		}
	})}
	type result struct {
		ip  string
		err error
	}
	done := make(chan result, 1)
	go func() {
		ip, err := fetchCustomInboundPublicIP(ctx, client, providers)
		done <- result{ip: ip, err: err}
	}()

	startedHosts := make(map[string]bool, len(providers))
	for range len(providers) {
		select {
		case request := <-started:
			if !request.hasDeadline || !request.deadline.After(time.Now()) {
				t.Errorf("provider %q has no active request deadline", request.host)
			}
			startedHosts[request.host] = true
		case <-time.After(time.Second):
			t.Fatalf("only %d providers started before timeout", len(startedHosts))
		}
	}
	for _, provider := range providers {
		host := strings.TrimPrefix(provider.url, "https://")
		host = strings.SplitN(host, "/", 2)[0]
		if !startedHosts[host] {
			t.Errorf("provider %q did not start with the others", provider.name)
		}
	}
	<-invalidReturned
	select {
	case got := <-done:
		t.Fatalf("query returned after only an invalid IP: %+v", got)
	case <-time.After(50 * time.Millisecond):
	}

	releaseWinnerRequest()
	select {
	case got := <-done:
		if got.err != nil {
			t.Fatal(got.err)
		}
		if got.ip != "8.8.8.8" {
			t.Fatalf("public IP = %q, want 8.8.8.8", got.ip)
		}
	case <-time.After(time.Second):
		t.Fatal("query did not return the first valid public IP")
	}
	select {
	case host := <-cancelled:
		if host != "slow.test" {
			t.Fatalf("cancelled provider = %q, want slow.test", host)
		}
	case <-time.After(time.Second):
		t.Fatal("remaining provider request was not cancelled")
	}
}

func TestFetchCustomInboundPublicIPReturnsErrorWhenAllProvidersFail(t *testing.T) {
	providers := []publicIPProvider{
		{name: "ipify", url: "https://ipify.test/ip", ipField: "ip"},
		{name: "seeip", url: "https://seeip.test/ip", ipField: "ip"},
		{name: "icanhazip", url: "https://icanhazip.test/ip", responseType: publicIPText},
	}
	calls := make(chan string, len(providers))
	client := &http.Client{Transport: shareAddressRoundTripper(func(req *http.Request) (*http.Response, error) {
		calls <- req.URL.Host
		switch req.URL.Host {
		case "ipify.test":
			return shareAddressResponse(http.StatusServiceUnavailable, ""), nil
		case "seeip.test":
			return shareAddressResponse(http.StatusOK, `{"ip":"10.0.0.1"}`), nil
		default:
			return shareAddressResponse(http.StatusOK, "not-an-ip\n"), nil
		}
	})}
	if _, err := fetchCustomInboundPublicIP(context.Background(), client, providers); err == nil {
		t.Fatal("expected all invalid providers to fail")
	}
	gotCalls := make([]string, 0, len(providers))
	for range len(providers) {
		gotCalls = append(gotCalls, <-calls)
	}
	sort.Strings(gotCalls)
	wantCalls := []string{"icanhazip.test", "ipify.test", "seeip.test"}
	if !reflect.DeepEqual(gotCalls, wantCalls) {
		t.Fatalf("provider calls = %v, want %v", gotCalls, wantCalls)
	}
}

func TestPublicIPProvidersAndResponseFormats(t *testing.T) {
	wantNames := []string{"ipify", "seeip", "ipconfig", "ip-api", "PConline", "IP2Location", "ident.me", "icanhazip", "ifconfig.me", "ipinfo"}
	wantURLs := []string{
		"https://api.ipify.org?format=json",
		"https://api.seeip.org/jsonip",
		"https://ipconfig.io/json",
		"http://ip-api.com/json?fields=query",
		"https://whois.pconline.com.cn/ipJson.jsp",
		"https://api.ip2location.io/",
		"https://4.ident.me/json",
		"https://ipv4.icanhazip.com",
		"https://ifconfig.me/ip",
		"https://v4.api.ipinfo.io/ip",
	}
	gotNames := make([]string, len(publicIPProviders))
	for i, provider := range publicIPProviders {
		gotNames[i] = provider.name
		if provider.url != wantURLs[i] {
			t.Errorf("%s URL = %q, want %q", provider.name, provider.url, wantURLs[i])
		}
		var body string
		switch provider.responseType {
		case publicIPJSON:
			body = `{"` + provider.ipField + `":"8.8.8.8"}`
		case publicIPPConlineJSONP:
			body = `if(window.IPCallBack) {IPCallBack({"ip":"8.8.8.8"});}`
		case publicIPText:
			body = "8.8.8.8\n"
		default:
			t.Fatalf("%s has unsupported response type %d", provider.name, provider.responseType)
		}
		response := shareAddressResponse(http.StatusOK, body)
		got, err := parseCustomInboundPublicIP(response, provider)
		_ = response.Body.Close()
		if err != nil {
			t.Errorf("parse %s response: %v", provider.name, err)
		} else if got != "8.8.8.8" {
			t.Errorf("%s IP = %q, want 8.8.8.8", provider.name, got)
		}
	}
	if !reflect.DeepEqual(gotNames, wantNames) {
		t.Fatalf("provider order = %v, want %v", gotNames, wantNames)
	}
}

func TestFetchCustomInboundPublicIPStopsAfterEachProviderFailsOnce(t *testing.T) {
	calls := make(chan string, len(publicIPProviders))
	client := &http.Client{Transport: shareAddressRoundTripper(func(req *http.Request) (*http.Response, error) {
		calls <- req.URL.Host
		return shareAddressResponse(http.StatusServiceUnavailable, ""), nil
	})}
	_, err := fetchCustomInboundPublicIP(context.Background(), client, publicIPProviders)
	if err == nil {
		t.Fatal("expected all providers to fail")
	}
	gotCalls := make([]string, 0, len(publicIPProviders))
	for range len(publicIPProviders) {
		gotCalls = append(gotCalls, <-calls)
	}
	sort.Strings(gotCalls)
	wantCalls := []string{
		"4.ident.me",
		"api.ip2location.io",
		"api.ipify.org",
		"api.seeip.org",
		"ifconfig.me",
		"ip-api.com",
		"ipconfig.io",
		"ipv4.icanhazip.com",
		"v4.api.ipinfo.io",
		"whois.pconline.com.cn",
	}
	if !reflect.DeepEqual(gotCalls, wantCalls) {
		t.Fatalf("provider calls = %v, want each provider once: %v", gotCalls, wantCalls)
	}
}

func TestParsePConlinePublicIPJSONP(t *testing.T) {
	for _, tt := range []struct {
		name string
		body string
		want string
		fail bool
	}{
		{name: "valid", body: `IPCallBack({"ip":"8.8.8.8"});`, want: "8.8.8.8"},
		{name: "PConline conditional wrapper", body: `if(window.IPCallBack) {IPCallBack({"ip":"8.8.8.8"});}`, want: "8.8.8.8"},
		{name: "wrong callback", body: `callback({"ip":"8.8.8.8"});`, fail: true},
		{name: "missing terminator", body: `IPCallBack({"ip":"8.8.8.8"})`, fail: true},
		{name: "unexpected JavaScript", body: `alert(1);IPCallBack({"ip":"8.8.8.8"});`, fail: true},
		{name: "invalid JSON", body: `IPCallBack({invalid});`, fail: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parsePConlinePublicIPJSONP([]byte(tt.body), "ip")
			if (err != nil) != tt.fail {
				t.Fatalf("parsePConlinePublicIPJSONP() error = %v, fail = %v", err, tt.fail)
			}
			if got != tt.want {
				t.Fatalf("parsed IP = %q, want %q", got, tt.want)
			}
		})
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
	if client.Timeout != 0 {
		t.Fatalf("HTTP client timeout = %v, want no client-wide timeout", client.Timeout)
	}
	if transport.TLSHandshakeTimeout != 0 || transport.ResponseHeaderTimeout != 0 {
		t.Fatal("transport phase timeouts should rely on the request context deadline")
	}
	if !transport.DisableKeepAlives {
		t.Fatal("one-shot public IP lookups must not retain keep-alive connections")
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
