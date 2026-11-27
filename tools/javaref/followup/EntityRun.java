import jagex2.config.SeqType;
import jagex2.client.Client;
import jagex2.config.SpotAnimType;
import jagex2.dash3d.*;
import jagex2.io.Packet;

// EntityRun <rounds>
//
// Drives the reference entity classes (jagex2/dash3d @2e62978) and prints the
// state after every call:
//   seq <id> <numFrames> <loops> <postanim_move> <delay,...>     the four SeqTypes used
//   ent anim <id> | tele <x> <jump> <z> | move <dir> <run> | hit <loopCycle> <value> <type> | abort
//       => <x> <z> <primaryAnim> <routeLength> <preanimRouteLength> <animDelayMove>
//          <routeX,...> <routeZ,...> <routeRun,...> <damageValues,...> <damageTypes,...> <damageCycles,...>
//   app <appearance block, hex> => <gender> <headicons> <appearance,...> <colour,...>
//       <readyanim> <turnanim> <walkanim> <walkanim_b> <walkanim_l> <walkanim_r> <runanim>
//       <name> <combatLevel> <baseId> <ready>
//   spot new <seq> <delay> <cycle> => <startCycle>
//   spot update <delta> => <animFrame> <animCycle> <animComplete>
public class EntityRun {
	static int seed = 0x6B8B4567;
	static int rnd(int n) { seed ^= seed << 13; seed ^= seed >>> 17; seed ^= seed << 5; return (int) ((seed & 0x7FFFFFFFL) % n); }
	static String j(int[] a) { StringBuilder sb = new StringBuilder(); for (int v : a) sb.append(v).append(','); return sb.toString(); }
	static String j(boolean[] a) { StringBuilder sb = new StringBuilder(); for (boolean v : a) sb.append(v ? 1 : 0).append(','); return sb.toString(); }
	static String ent(ClientEntity e) {
		return e.x + " " + e.z + " " + e.primarySeqId + " " + e.routeLength + " " + e.preanimRouteLength + " " + e.seqDelayMove + " " + j(e.routeTileX) + " " + j(e.routeTileZ) + " " + j(e.routeRun) + " " + j(e.damage) + " " + j(e.damageType) + " " + j(e.damageCycle);
	}
	public static void main(String[] a) throws Exception {
		int rounds = Integer.parseInt(a[0]);
		java.lang.reflect.Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		SeqType.list = new SeqType[4];
		for (int i = 0; i < 4; i++) {
			SeqType s = new SeqType();
			s.numFrames = 1 + rnd(6);
			s.frames = new int[s.numFrames];
			s.delay = new int[s.numFrames];
			for (int f = 0; f < s.numFrames; f++) { s.frames[f] = f; s.delay[f] = 1 + rnd(5); }
			s.loops = i == 0 ? -1 : rnd(3);
			s.postanim_move = i - 1; // -1, 0, 1, 2
			SeqType.list[i] = s;
			System.out.println("seq " + i + " " + s.numFrames + " " + s.loops + " " + s.postanim_move + " " + j(s.delay));
		}
		SpotAnimType.list = new SpotAnimType[4];
		for (int i = 0; i < 4; i++) {
			SpotAnimType st = (SpotAnimType) u.allocateInstance(SpotAnimType.class);
			st.seq = SeqType.list[i];
			SpotAnimType.list[i] = st;
		}
		for (int r = 0; r < rounds; r++) {
			ClientNpc e = new ClientNpc();
			e.size = 1 + rnd(3);
			System.out.println("ent new " + e.size + " => " + ent(e));
			int cycle = 100;
			for (int op = 0; op < 40; op++) {
				int k = rnd(100);
				if (k < 10) { int id = rnd(5) - 1; e.primarySeqId = id; System.out.println("ent anim " + id + " => " + ent(e)); }
				else if (k < 30) {
					boolean jump = rnd(4) == 0;
					int x = e.routeTileX[0] + rnd(25) - 12, z = e.routeTileZ[0] + rnd(25) - 12;
					e.teleport(z, x, jump);
					System.out.println("ent tele " + x + " " + (jump ? 1 : 0) + " " + z + " => " + ent(e));
				} else if (k < 70) {
					int dir = rnd(8); boolean run = rnd(2) == 0;
					e.moveCode(run, dir);
					System.out.println("ent move " + dir + " " + (run ? 1 : 0) + " => " + ent(e));
				} else if (k < 95) {
					cycle += rnd(60);
					int v = rnd(100), t = rnd(3);
					Client.loopCycle = cycle; // 254 reads the clock itself (ClientEntity.java addHitmark)
					e.addHitmark(t, v);
					System.out.println("ent hit " + cycle + " " + v + " " + t + " => " + ent(e));
				} else { e.abortRoute(); System.out.println("ent abort => " + ent(e)); }
			}
			// appearance block
			Packet p = new Packet(new byte[100]);
			p.p1(rnd(2)); p.p1(rnd(256));
			for (int s = 0; s < 12; s++) {
				int v = rnd(3) == 0 ? 0 : 256 + rnd(8000);
				if (s == 0 && v == 65535) v = 300;
				if (v == 0) p.p1(0); else p.p2(v);
			}
			for (int c = 0; c < 5; c++) p.p1(rnd(20));
			for (int s = 0; s < 7; s++) p.p2(rnd(5) == 0 ? 65535 : rnd(4000));
			long name = ((long) rnd(1 << 30) << 31 | rnd(1 << 30)) % 6582952005840035281L;
			p.p8(name); p.p1(rnd(256)); p.p2(rnd(2500));
			StringBuilder hex = new StringBuilder();
			for (int i = 0; i < p.pos; i++) hex.append(String.format("%02x", p.data[i] & 0xFF));
			ClientPlayer pl = new ClientPlayer();
			pl.setAppearance(p);
			System.out.println("app " + hex + " => " + pl.gender + " " + pl.headicon + " " + j(pl.appearance) + " " + j(pl.colour) + " " + pl.readyanim + " " + pl.turnanim + " " + pl.walkanim + " " + pl.walkanim_b + " " + pl.walkanim_l + " " + pl.walkanim_r + " " + pl.runanim + " [" + pl.name + "] " + pl.combatLevel + " " + pl.baseId + " " + (pl.ready ? 1 : 0));
			// map spotanim
			int si = rnd(4), delay = rnd(30), loop = rnd(100000);
			MapSpotAnim m = new MapSpotAnim(-100, delay, 6464, 0, 6464, si, loop); // 254 order: y, delay, z, level, x, type, loopCycle
			System.out.println("spot new " + si + " " + delay + " " + loop + " => " + m.startCycle);
			for (int k = 0; k < 12 && !m.seqComplete; k++) {
				int d = rnd(9);
				m.update(d);
				System.out.println("spot update " + d + " => " + m.seqFrame + " " + m.seqCycle + " " + (m.seqComplete ? 1 : 0));
			}
		}
	}
}
