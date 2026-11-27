import jagex2.config.SpotAnimType;
import jagex2.dash3d.entity.ProjectileEntity;

// ProjRun <cases> [full]
//
// Drives the reference ProjectileEntity (ProjectileEntity.java @cc3781d:
// constructor, updateVelocity, update) the way the client does
// (deob/client.java:1806-1807, 6433-6448) — re-target, then move by the
// frame's cycle delta — and prints the projectile's state after every call
// with its doubles as raw bits:
//   new <offsetY> <peakPitch> <srcZ> <lastCycle> <level> <target> <startCycle> <arc> <srcY> <spotanim> <srcX>
//   target <dstY> <dstZ> <dstX> <cycle> => <x> <z> <y> <vx> <vz> <v> <vy> <ay>
//   move <delta> => <x> <z> <y> <vx> <vz> <v> <vy> <ay> <yaw> <pitch>
// (arguments in the Java methods' own order) and, first, Math.tan for the 256
// launch angles: tan <angle> <bits>.
// Without "full" everything after "=>" is reduced to its String.hashCode.
public class ProjRun {
	static int seed = 0x2545F491;
	static int rnd(int n) { seed ^= seed << 13; seed ^= seed >>> 17; seed ^= seed << 5; return (int) ((seed & 0x7FFFFFFFL) % n); }
	static String h(double d) { return Long.toHexString(Double.doubleToRawLongBits(d)); }
	static String state(ProjectileEntity p) { return h(p.x) + " " + h(p.z) + " " + h(p.y) + " " + h(p.velocityX) + " " + h(p.velocityZ) + " " + h(p.velocity) + " " + h(p.velocityY) + " " + h(p.accelerationY); }
	static boolean full;
	static String out(String s) { return full ? s : Integer.toHexString(s.hashCode()); }
	public static void main(String[] a) throws Exception {
		int cases = Integer.parseInt(a[0]);
		full = a.length > 1;
		SpotAnimType.instances = new SpotAnimType[] { new SpotAnimType() }; // seq == null
		for (int ang = 0; ang < 256; ang++) System.out.println("tan " + ang + " " + h(Math.tan((double) ang * 0.02454369D)));
		for (int c = 0; c < cases; c++) {
			int srcX = rnd(13312), srcZ = rnd(13312), srcY = -rnd(2000), offsetY = rnd(200), arc = rnd(256), peakPitch = rnd(64);
			int startCycle = 1000 + rnd(50), lastCycle = startCycle + 5 + rnd(60);
			ProjectileEntity p = new ProjectileEntity(offsetY, peakPitch, srcZ, lastCycle, 0, 0, startCycle, arc, srcY, 0, srcX);
			System.out.println("new " + offsetY + " " + peakPitch + " " + srcZ + " " + lastCycle + " 0 0 " + startCycle + " " + arc + " " + srcY + " 0 " + srcX);
			int dstX = rnd(13312), dstZ = rnd(13312), dstY = -rnd(2000);
			int cycle = startCycle;
			while (cycle < lastCycle) {
				// the target walks a little, as an entity would
				dstX += rnd(9) - 4;
				dstZ += rnd(9) - 4;
				dstY += rnd(5) - 2;
				p.updateVelocity(dstY, dstZ, dstX, cycle);
				System.out.println("target " + dstY + " " + dstZ + " " + dstX + " " + cycle + " => " + out(state(p)));
				int delta = 1 + rnd(3);
				p.update(delta);
				System.out.println("move " + delta + " => " + out(state(p) + " " + p.yaw + " " + p.pitch));
				cycle += delta;
			}
		}
	}
}
