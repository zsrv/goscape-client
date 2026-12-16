// Package signlink is used for signed Java applets to be able to use the filesystem etc.
// Not used in unsigned mode.
package signlink

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
)

// mu serializes the signlink polling protocol's request setup, mirroring
// the `synchronized` modifier on the Java methods. The polling loop
// (Run) dispatches one request slot per cycle (DNSReq, LoadReq, SaveReq,
// URLReq); without this mutex, two goroutines calling CacheLoad
// concurrently overwrite each other's LoadReq and both readers receive
// the bytes of whichever file the polling loop happened to process.
// Symptom: RunMidi receives the `config` jagfile when it asks for
// `scape_main.mid`.
// Java: signlink (sign/signlink.java) — all protocol methods are
// `static synchronized`, sharing the class monitor.
//
// mu also acts as the memory barrier for the protocol fields below
// (LoadReq/LoadBuf, SaveReq/SaveBuf/SaveLen, URLReq/URLStream,
// DNSReq/DNS, and the Wave/Midi flag fields). The polling goroutine
// (Run) and request-submitting goroutines both take this lock when
// reading or writing those fields. Long I/O operations inside Run
// release the lock and reacquire it before publishing the result.
var mu sync.Mutex

// cond signals state transitions on the protocol fields protected by mu.
// Run.Broadcast()s after clearing a request (LoadReq, SaveReq, URLReq,
// DNSReq); the corresponding caller (CacheLoad, CacheSave, OpenURL)
// Wait()s on cond instead of spin-sleeping. This replaces the Java
// `while (loadreq != null) Thread.sleep(1L)` busy-wait
// (signlink.java:249-254, 262-267, 271-276, 295-300) with a proper
// condition-variable handoff that carries a memory barrier.
var cond = sync.NewCond(&mu)

// slotMu serializes callers contending for the same single-slot request
// fields (LoadReq, SaveReq, URLReq). cond.Wait() drops mu while the
// polling goroutine works, so without an outer serializing mutex a
// second caller could steal the slot after Run clears it but before the
// original caller wakes, causing the wrong LoadBuf/URLStream to be
// returned. Java doesn't need this because its `synchronized` methods
// retain the monitor across `Thread.sleep()`; Go's sync.Cond does not.
var slotMu sync.Mutex

var (
	DNSReq string
	// DNS is Java's `dns`, null until the first dnslookup (signlink.java:27,
	// 246-249 @32f3062). Its one reader concatenates it — "You last logged in
	// ... from: " + signlink.dns (Client.java:2516) — which Java renders as
	// "null" when LAST_LOGIN_INFO arrived while a modal was open and no
	// lookup was made (Client.java:7908). Nothing tests it for null, so the
	// text Java prints is held here.
	DNS       string = "null"
	LoadReq   string
	LoadBuf   []byte
	SaveReq   string
	SaveBuf   []byte
	URLReq    string
	URLStream []byte // this was DataInputStream in java
	LoopRate  int    = 50
	// Midi is the single-slot audio command: "" (no command), "stop",
	// "voladjust", or "play" (track bytes pending in MidiData). Latest write
	// wins — exactly Java's lone `midi` field, where a command can clobber a
	// pending track and vice versa.
	// Java: midi = null (signlink.java:37 @176a85f; the 244 deob's "none"
	// sentinel became null at 245.2 — Go's "" stands in for both); "play"
	// stands in for the jingle<pos>.mid path of the disk protocol
	// (SignLink.java:179-182), which the Go port replaces with in-memory bytes.
	Midi string
	// MidiData holds the pending track bytes when Midi == "play".
	MidiData    []byte
	Save        string
	ReportError bool = true
	ErrorName   string
	MidiFade    int
	// MidiVol holds the published music volume. 245.2 drops the 244
	// initializer (= 96 linear): the zero default is 0 centibels = full
	// volume. Java: midivol (signlink.java:51 @176a85f).
	MidiVol int
	SaveLen int
	//ThreadLiveID  int // not needed in go
	UID int
	// WaveVol holds the published SFX volume; like MidiVol, 245.2 drops the
	// 244 initializer (= 96) — zero default = 0 cB = full volume.
	// Java: wavevol (signlink.java:63 @176a85f).
	WaveVol int
	//MainApp Applet
	//SocketIP net.IPAddr // not needed in go
	SunJava bool
	// StoreID selects the .file_store_<id> disk cache directory; clamped to
	// 32..34 by storeDirName. Set from the -store-id flag at boot, before
	// StartPriv brings the store up. Java: storeid (SignLink.java:19),
	// settable on the applet loader. The browser build's IndexedDB store
	// does not use it.
	StoreID int = 32
)

// ClientVersion is the game revision this client speaks. 245.2 made the
// Java field final (it was a plain static at 244), so it ports as a const.
// The main banner prints it; the login handshake bytes stay literals,
// matching Java (p1(255)+p2(274), Client.java:3586-3587 @32f3062).
// Java 274's clientversion (signlink.java @32f3062) is a dead uninitialized
// field — the deob constant-folded the literal into every use site. Go keeps
// the named constant as an intentional deviation.
const ClientVersion = 274

type SignLink struct {
}

// StartPriv enters the polling loop.
//
// Java: startpriv (sign/signlink.java:80-105) seeds threadliveid, clears the
// request fields, and then spins `while (!active) Thread.sleep(50)` so no
// caller can submit a request before run() finishes initializing. The
// `active` lifecycle flag, the threadliveid stale-instance re-entrancy guard,
// the explicit field-clearing, and the !active early-return-null paths in
// cacheload/cachesave/reporterror are INTENTIONALLY NOT PORTED: they exist to
// coordinate restarts of the signed applet's privileged thread, which has no
// analog in this single-shot standalone process (the loop never terminates and
// is never restarted — see pkg/jagex2/launch/launch.go:107). The request fields are
// zero-valued ("") at program start, so there is nothing to clear; clearing
// them here would in fact be unsafe, since StartPriv runs in its own
// goroutine (see pkg/jagex2/launch/launch.go:107) and a caller submitting
// a request concurrently with startup could have it wiped out by the reset. The
// mu/cond handoff already orders submissions safely: a request issued before
// Run's loop spins up simply waits on cond and is serviced once Run reaches
// it (benign) rather than returning null — which here would be worse,
// reading as a spurious cache miss.
func StartPriv() {
	Run()
}

// Run is the polling goroutine. It owns the I/O side of every request
// slot: it reads requests under mu, performs the I/O without holding mu
// (so submissions are not blocked on slow disk/network), then reacquires
// mu to publish results and clear the request, broadcasting cond so any
// goroutine waiting in CacheLoad/CacheSave/OpenURL wakes up.
//
// Java: signlink.run() (sign/signlink.java:107-178).
func Run() {
	uid := store.uid()
	mu.Lock()
	UID = uid
	mu.Unlock()

	for {
		mu.Lock()
		dnsReq := DNSReq
		loadReq := LoadReq
		saveReq := SaveReq
		saveBuf := SaveBuf
		saveLen := SaveLen
		urlReq := URLReq
		loopRate := LoopRate
		mu.Unlock()

		switch {
		case dnsReq != "":
			// Java: sign/signlink.java:127-131 —
			//   try { dns = InetAddress.getByName(dnsreq).getHostName(); }
			//   catch (Exception) { dns = "unknown"; }
			// getByName(x).getHostName() has two distinct paths:
			//   - x is an IP literal: getByName parses it (never throws) and
			//     getHostName does a REVERSE lookup, returning the PTR name or,
			//     on failure, the IP text itself.
			//   - x is a hostname: getByName FORWARD-resolves it (throwing
			//     UnknownHostException -> "unknown" if unresolvable) and
			//     getHostName returns the original (cached) host string.
			// The sole caller passes jstring.FormatIPv4(...) (an IP literal), so
			// the IP branch is taken in practice; the hostname branch restores
			// the "unknown" sentinel for parity completeness.
			var resolved string
			if net.ParseIP(dnsReq) != nil {
				names, err := net.LookupAddr(dnsReq)
				if err == nil && len(names) > 0 {
					resolved = strings.TrimSuffix(names[0], ".")
				} else {
					resolved = dnsReq
				}
			} else if _, err := net.LookupHost(dnsReq); err != nil {
				resolved = "unknown" // Java: catch -> UnknownHostException path
			} else {
				resolved = dnsReq // getHostName returns the cached input host
			}
			mu.Lock()
			DNS = resolved
			DNSReq = ""
			cond.Broadcast()
			mu.Unlock()
		case loadReq != "":
			buf := store.load(loadReq)
			mu.Lock()
			LoadBuf = buf
			LoadReq = ""
			cond.Broadcast()
			mu.Unlock()
		case saveReq != "":
			if saveBuf != nil {
				store.save(saveReq, saveBuf[0:saveLen])
			}
			mu.Lock()
			SaveReq = ""
			cond.Broadcast()
			mu.Unlock()
		case urlReq != "":
			// Java: signlink.openurl dispatches to applet.getCodeBase() (signlink.java).
			// Go is always standalone, so we construct the URL inline against the
			// configured port offset.
			resp, err := clientextras.HTTPClient.Get(urlBase() + "/" + urlReq)
			var body []byte
			if err == nil {
				// Java: URL.openStream() throws on non-2xx; the catch block
				// sets urlstream = null. http.Get does NOT error on 4xx/5xx
				// (it returns a response with the error body), so we must
				// reject non-2xx explicitly to match Java.
				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					b, readErr := io.ReadAll(resp.Body)
					if readErr != nil {
						log.Printf("signlink: failed to read response body: %v", readErr)
					} else {
						body = b
					}
				} else {
					log.Printf("signlink: openurl %s: HTTP %d", urlReq, resp.StatusCode)
				}
				_ = resp.Body.Close()
			}
			mu.Lock()
			URLStream = body
			URLReq = ""
			cond.Broadcast()
			mu.Unlock()
		}

		time.Sleep(time.Duration(loopRate) * time.Millisecond)
	}
}

// GetHash is Java's signlink.gethash: a base-37 hash of the first 12 chars
// (case-insensitive). It was the file-store key derivation, but CacheLoad/
// CacheSave now key by the plain name (see the DEVIATION note there), so this
// is no longer used for caching. Retained as a faithful port of the Java
// algorithm; remove if a future cleanup wants it gone.
func GetHash(arg0 string) int64 {
	// Java: arg0.trim() strips only chars <= U+0020 (not all Unicode whitespace
	// like strings.TrimSpace), and charAt iterates UTF-16 code units, not bytes.
	// Iterate runes over the Java-equivalent trim so a non-ASCII resource name
	// would hash the same as the Java client (dead today; GetHash has no callers).
	var5 := []rune(strings.TrimFunc(arg0, func(r rune) bool { return r <= ' ' }))
	var1 := int64(0)
	for i := 0; i < len(var5) && i < 12; i++ {
		var4 := var5[i]
		var1 *= 37
		if var4 >= 'A' && var4 <= 'Z' {
			var1 += int64(var4) + 1 - 65
		} else if var4 >= 'a' && var4 <= 'z' {
			var1 += int64(var4) + 1 - 97
		} else if var4 >= '0' && var4 <= '9' {
			var1 += int64(var4) + 27 - 48
		}
	}
	return var1
}

// CacheLoad submits a LoadReq to the polling goroutine and blocks until
// Run clears it. The mu/cond pair replaces the Java
// `while (loadreq != null) Thread.sleep(1L)` busy-wait
// (signlink.java:249-254) with a condition-variable handoff that also
// supplies the memory barrier the spin loop lacked.
//
// slotMu serializes callers so that exactly one CacheLoad is in flight
// at a time. Without it, cond.Wait() would drop mu and let a second
// caller steal the LoadReq slot before the first observed LoadBuf,
// returning the wrong file's bytes.
func CacheLoad(arg0 string) []byte {
	slotMu.Lock()
	defer slotMu.Unlock()
	mu.Lock()
	defer mu.Unlock()
	// DEVIATION from Java: the original signlink hashes the resource name via
	// GetHash and keys the file store by the decimal hash (Client-Java does the
	// same). We use the plain name as the key instead — readable cache keys
	// matching the Client-TS browser client, easy to inspect in IndexedDB and
	// on disk. Java: cacheload set loadreq = String.valueOf(gethash(name)).
	LoadReq = arg0
	for LoadReq != "" {
		cond.Wait()
	}
	return LoadBuf
}

// CacheSave is the dual of CacheLoad on the SaveReq slot.
// Java: signlink.java:258-277.
func CacheSave(arg0 string, arg1 []byte) {
	slotMu.Lock()
	defer slotMu.Unlock()
	mu.Lock()
	defer mu.Unlock()
	if len(arg1) > 2000000 {
		return
	}
	for SaveReq != "" {
		cond.Wait()
	}
	SaveLen = len(arg1)
	SaveBuf = arg1
	// DEVIATION from Java: plain name as the key, not GetHash. See CacheLoad.
	SaveReq = arg0
	for SaveReq != "" {
		cond.Wait()
	}
}

// OpenSocket dials clientextras.Host on the given port and returns the
// connected net.Conn.
//
// Java: opensocket (sign/signlink.java:279-291). The Java version sets a
// socketreq field and busy-waits while a privileged polling thread performs
// the dial — required because the signed applet's network stack is gated by
// AccessController. Go has no such sandbox; we dial directly. The Java
// caller's IOException maps onto Go's returned error.
//
// Deviation: a 10s connect timeout is applied (Java has none) so a stuck DNS
// or unreachable host doesn't hang the caller indefinitely.
// Transport branch (Go-original extension): ws:// or wss:// hosts dial a
// WebSocket instead of a raw TCP socket, enabling a future js/wasm browser
// build. TCP remains the Java-parity default. See
// docs/superpowers/specs/2026-05-24-websocket-transport-design.md.
func OpenSocket(port int) (net.Conn, error) {
	const dialTimeout = 10 * time.Second
	switch clientextras.Transport {
	case clientextras.TransportWS, clientextras.TransportWSS:
		return openWebSocket(clientextras.Transport, clientextras.Host, port, dialTimeout)
	case clientextras.TransportInProc:
		// The embedder owns endpoint selection: it maps the port to one of
		// its in-memory listeners, or errors for a port it does not serve
		// (JAGGRAB's 43595), which the caller treats exactly like a refused
		// TCP connection.
		if clientextras.DialInProc == nil {
			return nil, errors.New("signlink: TransportInProc selected but DialInProc is nil")
		}
		return clientextras.DialInProc(port)
	default:
		return dialTCP(clientextras.Host, port, dialTimeout)
	}
}

// OpenURL submits a URLReq to the polling goroutine and waits until Run
// clears it. See CacheLoad for the mu/cond + slotMu pattern.
// Java: signlink.java:293-305.
func OpenURL(arg0 string) ([]byte, error) {
	slotMu.Lock()
	defer slotMu.Unlock()
	mu.Lock()
	URLReq = arg0
	for URLReq != "" {
		cond.Wait()
	}
	stream := URLStream
	mu.Unlock()
	if stream == nil {
		return nil, errors.New("could not open: " + arg0)
	}
	return stream, nil
}

func DNSLookup(arg0 string) {
	mu.Lock()
	defer mu.Unlock()
	DNS = arg0
	DNSReq = arg0
}

// PeekMidi returns the pending command slot without clearing it. The
// consumer (audio.runAudioLoop) clears via ClearMidi only when not fading
// out, porting the latch `if (!midiFadingOut) midi = "none"`
// (SignLink.java:422-424).
func PeekMidi() (string, []byte) {
	mu.Lock()
	defer mu.Unlock()
	return Midi, MidiData
}

// ClearMidi empties the command slot (Java: midi = "none").
func ClearMidi() {
	mu.Lock()
	defer mu.Unlock()
	Midi = ""
	MidiData = nil
}

// SetMidiTrack publishes track bytes for the audio consumer. Single slot,
// latest-wins: it clobbers any pending command, exactly like Java's lone
// `midi` field. Java: midisave → run loop → midi = cachedir + savereq
// (SignLink.java:179-182, 327-337); the Go port hands the bytes over
// in-memory instead of via jingle<pos>.mid.
// The caller must not mutate data after publishing (the slot aliases it).
func SetMidiTrack(data []byte) {
	mu.Lock()
	defer mu.Unlock()
	Midi = "play"
	MidiData = data
}

// SetMidiCommand publishes the "stop" or "voladjust" sentinel. Clobbers a
// pending track (single slot, see SetMidiTrack).
func SetMidiCommand(s string) {
	mu.Lock()
	defer mu.Unlock()
	Midi = s
	MidiData = nil
}

// SetMidiFade publishes the fade flag (0 = immediate cut, 1 = crossfade)
// read by the consumer's playMidi at dispatch time. It selects ONLY the
// transition between tracks — fade=1 fades the current track out and the
// next in via the audioLoop fade machine; fade=0 cuts immediately. It is
// NOT a loop flag: music never loops (the canonical client's MIDI playback
// lived in the unported signed-applet wrapper, and its TS reconstruction
// tinymidipcm.js disables looping — see audioloop.go midiSink.play). Java:
// midifade (SignLink.java:55).
func SetMidiFade(v int) {
	mu.Lock()
	defer mu.Unlock()
	MidiFade = v
}

// SetMidiVol publishes the music volume on the 245.2 centibel scale (the
// client sends 0/-400/-800/-1200; default 0 = full; the consumer converts
// back to its internal linear domain — see audio.centibelToVol128). The
// consumer applies it on the next "voladjust", track change, or fade step.
// Java: midivol (signlink.java:51 @176a85f).
func SetMidiVol(v int) {
	mu.Lock()
	defer mu.Unlock()
	MidiVol = v
}

// ReadMidiFade snapshots MidiFade for the audio driver.
func ReadMidiFade() int {
	mu.Lock()
	defer mu.Unlock()
	return MidiFade
}

// ReadMidiVol snapshots MidiVol for the audio consumer.
func ReadMidiVol() int {
	mu.Lock()
	defer mu.Unlock()
	return MidiVol
}

// SetWaveVol publishes the SFX volume on the 245.2 centibel scale (see
// SetMidiVol). The audio driver reads it when spawning a per-SFX player
// so the in-game slider affects freshly-triggered sound effects.
// Java: wavevol (signlink.java:63 @176a85f) — dead in the deob (the 245.2
// repo drops the wrapper-side consumer); see the DEVIATION note in
// audio/wave_native.go.
func SetWaveVol(v int) {
	mu.Lock()
	defer mu.Unlock()
	WaveVol = v
}

// ReadWaveVol snapshots WaveVol for the audio driver. Race-free
// counterpart to direct field reads.
func ReadWaveVol() int {
	mu.Lock()
	defer mu.Unlock()
	return WaveVol
}

// ReadDNS is the name the last lookup resolved to, for the game loop; Run
// publishes it from the signlink goroutine.
func ReadDNS() string {
	mu.Lock()
	defer mu.Unlock()
	return DNS
}

// ReadUID is the client's uid, for the login packet; 0 until Run has read it.
func ReadUID() int {
	mu.Lock()
	defer mu.Unlock()
	return UID
}

// ReportErrorFunc prints the error and sends nothing.
//
// Java: reporterror (signlink.java:293-308 @32f3062) prints "Error: " + arg0
// and then asks openurl for "reporterror274.cgi?error=<errorname> <msg>". The
// signlink thread serves that with `new URL(mainapp.getCodeBase(), urlreq)`
// (signlink.java:160), and at this pin `mainapp` is the constant null
// (signlink.java:17), so the request dies on a NullPointerException before
// any connection is made: openurl throws "could not open", reporterror's
// empty catch swallows it, and no HTTP request ever leaves the standalone
// client. (Client.openURL bypasses signlink.openurl for the same reason —
// Client.java:6519-6522.) Run against the reference: "Error: …" on stdout,
// zero requests.
//
// DEVIATION: Java's caller is held for one signlink poll (50 ms, the
// Thread.sleep in openurl) while the doomed request is picked up; Go returns
// at once. The `!active` early return is not ported (see StartPriv).
func ReportErrorFunc(e string) {
	if !ReportError {
		return
	}
	fmt.Println("Error: " + e) // Java: System.out.println("Error: " + arg0) (signlink.java:297 @32f3062)
}
