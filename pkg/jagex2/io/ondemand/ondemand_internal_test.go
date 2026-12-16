package ondemand

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"testing"
	"time"
)

// fakeArchiveInternal satisfies the Archive interface for internal tests.
type fakeArchiveInternal map[string][]byte

func (f fakeArchiveInternal) Read(name string, _ []byte) []byte {
	return f[name]
}

// buildMinimalVersionlist returns a fakeArchiveInternal with one model entry
// for version/crc at index 0, and minimal valid tables for the remaining
// archives so that Unpack does not panic.
func buildMinimalVersionlist(version, wantCRC int) fakeArchiveInternal {
	p2 := func(vals ...int) []byte {
		buf := make([]byte, len(vals)*2)
		for i, v := range vals {
			binary.BigEndian.PutUint16(buf[i*2:], uint16(v))
		}
		return buf
	}
	p4 := func(vals ...int) []byte {
		buf := make([]byte, len(vals)*4)
		for i, v := range vals {
			binary.BigEndian.PutUint32(buf[i*4:], uint32(v))
		}
		return buf
	}
	p1 := func(vals ...int) []byte {
		buf := make([]byte, len(vals))
		for i, v := range vals {
			buf[i] = byte(v)
		}
		return buf
	}

	a := fakeArchiveInternal{}

	// model archive (index 0): one file
	a["model_version"] = p2(version)
	a["model_crc"] = p4(wantCRC)
	a["model_index"] = p1(0)

	// anim archive (index 1): one file, minimal
	a["anim_version"] = p2(0)
	a["anim_crc"] = p4(0)

	// midi archive (index 2): one file, minimal
	a["midi_version"] = p2(0)
	a["midi_crc"] = p4(0)

	// map archive (index 3): one file, minimal
	a["map_version"] = p2(0)
	a["map_crc"] = p4(0)

	// map_index: 0 records (empty)
	a["map_index"] = []byte{}

	// anim_index: 0 entries (empty)
	a["anim_index"] = []byte{}

	// midi_index: 0 entries (empty)
	a["midi_index"] = []byte{}

	return a
}

// TestUnpack_ParsedCRCValidates checks that Unpack stores the parsed version and
// CRC correctly, and that Validate accepts a payload whose trailer and CRC match
// the stored values — exercising the parsed-CRC path end to end.
func TestUnpack_ParsedCRCValidates(t *testing.T) {
	payload := []byte{1, 2, 3, 4, 5}
	version := 7
	wantCRC := int(int32(crc32.ChecksumIEEE(payload)))

	fake := buildMinimalVersionlist(version, wantCRC)
	od := New(fake, nil, nil)

	if got := od.versions[0][0]; got != version {
		t.Fatalf("od.versions[0][0] = %d, want %d", got, version)
	}
	if got := od.crcs[0][0]; got != wantCRC {
		t.Fatalf("od.crcs[0][0] = %d, want %d", got, wantCRC)
	}

	src := append(append([]byte{}, payload...), byte(version>>8), byte(version))
	if !Validate(src, od.crcs[0][0], od.versions[0][0]) {
		t.Fatal("Validate returned false for payload whose CRC and version match the parsed tables")
	}
}

// memCache is a Cache held in memory, keyed like the file store (archive+1, file).
type memCache map[[2]int][]byte

func (m memCache) Read(archive, file int) []byte { return m[[2]int{archive, file}] }
func (m memCache) Write(archive, file int, data []byte) {
	m[[2]int{archive, file}] = data
}

// TestCachedFileWithTopBitCRCValidates: the CRC table is read with Packet.g4
// (OnDemand.java:159 @01f1608), a Java int, and validate compares it with
// (int) crc32.getValue() (OnDemand.java:784-788), so a file whose CRC has the
// top bit set validates against a negative table word. Go's G4 used to return
// the unsigned word, which never equals the narrowed CRC: every such file in
// the cache failed validation and was fetched again.
//
// The expected ints come from RUNNING java.util.zip.CRC32 and the unmodified
// 244 OnDemand.validate (JDK 25) over the payloads {1,2,3,4,k}:
// k=6 -> 3724724302 / (int) -570242994, k=7 -> (int) -1459226408,
// k=5 -> 1191942644 (top bit clear); validate returned true for each.
func TestCachedFileWithTopBitCRCValidates(t *testing.T) {
	const version = 7
	cases := []struct {
		last    byte
		wantCRC int
	}{
		{5, 1191942644},
		{6, -570242994},
		{7, -1459226408},
	}
	for _, tc := range cases {
		payload := []byte{1, 2, 3, 4, tc.last}
		sum := crc32.ChecksumIEEE(payload)
		if int(int32(sum)) != tc.wantCRC {
			t.Fatalf("payload %v: CRC32 = %d, want the Java value %d", payload, int32(sum), tc.wantCRC)
		}
		src := append(append([]byte{}, payload...), byte(version>>8), byte(version))

		// The table holds the CRC as the four bytes the server packs.
		cache := memCache{{1, 0}: src}
		od := New(buildModelVersionlist(1, version, int(sum)), nil, cache)
		if got := od.crcs[0][0]; got != tc.wantCRC {
			t.Errorf("payload %v: crcs[0][0] = %d, want %d (Java int)", payload, got, tc.wantCRC)
		}
		if !Validate(src, od.crcs[0][0], od.versions[0][0]) {
			t.Errorf("payload %v: Validate rejected the cached file", payload)
		}

		// End to end: a request for the file is served from the cache
		// instead of being routed to the missing list.
		od.Request(0, 0)
		od.handleQueue()
		if od.missing.Head() != nil {
			t.Errorf("payload %v: cached file went to the missing list", payload)
		}
		if n := od.completed.Head(); n == nil || !bytes.Equal(n.Value.Data, src) {
			t.Errorf("payload %v: cached file was not completed from the cache", payload)
		}
	}
}

// ---- state-machine tests ----------------------------------------------------

// buildModelVersionlist returns a versionlist with `count` model files, all
// with the given version and crc (so files 0..count-1 are valid for Request),
// plus minimal empty tables for the other archives.
func buildModelVersionlist(count, version, crc int) fakeArchiveInternal {
	p2 := func(vals ...int) []byte {
		buf := make([]byte, len(vals)*2)
		for i, v := range vals {
			binary.BigEndian.PutUint16(buf[i*2:], uint16(v))
		}
		return buf
	}
	p4 := func(vals ...int) []byte {
		buf := make([]byte, len(vals)*4)
		for i, v := range vals {
			binary.BigEndian.PutUint32(buf[i*4:], uint32(v))
		}
		return buf
	}

	versions := make([]int, count)
	crcs := make([]int, count)
	for i := range count {
		versions[i] = version
		crcs[i] = crc
	}

	a := fakeArchiveInternal{}
	a["model_version"] = p2(versions...)
	a["model_crc"] = p4(crcs...)
	a["model_index"] = make([]byte, count)

	a["anim_version"] = p2(0)
	a["anim_crc"] = p4(0)
	a["midi_version"] = p2(0)
	a["midi_crc"] = p4(0)
	a["map_version"] = p2(0)
	a["map_crc"] = p4(0)
	a["map_index"] = []byte{}
	a["anim_index"] = []byte{}
	a["midi_index"] = []byte{}
	return a
}

// gzipTrailer gzips payload and appends a 2-byte version trailer, mirroring the
// on-the-wire layout that Cycle()/loop() strips and decodes.
func gzipTrailer(t *testing.T, payload []byte, version int) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	if _, err := gw.Write(payload); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	out := buf.Bytes()
	return append(out, byte(version>>8), byte(version))
}

// fakeDownloader returns fixed bytes for any path.
type fakeDownloader struct {
	data []byte
	err  error
}

func (d fakeDownloader) Get(_ string) ([]byte, error) {
	return d.data, d.err
}

// buildMapVersionlist returns a versionlist where the map archive (index 3) has
// `mapCount` files, each with the given version and crc, plus minimal empty
// tables for the other archives. This lets tests place requests against archive 3.
func buildMapVersionlist(mapCount, version, crc int) fakeArchiveInternal {
	p2 := func(vals ...int) []byte {
		buf := make([]byte, len(vals)*2)
		for i, v := range vals {
			binary.BigEndian.PutUint16(buf[i*2:], uint16(v))
		}
		return buf
	}
	p4 := func(vals ...int) []byte {
		buf := make([]byte, len(vals)*4)
		for i, v := range vals {
			binary.BigEndian.PutUint32(buf[i*4:], uint32(v))
		}
		return buf
	}

	mapVersions := make([]int, mapCount)
	mapCRCs := make([]int, mapCount)
	for i := range mapCount {
		mapVersions[i] = version
		mapCRCs[i] = crc
	}

	a := fakeArchiveInternal{}
	a["model_version"] = p2(0)
	a["model_crc"] = p4(0)
	a["model_index"] = []byte{0}

	a["anim_version"] = p2(0)
	a["anim_crc"] = p4(0)

	a["midi_version"] = p2(0)
	a["midi_crc"] = p4(0)

	a["map_version"] = p2(mapVersions...)
	a["map_crc"] = p4(mapCRCs...)

	a["map_index"] = []byte{}
	a["anim_index"] = []byte{}
	a["midi_index"] = []byte{}
	return a
}

// TestRequest_Dedup verifies that requesting the same (archive, file) twice
// only enqueues a single in-flight request.
func TestRequest_Dedup(t *testing.T) {
	od := New(buildModelVersionlist(10, 7, 0), nil, nil)

	od.Request(0, 5)
	od.Request(0, 5)

	if got := od.Remaining(); got != 1 {
		t.Fatalf("Remaining() = %d after duplicate Request(0,5), want 1", got)
	}
}

// TestCycle_GunzipTrailer verifies that Cycle() strips the 2-byte trailer and
// gunzips a completed request's data back to the original payload.
func TestCycle_GunzipTrailer(t *testing.T) {
	od := New(buildModelVersionlist(10, 7, 0), nil, nil)

	payload := []byte("hello on-demand payload")
	r := newRequest()
	r.Archive = 0
	r.File = 1
	r.Data = gzipTrailer(t, payload, 7)
	// Place the request in both lists the way the real pipeline would: it is in
	// requests (DoublyLinkList) and completed (LinkList).
	od.requests.Push(r.node)
	od.completed.AddTail(r.node.Linkable)

	got := od.Cycle()
	if got == nil {
		t.Fatal("Cycle() returned nil, want the completed request")
	}
	if !bytes.Equal(got.Data, payload) {
		t.Fatalf("Cycle() decoded Data = %q, want %q", got.Data, payload)
	}
	// The request must have been unlinked from the requests list.
	if got := od.Remaining(); got != 0 {
		t.Fatalf("Remaining() = %d after Cycle(), want 0", got)
	}
}

// TestRun_BundleReadEndToEnd drives the full modernized path: Request → Run
// (handleQueue → missing → handlePending → pending → read → /ondemand.zip) →
// Cycle, with a nil cache so the file is fetched from the bundle.
func TestRun_BundleReadEndToEnd(t *testing.T) {
	payload := []byte("end-to-end model bytes")
	const version = 7
	entry := gzipTrailer(t, payload, version)

	// CRC over the gzip+payload bytes (everything but the 2-byte trailer),
	// narrowed to int32 like Validate.
	crc := int(int32(crc32.ChecksumIEEE(entry[:len(entry)-2])))

	// Build a real in-memory zip with entry "1.5" (archive 0 → 1, file 5).
	var zbuf bytes.Buffer
	zw := zip.NewWriter(&zbuf)
	w, err := zw.Create("1.5")
	if err != nil {
		t.Fatalf("zip create: %v", err)
	}
	if _, err := w.Write(entry); err != nil {
		t.Fatalf("zip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}

	dl := fakeDownloader{data: zbuf.Bytes()}
	od := New(buildModelVersionlist(10, version, crc), dl, nil)

	od.Request(0, 5)

	// Pump a few frames; one is enough but a few guards against ordering.
	for range 3 {
		od.Run()
	}

	got := od.Cycle()
	if got == nil {
		t.Fatal("Cycle() returned nil after Run(); expected the completed request")
	}
	if !bytes.Equal(got.Data, payload) {
		t.Fatalf("end-to-end decoded Data = %q, want %q", got.Data, payload)
	}
	if rem := od.Remaining(); rem != 0 {
		t.Fatalf("Remaining() = %d after Cycle(), want 0", rem)
	}
}

// TestRead_Archive3PromotedTo93 verifies the archive-3 → 93 promotion in read():
// a non-urgent map-archive fetch must emerge from completed with Archive==93 and
// Urgent==true, matching the Client-TS read() promotion path.
func TestRead_Archive3PromotedTo93(t *testing.T) {
	const (
		mapFile = 4
		version = 11
	)

	payload := []byte("map tile data")
	entry := gzipTrailer(t, payload, version)
	crc := int(int32(crc32.ChecksumIEEE(entry[:len(entry)-2])))

	// Build an in-memory zip containing "4.4" (archive 3+1=4, file 4).
	var zbuf bytes.Buffer
	zw := zip.NewWriter(&zbuf)
	w, err := zw.Create("4.4")
	if err != nil {
		t.Fatalf("zip create: %v", err)
	}
	if _, err := w.Write(entry); err != nil {
		t.Fatalf("zip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}

	dl := fakeDownloader{data: zbuf.Bytes()}
	// Map archive (index 3) needs at least mapFile+1 entries with non-zero versions.
	od := New(buildMapVersionlist(mapFile+1, version, crc), dl, nil)

	// Place a non-urgent request for archive 3, file 4 directly onto pending,
	// mirroring how handlePending promotes a missing request (Urgent defaults to
	// true from newRequest; we override it to false to exercise the promotion path).
	r := newRequest()
	r.Archive = 3
	r.File = mapFile
	r.Urgent = false
	od.requests.Push(r.node)
	od.pending.AddTail(r.node.Linkable)

	// read() services the head of pending; it calls downloadZip() internally.
	od.read()

	// The request must have landed on completed with the promoted fields.
	n := od.completed.RemoveHead()
	if n == nil {
		t.Fatal("completed list is empty after read(); expected the promoted request")
	}
	got := n.Value
	if got.Archive != 93 {
		t.Errorf("Archive = %d after promotion, want 93", got.Archive)
	}
	if !got.Urgent {
		t.Error("Urgent = false after promotion, want true")
	}

	// Cycle() decodes the gzip+trailer payload.
	od.requests.Push(got.node)              // re-link so Cycle's Uncache works
	od.completed.AddTail(got.node.Linkable) // put it back for Cycle
	result := od.Cycle()
	if result == nil {
		t.Fatal("Cycle() returned nil")
	}
	if !bytes.Equal(result.Data, payload) {
		t.Fatalf("Cycle() decoded Data = %q, want %q", result.Data, payload)
	}
}

// missCache is a Cache with nothing in it: every prefetch candidate is missing.
type missCache struct{}

func (missCache) Read(int, int) []byte   { return nil }
func (missCache) Write(int, int, []byte) {}

// TestCycleCountJavaRef: the worker's loop is `while (running) { cycle++;
// sleep; <pass> }` (OnDemand.java:416-417 @01f1608), so the public counter
// that Client.lag() prints as "Od-cycle" is one ahead of the passes done.
//
// RUN: tools/javaref/followup/LagDump.java starts the unmodified worker with
// nothing to do and reads the counter between its passes (section od-cycle of
// client/testdata/javaref_lag.txt):
//
//	not started: cycle=0
//	asleep before pass 1: cycle=1 passes=0
//	asleep after pass 1: cycle=2
//	asleep after pass 2: cycle=3
//	asleep after pass 3: cycle=4
//	stopped: cycle=4
func TestCycleCountJavaRef(t *testing.T) {
	if n := new(OnDemand).CycleCount; n != 0 {
		t.Fatalf("not started: CycleCount = %d, Java 0", n)
	}
	od := New(buildMinimalVersionlist(1, 0), fakeDownloader{}, nil)
	if od.CycleCount != 1 {
		t.Fatalf("before pass 1: CycleCount = %d, Java 1", od.CycleCount)
	}
	for pass := int32(1); pass <= 3; pass++ {
		od.Run()
		if od.CycleCount != pass+1 {
			t.Fatalf("after pass %d: CycleCount = %d, Java %d", pass, od.CycleCount, pass+1)
		}
	}
	od.Stop()
	od.Run()
	if od.CycleCount != 4 {
		t.Fatalf("stopped: CycleCount = %d, Java 4", od.CycleCount)
	}
}

// TestRun_ClearsMessageWhenNothingPending: the worker's pass ends by clearing
// the status line once the pending list is empty (OnDemand.java:448-491
// @01f1608, READ: `else { waitCycles = 0; message = ""; }`). Without it the
// "Loading extra files" text of the last prefetch stays up for good.
func TestRun_ClearsMessageWhenNothingPending(t *testing.T) {
	payload := []byte("prefetched model bytes")
	const version = 7
	entry := gzipTrailer(t, payload, version)
	crc := int(int32(crc32.ChecksumIEEE(entry[:len(entry)-2])))

	var zbuf bytes.Buffer
	zw := zip.NewWriter(&zbuf)
	w, err := zw.Create("1.5")
	if err != nil {
		t.Fatalf("zip create: %v", err)
	}
	if _, err := w.Write(entry); err != nil {
		t.Fatalf("zip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}

	od := New(buildModelVersionlist(10, version, crc), fakeDownloader{data: zbuf.Bytes()}, missCache{})
	od.PrefetchPriority(0, 5, 3)

	// The bundle transport answers within the pass that sent the request, so
	// the line is set and due for clearing in one and the same Run().
	for range 3 {
		od.Run()
		for od.Cycle() != nil {
		}
	}
	if od.loadedPrefetchFiles != 1 {
		t.Fatalf("loadedPrefetchFiles = %d, want 1 (the prefetch did not run)", od.loadedPrefetchFiles)
	}
	if od.pending.Head() != nil {
		t.Fatal("prefetch still pending after ten passes")
	}
	if got := od.Message(); got != "" {
		t.Fatalf("Message() = %q with nothing pending, Java clears it", got)
	}
}

// countingDownloader counts the requests and fails the first n of them.
type countingDownloader struct {
	fails int
	data  []byte
	gets  int
}

func (d *countingDownloader) Get(_ string) ([]byte, error) {
	d.gets++
	if d.gets <= d.fails {
		return nil, errors.New("HTTP 404")
	}
	return d.data, nil
}

// TestDownloadZip_WaitsBetweenAttempts: Client-TS sleeps a second after a
// failed /ondemand.zip attempt (OnDemand.ts:694-703). The client's boot loops
// spin on Run while files are outstanding, so the pause is the only thing
// between a server without the zip and a flood of requests.
func TestDownloadZip_WaitsBetweenAttempts(t *testing.T) {
	if zipRetryWait != time.Second {
		t.Errorf("zipRetryWait = %v, want 1s (Client-TS)", zipRetryWait)
	}
	defer func(w time.Duration) { zipRetryWait = w }(zipRetryWait)
	zipRetryWait = 20 * time.Millisecond

	var zbuf bytes.Buffer
	zw := zip.NewWriter(&zbuf)
	if _, err := zw.Create("1.5"); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	dl := &countingDownloader{fails: 3, data: zbuf.Bytes()}
	od := New(buildModelVersionlist(10, 7, 0), dl, nil)
	start := time.Now()
	for od.zip == nil && dl.gets < 100 {
		od.downloadZip()
	}
	if dl.gets != 4 {
		t.Errorf("%d requests, want 4 (three failures, then the zip)", dl.gets)
	}
	if got := time.Since(start); got < 3*zipRetryWait {
		t.Errorf("three failed attempts took %v, want at least %v", got, 3*zipRetryWait)
	}
	od.downloadZip()
	if dl.gets != 4 {
		t.Error("the zip was fetched again after it had been read")
	}
}
