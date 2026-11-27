import deob.client;
import jagex2.config.SeqType;
import jagex2.config.SpotAnimType;
import jagex2.dash3d.entity.*;
import jagex2.io.Packet;

// EntityRun <rounds>
//
// Drives the reference entity classes (jagex2/dash3d/entity @cc3781d) and
// prints the state after every call:
//   tab <name> <v,...>|...                              client.field1307 / field1438 (the design colours)
//   seq <id> <frameCount> <replayoff> <priority> <delay,...>   the four SeqTypes used
//   ent new <size> | anim <id> | trig <n> | tele <jump> <x> <z> | move <run> <dir>
//       => <x> <z> <primarySeqId> <pathLength> <seqTrigger> <pathTileX,...> <pathTileZ,...> <pathRunning,...>
//   app <appearance block, hex> => <gender> <headicons> <appearances,...> <colors,...>
//       <seqStandId> <seqTurnId> <seqWalkId> <seqTurnAroundId> <seqTurnLeftId> <seqTurnRightId> <seqRunId>
//       [<name>] <combatLevel> <appearanceHashcode> <visible>
//   spot new <id> <delay> <cycle> => <startCycle> <level> <x> <y> <z> <seqFrame> <seqCycle> <seqComplete>
//   spot update <delta> => <seqFrame> <seqCycle> <seqComplete>
//   loc <animated> <seq> => <level> <type> <x> <z> <index> <seqFrame> <seqCycle>   (the branch without Math.random)
//   merge <eight constructor arguments> => <plane> <layer> <x> <z> <locIndex> <angle> <shape> <lastCycle>
public class EntityRun {
	static int seed = 0x6B8B4567;
	static int rnd(int n) { seed ^= seed << 13; seed ^= seed >>> 17; seed ^= seed << 5; return (int) ((seed & 0x7FFFFFFFL) % n); }
	static String j(int[] a) { StringBuilder sb = new StringBuilder(); for (int v : a) sb.append(v).append(','); return sb.toString(); }
	static String j(boolean[] a) { StringBuilder sb = new StringBuilder(); for (boolean v : a) sb.append(v ? 1 : 0).append(','); return sb.toString(); }
	static String ent(PathingEntity e) {
		return e.x + " " + e.z + " " + e.primarySeqId + " " + e.pathLength + " " + e.seqTrigger + " " + j(e.pathTileX) + " " + j(e.pathTileZ) + " " + j(e.pathRunning);
	}
	public static void main(String[] a) throws Exception {
		int rounds = Integer.parseInt(a[0]);
		StringBuilder tab = new StringBuilder("tab field1307 ");
		for (int[] row : client.field1307) tab.append(j(row)).append('|');
		System.out.println(tab);
		System.out.println("tab field1438 " + j(client.field1438) + "|");
		SeqType.instances = new SeqType[4];
		SpotAnimType.instances = new SpotAnimType[4];
		for (int i = 0; i < 4; i++) {
			SeqType s = new SeqType();
			s.frameCount = 1 + rnd(6);
			s.frames = new int[s.frameCount];
			s.delay = new int[s.frameCount];
			for (int f = 0; f < s.frameCount; f++) { s.frames[f] = f; s.delay[f] = 1 + rnd(5); }
			s.replayoff = i == 0 ? -1 : rnd(3);
			s.priority = i; // 0, 1 are cancelled by a move; 2, 3 are kept
			SeqType.instances[i] = s;
			SpotAnimType st = new SpotAnimType();
			st.seq = s;
			SpotAnimType.instances[i] = st;
			System.out.println("seq " + i + " " + s.frameCount + " " + s.replayoff + " " + s.priority + " " + j(s.delay));
		}
		for (int r = 0; r < rounds; r++) {
			NpcEntity e = new NpcEntity();
			e.size = 1 + rnd(3);
			System.out.println("ent new " + e.size + " => " + ent(e));
			for (int op = 0; op < 40; op++) {
				int k = rnd(100);
				if (k < 12) { int id = rnd(5) - 1; e.primarySeqId = id; System.out.println("ent anim " + id + " => " + ent(e)); }
				else if (k < 20) { int n = rnd(9); e.seqTrigger = n; System.out.println("ent trig " + n + " => " + ent(e)); }
				else if (k < 45) {
					boolean jump = rnd(4) == 0;
					int x = e.pathTileX[0] + rnd(25) - 12, z = e.pathTileZ[0] + rnd(25) - 12;
					e.teleport(jump, x, z);
					System.out.println("ent tele " + (jump ? 1 : 0) + " " + x + " " + z + " => " + ent(e));
				} else {
					int dir = rnd(9); boolean run = rnd(2) == 0; // 8 is not a direction: the tile is repeated
					e.moveAlongRoute(run, dir);
					System.out.println("ent move " + (run ? 1 : 0) + " " + dir + " => " + ent(e));
				}
			}
			// appearance block
			Packet p = new Packet(new byte[100]);
			p.p1(rnd(2)); p.p1(rnd(256));
			for (int s = 0; s < 12; s++) {
				int v = rnd(3) == 0 ? 0 : 256 + rnd(8000);
				if (v == 0) p.p1(0); else p.p2(v);
			}
			for (int c = 0; c < 5; c++) p.p1(rnd(20));
			for (int s = 0; s < 7; s++) p.p2(rnd(5) == 0 ? 65535 : rnd(4000));
			long name = ((long) rnd(1 << 30) << 31 | rnd(1 << 30)) % 6582952005840035281L;
			p.p8(name); p.p1(rnd(256));
			StringBuilder hex = new StringBuilder();
			for (int i = 0; i < p.pos; i++) hex.append(String.format("%02x", p.data[i] & 0xFF));
			PlayerEntity pl = new PlayerEntity();
			pl.read(p);
			System.out.println("app " + hex + " => " + pl.gender + " " + pl.headicons + " " + j(pl.appearances) + " " + j(pl.colors) + " " + pl.seqStandId + " " + pl.seqTurnId + " " + pl.seqWalkId + " " + pl.seqTurnAroundId + " " + pl.seqTurnLeftId + " " + pl.seqTurnRightId + " " + pl.seqRunId + " [" + pl.name + "] " + pl.combatLevel + " " + pl.appearanceHashcode + " " + (pl.visible ? 1 : 0));
			// map spotanim
			int si = rnd(4), delay = rnd(30), loop = rnd(100000), sx = rnd(13312), sy = -rnd(900), sz = rnd(13312), sl = rnd(4);
			SpotAnimEntity m = new SpotAnimEntity(sx, si, sz, delay, sy, sl, loop);
			System.out.println("spot new " + si + " " + delay + " " + loop + " " + sx + " " + sy + " " + sz + " " + sl + " => " + m.startCycle + " " + m.level + " " + m.x + " " + m.y + " " + m.z + " " + m.seqFrame + " " + m.seqCycle + " " + (m.seqComplete ? 1 : 0));
			for (int k = 0; k < 12 && !m.seqComplete; k++) {
				int d = rnd(9);
				m.update(d);
				System.out.println("spot update " + d + " => " + m.seqFrame + " " + m.seqCycle + " " + (m.seqComplete ? 1 : 0));
			}
			// loc entity, on the branch that does not draw from Math.random
			boolean animated = rnd(2) == 0;
			int ls = animated ? 0 : rnd(4), li = rnd(5000), ll = rnd(4), lt = rnd(3), lz = rnd(104), lx = rnd(104);
			LocEntity le = new LocEntity(animated, li, ll, lt, SeqType.instances[ls], lz, lx);
			System.out.println("loc " + (animated ? 1 : 0) + " " + ls + " " + li + " " + ll + " " + lt + " " + lz + " " + lx + " => " + le.level + " " + le.type + " " + le.x + " " + le.z + " " + le.index + " " + le.seqFrame + " " + le.seqCycle);
			int[] c = new int[8];
			for (int i = 0; i < 8; i++) c[i] = rnd(1000);
			LocMergeEntity lm = new LocMergeEntity(c[0], c[1], c[2], c[3], c[4], c[5], c[6], c[7]);
			System.out.println("merge " + c[0] + " " + c[1] + " " + c[2] + " " + c[3] + " " + c[4] + " " + c[5] + " " + c[6] + " " + c[7] + " => " + lm.plane + " " + lm.layer + " " + lm.x + " " + lm.z + " " + lm.locIndex + " " + lm.angle + " " + lm.shape + " " + lm.lastCycle);
		}
	}
}
