import jagex2.dash3d.*;
import jagex2.graphics.*;
import java.io.*;

// FuzzGround <cases> <out> [seed] [extreme]
//
// Calls World3D.drawTileUnderlay / drawTileOverlay directly, the way drawTile
// does (World3D.java:1283-1311 @01f1608), on a 512x334 frame with the mouse
// taking input, and prints the frame hash and the clicked tile:
//   u <eyeX> <eyeY> <eyeZ> <pitch> <yaw> <lowMem> <mouseX> <mouseY> <tileX> <tileZ> <hSW> <hSE> <hNE> <hNW> <sw> <se> <ne> <nw> <texture> <flat> => h=<hash> click=<x>,<z> e=<exc>
//   o <eyeX> <eyeY> <eyeZ> <pitch> <yaw> <lowMem> <mouseX> <mouseY> <tileX> <tileZ> <flat> <n> <x y z>*n <m> <a b c ca cb cc tex>*m => ...
// The overlay's Ground is allocated without its constructor and its public
// arrays filled in, so the line carries everything the Go side needs.
// "extreme" puts the eye 1400-65535 units from the tile (a cutscene camera's
// height is an unsigned short), where the int rotation products wrap.
public class FuzzGround {
	static final int W = 512, H = 334;
	public static void main(String[] a) throws Exception {
		int n = Integer.parseInt(a[0]);
		PrintStream out = new PrintStream(new BufferedOutputStream(new FileOutputStream(a[1]), 1 << 20));
		Fz z = new Fz(a.length > 2 ? Integer.parseInt(a[2]) : 0x3456789);
		boolean extreme = a.length > 3 && a[3].equals("extreme");
		int[] buf = new int[W * H];
		Pix2D.bind(W, buf, H);
		Pix3D.init2D();
		for (int i = 0; i < 65536; i++) Pix3D.colourTable[i] = z.next() & 0xFFFFFF;
		for (int t = 0; t < 4; t++) {
			Pix3D.activeTexels[t] = new int[65536];
			for (int i = 0; i < 65536; i++) Pix3D.activeTexels[t][i] = (z.next() & 0x7) == 0 ? 0 : (z.next() & 0xF8F8FF);
			Pix3D.textureTranslucent[t] = (t & 1) == 1;
		}
		Pix3D.lowMem = false;
		Pix3D.jagged = false;
		java.lang.reflect.Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		int[][][] hm = new int[1][5][5];
		World3D w = new World3D(4, hm, 4, 1);
		for (int c = 0; c < n; c++) {
			boolean overlay = z.b();
			int tx = z.r(0, 3), tz = z.r(0, 3);
			int base = -z.r(0, 600);
			int[] hs = new int[4];
			for (int i = 0; i < 4; i++) hs[i] = base - z.r(0, 120);
			hm[0][tx][tz] = hs[0]; hm[0][tx + 1][tz] = hs[1]; hm[0][tx + 1][tz + 1] = hs[2]; hm[0][tx][tz + 1] = hs[3];
			int pitch = extreme && z.r(0, 3) != 0 ? z.r(300, 383) : z.r(128, 383), yaw = z.r(0, 2047);
			int dist = extreme ? z.r(1400, 65535) : z.r(150, 3000);
			int sp = Pix3D.sinTable[pitch], cp = Pix3D.cosTable[pitch], sy = Pix3D.sinTable[yaw], cy = Pix3D.cosTable[yaw];
			// forward = (-sinYaw*cosPitch, sinPitch, cosYaw*cosPitch); the eye sits `dist` behind the tile centre
			long fx = -(long) sy * cp >> 16, fy = sp, fz = (long) cy * cp >> 16;
			int jit = dist / 6 + 20;
			World3D.eyeX = (tx << 7) + 64 - (int) (fx * dist >> 16) + z.r(-jit, jit);
			World3D.eyeY = base - (int) (fy * dist >> 16) + z.r(-jit, jit);
			World3D.eyeZ = (tz << 7) + 64 - (int) (fz * dist >> 16) + z.r(-jit, jit);
			World3D.lowMem = z.r(0, 3) == 0;
			World3D.takingInput = true;
			World3D.mouseX = z.r(0, 3) == 0 ? z.r(0, W - 1) : W / 2 + z.r(-60, 60);
			World3D.mouseY = z.r(0, 3) == 0 ? z.r(0, H - 1) : H / 2 + z.r(-60, 60);
			World3D.clickTileX = -1;
			World3D.clickTileZ = -1;
			StringBuilder s = new StringBuilder();
			s.append(overlay ? "o " : "u ").append(World3D.eyeX).append(' ').append(World3D.eyeY).append(' ').append(World3D.eyeZ).append(' ').append(pitch).append(' ').append(yaw).append(' ').append(World3D.lowMem)
				.append(' ').append(World3D.mouseX).append(' ').append(World3D.mouseY).append(' ').append(tx).append(' ').append(tz);
			for (int i = 0; i < W * H; i++) buf[i] = (i * 0x9E3779B1) >>> 8;
			String e = "";
			if (!overlay) {
				int tex = z.r(0, 2) == 0 ? z.r(0, 3) : -1;
				int cmax = tex == -1 ? 65535 : 127;
				int sw = z.r(0, cmax), se = z.r(0, cmax), ne = z.r(0, 9) == 0 && tex == -1 ? 12345678 : z.r(0, cmax), nw = z.r(0, cmax);
				boolean flat = z.b();
				s.append(' ').append(hs[0]).append(' ').append(hs[1]).append(' ').append(hs[2]).append(' ').append(hs[3]).append(' ').append(sw).append(' ').append(se).append(' ').append(ne).append(' ').append(nw).append(' ').append(tex).append(' ').append(flat);
				QuickGround q = new QuickGround(sw, se, ne, nw, tex, 0, flat);
				try {
					w.drawTileUnderlay(q, 0, sp, cp, sy, cy, tx, tz);
				} catch (Throwable th) { e = Fz.exc(th); }
			} else {
				Ground g = (Ground) u.allocateInstance(Ground.class);
				int nv = z.r(4, 6), nt = z.r(2, 4);
				boolean textured = z.r(0, 2) == 0;
				g.flat = z.b();
				g.vertexX = new int[nv]; g.vertexY = new int[nv]; g.vertexZ = new int[nv];
				s.append(' ').append(g.flat).append(' ').append(nv);
				for (int i = 0; i < nv; i++) {
					g.vertexX[i] = (tx << 7) + z.r(0, 128); g.vertexY[i] = base - z.r(0, 120); g.vertexZ[i] = (tz << 7) + z.r(0, 128);
					s.append(' ').append(g.vertexX[i]).append(' ').append(g.vertexY[i]).append(' ').append(g.vertexZ[i]);
				}
				g.triangleVertexA = new int[nt]; g.triangleVertexB = new int[nt]; g.triangleVertexC = new int[nt];
				g.triangleColourA = new int[nt]; g.triangleColourB = new int[nt]; g.triangleColourC = new int[nt];
				if (textured) g.triangleTexture = new int[nt];
				s.append(' ').append(nt);
				for (int i = 0; i < nt; i++) {
					int tex = textured && z.b() ? z.r(0, 3) : -1;
					int cmax = tex == -1 ? 65535 : 127;
					g.triangleVertexA[i] = z.r(0, nv - 1); g.triangleVertexB[i] = z.r(0, nv - 1); g.triangleVertexC[i] = z.r(0, nv - 1);
					g.triangleColourA[i] = z.r(0, 9) == 0 && tex == -1 ? 12345678 : z.r(0, cmax); g.triangleColourB[i] = z.r(0, cmax); g.triangleColourC[i] = z.r(0, cmax);
					if (textured) g.triangleTexture[i] = tex;
					s.append(' ').append(g.triangleVertexA[i]).append(' ').append(g.triangleVertexB[i]).append(' ').append(g.triangleVertexC[i]).append(' ').append(g.triangleColourA[i]).append(' ').append(g.triangleColourB[i]).append(' ').append(g.triangleColourC[i]).append(' ').append(textured ? Integer.toString(tex) : "~");
				}
				try {
					w.drawTileOverlay(tx, sp, sy, cy, g, cp, tz);
				} catch (Throwable th) { e = Fz.exc(th); }
			}
			out.println(s + " => h=" + Fz.hash(buf) + " click=" + World3D.clickTileX + "," + World3D.clickTileZ + " e=" + e);
		}
		out.close();
	}
}
