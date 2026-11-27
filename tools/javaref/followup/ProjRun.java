import jagex2.config.SpotAnimType;
import jagex2.dash3d.ClientProj;

// ProjRun <cases> [full]
//
// Drives the reference ClientProj (ClientProj.java @01f1608: constructor,
// updateVelocity, update) the way Client.pushProjectiles does — re-target, then move
// by the frame's cycle delta — and prints the projectile's state after every
// call with its doubles as raw bits (the printed argument order is the
// rev-274 harness's, so the fixtures of the two revisions compare line by line):
//   new <srcX> <startpos> <h2> <t2> <angle> <t1> <level> <h1> <target> <srcZ>
//   target <cycle> <dstY> <dstX> <dstZ> => <x> <z> <y> <vx> <vz> <v> <vy> <ay>
//   move <delta> => <x> <z> <y> <vx> <vz> <v> <vy> <ay> <aw> <pitch>
// and, first, Math.tan for the 256 launch angles: tan <angle> <bits>.
// Without "full" everything after "=>" is reduced to its String.hashCode.
public class ProjRun {
	static int seed = 0x2545F491;
	static int rnd(int n) { seed ^= seed << 13; seed ^= seed >>> 17; seed ^= seed << 5; return (int) ((seed & 0x7FFFFFFFL) % n); }
	static String h(double d) { return Long.toHexString(Double.doubleToRawLongBits(d)); }
	static String state(ClientProj p) { return h(p.field516) + " " + h(p.field517) + " " + h(p.field518) + " " + h(p.field519) + " " + h(p.field520) + " " + h(p.field521) + " " + h(p.field522) + " " + h(p.field523); }
	static boolean full;
	static String out(String s) { return full ? s : Integer.toHexString(s.hashCode()); }
	public static void main(String[] a) throws Exception {
		int cases = Integer.parseInt(a[0]);
		full = a.length > 1;
		java.lang.reflect.Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		SpotAnimType.types = new SpotAnimType[] { (SpotAnimType) u.allocateInstance(SpotAnimType.class) }; // seq == null
		for (int ang = 0; ang < 256; ang++) System.out.println("tan " + ang + " " + h(Math.tan((double) ang * 0.02454369D)));
		for (int c = 0; c < cases; c++) {
			int srcX = rnd(13312), srcZ = rnd(13312), h1 = -rnd(2000), h2 = rnd(200), startpos = rnd(256), angle = rnd(64);
			int t1 = 1000 + rnd(50), t2 = t1 + 5 + rnd(60);
			ClientProj p = new ClientProj(srcX, 0, angle, h2, 0, srcZ, h1, startpos, t1, 0, t2); // 244 order: srcX, graphic, peak, dstHeight, level, srcZ, srcY, arc, start, target, end
			System.out.println("new " + srcX + " " + startpos + " " + h2 + " " + t2 + " " + angle + " " + t1 + " 0 " + h1 + " 0 " + srcZ);
			int dstX = rnd(13312), dstZ = rnd(13312), dstY = -rnd(2000);
			int cycle = t1;
			while (cycle < t2) {
				// the target walks a little, as an entity would
				dstX += rnd(9) - 4;
				dstZ += rnd(9) - 4;
				dstY += rnd(5) - 2;
				p.updateVelocity(dstZ, dstY, dstX, cycle);
				System.out.println("target " + cycle + " " + dstY + " " + dstX + " " + dstZ + " => " + out(state(p)));
				int delta = 1 + rnd(3);
				p.update(delta);
				System.out.println("move " + delta + " => " + out(state(p) + " " + p.field524 + " " + p.field525));
				cycle += delta;
			}
		}
	}
}
