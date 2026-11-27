import jagex2.dash3d.World3D;
import java.io.*;

// World3D.pointInsideTriangle (the ground click test) and World3D.mulLightness
// on generated arguments: "tri <tier> mx my yA yB yC xA xB xC => true|false",
// "tab hsl light => v" (mulLightness takes the light first).
public class FuzzWorldMath {
	public static void main(String[] a) throws Exception {
		int n = Integer.parseInt(a[0]);
		PrintStream out = new PrintStream(new BufferedOutputStream(new FileOutputStream(a[1]), 1 << 20));
		Fz z = new Fz(a.length > 2 ? Integer.parseInt(a[2]) : 0x4567891);
		World3D w = new World3D(1, new int[1][2][2], 1, 1);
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
		out.close();
	}
}
