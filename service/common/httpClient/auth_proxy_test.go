package httpClient

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/v2rayA/v2rayA/db/configure"
)

func TestBuiltinSocksClientUsesConfiguredAuthentication(t *testing.T) {
	listener := listenForProxyTest(t)
	previous := *configure.GetPortsNotNil()
	ports := configure.Ports{
		Socks5: listener.Addr().(*net.TCPAddr).Port,
		LocalAuthentication: configure.LocalAuthentication{
			Enabled: true, Username: "local-user", Password: "local-pass",
		},
	}
	if err := configure.SetPorts(&ports); err != nil {
		listener.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		listener.Close()
		if err := configure.SetPorts(&previous); err != nil {
			t.Errorf("restore ports: %v", err)
		}
	})

	serverResult := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverResult <- err
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
		var greetingHeader [2]byte
		if _, err := io.ReadFull(conn, greetingHeader[:]); err != nil {
			serverResult <- err
			return
		}
		methods := make([]byte, int(greetingHeader[1]))
		if _, err := io.ReadFull(conn, methods); err != nil {
			serverResult <- err
			return
		}
		if greetingHeader[0] != 0x05 || !containsByte(methods, 0x02) {
			serverResult <- fmt.Errorf("unexpected SOCKS greeting version=%d methods=%v", greetingHeader[0], methods)
			return
		}
		if _, err := conn.Write([]byte{0x05, 0x02}); err != nil {
			serverResult <- err
			return
		}
		var authHeader [2]byte
		if _, err := io.ReadFull(conn, authHeader[:]); err != nil {
			serverResult <- err
			return
		}
		username := make([]byte, int(authHeader[1]))
		if _, err := io.ReadFull(conn, username); err != nil {
			serverResult <- err
			return
		}
		var passwordLength [1]byte
		if _, err := io.ReadFull(conn, passwordLength[:]); err != nil {
			serverResult <- err
			return
		}
		password := make([]byte, int(passwordLength[0]))
		if _, err := io.ReadFull(conn, password); err != nil {
			serverResult <- err
			return
		}
		if authHeader[0] != 0x01 || string(username) != "local-user" || string(password) != "local-pass" {
			serverResult <- fmt.Errorf("unexpected SOCKS credentials: version=%d user=%q password=%q", authHeader[0], username, password)
			return
		}
		if _, err := conn.Write([]byte{0x01, 0x00}); err != nil {
			serverResult <- err
			return
		}
		var requestHeader [4]byte
		if _, err := io.ReadFull(conn, requestHeader[:]); err != nil {
			serverResult <- err
			return
		}
		switch requestHeader[3] {
		case 0x01:
			if _, err := io.CopyN(io.Discard, conn, 6); err != nil {
				serverResult <- err
				return
			}
		case 0x03:
			var n [1]byte
			if _, err := io.ReadFull(conn, n[:]); err != nil {
				serverResult <- err
				return
			}
			if _, err := io.CopyN(io.Discard, conn, int64(n[0])+2); err != nil {
				serverResult <- err
				return
			}
		default:
			serverResult <- fmt.Errorf("unexpected SOCKS address type %d", requestHeader[3])
			return
		}
		if _, err := conn.Write([]byte{0x05, 0x00, 0x00, 0x01, 127, 0, 0, 1, 0, 80}); err != nil {
			serverResult <- err
			return
		}
		reader := bufio.NewReader(conn)
		request, err := http.ReadRequest(reader)
		if err != nil {
			serverResult <- err
			return
		}
		_ = request.Body.Close()
		_, err = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Length: 2\r\nConnection: close\r\n\r\nok")
		serverResult <- err
	}()

	client, err := GetHttpClientWithv2rayAProxy()
	if err != nil {
		t.Fatal(err)
	}
	client.Timeout = 3 * time.Second
	response, err := client.Get("http://example.test/resource")
	if err != nil {
		t.Fatalf("SOCKS request failed: %v; proxy: %v", err, <-serverResult)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %s", response.Status)
	}
	if err := <-serverResult; err != nil {
		t.Fatal(err)
	}
}

func TestBuiltinHTTPProxyClientUsesConfiguredAuthentication(t *testing.T) {
	listener := listenForProxyTest(t)
	previous := *configure.GetPortsNotNil()
	ports := configure.Ports{
		HttpWithPac: listener.Addr().(*net.TCPAddr).Port,
		LocalAuthentication: configure.LocalAuthentication{
			Enabled: true, Username: "local-user", Password: "local-pass",
		},
	}
	if err := configure.SetPorts(&ports); err != nil {
		listener.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		listener.Close()
		if err := configure.SetPorts(&previous); err != nil {
			t.Errorf("restore ports: %v", err)
		}
	})

	serverResult := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverResult <- err
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
		request, err := http.ReadRequest(bufio.NewReader(conn))
		if err != nil {
			serverResult <- err
			return
		}
		wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("local-user:local-pass"))
		if request.Header.Get("Proxy-Authorization") != wantAuth {
			serverResult <- fmt.Errorf("Proxy-Authorization = %q", request.Header.Get("Proxy-Authorization"))
			return
		}
		_, err = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Length: 2\r\nConnection: close\r\n\r\nok")
		serverResult <- err
	}()

	client, err := GetHttpClientWithv2rayAPac()
	if err != nil {
		t.Fatal(err)
	}
	client.Timeout = 3 * time.Second
	response, err := client.Get("http://example.test/resource")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %s", response.Status)
	}
	if err := <-serverResult; err != nil {
		t.Fatal(err)
	}
}

func listenForProxyTest(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return listener
}

func containsByte(values []byte, want byte) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
