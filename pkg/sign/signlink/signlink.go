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
	// DNS is Java's `dns`, null until the first dnslookup (signlink.java:24,
	// 307-310 @cc3781d). Its one reader concatenates it — "You last logged in
	// ... from: " + signlink.dns (client.java:5717) — which Java renders as
	// "null" when the last-login packet arrived while a viewport interface
	// was open and no lookup was made (client.java:9835). Nothing tests it
	// for null, so the text Java prints is held here.
	DNS           string = "null"
	LoadReq       string
	LoadBuf       []byte
	SaveReq       string
	SaveBuf       []byte
	URLReq        string
	URLStream     []byte // this was DataInputStream in java
	LoopRate      int    = 50
	Midi          string
	Save          string
	ReportError   bool = true
	ErrorName     string
	ClientVersion int = 225
	MidiFade      int
	MidiVol       int
	SaveLen       int
	//ThreadLiveID  int // not needed in go
	UID     int
	WaveVol int
	//MainApp Applet
	//SocketIP net.IPAddr // not needed in go
	SunJava bool
)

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
// is never restarted — see launch.Run in pkg/jagex2/launch/launch.go). The
// request fields are zero-valued ("") at program start, so there is nothing
// to clear; clearing them here would in fact be unsafe, since StartPriv runs
// in its own goroutine (see launch.Run in pkg/jagex2/launch/launch.go) and a
// caller submitting a request concurrently with startup could have it wiped
// out by the reset. The mu/cond handoff already orders submissions safely: a
// request issued before Run's loop spins up simply waits on cond and is
// serviced once Run reaches it (benign) rather than returning null — which
// here would be worse, reading as a spurious cache miss.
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

// ConsumeMidi atomically reads and clears the Midi path/command. Returns
// the empty string when nothing is queued. The audio playback driver
// polls this; Java's signlink consumer (in the signed-applet wrapper)
// read `midi` and reset it to `null` after acting, which this mirrors.
//
// Recognised values: a filesystem path to a .mid file (play it), the
// sentinel "stop" (stop current track honoring MidiFade), or "voladjust"
// (re-read MidiVol without restarting the track).
func ConsumeMidi() string {
	mu.Lock()
	defer mu.Unlock()
	s := Midi
	Midi = ""
	return s
}

// SetMidiCommand publishes a command/path to the audio driver. Used for
// the "stop" and "voladjust" sentinels written from the game thread; the
// I/O polling loop publishes resolved paths directly under mu.
func SetMidiCommand(s string) {
	mu.Lock()
	defer mu.Unlock()
	Midi = s
}

// SetMidiFade publishes the fade flag (0 = immediate, 1 = crossfade) that
// the audio driver reads when honoring the next "stop" or track change.
func SetMidiFade(v int) {
	mu.Lock()
	defer mu.Unlock()
	MidiFade = v
}

// SetMidiVol publishes the music volume in centibels (negative = quieter,
// 0 = full). The audio driver applies it on the next "voladjust" or
// track change.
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

// ReadMidiVol snapshots MidiVol for the audio driver.
func ReadMidiVol() int {
	mu.Lock()
	defer mu.Unlock()
	return MidiVol
}

// SetWaveVol publishes the SFX volume in centibels (negative =
// quieter, 0 = full). The audio driver reads it when spawning a
// per-SFX Player so the slider in the in-game audio options affects
// freshly-triggered sound effects.
func SetWaveVol(v int) {
	mu.Lock()
	defer mu.Unlock()
	WaveVol = v
}

// ReadWaveVol snapshots WaveVol for the audio driver. Race-free
// counterpart to the bare `signlink.WaveVol` field reads that used
// to be in client code.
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

// SetLoopRate sets the pause between two passes of Run, in milliseconds.
func SetLoopRate(ms int) {
	mu.Lock()
	defer mu.Unlock()
	LoopRate = ms
}

// ReportErrorFunc prints the error and sends nothing.
//
// Java: reporterror (signlink.java:357-371 @cc3781d) prints "Error: " + e
// and then asks openurl for "reporterror225.cgi?error=<errorname> <msg>". The
// signlink thread serves that with `new URL(mainapp.getCodeBase(), urlreq)`
// (signlink.java:160), and `mainapp` (signlink.java:68) is never assigned by
// the standalone client — only the applet loader set it — so the request dies
// on a NullPointerException before any connection is made: openurl throws
// "could not open", reporterror's empty catch swallows it, and no HTTP request
// ever leaves the standalone client. (client.openUrl bypasses signlink.openurl
// for the same reason — client.java:6653.) Run against the reference:
// "Error: …" on stdout, zero requests.
//
// DEVIATION: Java's caller is held for one or two signlink polls (50 ms each,
// the Thread.sleep in openurl) while the doomed request is picked up; Go
// returns at once. The `!active` early return is not ported (see StartPriv).
func ReportErrorFunc(e string) {
	if !ReportError {
		return
	}
	fmt.Println("Error: " + e) // Java: System.out.println("Error: " + e) (signlink.java:361 @cc3781d)
}
