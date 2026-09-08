package signlink

import (
	"fmt"
	"net"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
)

func TestResolveWSTarget(t *testing.T) {
	cases := []struct {
		name           string
		hostname, port string
		protocol       string
		wantKind       clientextras.TransportKind
		wantHost       string
		wantPort       int
	}{
		{"http with explicit port", "localhost", "8080", "http:", clientextras.TransportWS, "localhost", 8080},
		{"https default port", "example.com", "", "https:", clientextras.TransportWSS, "example.com", 443},
		{"http default port", "example.com", "", "http:", clientextras.TransportWS, "example.com", 80},
		{"https explicit port", "10.0.0.1", "443", "https:", clientextras.TransportWSS, "10.0.0.1", 443},
		// A non-numeric port (Atoi returns 0) must fall through to the scheme
		// default — this also covers the "<undefined>" string syscall/js emits
		// for a missing location.port, which native tooling can't exercise.
		{"non-numeric port falls back to default", "example.com", "abc", "http:", clientextras.TransportWS, "example.com", 80},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			kind, host, port := resolveWSTarget(c.hostname, c.port, c.protocol)
			if kind != c.wantKind || host != c.wantHost || port != c.wantPort {
				t.Fatalf("got (%v,%q,%d), want (%v,%q,%d)",
					kind, host, port, c.wantKind, c.wantHost, c.wantPort)
			}
		})
	}
}

func TestOpenSocketUsesInProcDialer(t *testing.T) {
	prevTransport, prevDial := clientextras.Transport, clientextras.DialInProc
	t.Cleanup(func() {
		clientextras.Transport, clientextras.DialInProc = prevTransport, prevDial
	})

	client, server := net.Pipe()
	t.Cleanup(func() { _ = client.Close(); _ = server.Close() })

	var gotPort int
	clientextras.Transport = clientextras.TransportInProc
	clientextras.DialInProc = func(port int) (net.Conn, error) {
		gotPort = port
		return client, nil
	}

	conn, err := OpenSocket(43594)
	if err != nil {
		t.Fatalf("OpenSocket: %v", err)
	}
	if conn != client {
		t.Fatal("OpenSocket did not return the dialer's conn")
	}
	if gotPort != 43594 {
		t.Fatalf("dialer got port %d, want 43594", gotPort)
	}
}

// The JAGGRAB socket has no in-process endpoint; the dialer's error must
// reach the caller so the client falls back to HTTP.
func TestOpenSocketPropagatesInProcDialerError(t *testing.T) {
	prevTransport, prevDial := clientextras.Transport, clientextras.DialInProc
	t.Cleanup(func() {
		clientextras.Transport, clientextras.DialInProc = prevTransport, prevDial
	})

	clientextras.Transport = clientextras.TransportInProc
	clientextras.DialInProc = func(port int) (net.Conn, error) {
		return nil, fmt.Errorf("no in-process endpoint for port %d", port)
	}

	if _, err := OpenSocket(43595); err == nil {
		t.Fatal("OpenSocket(43595) = nil error, want the dialer's error")
	}
}

func TestOpenSocketInProcWithoutDialerErrors(t *testing.T) {
	prevTransport, prevDial := clientextras.Transport, clientextras.DialInProc
	t.Cleanup(func() {
		clientextras.Transport, clientextras.DialInProc = prevTransport, prevDial
	})

	clientextras.Transport = clientextras.TransportInProc
	clientextras.DialInProc = nil

	if _, err := OpenSocket(43594); err == nil {
		t.Fatal("OpenSocket with nil DialInProc = nil error, want a configuration error")
	}
}
