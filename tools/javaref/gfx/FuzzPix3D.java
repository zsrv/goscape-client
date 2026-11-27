import jagex2.graphics.*;
import java.io.*;

// 225 names: Pix3D.jagged is the raster detail switch (Go LowDetail, "ld="),
// Pix3D.lowDetail the texture size switch (Go LowMem, "lm=").
public class FuzzPix3D {
	static final int W = 96, H = 64;
	public static void main(String[] a) throws Exception {
		int n = Integer.parseInt(a[0]);
		PrintStream out = new PrintStream(new BufferedOutputStream(new FileOutputStream(a[1]), 1 << 20));
		int[] buf = new int[W * H];
		Pix2D.bind(W, buf, H);
		Pix3D.init2D();
		Fz z = new Fz(a.length > 2 ? Integer.parseInt(a[2]) : 0x1234567);
		for (int i = 0; i < 65536; i++) Pix3D.colourTable[i] = z.next() & 0xFFFFFF;
		for (int t = 0; t < 4; t++) {
			Pix3D.activeTexels[t] = new int[65536];
			for (int i = 0; i < 65536; i++) Pix3D.activeTexels[t][i] = (z.next() & 0x7) == 0 ? 0 : (z.next() & 0xF8F8FF);
			Pix3D.textureTranslucent[t] = (t & 1) == 1;
		}
		for (int tier = 0; tier < 6; tier++) {
			for (int c = 0; c < n; c++) {
				int fn = z.r(0, 2);
				Pix3D.jagged = z.b();
				Pix3D.lowDetail = z.b();
				Pix3D.trans = z.r(0, 3) == 0 ? z.r(1, 255) : 0;
				int xlo, xhi, ylo, yhi, vr, zhi;
				switch (tier) {
					case 0: xlo = -20; xhi = W + 20; ylo = -20; yhi = H + 20; vr = 600; zhi = 3500; break;
					case 1: xlo = -600; xhi = 600; ylo = -600; yhi = 600; vr = 2000; zhi = 3500; break;
					case 2: xlo = -16000; xhi = 16000; ylo = -100000; yhi = 100000; vr = 4000; zhi = 3500; break;
					case 4: xlo = -1073741823; xhi = 1073741823; ylo = -1073741823; yhi = 1073741823; vr = 1073741823; zhi = 1073741823; break;
					case 5: xlo = -40000; xhi = 40000; ylo = -300; yhi = 300; vr = 10000; zhi = 5000; break;
					default: xlo = -200000; xhi = 200000; ylo = -200000; yhi = 200000; vr = 100000; zhi = 100000; break;
				}
				int y0 = z.r(ylo, yhi), y1 = z.r(ylo, yhi), y2 = z.r(ylo, yhi);
				int x0 = z.r(xlo, xhi), x1 = z.r(xlo, xhi), x2 = z.r(xlo, xhi);
				if (z.r(0, 7) == 0) y1 = y0;
				if (z.r(0, 7) == 0) y2 = y1;
				if (z.r(0, 7) == 0) y2 = y0;
				boolean hc = x0 < 0 || x1 < 0 || x2 < 0 || x0 > Pix2D.safeWidth || x1 > Pix2D.safeWidth || x2 > Pix2D.safeWidth;
				if (z.r(0, 15) == 0) hc = !hc;
				Pix3D.hclip = hc;
				int[] p = new int[12];
				for (int i = 0; i < W * H; i++) buf[i] = (i * 0x9E3779B1) >>> 8;
				String e = "";
				StringBuilder sb = new StringBuilder();
				try {
					if (fn == 0) {
						int c0 = z.r(0, 65535), c1 = z.r(0, 65535), c2 = z.r(0, 65535);
						sb.append(c0).append(',').append(c1).append(',').append(c2);
						Pix3D.gouraudTriangle(y0, y1, y2, x0, x1, x2, c0, c1, c2);
					} else if (fn == 1) {
						int col = z.next() & 0xFFFFFF;
						sb.append(col);
						Pix3D.flatTriangle(y0, y1, y2, x0, x1, x2, col);
					} else {
						int c0 = z.r(0, 127), c1 = z.r(0, 127), c2 = z.r(0, 127);
						int px = z.r(-vr, vr), mx = z.r(-vr, vr), nx = z.r(-vr, vr);
						int py = z.r(-vr, vr), my = z.r(-vr, vr), ny = z.r(-vr, vr);
						int pz = z.r(50, zhi), mz = z.r(50, zhi), nz = z.r(50, zhi);
						int tex = z.r(0, 3);
						sb.append(c0).append(',').append(c1).append(',').append(c2).append(',').append(px).append(',').append(mx).append(',').append(nx).append(',').append(py).append(',').append(my).append(',').append(ny).append(',').append(pz).append(',').append(mz).append(',').append(nz).append(',').append(tex);
						Pix3D.textureTriangle(y0, y1, y2, x0, x1, x2, c0, c1, c2, px, mx, nx, py, my, ny, pz, mz, nz, tex);
					}
				} catch (Throwable th) {
					e = Fz.exc(th);
				}
				out.println(tier + " " + c + " fn" + fn + " ld=" + Pix3D.jagged + " lm=" + Pix3D.lowDetail + " tr=" + Pix3D.trans + " hc=" + Pix3D.hclip + " y=" + y0 + "," + y1 + "," + y2 + " x=" + x0 + "," + x1 + "," + x2 + " a=" + sb + " h=" + Fz.hash(buf) + " e=" + e);
			}
		}
		out.close();
	}
}
