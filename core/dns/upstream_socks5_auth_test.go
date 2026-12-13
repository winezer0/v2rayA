package dns

import (
	"bytes"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func TestSocks5ConnectSupportsOptionalUsernamePassword(t *testing.T) {
	for _, tt := range []struct {
		name     string
		username string
		password string
		method   byte
	}{
		{name: "no auth", method: 0x00},
		{name: "username and password", username: "local-user", password: "p@ss word", method: 0x02},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client, server := net.Pipe()
			defer client.Close()
			defer server.Close()
			_ = client.SetDeadline(time.Now().Add(2 * time.Second))
			serverResult := make(chan error, 1)
			go func() {
				defer server.Close()
				var greeting [3]byte
				if _, err := io.ReadFull(server, greeting[:]); err != nil {
					serverResult <- err
					return
				}
				if !bytes.Equal(greeting[:], []byte{0x05, 0x01, tt.method}) {
					serverResult <- io.ErrUnexpectedEOF
					return
				}
				if _, err := server.Write([]byte{0x05, tt.method}); err != nil {
					serverResult <- err
					return
				}
				if tt.method == 0x02 {
					var authHeader [2]byte
					if _, err := io.ReadFull(server, authHeader[:]); err != nil {
						serverResult <- err
						return
					}
					if authHeader[0] != 0x01 {
						serverResult <- io.ErrUnexpectedEOF
						return
					}
					username := make([]byte, int(authHeader[1]))
					if _, err := io.ReadFull(server, username); err != nil {
						serverResult <- err
						return
					}
					var passwordLength [1]byte
					if _, err := io.ReadFull(server, passwordLength[:]); err != nil {
						serverResult <- err
						return
					}
					password := make([]byte, int(passwordLength[0]))
					if _, err := io.ReadFull(server, password); err != nil {
						serverResult <- err
						return
					}
					if string(username) != tt.username || string(password) != tt.password {
						serverResult <- io.ErrUnexpectedEOF
						return
					}
					if _, err := server.Write([]byte{0x01, 0x00}); err != nil {
						serverResult <- err
						return
					}
				}
				var request [10]byte
				if _, err := io.ReadFull(server, request[:]); err != nil {
					serverResult <- err
					return
				}
				if !bytes.Equal(request[:], []byte{0x05, 0x01, 0x00, 0x01, 1, 1, 1, 1, 0, 53}) {
					serverResult <- io.ErrUnexpectedEOF
					return
				}
				_, err := server.Write([]byte{0x05, 0x00, 0x00, 0x01, 127, 0, 0, 1, 0, 53})
				serverResult <- err
			}()

			if err := socks5Connect(client, "1.1.1.1:53", tt.username, tt.password); err != nil {
				t.Fatal(err)
			}
			if err := <-serverResult; err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestParseSocks5ProxyAddressDecodesAndRedactsCredentials(t *testing.T) {
	proxy, err := parseSocks5ProxyAddress("socks5://user%40name:p%3Aa%3Fss@127.0.0.1:20170")
	if err != nil {
		t.Fatal(err)
	}
	if proxy.address != "127.0.0.1:20170" || proxy.username != "user@name" || proxy.password != "p:a?ss" {
		t.Fatalf("parsed proxy = %+v", proxy)
	}
	if redacted := redactSocks5ProxyAddress("socks5://user:secret@127.0.0.1:20170"); redacted != "127.0.0.1:20170" {
		t.Fatalf("redacted proxy address = %q", redacted)
	} else if strings.Contains(redacted, "secret") {
		t.Fatalf("redacted address contains password: %q", redacted)
	}
	if plain, err := parseSocks5ProxyAddress("127.0.0.1:20170"); err != nil || plain.address != "127.0.0.1:20170" || plain.username != "" {
		t.Fatalf("plain proxy = %+v, err=%v", plain, err)
	}
}

func TestSocks5ConnectRejectsAuthenticationFailure(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	go func() {
		var greeting [3]byte
		_, _ = io.ReadFull(server, greeting[:])
		_, _ = server.Write([]byte{0x05, 0x02})
		var auth []byte = make([]byte, 1)
		_, _ = io.ReadFull(server, auth)
		if auth[0] == 0x01 {
			var usernameLength [1]byte
			_, _ = io.ReadFull(server, usernameLength[:])
			usernameAndPass := make([]byte, int(usernameLength[0])+1)
			_, _ = io.ReadFull(server, usernameAndPass)
			if len(usernameAndPass) > 0 {
				passwordLength := int(usernameAndPass[len(usernameAndPass)-1])
				_, _ = io.CopyN(io.Discard, server, int64(passwordLength))
			}
			_, _ = server.Write([]byte{0x01, 0x01})
		}
	}()

	if err := socks5Connect(client, "1.1.1.1:53", "user", "bad"); err == nil || !strings.Contains(err.Error(), "authentication failed") {
		t.Fatalf("authentication error = %v", err)
	}
}
