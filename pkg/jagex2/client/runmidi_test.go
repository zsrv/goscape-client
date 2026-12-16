package client

import (
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/sign/signlink"
)

// TestRunMidi_CachedSignedCRCAndNegativeLength covers the midi loader's two
// g4 words (client.java:2141-2177 @cc3781d), both signed ints in Java:
//
//   - the CRC: a cached file is kept when (int) crc32.getValue() equals the
//     word the server sent (client.java:2145-2146), so one whose CRC has the
//     top bit set must validate and must not be requested again;
//   - the unpacked length at the head of the file: negative here, so Java's
//     `new byte[var6]` (client.java:2176) throws and the midi thread ends. The
//     Go goroutine must end too, without taking the process down.
func TestRunMidi_CachedSignedCRCAndNegativeLength(t *testing.T) {
	startSignlinkPump()

	// FF FF FF FF is the length word -1; the fifth byte is varied until the
	// file's CRC has the top bit set.
	file := []byte{0xFF, 0xFF, 0xFF, 0xFF, 0}
	for crc32.ChecksumIEEE(file)>>31 == 0 {
		file[4]++
	}
	signlink.CacheSave("signedcrc.mid", file)

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write(file)
	}))
	t.Cleanup(srv.Close)
	prevBase := clientextras.OndemandBaseURL
	clientextras.OndemandBaseURL = srv.URL
	t.Cleanup(func() { clientextras.OndemandBaseURL = prevBase })

	c := NewClient()
	c.MidiThreadActive.Store(true)
	// Java: the word as g4() returns it (client.java:9654).
	c.SetMidi(int(int32(crc32.ChecksumIEEE(file))), "signedcrc", len(file))

	done := make(chan struct{})
	go func() {
		defer close(done)
		c.RunMidi() // must return: Java's thread dies on the negative length
	}()
	<-done
	if n := hits.Load(); n != 0 {
		t.Errorf("the cached midi was requested %d time(s); its signed CRC matches, Java keeps it", n)
	}
}
