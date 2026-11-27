package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
)

// TestBuildSceneSwallowsBuildFailure pins the control flow of buildScene
// (Client.java:3294-3428 @01f1608): the whole scene assembly sits in
//
//	try { ... } catch (Exception ignore) { }
//
// and the tail after it (LocType.modelCacheStatic.clear(),
// Pix3D.initPool(20), onDemand.clearPrefetches(), the border-map prefetch)
// runs whether or not the build threw. The build can throw on bad map data
// — a loc id past the config table, a level above 3, more occluders than
// the fixed array holds, a zero blend total — and on sortObjStacks'
// addHead(null); the reference then carries on with whatever was built.
//
// The client here has no scene, so the build fails on its sixth statement
// (Java: this.scene.reset() on null). The tail must still run. It ends in
// onDemand.clearPrefetches(), and this client has no OnDemand either: that
// failure is outside the try in Java too, so it is expected to escape.
func TestBuildSceneSwallowsBuildFailure(t *testing.T) {
	prevPool, prevSize, prevLow := pix3d.TexelPool, pix3d.PoolSize, LowMemory
	t.Cleanup(func() { pix3d.TexelPool, pix3d.PoolSize, LowMemory = prevPool, prevSize, prevLow })
	pix3d.TexelPool, pix3d.PoolSize, LowMemory = nil, 0, false

	c := NewClient()
	c.MinimapLevel = 3

	var escaped any
	func() {
		defer func() { escaped = recover() }()
		c.BuildScene()
	}()

	if c.MinimapLevel != -1 {
		t.Errorf("MinimapLevel = %d, want -1 (first statement of the try block)", c.MinimapLevel)
	}
	if pix3d.PoolSize != 20 {
		t.Errorf("pix3d.PoolSize = %d, want 20: the tail after the try block did not run", pix3d.PoolSize)
	}
	if escaped == nil {
		t.Errorf("BuildScene returned normally; the tail's onDemand.clearPrefetches() on a nil OnDemand is outside the try block and must still fail")
	}
}
