package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
)

// TestForceMovement pins updateForceMovement / startForceMovement
// (Client.java:4919-4964 @176a85f) and that they touch nothing but the
// entity: StartForceMovement used to carry a dummy int parameter that was
// added to the network PacketSize field (callers passed 0), as did
// UpdateOrbitCamera and HandleChatMouseInput. The reference has no such
// parameter and never adds to psize.
//
// Expected values were produced by RUNNING this revision's two unmodified
// methods on a reference Client and a real ClientNpc under JDK 25
// (tools/javaref/client245/ForceMove.java).
func TestForceMovement(t *testing.T) {
	prevCycle := clientextras.LoopCycle
	t.Cleanup(func() { clientextras.LoopCycle = prevCycle })

	mk := func(facing int) *entity.ClientEntity {
		e := entity.NewClientEntity()
		e.X, e.Z, e.Size = 6400, 6500, 1
		e.ForceMoveEndCycle, e.ForceMoveStartCycle = 100, 130 // Java: forceMoveEndCycle, forceMoveStartCycle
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
			t.Errorf("startForceMovement facing %d: x, z, dstYaw, yaw, seqDelayMove = %d, %d, %d, %d, %d; want 6592, 6378, %d, %d, 0",
				facing, e.X, e.Z, e.DstYaw, e.Yaw, e.SeqTrigger, wantYaw, wantYaw)
		}
	}

	clientextras.LoopCycle = 93
	e := mk(1)
	c.UpdateForceMovement(e)
	if e.X != 6409 || e.Z != 6495 || e.DstYaw != 1536 || e.Yaw != 0 || e.SeqTrigger != 0 {
		t.Errorf("updateForceMovement: x, z, dstYaw, yaw, seqDelayMove = %d, %d, %d, %d, %d; want 6409, 6495, 1536, 0, 0",
			e.X, e.Z, e.DstYaw, e.Yaw, e.SeqTrigger)
	}

	if c.PacketSize != 1234 {
		t.Errorf("PacketSize = %d, want 1234 untouched", c.PacketSize)
	}
}
