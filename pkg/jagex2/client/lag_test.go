package client

import (
	"encoding/hex"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	jio "github.com/zsrv/goscape-client/pkg/jagex2/io"
	"github.com/zsrv/goscape-client/pkg/jagex2/io/clientstream"
	"github.com/zsrv/goscape-client/pkg/jagex2/io/ondemand"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform/platformtest"
)

// lagSection is one section of testdata/javaref_lag.txt, the output of
// tools/javaref/followup/LagDump.java (the unmodified Java client, RUN):
// what the reference code printed, and the harness's own lines after it.
type lagSection struct {
	printed string
	notes   []string
}

func lagFixture(t *testing.T) map[string]lagSection {
	t.Helper()
	raw, err := os.ReadFile("testdata/javaref_lag.txt")
	if err != nil {
		t.Fatal(err)
	}
	sections := map[string]lagSection{}
	var name string
	var cur lagSection
	inBlock := false
	for line := range strings.Lines(string(raw)) {
		text := strings.TrimSuffix(line, "\n")
		switch {
		case inBlock && text == "]":
			inBlock = false
		case inBlock:
			cur.printed += line
		case strings.HasPrefix(text, "# "):
			if name != "" {
				sections[name] = cur
			}
			name, cur = text[2:], lagSection{}
		case text == "[":
			inBlock = true
		default:
			cur.notes = append(cur.notes, text)
		}
	}
	sections[name] = cur
	return sections
}

// lagStdout returns what fn prints to standard output.
func lagStdout(t *testing.T, fn func()) string {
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

// TestLagJavaRef: Client.lag prints the client's counters, the packet being
// read and the stream's state, and sets GameShell.debug (Client.java:4812-4826
// @176a85f). Sections lag-bare (no OnDemand, no stream) and lag-full (both,
// seven bytes waiting on the stream) of the fixture.
func TestLagJavaRef(t *testing.T) {
	fix := lagFixture(t)
	prevLoop := clientextras.LoopCycle
	t.Cleanup(func() { clientextras.LoopCycle = prevLoop })

	bare := NewClient()
	bare.OnDemand, bare.Stream = nil, nil
	bare.PacketType, bare.PacketSize = 0, 0
	clientextras.LoopCycle = 0
	if got, want := lagStdout(t, bare.Lag), fix["lag-bare"].printed; got != want {
		t.Errorf("bare client: Lag printed\n%swant (Java)\n%s", got, want)
	}
	if got, want := "debug="+strconv.FormatBool(bare.Debug), fix["lag-bare"].notes[0]; got != want {
		t.Errorf("bare client: after Lag %s, Java %s", got, want)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	near, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	far, err := ln.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = far.Close() }()
	full := NewClient()
	full.FlameCycle.Store(1234)
	full.OnDemand = &ondemand.OnDemand{CycleCount: 77}
	clientextras.LoopCycle = 4321
	full.DrawCycle = 999
	full.PacketType, full.PacketSize = 184, -1
	full.Stream = clientstream.NewClientStream(near)
	defer full.Stream.Close()
	if _, err := far.Write(make([]byte, 7)); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(2 * time.Second); ; time.Sleep(2 * time.Millisecond) {
		if n, _ := full.Stream.Available(); n == 7 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the stream never saw the 7 bytes")
		}
	}
	if got, want := lagStdout(t, full.Lag), fix["lag-full"].printed; got != want {
		t.Errorf("full client: Lag printed\n%swant (Java)\n%s", got, want)
	}
	if got, want := "debug="+strconv.FormatBool(full.Debug), fix["lag-full"].notes[0]; got != want {
		t.Errorf("full client: after Lag %s, Java %s", got, want)
	}
}

// TestLagCommandJavaRef: "::lag" typed into the chat line and entered runs
// lag() for a staffmodlevel of 2 only, and goes to the server as a
// CLIENT_CHEAT either way (Client.java:4694-4712 @176a85f). Sections
// cmd-staff and cmd-user of the fixture: what handleInputKey printed, then
// the out packet (ISAAC keyed with zeros), the chat line and `debug` after it.
func TestLagCommandJavaRef(t *testing.T) {
	fix := lagFixture(t)
	prevLoop, prevLogic := clientextras.LoopCycle, CycleLogic4
	t.Cleanup(func() { clientextras.LoopCycle, CycleLogic4 = prevLoop, prevLogic })

	for _, tc := range []struct {
		section string
		staff   int
	}{{"cmd-staff", 2}, {"cmd-user", 0}} {
		c := NewClient()
		c.OnDemand, c.Stream = nil, nil
		c.KeyQueue[0] = 10
		c.KeyQueueReadPos, c.KeyQueueWritePos = 0, 1
		c.ViewportInterfaceID, c.ReportAbuseInterfaceID, c.ChatInterfaceID = -1, -1, -1
		c.ReportAbuseInput = ""
		c.ChatTyped = "::lag"
		c.StaffModLevel = tc.staff
		c.Out = jio.NewPacket(make([]byte, 5000))
		c.Out.Random = jio.NewIsaac([4]int{0, 0, 0, 0})
		c.FlameCycle.Store(31)
		clientextras.LoopCycle = 32
		c.DrawCycle = 33
		c.PacketType, c.PacketSize = 34, 35
		CycleLogic4 = 0

		want := fix[tc.section]
		if got := lagStdout(t, c.HandleInputKey); got != want.printed {
			t.Errorf("%s: HandleInputKey printed\n%swant (Java)\n%s", tc.section, got, want.printed)
		}
		after := "out=" + hex.EncodeToString(c.Out.Data[:c.Out.Pos]) + " chatInput=[" + c.ChatTyped + "] debug=" + strconv.FormatBool(c.Debug)
		if after != want.notes[0] {
			t.Errorf("%s: after HandleInputKey\n%s\nwant (Java)\n%s", tc.section, after, want.notes[0])
		}
	}
}

// TestShellDebugJavaRef: with `debug` set, GameShell.run prints its timing
// state after the draw — the time of the pass, the last ten pass times from
// the newest back, the pacing figures — and clears the flag
// (GameShell.java:228-239 @176a85f). Section shell of the fixture is the
// unmodified run() loop's dump; the numbers in it are those of that run, so
// this feeds them to shellDebug and expects the same text back.
func TestShellDebugJavaRef(t *testing.T) {
	want := lagFixture(t)["shell"].printed
	// "key:value" fields of the dump, by key.
	val := map[string]int64{}
	for field := range strings.FieldsSeq(want) {
		k, v, _ := strings.Cut(field, ":")
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			t.Fatalf("fixture field %q: %v", field, err)
		}
		val[k] = n
	}
	c := NewClient()
	for i := range 10 {
		c.OTim[i] = val["otim"+strconv.Itoa(i)]
	}
	c.Fps, c.DelTime, c.MinDel = int(val["fps"]), int(val["deltime"]), int(val["mindel"])
	if val["intex"] != 0 {
		t.Fatalf("fixture has intex:%d; nothing interrupts the Java run loop's sleep", val["intex"])
	}
	got := lagStdout(t, func() {
		c.shellDebug(val["ntime"], int(val["opos"]), int(val["ratio"]), int(val["count"]), int(val["del"]))
	})
	if got != want {
		t.Errorf("shellDebug printed\n%swant (Java)\n%s", got, want)
	}
}

// TestDrawCycleJavaRef: draw counts drawCycle once the error screens are
// ruled out, before it draws (Client.java:1983-1998 @176a85f). Section
// draw-cycle of the fixture: an error screen leaves the counter alone, a
// title-screen draw counts even though (with nothing loaded) it then fails.
func TestDrawCycleJavaRef(t *testing.T) {
	want := lagFixture(t)["draw-cycle"].notes
	t.Cleanup(pix2d.Reset)
	defer platformtest.Install()()
	c := &Client{}
	c.ScreenWidth, c.ScreenHeight = 789, 532
	draw := func() {
		defer func() { _ = recover() }()
		c.Draw()
	}
	c.ErrorHost = true
	draw()
	if got := "error screen: drawCycle=" + strconv.Itoa(int(c.DrawCycle)); got != want[0] {
		t.Errorf("%s, Java %s", got, want[0])
	}
	c.ErrorHost = false
	draw()
	if got := "title screen: drawCycle=" + strconv.Itoa(int(c.DrawCycle)); got != want[1] {
		t.Errorf("%s, Java %s", got, want[1])
	}
}
