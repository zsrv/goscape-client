package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
)

// TestForceMovement pins updateForceMovement / startForceMovement
// (client.java:4378-4426 @cc3781d).
//
// At this revision the reference itself carries the deobfuscator's dummy int:
// startForceMovement(PathingEntity, int) begins with
// `this.packetSize += arg1` (client.java:4401), as do seven other methods
// (2013, 2022, 2478, 2590, 3811, 6384, 6744), and every caller passes 0. The
// Go port reproduces those eight additions; unlike rev-274, where the Java
// has no such parameter, they are the reference here and stay.
//
// Expected values were produced by RUNNING both methods, lifted verbatim,
// under JDK 25.
func TestForceMovement(t *testing.T) {
	prevCycle := clientextras.LoopCycle
	t.Cleanup(func() { clientextras.LoopCycle = prevCycle })

	mk := func(facing int) *entity.PathingEntity {
		e := entity.NewPathingEntity()
		e.X, e.Z, e.Size = 6400, 6500, 1
		e.ForceMoveEndCycle, e.ForceMoveStartCycle = 100, 130
		e.ForceMoveStartSceneTileX, e.ForceMoveStartSceneTileZ = 50, 50
		e.ForceMoveEndSceneTileX, e.ForceMoveEndSceneTileZ = 53, 48
		e.ForceMoveFaceDirection = facing
		e.PrimarySeqID = -1
		e.SeqTrigger = 7
		return e
	}

	c := NewClient()
	c.PacketSize = 1234

	clientextras.LoopCycle = 110
	for facing, wantYaw := range []int{1024, 1536, 0, 512} {
		e := mk(facing)
		c.StartForceMovement(e, 0)
		if e.X != 6592 || e.Z != 6378 || e.DstYaw != wantYaw || e.Yaw != wantYaw || e.SeqTrigger != 0 {
			t.Errorf("startForceMovement facing %d: x, z, dstYaw, yaw, seqTrigger = %d, %d, %d, %d, %d; want 6592, 6378, %d, %d, 0",
				facing, e.X, e.Z, e.DstYaw, e.Yaw, e.SeqTrigger, wantYaw, wantYaw)
		}
	}

	clientextras.LoopCycle = 93
	e := mk(1)
	c.UpdateForceMovement(e)
	if e.X != 6409 || e.Z != 6495 || e.DstYaw != 1536 || e.Yaw != 0 || e.SeqTrigger != 0 {
		t.Errorf("updateForceMovement: x, z, dstYaw, yaw, seqTrigger = %d, %d, %d, %d, %d; want 6409, 6495, 1536, 0, 0",
			e.X, e.Z, e.DstYaw, e.Yaw, e.SeqTrigger)
	}

	if c.PacketSize != 1234 {
		t.Errorf("PacketSize = %d, want 1234 (every caller passes 0)", c.PacketSize)
	}
	// Java harness: packetSize after startForceMovement(e, 5) = 1239.
	clientextras.LoopCycle = 110
	c.StartForceMovement(mk(0), 5)
	if c.PacketSize != 1239 {
		t.Errorf("PacketSize after StartForceMovement(e, 5) = %d, want 1239 as in the reference", c.PacketSize)
	}
}
