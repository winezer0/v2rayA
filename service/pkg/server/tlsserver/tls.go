package tlsserver

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Options struct {
	Enabled   bool
	ConfigDir string
	CertFile  string
	KeyFile   string
}

// Serve keeps the configured TCP listener and selects HTTP or HTTPS on it.
func Serve(server *http.Server, listener net.Listener, options Options) error {
	if !options.Enabled {
		if options.CertFile != "" || options.KeyFile != "" {
			return fmt.Errorf("TLS certificate paths require HTTPS to be enabled")
		}
		return server.Serve(listener)
	}
	if listener.Addr().Network() == "unix" {
		return fmt.Errorf("HTTPS requires a TCP listener")
	}
	config, err := NewConfig(options)
	if err != nil {
		return err
	}
	server.TLSConfig = config
	return server.ServeTLS(listener, "", "")
}

func NewConfig(options Options) (*tls.Config, error) {
	if !options.Enabled {
		return nil, fmt.Errorf("HTTPS is not enabled")
	}
	certFile, keyFile := options.CertFile, options.KeyFile
	if (certFile == "") != (keyFile == "") {
		return nil, fmt.Errorf("TLS certificate and key files must be configured together")
	}
	if certFile == "" {
		var err error
		certFile, keyFile, err = certificateFiles(options.ConfigDir)
		if err != nil {
			return nil, err
		}
	}
	certificate, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("load TLS certificate and key: %w", err)
	}
	return &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{certificate},
	}, nil
}

func certificateFiles(configDir string) (string, string, error) {
	if strings.TrimSpace(configDir) == "" {
		return "", "", fmt.Errorf("configuration directory is required to store the generated TLS certificate")
	}
	tlsDir := filepath.Join(configDir, "tls")
	certFile := filepath.Join(tlsDir, "server.crt")
	keyFile := filepath.Join(tlsDir, "server.key")

	certExists, certErr := regularFileExists(certFile)
	keyExists, keyErr := regularFileExists(keyFile)
	if certErr != nil || keyErr != nil {
		return "", "", fmt.Errorf("inspect generated TLS certificate: %w", errors.Join(certErr, keyErr))
	}
	if certExists && keyExists {
		return certFile, keyFile, nil
	}
	if certExists || keyExists {
		return "", "", fmt.Errorf("generated TLS certificate is incomplete in %s", tlsDir)
	}
	if info, err := os.Lstat(tlsDir); err == nil {
		if !info.IsDir() {
			return "", "", fmt.Errorf("TLS certificate path is not a directory: %s", tlsDir)
		}
		entries, err := os.ReadDir(tlsDir)
		if err != nil {
			return "", "", fmt.Errorf("inspect TLS directory %s: %w", tlsDir, err)
		}
		if len(entries) != 0 {
			return "", "", fmt.Errorf("TLS directory contains files but no complete generated certificate: %s", tlsDir)
		}
		if err := os.Remove(tlsDir); err != nil && !os.IsNotExist(err) {
			certExists, certErr = regularFileExists(certFile)
			keyExists, keyErr = regularFileExists(keyFile)
			if certErr == nil && keyErr == nil && certExists && keyExists {
				return certFile, keyFile, nil
			}
			return "", "", fmt.Errorf("replace empty TLS directory %s: %w", tlsDir, err)
		}
	} else if !os.IsNotExist(err) {
		return "", "", fmt.Errorf("inspect TLS directory %s: %w", tlsDir, err)
	}

	if err := os.MkdirAll(configDir, 0750); err != nil {
		return "", "", fmt.Errorf("create configuration directory for TLS certificate: %w", err)
	}
	stageDir, err := os.MkdirTemp(configDir, ".v2raya-tls-")
	if err != nil {
		return "", "", fmt.Errorf("create temporary TLS directory: %w", err)
	}
	stageCert := filepath.Join(stageDir, "server.crt")
	stageKey := filepath.Join(stageDir, "server.key")
	defer func() {
		_ = os.Remove(stageCert)
		_ = os.Remove(stageKey)
		_ = os.Remove(stageDir)
	}()
	if err := os.Chmod(stageDir, 0700); err != nil {
		return "", "", fmt.Errorf("protect temporary TLS directory: %w", err)
	}
	certPEM, keyPEM, err := generateCertificate()
	if err != nil {
		return "", "", err
	}
	if err := writePrivateFile(stageCert, certPEM, 0644); err != nil {
		return "", "", fmt.Errorf("write generated TLS certificate: %w", err)
	}
	if err := writePrivateFile(stageKey, keyPEM, 0600); err != nil {
		return "", "", fmt.Errorf("write generated TLS private key: %w", err)
	}
	if err := os.Rename(stageDir, tlsDir); err != nil {
		// Another process may have installed a complete pair while this one
		// generated its temporary directory.
		certExists, certErr = regularFileExists(certFile)
		keyExists, keyErr = regularFileExists(keyFile)
		if certErr == nil && keyErr == nil && certExists && keyExists {
			return certFile, keyFile, nil
		}
		return "", "", fmt.Errorf("install generated TLS certificate: %w", err)
	}
	return certFile, keyFile, nil
}

func regularFileExists(path string) (bool, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("%s is not a regular file", path)
	}
	return true, nil
}

func writePrivateFile(path string, data []byte, mode os.FileMode) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err = file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err = file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func generateCertificate() ([]byte, []byte, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, fmt.Errorf("generate TLS private key: %w", err)
	}
	serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, nil, fmt.Errorf("generate TLS certificate serial number: %w", err)
	}
	dnsNames, ipAddresses := certificateNames()
	commonName := "localhost"
	if len(dnsNames) > 1 {
		commonName = dnsNames[1]
	}
	now := time.Now()
	template := x509.Certificate{
		SerialNumber:          serialNumber,
		Subject:               pkix.Name{CommonName: commonName},
		NotBefore:             now.Add(-time.Minute),
		NotAfter:              now.AddDate(5, 0, 0),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              dnsNames,
		IPAddresses:           ipAddresses,
	}
	der, err := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	if err != nil {
		return nil, nil, fmt.Errorf("create self-signed TLS certificate: %w", err)
	}
	keyDER := x509.MarshalPKCS1PrivateKey(privateKey)
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: keyDER}), nil
}

func certificateNames() ([]string, []net.IP) {
	dnsNames := []string{"localhost"}
	seenDNS := map[string]struct{}{"localhost": {}}
	if hostname, err := os.Hostname(); err == nil {
		if hostname != "" && net.ParseIP(hostname) == nil {
			if _, exists := seenDNS[hostname]; !exists {
				dnsNames = append(dnsNames, hostname)
				seenDNS[hostname] = struct{}{}
			}
		}
	}

	ipAddresses := []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}
	seenIPs := map[string]struct{}{"127.0.0.1": {}, "::1": {}}
	interfaceAddresses, err := net.InterfaceAddrs()
	if err != nil {
		return dnsNames, ipAddresses
	}
	for _, address := range interfaceAddresses {
		var ip net.IP
		switch value := address.(type) {
		case *net.IPNet:
			ip = value.IP
		case *net.IPAddr:
			ip = value.IP
		}
		if ip == nil || ip.IsUnspecified() || ip.IsMulticast() {
			continue
		}
		canonical := ip.String()
		if _, exists := seenIPs[canonical]; exists {
			continue
		}
		ipAddresses = append(ipAddresses, append(net.IP(nil), ip...))
		seenIPs[canonical] = struct{}{}
	}
	return dnsNames, ipAddresses
}
