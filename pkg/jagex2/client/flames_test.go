package client

import "testing"

// TestRunFlamesSwallowsLoopFailure pins the control flow of runFlames
// (client.java:6695-6724 @cc3781d): the flame thread's loop sits in
//
//	try { ... } catch (Exception var10) { }
//
// and `flameThread = false` after it runs whether or not the loop threw.
//
// The client here has the loop condition set and no flame buffers, so
// updateFlames fails on its first write to flameBuffer3. The expected values
// are the output of tools/javaref/client225/FlameCatch.java, which runs the
// unmodified reference method in the same state:
//
//	runFlames, no flame buffers: escaped=nothing flameThread=false flameActive=true
func TestRunFlamesSwallowsLoopFailure(t *testing.T) {
	c := NewClient()
	c.FlameBuffer3 = nil
	c.FlameActive.Store(true)

	var escaped any
	func() {
		defer func() { escaped = recover() }()
		c.RunFlames()
	}()

	if escaped != nil {
		t.Errorf("RunFlames panicked: %v; Java's catch-all swallows it and the thread ends", escaped)
	}
	if c.FlameThread.Load() {
		t.Errorf("FlameThread = true, want false: the statement after the try block did not run")
	}
	if !c.FlameActive.Load() {
		t.Errorf("FlameActive = false, want true: the catch does not clear it")
	}
}
