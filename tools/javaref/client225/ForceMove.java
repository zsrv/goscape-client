// updateForceMovement / startForceMovement lifted verbatim from deob/client.java:4378-4426 @cc3781d
// (arg0. is a PathingEntity stand-in; SeqType.instances is never reached: primarySeqId is -1 in every case,
// which short-circuits the delay check).
public class ForceMove {
	static class E {
		int x, z, size = 1, forceMoveEndCycle, forceMoveStartCycle, forceMoveStartSceneTileX, forceMoveStartSceneTileZ, forceMoveEndSceneTileX, forceMoveEndSceneTileZ, forceMoveFaceDirection;
		int seqTrigger = 7, dstYaw, yaw, primarySeqId = -1, primarySeqDelay, primarySeqCycle, primarySeqFrame;
	}
	static class SeqType { int[] delay; static SeqType[] instances = new SeqType[0]; }
	static int loopCycle;
	int packetSize = 1234;

	void updateForceMovement(E arg0) {
		int var3 = arg0.forceMoveEndCycle - loopCycle;
		int var4 = arg0.forceMoveStartSceneTileX * 128 + arg0.size * 64;
		int var5 = arg0.forceMoveStartSceneTileZ * 128 + arg0.size * 64;
		arg0.x += (var4 - arg0.x) / var3;
		arg0.z += (var5 - arg0.z) / var3;
		arg0.seqTrigger = 0;
		if (arg0.forceMoveFaceDirection == 0) {
			arg0.dstYaw = 1024;
		}
		if (arg0.forceMoveFaceDirection == 1) {
			arg0.dstYaw = 1536;
		}
		if (arg0.forceMoveFaceDirection == 2) {
			arg0.dstYaw = 0;
		}
		if (arg0.forceMoveFaceDirection == 3) {
			arg0.dstYaw = 512;
		}
	}

	void startForceMovement(E arg0, int arg1) {
		packetSize += arg1;
		if (arg0.forceMoveStartCycle == loopCycle || arg0.primarySeqId == -1 || arg0.primarySeqDelay != 0 || arg0.primarySeqCycle + 1 > SeqType.instances[arg0.primarySeqId].delay[arg0.primarySeqFrame]) {
			int var3 = arg0.forceMoveStartCycle - arg0.forceMoveEndCycle;
			int var4 = loopCycle - arg0.forceMoveEndCycle;
			int var5 = arg0.forceMoveStartSceneTileX * 128 + arg0.size * 64;
			int var6 = arg0.forceMoveStartSceneTileZ * 128 + arg0.size * 64;
			int var7 = arg0.forceMoveEndSceneTileX * 128 + arg0.size * 64;
			int var8 = arg0.forceMoveEndSceneTileZ * 128 + arg0.size * 64;
			arg0.x = (var5 * (var3 - var4) + var7 * var4) / var3;
			arg0.z = (var6 * (var3 - var4) + var8 * var4) / var3;
		}
		arg0.seqTrigger = 0;
		if (arg0.forceMoveFaceDirection == 0) {
			arg0.dstYaw = 1024;
		}
		if (arg0.forceMoveFaceDirection == 1) {
			arg0.dstYaw = 1536;
		}
		if (arg0.forceMoveFaceDirection == 2) {
			arg0.dstYaw = 0;
		}
		if (arg0.forceMoveFaceDirection == 3) {
			arg0.dstYaw = 512;
		}
		arg0.yaw = arg0.dstYaw;
	}

	static E mk(int facing) {
		E e = new E();
		e.x = 6400; e.z = 6500;
		e.forceMoveEndCycle = 100; e.forceMoveStartCycle = 130;
		e.forceMoveStartSceneTileX = 50; e.forceMoveStartSceneTileZ = 50; e.forceMoveEndSceneTileX = 53; e.forceMoveEndSceneTileZ = 48;
		e.forceMoveFaceDirection = facing;
		return e;
	}

	public static void main(String[] a) {
		ForceMove c = new ForceMove();
		for (int facing = 0; facing < 4; facing++) {
			loopCycle = 110;
			E e = mk(facing);
			c.startForceMovement(e, 0);
			System.out.println("startForceMovement facing=" + facing + " x=" + e.x + " z=" + e.z + " dstYaw=" + e.dstYaw + " yaw=" + e.yaw + " seqTrigger=" + e.seqTrigger);
		}
		loopCycle = 93;
		E e = mk(1);
		c.updateForceMovement(e);
		System.out.println("updateForceMovement x=" + e.x + " z=" + e.z + " dstYaw=" + e.dstYaw + " yaw=" + e.yaw + " seqTrigger=" + e.seqTrigger);
		System.out.println("packetSize=" + c.packetSize);
		c.startForceMovement(mk(0), 5);
		System.out.println("packetSize after startForceMovement(e, 5)=" + c.packetSize);
	}
}
