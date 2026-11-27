import jagex2.dash3d.CollisionMap;
import java.io.*;

// CollisionMap: random wall / loc / ground edits and reach tests on a
// non-square map. "<case> <op> <args> => <result>"; edits report the hash of
// the whole flag grid.
public class FuzzCollision {
	static Fz z;
	static PrintStream out;
	static int cs;
	static boolean dead;
	static CollisionMap map;

	interface Op { String run() throws Exception; }

	static void emit(String op, Op f) {
		if (dead) return;
		String r;
		try {
			r = f.run();
		} catch (Throwable t) {
			r = "EXC:" + Fz.exc(t);
			dead = true;
		}
		out.println(cs + " " + op + " => " + r);
	}

	static String grid() {
		int h = 17;
		for (int[] col : map.flags) { h = h * 31 + col.length; for (int v : col) h = h * 31 + v; }
		return map.sizeX + "," + map.sizeZ + "," + h;
	}

	public static void main(String[] a) throws Exception {
		int n = Integer.parseInt(a[0]);
		out = new PrintStream(new BufferedOutputStream(new FileOutputStream(a[1]), 1 << 20));
		z = new Fz(a.length > 2 ? Integer.parseInt(a[2]) : 0x6789123);
		for (cs = 0; cs < n; cs++) {
			dead = false;
			int sz = z.r(8, 20), sx = z.r(8, 20);
			emit("new " + sz + " " + sx, () -> { map = new CollisionMap(sz, sx); return grid(); });
			int nops = z.r(30, 80);
			for (int k = 0; k < nops; k++) {
				int op = z.r(0, 13);
				// mostly inside the map, sometimes on or over the edge
				int lo = z.r(0, 19) == 0 ? -1 : 1;
				int x = z.r(lo, sx - 1 - lo), zz = z.r(lo, sz - 1 - lo), x2 = x + z.r(-2, 2), z2 = zz + z.r(-2, 2);
				int angle = z.r(0, 3), shape = z.r(0, 3), w = z.r(1, 3), h = z.r(1, 3), mask = z.r(0, 15), flag = 1 << z.r(0, 23);
				boolean br = z.b();
				switch (op) {
					case 0: case 1: emit("addwall " + angle + " " + shape + " " + br + " " + zz + " " + x, () -> { map.addWall(x, zz, angle, br, shape); return grid(); }); break;
					case 2: emit("delwall " + shape + " " + br + " " + angle + " " + zz + " " + x, () -> { map.delWall(shape, x, angle, zz, br); return grid(); }); break;
					case 3: emit("addloc " + w + " " + x + " " + h + " " + zz + " " + angle + " " + br, () -> { map.addLoc(br, zz, angle, w, h, x); return grid(); }); break;
					case 4: emit("delloc " + w + " " + x + " " + zz + " " + angle + " " + br + " " + h, () -> { map.delLoc(br, w, zz, h, angle, x); return grid(); }); break;
					case 5: emit("blockground " + x + " " + zz, () -> { map.blockGround(zz, x); return grid(); }); break;
					case 6: emit("unblockground " + x + " " + zz, () -> { map.unblockGround(zz, x); return grid(); }); break;
					case 7: emit("addcmap " + x + " " + zz + " " + flag, () -> { map.addCMap(x, zz, flag); return grid(); }); break;
					case 8: emit("remcmap " + zz + " " + flag + " " + x, () -> { map.remCMap(zz, flag, x); return grid(); }); break;
					case 9: case 10: emit("testwall " + x + " " + angle + " " + x2 + " " + z2 + " " + shape + " " + zz, () -> "" + map.testWall(angle, x2, zz, z2, shape, x)); break;
					case 11: { int ds = z.r(5, 9); emit("testwdecor " + x2 + " " + z2 + " " + x + " " + ds + " " + angle + " " + zz, () -> "" + map.testWDecor(x2, zz, ds, angle, x, z2)); break; }
					case 12: emit("testloc " + x2 + " " + w + " " + mask + " " + z2 + " " + zz + " " + x + " " + h, () -> "" + map.testLoc(w, x, mask, x2, zz, h, z2)); break;
					default: if (z.r(0, 9) == 0) emit("reset", () -> { map.reset(); return grid(); });
				}
			}
		}
		out.close();
	}
}
