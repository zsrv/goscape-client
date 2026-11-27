package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
)

// TestForceMovement pins exactMove1 / exactMove2 (Client.java:10589-10636
// @32f3062; Go UpdateForceMovement / StartForceMovement) and that they touch
// nothing but the entity: the Go functions used to carry an old deob's dummy
// int parameter that was added to the network PacketSize field (callers
// passed 0), as did UpdateOrbitCamera.
//
// Java's exactMoveStart / exactMoveEnd are Go's ForceMoveEndCycle /
// ForceMoveStartCycle (the 274 deob swapped the names; the port kept its
// own). Expected values were produced by RUNNING both methods, lifted
// verbatim, under JDK 25.
func TestForceMovement(t *testing.T) {
	prevCycle := clientextras.LoopCycle
	t.Cleanup(func() { clientextras.LoopCycle = prevCycle })

	mk := func(facing int) *entity.ClientEntity {
		e := entity.NewClientEntity()
		e.X, e.Z, e.Size = 6400, 6500, 1
		e.ForceMoveEndCycle, e.ForceMoveStartCycle = 100, 130 // Java: exactMoveStart, exactMoveEnd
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
		c.StartForceMovement(e)
		if e.X != 6592 || e.Z != 6378 || e.DstYaw != wantYaw || e.Yaw != wantYaw || e.SeqTrigger != 0 {
			t.Errorf("exactMove2 facing %d: x, z, dstYaw, yaw, animDelayMove = %d, %d, %d, %d, %d; want 6592, 6378, %d, %d, 0",
				facing, e.X, e.Z, e.DstYaw, e.Yaw, e.SeqTrigger, wantYaw, wantYaw)
		}
	}

	clientextras.LoopCycle = 93
	e := mk(1)
	c.UpdateForceMovement(e)
	if e.X != 6409 || e.Z != 6495 || e.DstYaw != 1536 || e.Yaw != 0 || e.SeqTrigger != 0 {
		t.Errorf("exactMove1: x, z, dstYaw, yaw, animDelayMove = %d, %d, %d, %d, %d; want 6409, 6495, 1536, 0, 0",
			e.X, e.Z, e.DstYaw, e.Yaw, e.SeqTrigger)
	}

	if c.PacketSize != 1234 {
		t.Errorf("PacketSize = %d, want 1234 untouched", c.PacketSize)
	}
}
