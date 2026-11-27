package client

import (
	"slices"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform/platformtest"
)

// Regression: the host-shell refactor (036edcb) removed InitApplication, which
// used to set ScreenWidth/Height from the window size. RunShell must
// re-establish them from the active backend BEFORE the first DrawProgress, or
// ensureOverlay allocates a 0x0 PixMap whose empty pixel slice crashes the
// native gl.Ptr (panic: reflect: slice index out of range). This test does NOT
// hand-set the dimensions — it exercises the production init path.
func TestInitScreenSize_PopulatesNonEmptyOverlayFromBackend(t *testing.T) {
	t.Cleanup(pix2d.Reset)
	defer platformtest.Install()() // fake backend Size() = 789x532

	c := &Client{} // ScreenWidth/Height intentionally left zero

	c.initScreenSize()

	if c.ScreenWidth != 789 || c.ScreenHeight != 532 {
		t.Fatalf("initScreenSize set (%d,%d); want (789,532) from backend",
			c.ScreenWidth, c.ScreenHeight)
	}

	// With dims set, the overlay must allocate non-empty (the crash precondition).
	c.Refresh = true
	c.DrawProgressGameShell("Loading...", 0)
	if c.OverlayPixMap == nil || len(c.OverlayPixMap.Data) == 0 {
		t.Fatalf("overlay empty after boot init; native gl.Ptr would panic")
	}
	if c.OverlayPixMap.Width != 789 || c.OverlayPixMap.Height != 532 {
		t.Errorf("overlay size = (%d,%d); want (789,532)",
			c.OverlayPixMap.Width, c.OverlayPixMap.Height)
	}
}

func TestDrawProgressGameShell_ClearsRefreshAndPopulatesOverlay(t *testing.T) {
	t.Cleanup(pix2d.Reset)
	defer platformtest.Install()()

	c := &Client{}
	c.ScreenWidth = 789
	c.ScreenHeight = 532
	c.Refresh = true

	c.DrawProgressGameShell("Connecting to fileserver", 25)

	if c.Refresh {
		t.Errorf("Refresh = true after DrawProgressGameShell; want false")
	}
	if c.OverlayPixMap == nil {
		t.Fatalf("OverlayPixMap nil after DrawProgressGameShell")
	}
	if c.OverlayPixMap.Width != 789 || c.OverlayPixMap.Height != 532 {
		t.Errorf("OverlayPixMap size = (%d,%d); want (789,532)",
			c.OverlayPixMap.Width, c.OverlayPixMap.Height)
	}
	// Verify at least one red pixel from the bar fill exists somewhere
	// in the overlay buffer (indicating draw calls actually fired).
	if !slices.Contains(c.OverlayPixMap.Data, 0x8C1111) {
		t.Errorf("no 0x8C1111 (bar red) pixels found in overlay; draw did not fire")
	}
}

// TestDrawProgressGameShell_BarGeometry compares the boot progress bar with
// Java's. GameShell.drawProgress (GameShell.java:550-556 @cc3781d) draws its
// outline with java.awt.Graphics.drawRect(x, y, 304, 34), which covers 305 by
// 35 pixels (the right and bottom edges are at x + width and y + height).
// Expected values from running tools/javaref/client225/ProgressBar.java
// (`ProgressBar 789 532 0 25 100`, the rectangles on an off-screen image
// filled with 0x102030):
//
//	percent 0 red x 242..546 y 248..282 count 676 black 9000 hash -393509999
//	percent 25 red x 242..546 y 248..282 count 2926 black 6750 hash -1373033231
//	percent 100 red x 242..546 y 248..282 count 9676 black 0 hash -1918190703
func TestDrawProgressGameShell_BarGeometry(t *testing.T) {
	t.Cleanup(pix2d.Reset)
	defer platformtest.Install()()

	for _, want := range []struct {
		percent, red, black int
		hash                int32
	}{
		{0, 676, 9000, -393509999},
		{25, 2926, 6750, -1373033231},
		{100, 9676, 0, -1918190703},
	} {
		c := &Client{}
		c.ScreenWidth = 789
		c.ScreenHeight = 532
		c.ensureOverlay()
		for i := range c.OverlayPixMap.Data {
			c.OverlayPixMap.Data[i] = 0x102030
		}
		c.DrawProgressGameShell("", want.percent)

		minX, maxX, minY, maxY, red, black := 1<<30, -1, 1<<30, -1, 0, 0
		hash := int32(17)
		for i, p := range c.OverlayPixMap.Data {
			hash = hash*31 + int32(p)
			if p == 0 {
				black++
			}
			if p != 0x8C1111 {
				continue
			}
			red++
			x, y := i%789, i/789
			minX, maxX = min(minX, x), max(maxX, x)
			minY, maxY = min(minY, y), max(maxY, y)
		}
		if minX != 242 || maxX != 546 || minY != 248 || maxY != 282 || red != want.red || black != want.black || hash != want.hash {
			t.Errorf("percent %d: red x %d..%d y %d..%d count %d black %d hash %d; Java has x 242..546 y 248..282 count %d black %d hash %d",
				want.percent, minX, maxX, minY, maxY, red, black, hash, want.red, want.black, want.hash)
		}
	}
}
