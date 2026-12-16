package client

import "testing"

// TestRenderFlamesSwallowsLoopFailure pins the control flow of renderFlames
// (Client.java:11083-11114 @2e62978): the flame thread's loop sits in
//
//	try { ... } catch (Exception var10) { }
//
// and `flameThread = false` after it runs whether or not the loop threw.
//
// The client here has the loop condition set and no flame buffers, so
// updateFlames fails on its first write to a flame buffer. The expected values
// are the output of tools/javaref/followup/FlameCatch.java, which runs the
// unmodified reference method in the same state:
//
//	renderFlames, no flame buffers: escaped=nothing flameThread=false flameActive=true flameCycle=1
//
// flameCycle (Client.java:11091) counts the pass the loop began before it
// failed.
func TestRenderFlamesSwallowsLoopFailure(t *testing.T) {
	c := NewClient()
	c.FlameBuffer3 = nil
	c.FlameActive.Store(true)

	var escaped any
	func() {
		defer func() { escaped = recover() }()
		c.RenderFlames()
	}()

	if escaped != nil {
		t.Errorf("RenderFlames panicked: %v; Java's catch-all swallows it and the thread ends", escaped)
	}
	if c.FlameThread.Load() {
		t.Errorf("FlameThread = true, want false: the statement after the try block did not run")
	}
	if !c.FlameActive.Load() {
		t.Errorf("FlameActive = false, want true: the catch does not clear it")
	}
	if n := c.FlameCycle.Load(); n != 1 {
		t.Errorf("FlameCycle = %d, Java 1", n)
	}
}
