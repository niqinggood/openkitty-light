package main

import (
	"net"
	"strconv"
	"testing"
)

func TestListenOnAvailablePortUsesNextPort(t *testing.T) {
	occupied, occupiedPort := occupyPortWithFreeSuccessor(t)
	defer occupied.Close()

	listener, addr, err := listenOnAvailablePort(net.JoinHostPort("127.0.0.1", strconv.Itoa(occupiedPort)))
	if err != nil {
		t.Fatalf("listenOnAvailablePort() error = %v", err)
	}
	defer listener.Close()

	wantPort := occupiedPort + 1
	if gotPort := listener.Addr().(*net.TCPAddr).Port; gotPort != wantPort {
		t.Fatalf("listener port = %d, want %d", gotPort, wantPort)
	}
	wantAddr := net.JoinHostPort("127.0.0.1", strconv.Itoa(wantPort))
	if addr != wantAddr {
		t.Fatalf("listen address = %q, want %q", addr, wantAddr)
	}
}

func TestListenOnAvailablePortResolvesDynamicPort(t *testing.T) {
	listener, addr, err := listenOnAvailablePort("127.0.0.1:0")
	if err != nil {
		t.Fatalf("listenOnAvailablePort() error = %v", err)
	}
	defer listener.Close()

	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatalf("SplitHostPort(%q) error = %v", addr, err)
	}
	if port == "0" || port == "" {
		t.Fatalf("listen address contains unresolved port: %q", addr)
	}
}

func TestListenOnAvailablePortRejectsInvalidAddress(t *testing.T) {
	if listener, _, err := listenOnAvailablePort("127.0.0.1"); err == nil {
		listener.Close()
		t.Fatal("listenOnAvailablePort() error = nil, want invalid address error")
	}
}

func TestDisplayURL(t *testing.T) {
	tests := map[string]string{
		":8090":          "http://localhost:8090",
		"0.0.0.0:8091":   "http://localhost:8091",
		"127.0.0.1:8092": "http://127.0.0.1:8092",
		"[::]:8093":      "http://localhost:8093",
		"[::1]:8094":     "http://[::1]:8094",
	}
	for addr, want := range tests {
		t.Run(addr, func(t *testing.T) {
			if got := displayURL(addr); got != want {
				t.Fatalf("displayURL(%q) = %q, want %q", addr, got, want)
			}
		})
	}
}

func occupyPortWithFreeSuccessor(t *testing.T) (net.Listener, int) {
	t.Helper()
	for attempt := 0; attempt < 100; attempt++ {
		occupied, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("reserve occupied port: %v", err)
		}
		port := occupied.Addr().(*net.TCPAddr).Port
		if port == 65535 {
			occupied.Close()
			continue
		}

		next, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port+1)))
		if err != nil {
			occupied.Close()
			continue
		}
		next.Close()
		return occupied, port
	}
	t.Fatal("could not reserve an occupied port with a free successor")
	return nil, 0
}
