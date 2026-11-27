package client

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
)

// jaggrabServer answers one JAGGRAB request on a loopback listener: it reads
// the request line, writes chunks with gap between them, then holds the
// connection open for stall before closing it.
func jaggrabServer(t *testing.T, chunks [][]byte, gap, stall time.Duration) (addr string, request <-chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	req := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		buf := make([]byte, 64)
		n, _ := conn.Read(buf)
		req <- string(buf[:n])
		for _, c := range chunks {
			if _, err := conn.Write(c); err != nil {
				return
			}
			time.Sleep(gap)
		}
		time.Sleep(stall)
	}()
	return ln.Addr().String(), req
}

func useJaggrab(t *testing.T, addr string, timeout time.Duration) *Client {
	t.Helper()
	prevTransport, prevDial, prevTimeout := clientextras.Transport, clientextras.DialInProc, jaggrabReadTimeout
	clientextras.Transport = clientextras.TransportInProc
	var dialled []int
	clientextras.DialInProc = func(port int) (net.Conn, error) {
		dialled = append(dialled, port)
		return net.Dial("tcp", addr)
	}
	jaggrabReadTimeout = timeout
	t.Cleanup(func() {
		clientextras.Transport, clientextras.DialInProc, jaggrabReadTimeout = prevTransport, prevDial, prevTimeout
		if len(dialled) != 1 || dialled[0] != 43595 {
			t.Errorf("dialled ports %v, want [43595]", dialled) // Java: openSocket(43595)
		}
	})
	return &Client{JaggrabEnabled: true}
}

// TestOpenURL_JaggrabTimeoutIsPerRead: Java gives the JAGGRAB socket
// setSoTimeout(10000) (Client.java:6514 @32f3062), which bounds each blocking
// read. A response that keeps arriving must succeed however long it takes in
// total. RUN in Java (JDK 25, loopback): with SO_TIMEOUT 200 ms, readFully of
// five 4-byte chunks sent 80 ms apart succeeded after more than 300 ms.
//
// The port used to set one deadline for the whole exchange, so the same
// transfer failed once it outlasted the timeout.
func TestOpenURL_JaggrabTimeoutIsPerRead(t *testing.T) {
	chunks := [][]byte{{0, 0, 0, 0}, {1, 1, 1, 1}, {2, 2, 2, 2}, {3, 3, 3, 3}, {4, 4, 4, 4}}
	addr, request := jaggrabServer(t, chunks, 80*time.Millisecond, 0)
	c := useJaggrab(t, addr, 200*time.Millisecond)

	r, err := c.OpenURL("crc123")
	if err != nil {
		t.Fatalf("OpenURL: %v (the response kept arriving; only a silent read may time out)", err)
	}
	got, _ := io.ReadAll(r)
	if want := bytes.Join(chunks, nil); !bytes.Equal(got, want) {
		t.Errorf("body = %x, want %x", got, want)
	}
	// Java: ("JAGGRAB /" + arg0 + "\n\n").getBytes() (Client.java:6517).
	if req := <-request; req != "JAGGRAB /crc123\n\n" {
		t.Errorf("request = %q, want %q", req, "JAGGRAB /crc123\n\n")
	}
}

// TestOpenURL_JaggrabSilentReadTimesOut is the other half: a read that gets
// nothing for the timeout fails. RUN in Java: with SO_TIMEOUT 200 ms and the
// server silent for 600 ms after 8 of 20 bytes, readFully threw
// SocketTimeoutException (an IOException, not an EOFException).
func TestOpenURL_JaggrabSilentReadTimesOut(t *testing.T) {
	addr, _ := jaggrabServer(t, [][]byte{{0, 0, 0, 0}, {1, 1, 1, 1}}, 10*time.Millisecond, 600*time.Millisecond)
	c := useJaggrab(t, addr, 200*time.Millisecond)

	if r, err := c.OpenURL("crc123"); err == nil {
		t.Fatalf("OpenURL returned %d bytes, want a timeout error", r.Len())
	}
}
