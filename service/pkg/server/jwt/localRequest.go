package jwt

import (
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

// IsLocalBrowserRequest checks the socket peer and browser origin signals. It
// deliberately does not use Gin's ClientIP or any forwarded address header.
func IsLocalBrowserRequest(r *http.Request, requireOrigin bool) bool {
	if r == nil || !isLocalIPv4Peer(r.RemoteAddr) || !isLocalAuthority(r.Host, requestScheme(r)) || hasForwardingHeaders(r.Header) {
		return false
	}
	if r.URL == nil || r.URL.IsAbs() || r.URL.Host != "" {
		return false
	}
	scheme := requestScheme(r)

	origin, hasOrigin, ok := oneHeader(r.Header, "Origin")
	if !ok {
		return false
	}
	referrer, hasReferer, ok := oneHeader(r.Header, "Referer")
	if !ok {
		return false
	}
	fetchSite, hasFetchSite, ok := oneHeader(r.Header, "Sec-Fetch-Site")
	if !ok {
		return false
	}
	if hasFetchSite && !strings.EqualFold(fetchSite, "same-origin") {
		return false
	}
	if hasOrigin && !originMatchesRequest(origin, r.Host, scheme, false) {
		return false
	}
	if hasReferer && !originMatchesRequest(referrer, r.Host, scheme, true) {
		return false
	}
	if requireOrigin || isWebSocketRequest(r) {
		return hasOrigin
	}
	return hasOrigin || hasReferer || hasFetchSite
}

func requestScheme(r *http.Request) string {
	if r.TLS != nil {
		return "https"
	}
	return "http"
}

func isWebSocketRequest(r *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket")
}

func isLocalIPv4Peer(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return false
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	return peer == netip.MustParseAddr("127.0.0.1")
}

func isLocalAuthority(authority, scheme string) bool {
	canonical, ok := normalizeLocalAuthority(authority, scheme)
	return ok && canonical != ""
}

func sameLocalAuthority(left, right, scheme string) bool {
	leftCanonical, leftOK := normalizeLocalAuthority(left, scheme)
	rightCanonical, rightOK := normalizeLocalAuthority(right, scheme)
	return leftOK && rightOK && leftCanonical == rightCanonical
}

func normalizeLocalAuthority(authority, scheme string) (string, bool) {
	if authority == "" || strings.TrimSpace(authority) != authority || strings.ContainsAny(authority, "@,/\\?#") {
		return "", false
	}
	host, port, err := net.SplitHostPort(authority)
	if err != nil {
		if strings.HasPrefix(authority, "[") && strings.HasSuffix(authority, "]") {
			host = authority[1 : len(authority)-1]
		} else if strings.Contains(authority, ":") {
			return "", false
		} else {
			host = authority
		}
	}
	canonicalHost := ""
	if strings.EqualFold(host, "localhost") {
		canonicalHost = "localhost"
	} else if ip, parseErr := netip.ParseAddr(host); parseErr == nil && (ip == netip.MustParseAddr("127.0.0.1") || ip == netip.MustParseAddr("::1")) {
		canonicalHost = ip.String()
	} else {
		return "", false
	}
	if port == "" {
		if scheme == "https" {
			port = "443"
		} else if scheme == "http" {
			port = "80"
		} else {
			return "", false
		}
	} else {
		for _, r := range port {
			if r < '0' || r > '9' {
				return "", false
			}
		}
		portNum, parseErr := strconv.Atoi(port)
		if parseErr != nil || portNum < 1 || portNum > 65535 {
			return "", false
		}
		port = strconv.Itoa(portNum)
	}
	return net.JoinHostPort(canonicalHost, port), true
}

func originMatchesRequest(raw, requestHost, scheme string, allowPath bool) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Opaque != "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return false
	}
	if !allowPath && (parsed.Path != "" || parsed.RawPath != "") {
		return false
	}
	if !strings.EqualFold(parsed.Scheme, scheme) || parsed.Host == "" {
		return false
	}
	return sameLocalAuthority(parsed.Host, requestHost, scheme)
}

func oneHeader(headers http.Header, name string) (string, bool, bool) {
	values := headers.Values(name)
	if len(values) == 0 {
		return "", false, true
	}
	if len(values) != 1 || values[0] == "" || strings.TrimSpace(values[0]) != values[0] {
		return "", false, false
	}
	return values[0], true, true
}

func hasForwardingHeaders(headers http.Header) bool {
	for name := range headers {
		lower := strings.ToLower(name)
		if lower == "forwarded" || lower == "via" || strings.HasPrefix(lower, "x-forwarded-") || strings.HasPrefix(lower, "x-original-") {
			return true
		}
		switch lower {
		case "x-real-ip", "x-host", "x-proxyuser-ip",
			"x-client-ip", "x-cluster-client-ip", "true-client-ip", "cf-connecting-ip",
			"cf-visitor", "fly-client-ip", "x-envoy-external-address", "x-forwarded-client-cert":
			return true
		}
	}
	return false
}
