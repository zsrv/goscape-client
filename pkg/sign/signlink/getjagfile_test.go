package signlink_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/client"
	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform/platformtest"
	"github.com/zsrv/goscape-client/pkg/sign/signlink"
)

// TestGetJagFileSignedChecksum drives Client.GetJagFile with the checksum word
// the way Load hands it over — Packet.g4's signed int (Client.java:1524-1526,
// 1542 @2e62978) — against the signlink store and a web server.
//
// Java compares the cached and the downloaded bytes with
// (int) crc32.getValue() (Client.java:2140, 2194) and asks for the archive as
// arg4 + arg1 (Client.java:2155), so a CRC with the top bit set is a negative
// number in both places: a cached copy validates without any request, and an
// uncached one is requested in its signed decimal form. The expected paths
// come from RUNNING the Java expression `"title" + (int) crc32.getValue()`
// (java.util.zip.CRC32, JDK 25) over the two archive bodies below.
//
// The test lives here, not in package client, because GetJagFile reaches its
// cache through the signlink pump, which only this package's tests can give
// an in-memory store.
func TestGetJagFileSignedChecksum(t *testing.T) {
	signlink.StartTestPump()
	t.Cleanup(platformtest.Install())
	t.Cleanup(pix2d.Reset)

	cases := []struct {
		name string
		body []byte // smallest JAG archive: sizes 3/3, file count 0, one filler byte
		crc  uint32 // CRC32 of body
		path string // Java: name + (int) crc
	}{
		{"top bit set", []byte{0, 0, 3, 0, 0, 3, 0, 0, 0}, 3310658013, "-984309283"},
		{"top bit clear", []byte{0, 0, 3, 0, 0, 3, 0, 0, 2}, 727367921, "727367921"},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var paths []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				paths = append(paths, r.URL.Path)
				mu.Unlock()
				_, _ = w.Write(tc.body)
			}))
			t.Cleanup(srv.Close)
			prevBase := clientextras.OndemandBaseURL
			clientextras.OndemandBaseURL = srv.URL
			t.Cleanup(func() { clientextras.OndemandBaseURL = prevBase })

			c := client.NewClient()
			c.ScreenWidth = 789
			c.ScreenHeight = 532
			crc := int(int32(tc.crc)) // what Packet.G4 hands Load

			// GetJagFile retries a failed validation forever, so run it under a
			// deadline.
			get := func(name string) bool {
				done := make(chan bool, 1)
				go func() { done <- c.GetJagFile("test archive", crc, name, 25) != nil }()
				select {
				case ok := <-done:
					return ok
				case <-time.After(5 * time.Second):
					return false
				}
			}

			// Cached: the stored copy validates and no request is made.
			cached := []string{"jagcrc-cached-a", "jagcrc-cached-b"}[i]
			signlink.CacheSave(cached, tc.body)
			if !get(cached) {
				t.Fatal("GetJagFile did not accept the cached archive")
			}
			mu.Lock()
			if len(paths) != 0 {
				t.Errorf("cached archive was requested again: %q", paths)
			}
			mu.Unlock()

			// Not cached: requested as name + signed checksum, then stored.
			fresh := []string{"jagcrc-fresh-a", "jagcrc-fresh-b"}[i]
			if !get(fresh) {
				t.Fatal("GetJagFile did not accept the downloaded archive")
			}
			mu.Lock()
			if want := "/" + fresh + tc.path; !slices.Contains(paths, want) {
				t.Errorf("requested %q, want an archive request for %q", paths, want)
			}
			mu.Unlock()
			if got := signlink.CacheLoad(fresh); !bytes.Equal(got, tc.body) {
				t.Errorf("downloaded archive not stored: %v", got)
			}
		})
	}
}
