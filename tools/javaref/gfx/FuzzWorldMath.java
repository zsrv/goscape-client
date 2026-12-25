import jagex2.dash3d.Occlude;
import jagex2.dash3d.World;
import java.io.*;

// World.insideTriangle (the ground click test) and World.getTable on generated
// arguments: "tri <tier> mx my yA yB yC xA xB xC => true|false", "tab a b => v";
// then calcOcclude and occluded ("occ", see below).
public class FuzzWorldMath {
	public static void main(String[] a) throws Exception {
		int n = Integer.parseInt(a[0]);
		PrintStream out = new PrintStream(new BufferedOutputStream(new FileOutputStream(a[1]), 1 << 20));
		Fz z = new Fz(a.length > 2 ? Integer.parseInt(a[2]) : 0x4567891);
		World w = new World(104, 4, new int[4][105][105], 104, 1);
		int[] ext = { 60, 200, 512, 3000, 40000 };
		for (int tier = 0; tier < 5; tier++) {
			int e = ext[tier];
			for (int i = 0; i < n; i++) {
				// a triangle around the 512x334 viewport and a point that is usually inside it
				int cx = z.r(0, 511), cy = z.r(0, 333);
				int x0 = cx + z.r(-e, e), x1 = cx + z.r(-e, e), x2 = cx + z.r(-e, e);
				int y0 = cy + z.r(-e, e), y1 = cy + z.r(-e, e), y2 = cy + z.r(-e, e);
				int mx, my;
				if (z.r(0, 3) == 0) {
					mx = z.r(0, 511); my = z.r(0, 333);
				} else {
					int p = z.r(1, 14), q = z.r(1, 15 - p);
					mx = (x0 * p + x1 * q + x2 * (16 - p - q)) / 16;
					my = (y0 * p + y1 * q + y2 * (16 - p - q)) / 16;
				}
				out.println("tri " + tier + " " + mx + " " + my + " " + y0 + " " + y1 + " " + y2 + " " + x0 + " " + x1 + " " + x2 + " => " + w.insideTriangle(mx, my, y0, y1, y2, x0, x1, x2));
			}
		}
		for (int i = 0; i < n; i++) {
			int hsl = z.r(0, 65535), light = z.r(-40, 300);
			out.println("tab " + hsl + " " + light + " => " + w.method93(light, hsl, 5));
		}
		// The occluder set-up and test, as renderAll runs them: one occluder in
		// ClientBuild's three shapes on a full-size (104-tile) scene, every
		// tile in view, then 24 points. Tier 0 has the camera 150-1400 units
		// up; tier 1 1400-65535 (a cutscene camera's height is an unsigned
		// short), points within the 25 tiles that are drawn; tier 2 55000-65535
		// up and 33-45 units from the occluder's plane, points up to 7000 units
		// away — where only the far corner of a wide loc on the edge of the
		// draw range can be (spriteOccluded2), and where a height slope times
		// the distance passes 2^31.
		// "occ <tier> <type> <a> <lo> <hi> <y0> <y1> <cx> <cy> <cz> <x y z>*24
		//  => <active> <mode> <the six deltas> <one 0/1 per point>"
		boolean[][] all = new boolean[51][51];
		for (boolean[] row : all) java.util.Arrays.fill(row, true);
		for (int tier = 0; tier < 3; tier++) {
			for (int i = 0; i < n * (tier == 0 ? 1 : 4); i++) {
				int ty = tier == 2 ? 1 << z.r(0, 1) : 1 << z.r(0, 2), at = z.r(1, 102), b = z.r(0, 103), c = z.r(0, 103);
				int lo = Math.min(b, c), hi = Math.min(Math.max(b, c), lo + 12);
				int y0 = -z.r(100, 400), y1 = z.r(0, 60);
				int cy = tier == 0 ? -z.r(150, 1400) : tier == 1 ? -z.r(1400, 65535) : -z.r(55000, 65535);
				// usually close to the occluder's plane, where the slopes are steepest
				int off = tier == 2 ? (z.b() ? 1 : -1) * z.r(33, 45) : z.r(0, 3) == 0 ? z.r(-3200, 3200) : (z.b() ? 1 : -1) * z.r(20, 400);
				int cx, cz;
				if (ty == 1) { cx = at * 128 + off; cz = (lo + hi) * 64 + z.r(-1500, 1500); }
				else if (ty == 2) { cz = at * 128 + off; cx = (lo + hi) * 64 + z.r(-1500, 1500); }
				else { cx = (lo + hi) * 64 + z.r(-1500, 1500); cz = (lo + hi) * 64 + z.r(-1500, 1500); }
				cx = Math.max(0, Math.min(104 * 128 - 1, cx));
				cz = Math.max(0, Math.min(104 * 128 - 1, cz));
				World.numOccluders[0] = 0;
				// setOcclude(minZ, level, minY, maxX, minX, maxY, maxZ, type)
				if (ty == 1) World.setOcclude(lo * 128, 0, y0, at * 128, at * 128, y1, hi * 128 + 128, 1);
				else if (ty == 2) World.setOcclude(at * 128, 0, y0, hi * 128 + 128, lo * 128, y1, at * 128, 2);
				else World.setOcclude(lo * 128, 0, y0, hi * 128 + 128, lo * 128, y0, hi * 128 + 128, 4);
				World.field292 = 0;
				World.field300 = cx; World.field301 = cy; World.field302 = cz;
				World.field298 = cx / 128; World.field299 = cz / 128;
				World.visBackingDirty = all;
				w.method95();
				StringBuilder sb = new StringBuilder("occ " + tier + " " + ty + " " + at + " " + lo + " " + hi + " " + y0 + " " + y1 + " " + cx + " " + cy + " " + cz);
				StringBuilder res = new StringBuilder();
				int far = tier == 2 ? 7000 : 3200;
				for (int k = 0; k < 24; k++) {
					int px = cx + z.r(-far, far), pz = cz + z.r(-far, far), py = z.b() ? -z.r(0, 480) : z.r(y0 - 40, y1 + 40);
					sb.append(' ').append(px).append(' ').append(py).append(' ').append(pz);
					res.append(w.method100(px, py, pz) ? '1' : '0');
				}
				Occlude o = World.occluders[0][0];
				out.println(sb + " => " + World.field320 + " " + o.field232 + " " + o.field233 + "," + o.field234 + "," + o.field235 + "," + o.field236 + "," + o.field237 + "," + o.field238 + " " + res);
			}
		}
		out.close();
	}
}
