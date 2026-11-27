package client

import (
	"math"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/spotanimtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/world3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct"
)

// TestJavaD2I pins the (int) cast of a double as Java defines it
// (JLS 5.1.3): NaN is 0 and out-of-range values saturate. Go leaves both
// implementation-defined (amd64 yields math.MinInt64 for NaN). Expected
// values were produced by RUNNING `(int) v` under JDK 25.
func TestJavaD2I(t *testing.T) {
	tests := []struct {
		in   float64
		want int
	}{
		{math.NaN(), 0},
		{math.Inf(1), 2147483647},
		{math.Inf(-1), -2147483648},
		{1e10, 2147483647},
		{-1e10, -2147483648},
		{2147483647.5, 2147483647},
		{-2147483648.5, -2147483648},
		{2.9, 2},
		{-2.9, -2},
		{0, 0},
		{math.Copysign(0, -1), 0},
	}
	for _, tt := range tests {
		if got := javaD2I(tt.in); got != tt.want {
			t.Errorf("javaD2I(%v) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

// TestPushProjectilesZeroLengthFlight covers a projectile whose target point
// is its own source point (the server launches one at a target standing on
// the shooter's tile). ProjectileEntity.updateVelocity then divides 0 by the
// zero distance (ProjectileEntity.java:101-105 @cc3781d), x/y/z go NaN, and
// pushProjectiles hands `(int) var2.z, ..., (int) var2.x, ..., (int) var2.y`
// to World3D.addTemporary (client.java:6449): Java's cast makes that
// (0, 0, 0), so the projectile is parked on tile (0, 0) of the scene for its
// lifetime. Go's float-to-int conversion of NaN is implementation-defined;
// on amd64 it gave math.MinInt64 and the sprite landed nowhere.
//
// The (0, 0, 0) position and the 1024 yaw were produced by RUNNING this
// revision's updateVelocity + update + the three casts, lifted verbatim,
// under JDK 25; that addTemporary then files the sprite under tile (0, 0)
// was READ (World3D.java:440-541).
func TestPushProjectilesZeroLengthFlight(t *testing.T) {
	prevCycle := clientextras.LoopCycle
	t.Cleanup(func() { clientextras.LoopCycle = prevCycle })
	clientextras.LoopCycle = 100

	c := NewClient()
	c.LevelTileFlags = make([][][]int8, 4)
	c.LevelHeightMap = make([][][]int, 4)
	for l := range 4 {
		c.LevelTileFlags[l] = make([][]int8, 104)
		c.LevelHeightMap[l] = make([][]int, 105)
		for x := range 105 {
			if x < 104 {
				c.LevelTileFlags[l][x] = make([]int8, 104)
			}
			c.LevelHeightMap[l][x] = make([]int, 105)
		}
	}
	c.Scene = world3d.NewWorld3D(c.LevelHeightMap, 104, 4, 104)
	c.SceneDelta = 1

	// Java harness: srcX = srcZ = 6464, srcY = -160, lastCycle = 130,
	// peakPitch = 16, arc = 64; updateVelocity(-200, 6464, 6464, 100);
	// update(1).
	proj := &entity.ProjectileEntity{
		SpotAnim:  &spotanimtype.SpotAnimType{},
		SrcX:      6464,
		SrcZ:      6464,
		SrcY:      -160,
		LastCycle: 130,
		PeakPitch: 16,
		Arc:       64,
	}
	proj.UpdateVelocity(-200, 6464, 6464, 100)
	if !math.IsNaN(proj.X) || !math.IsNaN(proj.Z) {
		t.Fatalf("zero-length flight: X, Z = %v, %v; want NaN, NaN", proj.X, proj.Z)
	}
	c.Projectiles.AddTail(datastruct.NewLinkable(proj))

	c.PushProjectiles()

	sq := c.Scene.LevelTiles[0][0][0]
	if sq == nil || sq.LocCount != 1 {
		t.Fatalf("tile (0,0) holds no sprite; Java files the NaN projectile there")
	}
	if s := sq.Locs[0]; s.X != 0 || s.Y != 0 || s.Z != 0 || s.Yaw != 1024 {
		t.Errorf("sprite x, y, z, yaw = %d, %d, %d, %d; want 0, 0, 0, 1024", s.X, s.Y, s.Z, s.Yaw)
	}
}
