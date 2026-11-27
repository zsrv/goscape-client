package client

import (
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform"
	"github.com/zsrv/goscape-client/pkg/sign/signlink"
)

// startSignlinkPump runs signlink's request pump over an in-memory store, once
// per test binary (signlink has no Stop). GetJagFile's cacheload/cachesave
// block until the pump serves them.
var startSignlinkPump = sync.OnceFunc(func() {
	signlink.UseVolatileStore()
	go signlink.StartPriv()
})

// TestGetJagFile_RequestsSignedChecksum drives the boot fetch the way Load
// does — the checksum word parsed with g4 out of the crc reply
// (client.java:5999-6001 @cc3781d), then loadArchive with that word — and
// checks the archive path sent to the server.
//
// Java builds the path as arg2 + arg1 with arg1 the int archiveChecksum word
// (client.java:3066 @cc3781d), so a CRC with the top bit set is requested in
// its signed decimal form. Four of the eight archives in the 225 cache have
// such a CRC (config -1494598746, models, textures, sounds).
//
// The expected paths come from RUNNING the Java expression
// `"title" + (int) crc32.getValue()` (java.util.zip.CRC32, JDK 25) over the
// two archive bodies below.
//
// The second call checks the cached copy: Java compares it with
// (int) crc32.getValue() (client.java:3054), so the archive just saved must be
// accepted without another request.
func TestGetJagFile_RequestsSignedChecksum(t *testing.T) {
	startSignlinkPump()
	cases := []struct {
		name  string
		entry string // cache key; one per case, the store outlives the case
		body  []byte // smallest JAG archive: sizes 3/3, file count 0, one filler byte
		crc   uint32 // CRC32 of body
		want  string
	}{
		{"top bit set", "title", []byte{0, 0, 3, 0, 0, 3, 0, 0, 0}, 3310658013, "/title-984309283"},
		{"top bit clear", "config", []byte{0, 0, 3, 0, 0, 3, 0, 0, 2}, 727367921, "/config727367921"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(pix2d.Reset)
			prevBackend := platform.Active
			platform.Active = &countingBackend{}
			t.Cleanup(func() { platform.Active = prevBackend })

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

			c := NewClient()
			c.ScreenWidth = 789
			c.ScreenHeight = 532

			// One word of the crc reply, read the way Load reads it.
			word := make([]byte, 4)
			binary.BigEndian.PutUint32(word, tc.crc)
			checksum := io.NewPacket(word).G4()
			if want := int(int32(tc.crc)); checksum != want {
				t.Fatalf("checksum word = %d, want %d (Java int)", checksum, want)
			}

			if jag := c.GetJagFile("title screen", checksum, tc.entry, 10); jag == nil {
				t.Fatal("GetJagFile returned nil")
			}
			mu.Lock()
			if !slices.Equal(paths, []string{tc.want}) {
				t.Errorf("requested %q, want one archive request for %q", paths, tc.want)
			}
			mu.Unlock()

			if jag := c.GetJagFile("title screen", checksum, tc.entry, 10); jag == nil {
				t.Fatal("GetJagFile (cached) returned nil")
			}
			mu.Lock()
			if len(paths) != 1 {
				t.Errorf("cached archive was requested again: %q", paths)
			}
			mu.Unlock()
		})
	}
}
