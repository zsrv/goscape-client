package clientstream

import (
	"io"
	"os"
	"testing"
	"time"
)

// captureStdout returns what fn prints to standard output.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	prev := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = prev }()
	fn()
	_ = w.Close()
	os.Stdout = prev
	printed, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(printed)
}

func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(2 * time.Second); !cond(); time.Sleep(2 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}

// TestDebugJavaRef: ClientStream.debug prints six lines — dummy, tcycl, tnum,
// writer, ioerror, available (ClientStream.java:187-197 @176a85f).
//
// RUN: tools/javaref/followup/LagDump.java takes the unmodified ClientStream
// over a loopback socket through the four states below (seven bytes waiting
// to be read; five bytes written and sent by the writer thread; ioerror set;
// closed) and prints debug()'s output in each: the sections stream-fresh,
// stream-written, stream-ioerror and stream-closed of
// client/testdata/javaref_lag.txt, repeated here.
func TestDebugJavaRef(t *testing.T) {
	near, far := loopbackPair(t)
	defer func() { _ = far.Close() }()
	cs := NewClientStream(near)
	defer cs.Close()
	check := func(state, want string) {
		t.Helper()
		if got := captureStdout(t, cs.Debug); got != want {
			t.Errorf("%s: Debug printed\n%swant (Java)\n%s", state, got, want)
		}
	}

	if _, err := far.Write(make([]byte, 7)); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "7 bytes available", func() bool { n, _ := cs.Available(); return n == 7 })
	check("fresh", "dummy:false\ntcycl:0\ntnum:0\nwriter:false\nioerror:false\navailable:7\n")

	if err := cs.Write([]byte{1, 2, 3, 4, 5}, 5, 0); err != nil {
		t.Fatal(err)
	}
	readN(t, far, 5)
	waitUntil(t, "the writer to drain", func() bool {
		cs.mu.Lock()
		defer cs.mu.Unlock()
		return cs.bufLen == cs.bufPos
	})
	check("written", "dummy:false\ntcycl:5\ntnum:5\nwriter:true\nioerror:false\navailable:7\n")

	cs.mu.Lock()
	cs.ioerror = true
	cs.mu.Unlock()
	check("ioerror", "dummy:false\ntcycl:5\ntnum:5\nwriter:true\nioerror:true\navailable:7\n")

	cs.Close()
	check("closed", "dummy:true\ntcycl:5\ntnum:5\nwriter:false\nioerror:true\navailable:0\n")
}
