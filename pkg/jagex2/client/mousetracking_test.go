package client

import (
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// TestMouseTrackingFlush replays the mouse-tracking flush of the game loop
// against the reference. Expected values come from RUNNING the Java loop
// (Client.java:9349-9407 @32f3062, lifted verbatim into
// tools/javaref/followup/MouseFlush.java, JDK 25) on the same generated
// samples: payload length, the length byte psize1 wrote, a hash of the packet
// after the opcode, a hash of the payload alone, and the delta state left
// behind.
//
// Java's loop has no working size cap (`var4 - out.data < 240` is always
// true), so a payload over 255 bytes gets a wrapped length byte and corrupts
// the outgoing stream. The Go client stops before the sample that would take
// the payload past 255 and sends the rest with the next flush (DEVIATION).
// So: wherever Java's packet is well-formed (payload <= 255) Go's single
// flush must be byte-identical; otherwise Go's flushes must each be
// well-formed, the first as long as fits ("first"), and their payloads
// concatenated must be Java's payload byte for byte.
func TestMouseTrackingFlush(t *testing.T) {
	prevTracked := MouseTracked
	t.Cleanup(func() { MouseTracked = prevTracked })
	MouseTracked = true

	// The generators of MouseFlush.java.
	fill := func(c *Client, n, step int) {
		c.MouseTracking.Length = n
		for i := range n {
			// step 0: every fourth sample idle, the rest small moves;
			// otherwise a jump of step pixels.
			if step == 0 {
				c.MouseTracking.X[i] = 100 + (i-i/4)*3%400
				c.MouseTracking.Y[i] = 100 + (i-i/4)*2%300
			} else {
				c.MouseTracking.X[i] = (i * step) % 765
				c.MouseTracking.Y[i] = (i * step * 7) % 503
			}
		}
		if n > 3 {
			c.MouseTracking.X[3], c.MouseTracking.Y[3] = -1, -1 // mouse left the window
		}
	}
	// A pattern is a list of <kind><count> runs from (0,0): s = a 3-pixel
	// move (2 bytes), j = a 100-pixel move down (3 bytes), i = no move (0
	// bytes; the move after eight or more of them takes 4 bytes).
	pattern := func(c *Client, pat string) {
		n, x, y := 0, 0, 0
		for run := range strings.SplitSeq(pat, " ") {
			count, err := strconv.Atoi(run[1:])
			if err != nil {
				t.Fatalf("bad pattern %q", pat)
			}
			for range count {
				switch run[0] {
				case 's':
					x += 3
				case 'j':
					y = (y + 100) % 500
				}
				c.MouseTracking.X[n], c.MouseTracking.Y[n] = x, y
				n++
			}
		}
		c.MouseTracking.Length = n
	}

	for _, tc := range []struct {
		name                       string // "small" / "jump" with samples and step, or a pattern
		samples, step              int
		payload, lenByte           int   // Java
		hash, payloadHash          int32 // Java
		trackedX, trackedY, tDelta int   // Java's delta state afterwards
		first                      int   // Go's first flush when Java's payload is over 255
	}{
		{"small", 40, 0, 67, 67, 1422897801, 1678157228, 190, 160, 0, 0},
		{"small", 100, 0, 157, 157, 258788497, 1116625678, 325, 250, 0, 0},
		{"small", 127, 0, 197, 197, 441037825, 1473292454, 385, 290, 0, 0},
		{"small", 128, 0, 199, 199, -1150795175, -1505159168, 388, 292, 0, 0},
		{"small", 200, 0, 309, 53, -1210782535, 2002195918, 150, 100, 0, 255},
		{"small", 500, 0, 761, 249, 1263632901, 16845790, 425, 250, 0, 255},
		{"jump", 40, 37, 117, 117, 1837790693, 100953914, 678, 41, 0, 0},
		{"jump", 80, 37, 237, 237, 866708972, 420591801, 628, 341, 0, 0},
		{"jump", 85, 37, 252, 252, 551365284, 863849640, 48, 127, 0, 0},
		{"jump", 86, 37, 255, 255, 67376491, -499535542, 85, 386, 0, 0},
		{"jump", 200, 37, 597, 85, 1984613846, 866021131, 478, 235, 0, 255},
		{"jump", 500, 37, 1497, 217, 1257811916, -121118331, 103, 473, 0, 255},
		// payloads ending exactly at 239, 240, 254 and 255 bytes
		{"s118 j1", 119, 0, 239, 239, -319799956, -1884089029, 354, 100, 0, 0},
		{"s120", 120, 0, 240, 240, 627813680, 1726729536, 360, 0, 0, 0},
		{"s127", 127, 0, 254, 254, 1282849958, 1107727656, 381, 0, 0, 0},
		{"s126 j1", 127, 0, 255, 255, 546603700, -20308333, 378, 100, 0, 0},
		{"s124 j1 i8 s1", 134, 0, 255, 255, -1068124226, -1635036259, 375, 100, 0, 0},
		// the first sample that takes the payload past 255, for each
		// encoding: 2 bytes (from 254 and 255), 3 bytes (from 254, 255 and
		// 253), 4 bytes (from 254, 255, 252 and 253)
		{"s127 s1 s5", 133, 0, 266, 10, 680480706, 1495635000, 399, 0, 0, 254},
		{"s126 j1 s1 s5", 133, 0, 267, 11, 1178390584, -660122333, 396, 100, 0, 255},
		{"s127 j1 s5", 133, 0, 267, 11, 1780215947, -58296970, 396, 100, 0, 254},
		{"s126 j1 j1 s5", 133, 0, 268, 12, 1055169534, 1352257010, 393, 200, 0, 255},
		{"s125 j1 j1 s5", 132, 0, 266, 10, 1859142020, -1620670982, 390, 200, 0, 253},
		{"s127 i8 s1 s5", 141, 0, 268, 12, 1937728203, -2060151617, 399, 0, 0, 254},
		{"s126 j1 i8 s1 s5", 141, 0, 269, 13, 1263821060, -212237327, 396, 100, 0, 255},
		{"s126 i8 s1 s5", 140, 0, 266, 10, 766977582, 1582131876, 396, 0, 0, 252},
		{"s125 j1 i8 s1 s5", 140, 0, 267, 11, 1142955992, -695556925, 393, 100, 0, 253},
		// several packets' worth
		{"s130 j40 i9 s60 j30 s100", 369, 0, 722, 210, 226835570, 1923743008, 764, 0, 35, 254},
	} {
		c := NewClient()
		c.MouseTracking = NewMouseTracking(c)
		c.Out = io.NewPacket(make([]byte, 5000))
		c.Out.Random = io.NewIsaac([4]int{0, 0, 0, 0})
		label := tc.name
		if tc.name == "small" || tc.name == "jump" {
			fill(c, tc.samples, tc.step)
			label += " " + strconv.Itoa(tc.samples)
		} else {
			pattern(c, tc.name)
		}
		if c.MouseTracking.Length != tc.samples {
			t.Fatalf("%s: generated %d samples, Java %d", label, c.MouseTracking.Length, tc.samples)
		}

		// Flush until the queue is empty; a click flushes whatever is left.
		var payload []byte
		var sizes []int
		for len(sizes) == 0 || (c.MouseTracking.Length > 0 && len(sizes) < 20) {
			start := c.Out.Pos
			c.flushMouseTracking()
			n := c.Out.Pos - start - 2
			if n < 0 || n > 255 || int(c.Out.Data[start+1]) != n {
				t.Fatalf("%s: flush %d has %d payload bytes and length byte %d", label, len(sizes)+1, n, c.Out.Data[start+1])
			}
			payload = append(payload, c.Out.Data[start+2:c.Out.Pos]...)
			sizes = append(sizes, n)
			c.MouseClickButton = 1
		}
		var payloadHash int32
		for _, b := range payload {
			payloadHash = payloadHash*31 + int32(int8(b))
		}
		if c.MouseTracking.Length != 0 || len(payload) != tc.payload || payloadHash != tc.payloadHash ||
			c.MouseTrackedX != tc.trackedX || c.MouseTrackedY != tc.trackedY || c.MouseTrackedDelta != tc.tDelta {
			t.Errorf("%s: flushes %v: %d left, %d payload bytes (hash %d), tracked %d,%d,%d; Java %d bytes (hash %d), tracked %d,%d,%d",
				label, sizes, c.MouseTracking.Length, len(payload), payloadHash, c.MouseTrackedX, c.MouseTrackedY, c.MouseTrackedDelta,
				tc.payload, tc.payloadHash, tc.trackedX, tc.trackedY, tc.tDelta)
		}

		if tc.payload <= 255 {
			// Java's packet is well-formed: one flush, the same bytes.
			var hash int32
			for _, b := range c.Out.Data[1:c.Out.Pos] {
				hash = hash*31 + int32(int8(b))
			}
			if len(sizes) != 1 || sizes[0] != tc.lenByte || hash != tc.hash {
				t.Errorf("%s: flushes %v, packet hash %d; Java one flush of %d bytes, hash %d", label, sizes, hash, tc.lenByte, tc.hash)
			}
			continue
		}
		// Java's length byte wrapped (tc.lenByte). Go cuts before the first
		// sample that does not fit.
		if sizes[0] != tc.first {
			t.Errorf("%s: first flush %d bytes, want %d (Java: %d bytes, length byte %d)", label, sizes[0], tc.first, tc.payload, tc.lenByte)
		}
	}
}
