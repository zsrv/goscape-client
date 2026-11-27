import jagex2.client.Client;
import jagex2.dash3d.ClientEntity;
import jagex2.dash3d.ClientNpc;

// ForceMove (rev 245.2)
//
// Calls the reference client's unmodified updateForceMovement and
// startForceMovement (Client.java:4919-4964 @176a85f) on a real ClientNpc and
// prints the entity afterwards, plus the packet-size field the Go port's
// versions used to add a dummy argument to.
//
// Run with -Djava.awt.headless=false: Client is an Applet.
public class ForceMove {
	static ClientEntity mk(int facing) {
		ClientEntity e = new ClientNpc();
		e.x = 6400; e.z = 6500; e.size = 1;
		e.forceMoveEndCycle = 100; e.forceMoveStartCycle = 130;
		e.forceMoveStartSceneTileX = 50; e.forceMoveStartSceneTileZ = 50; e.forceMoveEndSceneTileX = 53; e.forceMoveEndSceneTileZ = 48;
		e.forceMoveFaceDirection = facing;
		e.primarySeqId = -1;
		e.seqDelayMove = 7;
		return e;
	}
	public static void main(String[] a) {
		Client c = new Client();
		c.psize = 1234;
		for (int facing = 0; facing < 4; facing++) {
			Client.loopCycle = 110;
			ClientEntity e = mk(facing);
			c.startForceMovement(e);
			System.out.println("startForceMovement facing=" + facing + " x=" + e.x + " z=" + e.z + " dstYaw=" + e.dstYaw + " yaw=" + e.yaw + " seqDelayMove=" + e.seqDelayMove);
		}
		Client.loopCycle = 93;
		ClientEntity e = mk(1);
		c.updateForceMovement(e);
		System.out.println("updateForceMovement x=" + e.x + " z=" + e.z + " dstYaw=" + e.dstYaw + " yaw=" + e.yaw + " seqDelayMove=" + e.seqDelayMove);
		System.out.println("psize=" + c.psize);
	}
}
