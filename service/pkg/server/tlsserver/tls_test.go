package tlsserver

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestServeKeepsHTTPWhenHTTPSIsDisabled(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "http-ready")
	})}
	serveDone := make(chan error, 1)
	go func() { serveDone <- Serve(server, listener, Options{}) }()

	client := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{Proxy: nil}}
	response, err := client.Get("http://" + listener.Addr().String())
	if err != nil {
		_ = server.Close()
		t.Fatalf("HTTP request failed: %v", err)
	}
	body, readErr := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if readErr != nil {
		t.Fatal(readErr)
	}
	if response.StatusCode != http.StatusOK || string(body) != "http-ready" {
		t.Fatalf("HTTP response = %d %q", response.StatusCode, body)
	}
	if err := server.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-serveDone; err != http.ErrServerClosed {
		t.Fatalf("Serve returned %v, want http.ErrServerClosed", err)
	}
}

func TestGeneratedCertificateIsPersistentAndUsable(t *testing.T) {
	configDir := t.TempDir()
	options := Options{Enabled: true, ConfigDir: configDir}
	first, err := NewConfig(options)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewConfig(options)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.Certificates[0].Certificate[0], second.Certificates[0].Certificate[0]) {
		t.Fatal("generated certificate changed between loads")
	}
	parsed, err := x509.ParseCertificate(first.Certificates[0].Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if parsed.NotAfter.Before(time.Now().AddDate(4, 0, 0)) {
		t.Fatalf("generated certificate expires too soon: %v", parsed.NotAfter)
	}
	if err := parsed.VerifyHostname("localhost"); err != nil {
		t.Fatalf("generated certificate does not cover localhost: %v", err)
	}
	if err := parsed.VerifyHostname("127.0.0.1"); err != nil {
		t.Fatalf("generated certificate does not cover loopback IPv4: %v", err)
	}
	if runtime.GOOS != "windows" {
		keyInfo, err := os.Stat(filepath.Join(configDir, "tls", "server.key"))
		if err != nil {
			t.Fatal(err)
		}
		if keyInfo.Mode().Perm() != 0600 {
			t.Fatalf("private key permissions = %o, want 600", keyInfo.Mode().Perm())
		}
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "https-ready")
	})}
	serveDone := make(chan error, 1)
	go func() { serveDone <- Serve(server, listener, options) }()

	plainResponse, err := (&http.Client{Timeout: 3 * time.Second}).Get("http://" + listener.Addr().String())
	if err != nil {
		_ = server.Close()
		t.Fatalf("plain HTTP probe failed before receiving the HTTPS rejection: %v", err)
	}
	_, _ = io.Copy(io.Discard, plainResponse.Body)
	_ = plainResponse.Body.Close()
	if plainResponse.StatusCode == http.StatusOK || plainResponse.Header.Get("Location") != "" {
		_ = server.Close()
		t.Fatalf("plain HTTP unexpectedly served or redirected: status %d, location %q", plainResponse.StatusCode, plainResponse.Header.Get("Location"))
	}

	client := &http.Client{
		Timeout: 3 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
	response, err := client.Get("https://" + listener.Addr().String())
	if err != nil {
		_ = server.Close()
		t.Fatalf("HTTPS request failed: %v", err)
	}
	body, readErr := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if readErr != nil {
		t.Fatal(readErr)
	}
	if response.StatusCode != http.StatusOK || string(body) != "https-ready" {
		t.Fatalf("HTTPS response = %d %q", response.StatusCode, body)
	}
	if err := server.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-serveDone; err != http.ErrServerClosed {
		t.Fatalf("Serve returned %v, want http.ErrServerClosed", err)
	}
}

func TestNewConfigAcceptsCustomSelfSignedPair(t *testing.T) {
	dir := t.TempDir()
	certPEM, keyPEM, err := generateCertificate()
	if err != nil {
		t.Fatal(err)
	}
	certFile := filepath.Join(dir, "custom.crt")
	keyFile := filepath.Join(dir, "custom.key")
	if err := os.WriteFile(certFile, certPEM, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, keyPEM, 0600); err != nil {
		t.Fatal(err)
	}
	config, err := NewConfig(Options{Enabled: true, CertFile: certFile, KeyFile: keyFile})
	if err != nil {
		t.Fatalf("self-signed custom pair was rejected: %v", err)
	}
	if len(config.Certificates) != 1 {
		t.Fatalf("loaded %d certificates", len(config.Certificates))
	}
}

func TestNewConfigRejectsIncompleteGeneratedOrCustomPair(t *testing.T) {
	dir := t.TempDir()
	if _, err := NewConfig(Options{Enabled: true, CertFile: filepath.Join(dir, "cert.pem")}); err == nil {
		t.Fatal("certificate without key was accepted")
	}
	tlsDir := filepath.Join(dir, "tls")
	if err := os.Mkdir(tlsDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tlsDir, "server.crt"), []byte("partial"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewConfig(Options{Enabled: true, ConfigDir: dir}); err == nil {
		t.Fatal("incomplete certificate pair was silently replaced")
	}
}

func TestNewConfigUsesEmptyExistingTLSDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "tls"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := NewConfig(Options{Enabled: true, ConfigDir: dir}); err != nil {
		t.Fatalf("empty TLS directory prevented automatic certificate generation: %v", err)
	}
}

func TestGeneratedCertificateIsPEM(t *testing.T) {
	certPEM, keyPEM, err := generateCertificate()
	if err != nil {
		t.Fatal(err)
	}
	certBlock, _ := pem.Decode(certPEM)
	keyBlock, _ := pem.Decode(keyPEM)
	if certBlock == nil || certBlock.Type != "CERTIFICATE" || keyBlock == nil || keyBlock.Type != "RSA PRIVATE KEY" {
		t.Fatal("generated certificate or key is not PEM encoded")
	}
}
