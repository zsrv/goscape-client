package client

import (
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform"
)

// TestGetJagFile_RequestsSignedChecksum drives the boot fetch the way Load
// does — getJagChecksums, then getJagFile with the checksum word it parsed —
// and checks the archive path sent to the server.
//
// Java builds the path as arg2 + arg3 with arg3 the int jagChecksum word
// (Client.java:4844 @32f3062), so a CRC with the top bit set is requested in
// its signed decimal form. Four of the eight archives in the 274 cache have
// such a CRC (title -1014372549, media, wordenc, sounds).
//
// The expected paths come from RUNNING the Java expression
// `"title" + (int) crc32.getValue()` (java.util.zip.CRC32, JDK 25) over the
// two archive bodies below.
func TestGetJagFile_RequestsSignedChecksum(t *testing.T) {
	cases := []struct {
		name string
		body []byte // smallest JAG archive: sizes 3/3, file count 0, one filler byte
		crc  uint32 // CRC32 of body
		want string
	}{
		{"top bit set", []byte{0, 0, 3, 0, 0, 3, 0, 0, 0}, 3310658013, "/title-984309283"},
		{"top bit clear", []byte{0, 0, 3, 0, 0, 3, 0, 0, 2}, 727367921, "/title727367921"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(pix2d.Reset)
			prevBackend := platform.Active
			platform.Active = &countingBackend{}
			t.Cleanup(func() { platform.Active = prevBackend })

			// The crc reply: nine checksum words and the word that validates
			// them (Client.java:11223-11233 @32f3062). Word 1 is the title
			// archive's; word 8 must be non-zero or the client retries.
			words := [9]uint32{1, tc.crc, 3, 4, 5, 6, 7, 8, 9}
			reply := make([]byte, 40)
			check := uint32(1234)
			for i, w := range words {
				binary.BigEndian.PutUint32(reply[i*4:], w)
				check = check<<1 + w
			}
			binary.BigEndian.PutUint32(reply[36:], check)

			var mu sync.Mutex
			var paths []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				paths = append(paths, r.URL.Path)
				mu.Unlock()
				if strings.HasPrefix(r.URL.Path, "/crc") {
					_, _ = w.Write(reply)
					return
				}
				_, _ = w.Write(tc.body)
			}))
			t.Cleanup(srv.Close)
			prevBase := clientextras.OndemandBaseURL
			clientextras.OndemandBaseURL = srv.URL
			t.Cleanup(func() { clientextras.OndemandBaseURL = prevBase })

			c := NewClient()
			c.ScreenWidth = 789
			c.ScreenHeight = 532
			c.GetJagChecksums()
			if got, want := c.JagChecksum[1], int(int32(tc.crc)); got != want {
				t.Fatalf("JagChecksum[1] = %d, want %d (Java int)", got, want)
			}
			if jag := c.GetJagFile("title screen", 1, c.JagChecksum[1], "title", 25); jag == nil {
				t.Fatal("GetJagFile returned nil")
			}

			mu.Lock()
			defer mu.Unlock()
			if !slices.Contains(paths, tc.want) {
				t.Errorf("requested %q, want an archive request for %q", paths, tc.want)
			}
		})
	}
}
