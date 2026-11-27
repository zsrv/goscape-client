package client

import (
	"math"
	"slices"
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

// TestPushProjectilesZeroLengthFlight covers a projectile whose target
// point is its own source point (the server launches one at a target
// standing on the shooter's tile). ClientProj.updateVelocity then divides 0
// by the zero distance (ClientProj.java:99-116 @176a85f), x/y/z go NaN, and
// pushProjectiles hands `(int) proj.z, (int) proj.x, (int) proj.y` to
// World3D.addTemporary (Client.java:6020): Java's cast makes that (0, 0, 0),
// so the projectile is parked on tile (0, 0) of the scene for its lifetime.
// Go's float-to-int conversion of NaN is implementation-defined; on amd64
// it gave math.MinInt64 and the sprite landed nowhere.
//
// Expected values were produced by RUNNING this revision's unmodified
// pushProjectiles on a reference Client with a real World3D under JDK 25
// (tools/javaref/client245/ProjNaN.java): "src==dst ... yaw=1024 pitch=0 ->
// tile(0,0) sprite x=0 y=0 z=0 angle=1024", and for the ordinary flight of
// the second case four tiles (50..51, 50..51) holding x=6527 y=-162 z=6495
// angle=1384.
func TestPushProjectilesZeroLengthFlight(t *testing.T) {
	prevCycle := clientextras.LoopCycle
	t.Cleanup(func() { clientextras.LoopCycle = prevCycle })
	clientextras.LoopCycle = 100

	type tile struct{ x, z int }
	tests := []struct {
		name                string
		dstX, dstZ          int
		wantNaN             bool
		tiles               []tile
		x, y, z, yaw, pitch int
	}{
		{"src == dst", 6464, 6464, true, []tile{{0, 0}}, 0, 0, 0, 1024, 0},
		{"src != dst", 6720, 6592, false, []tile{{50, 50}, {50, 51}, {51, 50}, {51, 51}}, 6527, -162, 6495, 1384, 1925},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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

			// Java harness: new ClientProj(srcY -160, arc 64, level 0, srcZ,
			// endCycle 130, dstHeight 0, graphic 0, peak 16, target 0, srcX,
			// startCycle 90); updateVelocity(dstX, dstZ, 100, -200).
			proj := &entity.ClientProj{
				SpotAnim:   &spotanimtype.SpotAnimType{},
				SrcX:       6464,
				SrcZ:       6464,
				SrcY:       -160,
				StartCycle: 90,
				LastCycle:  130,
				PeakPitch:  16,
				Arc:        64,
			}
			proj.UpdateVelocity(-200, tt.dstZ, tt.dstX, 100)
			c.Projectiles.AddTail(datastruct.NewLinkable(proj))

			c.PushProjectiles()

			if got := math.IsNaN(proj.X) && math.IsNaN(proj.Y) && math.IsNaN(proj.Z); got != tt.wantNaN {
				t.Fatalf("X, Y, Z = %v, %v, %v; NaN wanted: %v", proj.X, proj.Y, proj.Z, tt.wantNaN)
			}

			if proj.Yaw != tt.yaw || proj.Pitch != tt.pitch {
				t.Errorf("yaw, pitch = %d, %d; want %d, %d", proj.Yaw, proj.Pitch, tt.yaw, tt.pitch)
			}
			var got []tile
			for x := range 104 {
				for z := range 104 {
					sq := c.Scene.LevelTiles[0][x][z]
					if sq == nil {
						continue
					}
					for i := range sq.LocCount {
						got = append(got, tile{x, z})
						if s := sq.Locs[i]; s.X != tt.x || s.Y != tt.y || s.Z != tt.z || s.Yaw != tt.yaw {
							t.Errorf("tile (%d,%d) sprite x, y, z, yaw = %d, %d, %d, %d; want %d, %d, %d, %d", x, z, s.X, s.Y, s.Z, s.Yaw, tt.x, tt.y, tt.z, tt.yaw)
						}
					}
				}
			}
			if !slices.Equal(got, tt.tiles) {
				t.Errorf("sprite filed under tiles %v, want %v", got, tt.tiles)
			}
		})
	}
}
