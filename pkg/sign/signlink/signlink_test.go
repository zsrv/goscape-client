//go:build !js

package signlink

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
)

// TestFindCacheDir walks findcachedir's candidates (signlink.java:180-201
// @cc3781d): roots that do not exist are skipped, the store directory is
// created under the first one that does, and getuid then persists a uid there.
// The search is pointed at a temp dir so nothing is left behind.
func TestFindCacheDir(t *testing.T) {
	root := t.TempDir()
	prevRoots := cacheRoots
	t.Cleanup(func() { cacheRoots = prevRoots })
	cacheRoots = []string{filepath.Join(root, "missing") + "/", root + "/", ""}

	dir := FindCacheDir()
	if want := root + "/.file_store_32"; dir != want {
		t.Fatalf("FindCacheDir() = %q, want %q", dir, want)
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		t.Fatalf("store directory not created: %v", err)
	}
	if again := FindCacheDir(); again != dir {
		t.Fatalf("second FindCacheDir() = %q, want the existing %q", again, dir)
	}

	uid := GetUID(dir)
	if raw, err := os.ReadFile(filepath.Join(dir, "uid.dat")); err != nil || len(raw) != 4 {
		t.Fatalf("uid.dat: %d bytes, err %v; want 4 bytes", len(raw), err)
	}
	if again := GetUID(dir); again != uid {
		t.Fatalf("GetUID not stable: %d then %d", uid, again)
	}
}

func TestOpenSocket(t *testing.T) {
	t.Run("connects to a listening port and round-trips one byte", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		t.Cleanup(func() { _ = ln.Close() })

		_, portStr, err := net.SplitHostPort(ln.Addr().String())
		if err != nil {
			t.Fatalf("split host/port: %v", err)
		}
		port, err := strconv.Atoi(portStr)
		if err != nil {
			t.Fatalf("parse port: %v", err)
		}

		accepted := make(chan net.Conn, 1)
		go func() {
			c, err := ln.Accept()
			if err != nil {
				t.Errorf("accept: %v", err)
				close(accepted)
				return
			}
			accepted <- c
		}()

		prev := clientextras.Host
		clientextras.Host = "127.0.0.1"
		t.Cleanup(func() { clientextras.Host = prev })

		conn, err := OpenSocket(port)
		if err != nil {
			t.Fatalf("OpenSocket: %v", err)
		}
		t.Cleanup(func() { _ = conn.Close() })

		var server net.Conn
		select {
		case server = <-accepted:
			if server == nil {
				t.Fatal("accept failed")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("server never accepted")
		}
		t.Cleanup(func() { _ = server.Close() })

		if _, err := conn.Write([]byte{0x42}); err != nil {
			t.Fatalf("client write: %v", err)
		}
		buf := make([]byte, 1)
		if err := server.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
			t.Fatalf("set deadline: %v", err)
		}
		if _, err := server.Read(buf); err != nil {
			t.Fatalf("server read: %v", err)
		}
		if buf[0] != 0x42 {
			t.Fatalf("round-trip byte = %#x, want 0x42", buf[0])
		}
	})

	t.Run("returns an error when dialing a port that isn't listening", func(t *testing.T) {
		// Grab a port, then close the listener so the port is (almost certainly)
		// free. Any subsequent dial should be refused.
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		_, portStr, err := net.SplitHostPort(ln.Addr().String())
		if err != nil {
			_ = ln.Close()
			t.Fatalf("split host/port: %v", err)
		}
		port, err := strconv.Atoi(portStr)
		if err != nil {
			_ = ln.Close()
			t.Fatalf("parse port: %v", err)
		}
		_ = ln.Close()

		prev := clientextras.Host
		clientextras.Host = "127.0.0.1"
		t.Cleanup(func() { clientextras.Host = prev })

		conn, err := OpenSocket(port)
		if err == nil {
			_ = conn.Close()
			t.Fatal("OpenSocket succeeded against a closed port; expected error")
		}
	})
}

// TestGetUIDIsSigned: getuid returns readInt() + 1 as a Java int
// (signlink.java:215-217 @cc3781d; READ). Only a uid.dat this client did not
// write holds a value this large — it writes one below 10^8.
func TestGetUIDIsSigned(t *testing.T) {
	for _, tc := range []struct {
		file []byte
		want int
	}{
		{[]byte{0, 0, 0, 41}, 42},
		{[]byte{0x7F, 0xFF, 0xFF, 0xFF}, -2147483648},
		{[]byte{0x80, 0, 0, 0}, -2147483647},
		{[]byte{0xFF, 0xFF, 0xFF, 0xFF}, 0},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "uid.dat"), tc.file, 0o644); err != nil {
			t.Fatal(err)
		}
		if got := GetUID(dir); got != tc.want {
			t.Errorf("GetUID with uid.dat % x = %d, Java %d", tc.file, got, tc.want)
		}
	}
}
