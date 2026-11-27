package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// TestMouseTrackingFlush replays the mouse-tracking flush of the game loop
// against the reference. Expected values come from RUNNING the Java loop
// (Client.java:9349-9407 @32f3062, lifted verbatim into
// tools/javaref/followup/MouseFlush.java, JDK 25) on the same generated
// samples: payload length, the length byte psize1 wrote, and a hash of the
// packet bytes after the opcode.
//
// Java's loop has no working size cap (`var4 - out.data < 240` is always
// true), so a payload over 255 bytes gets a wrapped length byte — the
// "javaLen" column — and corrupts the outgoing stream. The Go client stops a
// flush once 240 bytes are written (DEVIATION). Rows whose Java payload stays
// under 240 bytes must match Java byte for byte; the others must be a valid
// packet and deliver the same samples over several flushes.
func TestMouseTrackingFlush(t *testing.T) {
	prevTracked := MouseTracked
	t.Cleanup(func() { MouseTracked = prevTracked })
	MouseTracked = true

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

	for _, tc := range []struct {
		name                 string
		samples, step        int
		javaPayload, javaLen int
		javaHash             int32
		trackedX, trackedY   int // Java's mouseTrackedX/Y once every sample is flushed
	}{
		{"small", 40, 0, 67, 67, 1422897801, 190, 160},
		{"small", 100, 0, 157, 157, 258788497, 325, 250},
		{"small", 127, 0, 197, 197, 441037825, 385, 290},
		{"small", 128, 0, 199, 199, -1150795175, 388, 292},
		{"small", 200, 0, 309, 53, -1210782535, 150, 100},
		{"small", 500, 0, 761, 249, 1263632901, 425, 250},
		{"jump", 40, 37, 117, 117, 1837790693, 678, 41},
		{"jump", 80, 37, 237, 237, 866708972, 628, 341},
		{"jump", 85, 37, 252, 252, 551365284, 48, 127},
		{"jump", 86, 37, 255, 255, 67376491, 85, 386},
		{"jump", 200, 37, 597, 85, 1984613846, 478, 235},
		{"jump", 500, 37, 1497, 217, 1257811916, 103, 473},
	} {
		c := NewClient()
		c.MouseTracking = NewMouseTracking(c)
		c.Out = io.NewPacket(make([]byte, 5000))
		c.Out.Random = io.NewIsaac([4]int{0, 0, 0, 0})
		fill(c, tc.samples, tc.step)

		c.flushMouseTracking()
		payload := c.Out.Pos - 2
		lenByte := int(c.Out.Data[1])
		var hash int32
		for _, b := range c.Out.Data[1:c.Out.Pos] {
			hash = hash*31 + int32(int8(b))
		}

		if tc.javaPayload < 240 {
			if payload != tc.javaPayload || lenByte != tc.javaLen || hash != tc.javaHash || c.MouseTracking.Length != 0 {
				t.Errorf("%s %d: payload %d, length byte %d, hash %d, %d left; Java %d, %d, %d, 0",
					tc.name, tc.samples, payload, lenByte, hash, c.MouseTracking.Length, tc.javaPayload, tc.javaLen, tc.javaHash)
			}
			continue
		}

		// Capped: a valid packet now, the rest in later flushes.
		if payload < 240 || payload > 243 || lenByte != payload {
			t.Errorf("%s %d: first flush payload %d with length byte %d; want 240..243 and equal (Java: %d bytes, length byte %d)",
				tc.name, tc.samples, payload, lenByte, tc.javaPayload, tc.javaLen)
		}
		total, flushes := payload, 1
		for c.MouseTracking.Length > 0 && flushes < 20 {
			c.MouseClickButton = 1 // a click flushes whatever is queued
			start := c.Out.Pos
			c.flushMouseTracking()
			n := c.Out.Pos - start - 2
			if n > 243 || int(c.Out.Data[start+1]) != n {
				t.Errorf("%s %d: flush %d payload %d with length byte %d", tc.name, tc.samples, flushes+1, n, c.Out.Data[start+1])
			}
			total += n
			flushes++
		}
		// Same samples, same encoding: the bytes add up to Java's payload and
		// the delta state ends where Java's does.
		if c.MouseTracking.Length != 0 || total != tc.javaPayload || c.MouseTrackedX != tc.trackedX || c.MouseTrackedY != tc.trackedY || c.MouseTrackedDelta != 0 {
			t.Errorf("%s %d: %d flushes, %d bytes in all, %d left, tracked %d,%d,%d; Java %d bytes, tracked %d,%d,0",
				tc.name, tc.samples, flushes, total, c.MouseTracking.Length, c.MouseTrackedX, c.MouseTrackedY, c.MouseTrackedDelta, tc.javaPayload, tc.trackedX, tc.trackedY)
		}
	}
}
