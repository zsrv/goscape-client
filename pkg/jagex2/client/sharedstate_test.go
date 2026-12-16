package client

import (
	"testing"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix32"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixmap"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform/platformtest"
)

// flameClient has just what the flame thread reads and writes.
func flameClient(t *testing.T) *Client {
	t.Cleanup(platformtest.Install())
	c := NewClient()
	c.ImageTitle0 = pixmap.NewPixMap(128, 265)
	c.ImageTitle1 = pixmap.NewPixMap(128, 265)
	c.ImageFlamesLeft = pix32.NewPix321(128, 265)
	c.ImageFlamesRight = pix32.NewPix321(128, 265)
	c.FlameGradient = make([]int, 256)
	c.FlameGradient0 = make([]int, 256)
	c.FlameGradient1 = make([]int, 256)
	c.FlameGradient2 = make([]int, 256)
	c.FlameBuffer0 = make([]int, 32768)
	c.FlameBuffer1 = make([]int, 32768)
	c.FlameBuffer2 = make([]int, 32768)
	c.FlameBuffer3 = make([]int, 32768)
	return c
}

// TestFlameThreadSharesNothingUnsynchronized runs the flame thread beside what
// the game loop does meanwhile: count LoopCycle, draw the two flame tiles,
// stop the flames and drop the buffers. `go test -race` is the check; without
// it the test only shows that stopFlames waits for the thread.
func TestFlameThreadSharesNothingUnsynchronized(t *testing.T) {
	prev := clientextras.LoopCycle
	t.Cleanup(func() {
		clientextras.LoopCycle = prev
		clientextras.SharedLoopCycle.Store(int64(prev))
	})
	c := flameClient(t)
	for round := range 3 {
		c.startFlames()
		if !c.FlameThread.Load() {
			t.Fatal("startFlames returned with FlameThread clear: stopFlames would not wait")
		}
		for range 10 * round { // round 0 stops a thread that may not have run yet
			c.Loop()
			c.flameMu.Lock()
			c.ImageTitle0.Draw(0, 0)
			c.ImageTitle1.Draw(637, 0)
			c.flameMu.Unlock()
			time.Sleep(2 * time.Millisecond)
		}
		c.stopFlames()
		if c.FlameThread.Load() || c.FlameActive.Load() {
			t.Fatal("stopFlames returned with the flame thread running")
		}
		// the caller's goroutine owns the buffers now
		clear(c.FlameBuffer3)
		c.ImageTitle0.Data[0]++
	}
}

// TestFlamesUseTheLoopCycle: the flames' sway follows the game loop's cycle,
// read through its shared copy.
func TestFlamesUseTheLoopCycle(t *testing.T) {
	prev := clientextras.SharedLoopCycle.Load()
	t.Cleanup(func() { clientextras.SharedLoopCycle.Store(prev) })
	c := flameClient(t)
	for _, tc := range []struct{ cycle, want int }{{0, 0}, {20, 40}, {60, -32}} {
		clientextras.SharedLoopCycle.Store(int64(tc.cycle))
		c.UpdateFlames()
		if got := c.FlameLineOffset[255]; got != tc.want {
			t.Errorf("cycle %d: line offset %d, want %d", tc.cycle, got, tc.want)
		}
	}
}

// TestMouseSamplerReadsWholePositions: the sampler goroutine gets the mouse
// position as one value, the (-1, -1) of a mouse that left the window
// included. Under `go test -race` it is also the check that the sampler and
// the input handlers share nothing else.
func TestMouseSamplerReadsWholePositions(t *testing.T) {
	c := NewClient()
	mt := NewMouseTracking(c)
	done := make(chan struct{})
	go func() {
		mt.Run()
		close(done)
	}()
	for i := range 60 {
		c.handleMouseMove(platform.MouseMove{X: i, Y: 1000 + i})
		time.Sleep(2 * time.Millisecond)
	}
	c.handleMouseCross(platform.MouseCross{Entered: false})
	if x, y := c.mouseSample(); x != -1 || y != -1 {
		t.Errorf("after the mouse left the sample is %d,%d, want -1,-1", x, y)
	}
	mt.Active.Store(false)
	<-done
	for i := range mt.Length {
		x, y := mt.X[i], mt.Y[i]
		if y != 1000+x && !(x == 0 && y == 0) && !(x == -1 && y == -1) {
			t.Errorf("sample %d is %d,%d: the mouse was never there", i, x, y)
		}
	}
	if mt.Length < 2 {
		t.Errorf("%d samples in 120 ms, want at least 2", mt.Length)
	}
}
