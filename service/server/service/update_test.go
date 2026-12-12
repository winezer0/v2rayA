package service

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type updateTransport func(*http.Request) (*http.Response, error)

func (f updateTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCheckUpdateUsesGitHubReleases(t *testing.T) {
	releases := `[
		{"tag_name":"v2.5.18-beta.2","prerelease":true},
		{"tag_name":"v2.5.18","prerelease":false},
		{"tag_name":"v2.5.19-beta.1","prerelease":true},
		{"tag_name":"v9.0.0","prerelease":false,"draft":true}
	]`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/releases" || r.URL.Query().Get("per_page") != "100" {
			t.Errorf("unexpected GitHub API request: %s", r.URL.String())
		}
		if r.Header.Get("Accept") != "application/vnd.github+json" || r.Header.Get("User-Agent") == "" {
			t.Errorf("missing GitHub API headers: %v", r.Header)
		}
		_, _ = w.Write([]byte(releases))
	}))
	defer server.Close()

	tests := []struct {
		name       string
		current    string
		wantNew    bool
		wantRemote string
	}{
		{name: "beta follows beta channel", current: "2.5.18-beta.1", wantNew: true, wantRemote: "v2.5.19-beta.1"},
		{name: "stable does not follow beta channel", current: "2.5.18", wantNew: false, wantRemote: "v2.5.18"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotNew, gotVersion, err := checkUpdate(server.Client(), server.URL+"/releases?per_page=100", test.current)
			if err != nil {
				t.Fatal(err)
			}
			if gotNew != test.wantNew || gotVersion != test.wantRemote {
				t.Fatalf("checkUpdate() = (%v, %q), want (%v, %q)", gotNew, gotVersion, test.wantNew, test.wantRemote)
			}
		})
	}
}

func TestCheckUpdateRejectsGitHubAPIErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rate limited", http.StatusForbidden)
	}))
	defer server.Close()

	_, _, err := checkUpdate(server.Client(), server.URL, "2.5.18")
	if err == nil || !strings.Contains(err.Error(), "403 Forbidden") {
		t.Fatalf("checkUpdate() error = %v, want GitHub API status error", err)
	}
}
