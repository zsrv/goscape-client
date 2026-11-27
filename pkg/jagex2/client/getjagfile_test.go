package client

import (
	"bytes"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform"
)

// TestGetJagFileRevalidatesDownload: getJagFile stores what it downloaded
// and then checks its CRC against the checksum it asked for; on a mismatch
// it drops the data, counts the failure and requests the archive again after
// the retry countdown (Client.java:2371-2388, 2402-2423 @01f1608). The Go
// port, carried over from rev-225 whose loadArchive has no such check,
// accepted the first body whatever it was. Checked by READING the Java; the
// Go side is run here: the server answers twice with an archive whose CRC is
// wrong and then with the right one.
func TestGetJagFileRevalidatesDownload(t *testing.T) {
	t.Cleanup(pix2d.Reset)
	prevBackend, prevTick, prevBase := platform.Active, jagRetryTick, clientextras.OndemandBaseURL
	prevLoad, prevSave := jagCacheLoad, jagCacheSave
	platform.Active = &countingBackend{}
	jagRetryTick = time.Millisecond
	var saved [][]byte
	jagCacheLoad = func(string) []byte { return nil }
	jagCacheSave = func(_ string, b []byte) { saved = append(saved, b) }
	t.Cleanup(func() {
		platform.Active, jagRetryTick, clientextras.OndemandBaseURL = prevBackend, prevTick, prevBase
		jagCacheLoad, jagCacheSave = prevLoad, prevSave
	})

	// The smallest JAG archive: sizes 3/3 (stored, not compressed), file
	// count 0, one filler byte.
	good, bad := []byte{0, 0, 3, 0, 0, 3, 0, 0, 1}, []byte{0, 0, 3, 0, 0, 3, 0, 0, 2}
	crc := int(crc32.ChecksumIEEE(good))

	var mu sync.Mutex
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		k := requests
		mu.Unlock()
		if k <= 2 {
			_, _ = w.Write(bad)
			return
		}
		_, _ = w.Write(good)
	}))
	t.Cleanup(srv.Close)
	clientextras.OndemandBaseURL = srv.URL

	c := NewClient()
	c.ScreenWidth, c.ScreenHeight = 789, 532
	jag := c.GetJagFile("audit test archive", crc, "audit244-revalidate-test", 25)
	if jag == nil {
		t.Fatal("GetJagFile returned nil")
	}
	mu.Lock()
	defer mu.Unlock()
	if requests != 3 {
		t.Errorf("archive requested %d times, want 3 (two CRC mismatches, then the good body)", requests)
	}
	// Java writes every download to the store before validating it.
	if len(saved) != 3 || !bytes.Equal(saved[0], bad) || !bytes.Equal(saved[1], bad) || !bytes.Equal(saved[2], good) {
		t.Errorf("stored %d bodies, want bad, bad, good (the store write precedes the CRC check)", len(saved))
	}
}
