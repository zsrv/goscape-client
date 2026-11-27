package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
)

// TestBuildSceneSwallowsBuildFailure pins the control flow of buildScene
// (client.java:8519-8599 @cc3781d): the whole scene assembly sits in
//
//	try { ... } catch (Exception var13) { }
//
// and the tail after it (LocType.modelCacheStatic.clear(), System.gc(),
// Pix3D.initPool(20)) runs whether or not the build threw. The build can
// throw on bad map data — a loc id past the config table, a level above 3,
// more occluders than the fixed array holds, a BZip2 stream longer than the
// 100000-byte buffer — and on sortObjStacks' addHead(null); the reference
// then carries on with whatever was built.
//
// buildScene is only called from read() (client.java:10354, 10362), whose
// catch reports "T2" and logs out: a build failure that escaped BuildScene —
// as it did before the recover was added — ended the session in the Go port
// (Read's recover), where the reference stays logged in.
//
// The client here has no scene, so the build fails on its eighth statement
// (Java: this.scene.reset() on null). The tail must still run and
// BuildScene must return normally.
func TestBuildSceneSwallowsBuildFailure(t *testing.T) {
	prevPool, prevSize := pix3d.TexelPool, pix3d.PoolSize
	t.Cleanup(func() { pix3d.TexelPool, pix3d.PoolSize = prevPool, prevSize })
	pix3d.TexelPool, pix3d.PoolSize = nil, 0

	c := NewClient()
	c.MinimapLevel = 3

	var escaped any
	func() {
		defer func() { escaped = recover() }()
		c.BuildScene()
	}()

	if escaped != nil {
		t.Errorf("BuildScene panicked with %v; Java's empty catch swallows a failed build", escaped)
	}
	if c.MinimapLevel != -1 {
		t.Errorf("MinimapLevel = %d, want -1 (first statement of the try block)", c.MinimapLevel)
	}
	if pix3d.PoolSize != 20 {
		t.Errorf("pix3d.PoolSize = %d, want 20: the tail after the try block did not run", pix3d.PoolSize)
	}
}
