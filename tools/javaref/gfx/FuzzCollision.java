import jagex2.dash3d.CollisionMap;
import java.io.*;

// CollisionMap: random wall / loc / ground edits and reach tests on a
// non-square map. "<case> <op> <args> => <result>"; the arguments are in the
// 225 Java methods' own order, which the Go port keeps. Edits report the hash
// of the whole flag grid.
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
			emit("new " + sx + " " + sz, () -> { map = new CollisionMap(sx, sz); return grid(); });
			int nops = z.r(30, 80);
			for (int k = 0; k < nops; k++) {
				int op = z.r(0, 13);
				// mostly inside the map, sometimes on or over the edge
				int lo = z.r(0, 19) == 0 ? -1 : 1;
				int x = z.r(lo, sx - 1 - lo), zz = z.r(lo, sz - 1 - lo), x2 = x + z.r(-2, 2), z2 = zz + z.r(-2, 2);
				int angle = z.r(0, 3), shape = z.r(0, 3), w = z.r(1, 3), h = z.r(1, 3), mask = z.r(0, 15), flag = 1 << z.r(0, 23);
				boolean br = z.b();
				switch (op) {
					// addWall(angle, z, x, blockrange, shape)
					case 0: case 1: emit("addwall " + angle + " " + zz + " " + x + " " + br + " " + shape, () -> { map.addWall(angle, zz, x, br, shape); return grid(); }); break;
					// delWall(blockrange, angle, x, z, shape)
					case 2: emit("delwall " + br + " " + angle + " " + x + " " + zz + " " + shape, () -> { map.delWall(br, angle, x, zz, shape); return grid(); }); break;
					// addLoc(angle, sizeZ, sizeX, x, z, blockrange)
					case 3: emit("addloc " + angle + " " + h + " " + w + " " + x + " " + zz + " " + br, () -> { map.addLoc(angle, h, w, x, zz, br); return grid(); }); break;
					// delLoc(z, x, angle, sizeX, blockrange, sizeZ)
					case 4: emit("delloc " + zz + " " + x + " " + angle + " " + w + " " + br + " " + h, () -> { map.delLoc(zz, x, angle, w, br, h); return grid(); }); break;
					// setBlocked(z, x) / removeBlocked(z, x)
					case 5: emit("setblocked " + zz + " " + x, () -> { map.setBlocked(zz, x); return grid(); }); break;
					case 6: emit("removeblocked " + zz + " " + x, () -> { map.removeBlocked(zz, x); return grid(); }); break;
					// addCMap(x, z, flag) / remCMap(z, x, flag)
					case 7: emit("addcmap " + x + " " + zz + " " + flag, () -> { map.addCMap(x, zz, flag); return grid(); }); break;
					case 8: emit("remcmap " + zz + " " + x + " " + flag, () -> { map.remCMap(zz, x, flag); return grid(); }); break;
					// testWall(angle, dstZ, shape, srcZ, dstX, srcX); shape is 0, 2 or 9 in the client
					case 9: case 10: { int ws = new int[] { 0, 2, 9, shape }[z.r(0, 3)]; emit("testwall " + angle + " " + z2 + " " + ws + " " + zz + " " + x2 + " " + x, () -> "" + map.testWall(angle, z2, ws, zz, x2, x)); break; }
					// testWDecor(angle, shape, srcX, dstX, srcZ, dstZ)
					case 11: { int ds = z.r(5, 9); emit("testwdecor " + angle + " " + ds + " " + x + " " + x2 + " " + zz + " " + z2, () -> "" + map.testWDecor(angle, ds, x, x2, zz, z2)); break; }
					// testLoc(srcZ, sizeZ, srcX, dstX, mask, dstZ, sizeX)
					case 12: emit("testloc " + zz + " " + h + " " + x + " " + x2 + " " + mask + " " + z2 + " " + w, () -> "" + map.testLoc(zz, h, x, x2, mask, z2, w)); break;
					default: if (z.r(0, 9) == 0) emit("reset", () -> { map.reset(); return grid(); });
				}
			}
		}
		out.close();
	}
}
