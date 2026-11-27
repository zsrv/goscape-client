import jagex2.dash3d.Occlude;
import jagex2.dash3d.World3D;
import jagex2.graphics.Pix3D;
import java.io.*;

// World3D.pointInsideTriangle (the ground click test) and World3D.mulLightness
// on generated arguments: "tri <tier> mx my yA yB yC xA xB xC => true|false",
// "tab hsl light => v" (mulLightness takes the light first); then
// updateActiveOccluders and occluded ("occ", see below), and the visibility
// maps World3D.init builds ("vis").
public class FuzzWorldMath {
	public static void main(String[] a) throws Exception {
		int n = Integer.parseInt(a[0]);
		PrintStream out = new PrintStream(new BufferedOutputStream(new FileOutputStream(a[1]), 1 << 20));
		Fz z = new Fz(a.length > 2 ? Integer.parseInt(a[2]) : 0x4567891);
		World3D w = new World3D(new int[1][2][2], 1, 1, 1);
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
				out.println("tri " + tier + " " + mx + " " + my + " " + y0 + " " + y1 + " " + y2 + " " + x0 + " " + x1 + " " + x2 + " => " + w.pointInsideTriangle(mx, my, y0, y1, y2, x0, x1, x2));
			}
		}
		for (int i = 0; i < n; i++) {
			int hsl = z.r(0, 65535), light = z.r(-40, 300);
			out.println("tab " + hsl + " " + light + " => " + w.mulLightness(light, hsl));
		}
		// The occluder set-up and test, as draw() runs them: one occluder in
		// World.build's shapes on a full-size (104-tile) scene, every tile in
		// view, then 24 points. Tier 0 has the camera 150-1400 units up, tier 1
		// 1400-65535 (a cutscene camera's height is an unsigned short), where a
		// height slope times a distance passes 2^31.
		// "occ <tier> <type> <a> <lo> <hi> <y0> <y1> <eyeX> <eyeY> <eyeZ> <x y z>*24
		//  => <active> <mode> <the six deltas> <one 0/1 per point>"
		boolean[][] all = new boolean[51][51];
		for (boolean[] row : all) java.util.Arrays.fill(row, true);
		for (int tier = 0; tier < 2; tier++) {
			for (int i = 0; i < n * (tier == 0 ? 1 : 4); i++) {
				int ty = 1 << z.r(0, 2), at = z.r(1, 102), b = z.r(0, 103), c = z.r(0, 103);
				int lo = Math.min(b, c), hi = Math.min(Math.max(b, c), lo + 12);
				int y0 = -z.r(100, 400), y1 = z.r(0, 60);
				int eyeY = tier == 0 ? -z.r(150, 1400) : -z.r(1400, 65535);
				// usually close to the occluder's plane, where the slopes are steepest
				int off = z.r(0, 3) == 0 ? z.r(-3200, 3200) : (z.b() ? 1 : -1) * z.r(20, 400);
				int eyeX, eyeZ;
				if (ty == 1) { eyeX = at * 128 + off; eyeZ = (lo + hi) * 64 + z.r(-1500, 1500); }
				else if (ty == 2) { eyeZ = at * 128 + off; eyeX = (lo + hi) * 64 + z.r(-1500, 1500); }
				else { eyeX = (lo + hi) * 64 + z.r(-1500, 1500); eyeZ = (lo + hi) * 64 + z.r(-1500, 1500); }
				eyeX = Math.max(0, Math.min(104 * 128 - 1, eyeX));
				eyeZ = Math.max(0, Math.min(104 * 128 - 1, eyeZ));
				World3D.levelOccluderCount[0] = 0;
				// addOccluder(maxZ, minX, maxY, type, maxX, level, minY, minZ)
				if (ty == 1) World3D.addOccluder(hi * 128 + 128, at * 128, y1, 1, at * 128, 0, y0, lo * 128);
				else if (ty == 2) World3D.addOccluder(at * 128, lo * 128, y1, 2, hi * 128 + 128, 0, y0, at * 128);
				else World3D.addOccluder(hi * 128 + 128, lo * 128, y0, 4, hi * 128 + 128, 0, y0, lo * 128);
				World3D.topLevel = 0;
				World3D.eyeX = eyeX; World3D.eyeY = eyeY; World3D.eyeZ = eyeZ;
				World3D.eyeTileX = eyeX / 128; World3D.eyeTileZ = eyeZ / 128;
				World3D.visibilityMap = all;
				w.updateActiveOccluders();
				StringBuilder sb = new StringBuilder("occ " + tier + " " + ty + " " + at + " " + lo + " " + hi + " " + y0 + " " + y1 + " " + eyeX + " " + eyeY + " " + eyeZ);
				StringBuilder res = new StringBuilder();
				for (int k = 0; k < 24; k++) {
					int px = eyeX + z.r(-3200, 3200), pz = eyeZ + z.r(-3200, 3200), py = z.b() ? -z.r(0, 480) : z.r(y0 - 40, y1 + 40);
					sb.append(' ').append(px).append(' ').append(py).append(' ').append(pz);
					res.append(w.occluded(px, py, pz) ? '1' : '0');
				}
				Occlude o = World3D.levelOccluders[0][0];
				out.println(sb + " => " + World3D.activeOccluderCount + " " + o.mode + " " + o.minDeltaX + "," + o.maxDeltaX + "," + o.minDeltaZ + "," + o.maxDeltaZ + "," + o.minDeltaY + "," + o.maxDeltaY + " " + res);
			}
		}
		// World3D.init with the client's own arguments (client.java:6211-6218):
		// the 8 x 32 visibility maps draw() picks from, one hash per pitch step.
		// "vis <far> <width> <height> <near> => <h0>,...,<h7>"
		int[] dist = new int[9];
		for (int i = 0; i < 9; i++) {
			int angle = i * 32 + 128 + 15;
			dist[i] = (angle * 3 + 600) * Pix3D.sinTable[angle] >> 16;
		}
		World3D.init(dist, 800, 512, 334, 500);
		StringBuilder vis = new StringBuilder();
		for (int p = 0; p < 8; p++) {
			int h = 17;
			for (int y = 0; y < 32; y++) for (int x = 0; x < 51; x++) for (int zz = 0; zz < 51; zz++) h = h * 31 + (World3D.visibilityMatrix[p][y][x][zz] ? 1 : 0);
			vis.append(p > 0 ? "," : "").append(h);
		}
		out.println("vis 800 512 334 500 => " + vis);
		out.close();
	}
}
