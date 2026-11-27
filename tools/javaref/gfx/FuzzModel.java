import jagex2.graphics.*;
import java.io.*;

// Model at revision 225: the merges, the copy constructors, the transforms,
// createLabelReferences / applyTransform / applyTransforms, calculateNormals /
// applyLighting, the bounds, draw / drawSimple with mouse picking.
//
// Emits a script, one operation per line: "<case> <op> <args> => <result>".
// Models are not decoded from an archive here (the decoder is compared over
// the real cache elsewhere): `new Model(0)` with no metadata loaded leaves an
// empty object, and the "model" line carries the arrays that are put into its
// public fields. Animation frames are set up the same way ("frames").
public class FuzzModel {
	static final int W = 96, H = 64;
	static Fz z;
	static PrintStream out;
	static int[] buf = new int[W * H];

	static String a(int[] v) {
		if (v == null) return "-";
		StringBuilder s = new StringBuilder();
		for (int i = 0; i < v.length; i++) { if (i > 0) s.append(','); s.append(v[i]); }
		return v.length == 0 ? "." : s.toString();
	}

	// ---- dumping -------------------------------------------------------
	static String h(int[] a, int n) {
		if (a == null) return "-";
		if (a.length < n) return "short";
		int x = 17;
		for (int i = 0; i < n; i++) x = x * 31 + a[i];
		return Integer.toString(x);
	}
	static String hj(int[][] a) {
		if (a == null) return "-";
		int x = 17;
		for (int[] r : a) { x = x * 31 + (r == null ? -1 : r.length); if (r != null) for (int v : r) x = x * 31 + v; }
		return a.length + ":" + x;
	}
	static String hn(VertexNormal[] a, int n) {
		if (a == null) return "-";
		if (a.length < n) return "short";
		int x = 17;
		for (int i = 0; i < n; i++) { VertexNormal p = a[i]; x = x * 31 + p.x; x = x * 31 + p.y; x = x * 31 + p.z; x = x * 31 + p.w; }
		return Integer.toString(x);
	}
	// Java's maxY is the height above the origin (Go MinY), minY the depth below it (Go MaxY).
	static String dump(Model m, boolean bounded) {
		if (m == null) return "null";
		StringBuilder s = new StringBuilder();
		int np = m.vertexCount, nf = m.faceCount, nt = m.texturedFaceCount;
		s.append("n=").append(np).append(',').append(nf).append(',').append(nt);
		s.append(" p=").append(h(m.vertexX, np)).append('/').append(h(m.vertexY, np)).append('/').append(h(m.vertexZ, np));
		s.append(" f=").append(h(m.faceVertexA, nf)).append('/').append(h(m.faceVertexB, nf)).append('/').append(h(m.faceVertexC, nf));
		s.append(" c=").append(h(m.faceColor, nf)).append('/').append(h(m.faceColorA, nf)).append('/').append(h(m.faceColorB, nf)).append('/').append(h(m.faceColorC, nf));
		s.append(" t=").append(h(m.faceInfo, nf)).append('/').append(h(m.facePriority, nf)).append('/').append(h(m.faceAlpha, nf)).append('/').append(m.priority);
		s.append(" x=").append(h(m.texturedVertexA, nt)).append('/').append(h(m.texturedVertexB, nt)).append('/').append(h(m.texturedVertexC, nt));
		s.append(" l=").append(h(m.vertexLabel, np)).append('/').append(h(m.faceLabel, nf)).append('/').append(hj(m.labelVertices)).append('/').append(hj(m.labelFaces));
		s.append(" vn=").append(hn(m.vertexNormal, np)).append('/').append(hn(m.vertexNormalOriginal, np));
		s.append(" pk=").append(m.pickable).append(" or=").append(m.objRaise);
		if (bounded) s.append(" b=").append(m.maxY).append(',').append(m.minY).append(',').append(m.radius).append(',').append(m.minDepth).append(',').append(m.maxDepth).append(',').append(m.minX).append(',').append(m.maxX).append(',').append(m.minZ).append(',').append(m.maxZ);
		return s.toString();
	}

	static int cs;
	static boolean dead;
	static Model[] reg = new Model[8];
	static boolean[] bnd = new boolean[8];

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
	static boolean compact, extreme;
	// In compact mode a model dump is reduced to its String.hashCode in hex.
	static String d(int r) {
		String s = dump(reg[r], bnd[r]);
		return compact ? Integer.toHexString(s.hashCode()) : s;
	}

	static void clear() { for (int i = 0; i < W * H; i++) buf[i] = (i * 0x9E3779B1) >>> 8; }

	// "model r nv nf nt vx vy vz fa fb fc col info pri alpha flabel vlabel ta tb tc priority"
	static void genModel(int r, int mag, int maxPoints, int maxFaces) {
		int np = z.r(3, maxPoints), nf = z.r(1, maxFaces), nt = z.r(0, 3);
		boolean hasInfo = z.r(0, 2) != 0, hasPri = z.b(), hasAlpha = z.r(0, 3) == 0, hasFL = z.b(), hasVL = z.b();
		int[] vx = new int[np], vy = new int[np], vz = new int[np], vl = hasVL ? new int[np] : null;
		int step = mag < 64 ? mag : (z.b() ? 63 : mag);
		int px = 0, py = 0, pz = 0;
		for (int i = 0; i < np; i++) {
			int f = z.r(0, 7);
			if ((f & 1) != 0) px += z.r(-step, step);
			if ((f & 2) != 0) py += z.r(-step, step);
			if ((f & 4) != 0) pz += z.r(-step, step);
			vx[i] = px; vy[i] = py; vz[i] = pz;
			if (hasVL) vl[i] = z.r(0, 5);
		}
		int[] fa = new int[nf], fb = new int[nf], fc = new int[nf], col = new int[nf];
		int[] info = hasInfo ? new int[nf] : null, pri = hasPri ? new int[nf] : null, alpha = hasAlpha ? new int[nf] : null, fl = hasFL ? new int[nf] : null;
		for (int i = 0; i < nf; i++) {
			fa[i] = z.r(0, np - 1); fb[i] = z.r(0, np - 1); fc[i] = z.r(0, np - 1);
			int kind = z.r(0, 9), in, c;
			if (nt > 0 && kind >= 8) {
				in = (z.r(0, nt - 1) << 2) | (kind == 8 ? 2 : 3);
				c = z.r(0, 3);
			} else {
				in = kind == 7 ? 1 : 0;
				c = z.r(0, 65535);
			}
			col[i] = c;
			if (hasInfo) info[i] = in;
			if (hasPri) pri[i] = z.r(0, 11);
			if (hasAlpha) alpha[i] = z.r(0, 2) == 0 ? z.r(0, 255) : 0;
			if (hasFL) fl[i] = z.r(0, 5);
		}
		int[] ta = new int[nt], tb = new int[nt], tc = new int[nt];
		for (int i = 0; i < nt; i++) { ta[i] = z.r(0, np - 1); tb[i] = z.r(0, np - 1); tc[i] = z.r(0, np - 1); }
		int priority = hasPri ? 0 : z.r(0, 11);
		emit("model " + r + " " + np + " " + nf + " " + nt + " " + a(vx) + " " + a(vy) + " " + a(vz) + " " + a(fa) + " " + a(fb) + " " + a(fc) + " " + a(col) + " " + a(info) + " " + a(pri) + " " + a(alpha) + " " + a(fl) + " " + a(vl) + " " + a(ta) + " " + a(tb) + " " + a(tc) + " " + priority, () -> {
			Model m = new Model(0); // metadata == null: every field at its default
			m.vertexCount = np; m.faceCount = nf; m.texturedFaceCount = nt;
			m.vertexX = vx; m.vertexY = vy; m.vertexZ = vz; m.vertexLabel = vl;
			m.faceVertexA = fa; m.faceVertexB = fb; m.faceVertexC = fc; m.faceColor = col;
			m.faceInfo = info; m.facePriority = pri; m.faceAlpha = alpha; m.faceLabel = fl;
			m.texturedVertexA = ta; m.texturedVertexB = tb; m.texturedVertexC = tc; m.priority = priority;
			reg[r] = m; bnd[r] = false;
			return d(r);
		});
	}

	// "frames nb t0,t1,.. | l;l;l | f:delay:groups:x:y:z | ..."
	static void genFrames(int nfr) {
		int nb = z.r(1, 12);
		int[] types = new int[nb];
		int[][] labels = new int[nb][];
		StringBuilder s = new StringBuilder("frames " + nb + " ");
		for (int i = 0; i < nb; i++) types[i] = z.r(0, 9) < 8 ? z.r(0, 3) : 5;
		s.append(a(types)).append(' ');
		for (int i = 0; i < nb; i++) { labels[i] = new int[z.r(0, 4)]; for (int j = 0; j < labels[i].length; j++) labels[i][j] = z.r(0, 7); s.append(i > 0 ? ";" : "").append(a(labels[i])); }
		AnimFrame[] frames = new AnimFrame[nfr];
		for (int f = 0; f < nfr; f++) {
			AnimFrame fr = new AnimFrame();
			fr.delay = z.r(1, 9);
			int gc = z.r(0, nb), n = 0;
			int[] g = new int[gc], x = new int[gc], y = new int[gc], zz = new int[gc];
			for (int k = 0; k < gc; k++) {
				if (z.r(0, 2) == 0) continue;
				int ty = types[k];
				int range = ty == 2 ? 255 : ty == 3 ? 200 : ty == 5 ? 20 : 300;
				int def = ty == 3 ? 128 : 0;
				g[n] = k; x[n] = z.b() ? z.r(-range, range) : def; y[n] = z.b() ? z.r(-range, range) : def; zz[n] = z.b() ? z.r(-range, range) : def;
				n++;
			}
			fr.length = n; fr.groups = java.util.Arrays.copyOf(g, n); fr.x = java.util.Arrays.copyOf(x, n); fr.y = java.util.Arrays.copyOf(y, n); fr.z = java.util.Arrays.copyOf(zz, n);
			frames[f] = fr;
			s.append(" ").append(fr.delay).append(':').append(a(fr.groups)).append(':').append(a(fr.x)).append(':').append(a(fr.y)).append(':').append(a(fr.z));
		}
		emit(s.toString(), () -> {
			AnimBase b = new AnimBase();
			b.length = nb; b.types = types; b.labels = labels;
			for (AnimFrame fr : frames) fr.base = b;
			AnimFrame.instances = frames;
			return "ok";
		});
	}

	static void world(int r, int mag) {
		int yaw = z.r(0, 3) == 0 ? 0 : z.r(0, 2047);
		int pitch = z.r(128, 383), cam = z.r(0, 2047);
		int ext = mag * 6 + 50;
		int x, y, zz;
		if (z.r(0, extreme ? 1 : 4) == 0) {
			x = z.r(-ext * 4, ext * 4); y = z.r(-ext * 2, ext * 2); zz = z.r(-ext * 4, ext * 4);
		} else {
			int vz = z.r(60, 60 + ext * 3), vx = z.r(-vz / 6, vz / 6), vy = z.r(-vz / 6, vz / 6);
			int sp = Pix3D.sinTable[pitch], cp = Pix3D.cosTable[pitch], sy = Pix3D.sinTable[cam], cy = Pix3D.cosTable[cam];
			int dd = vz * cp - vy * sp >> 16;
			y = vz * sp + vy * cp >> 16;
			x = vx * cy - dd * sy >> 16;
			zz = vx * sy + dd * cy >> 16;
		}
		int tc = z.r(0, 3) == 0 ? 0 : z.r(1, 1 << 30);
		boolean mc = z.r(0, 3) != 0;
		int mx = z.r(0, W - 1), my = z.r(0, H - 1);
		// draw(yaw, sinPitch, cosPitch, sinYaw, cosYaw, x, y, z, bitset)
		emit("world " + r + " " + yaw + " " + pitch + " " + cam + " " + x + " " + y + " " + zz + " " + tc + " " + mc + " " + mx + " " + my, () -> {
			Model m = reg[r];
			Model.checkHover = mc;
			Model.mouseX = mx;
			Model.mouseZ = my;
			Model.pickedCount = 0;
			clear();
			m.draw(yaw, Pix3D.sinTable[pitch], Pix3D.cosTable[pitch], Pix3D.sinTable[cam], Pix3D.cosTable[cam], x, y, zz, tc);
			StringBuilder pk = new StringBuilder();
			for (int i = 0; i < Model.pickedCount; i++) pk.append(Model.pickedBitsets[i]).append(';');
			return "h=" + Fz.hash(buf) + " picked=" + Model.pickedCount + ":" + pk;
		});
	}

	static void obj(int r, int mag) {
		int a0 = z.r(0, 2) == 0 ? 0 : z.r(0, 2047), a1 = z.r(0, 2) == 0 ? 0 : z.r(0, 2047), a2 = z.r(0, 2) == 0 ? 0 : z.r(0, 2047);
		int ext = mag * 6 + 50;
		int a3, x, y, zz;
		if (z.r(0, extreme ? 1 : 4) == 0) {
			a3 = z.r(0, 2047); x = z.r(-ext, ext); y = z.r(-ext * 3, ext * 3); zz = z.r(-ext * 3, ext * 3);
		} else {
			a3 = z.r(0, 400); x = z.r(-ext / 4, ext / 4);
			int zoom = z.r(ext * 2, ext * 16 + 300);
			y = (Pix3D.sinTable[a3] * zoom >> 16) + z.r(-ext / 2, ext / 2); zz = (Pix3D.cosTable[a3] * zoom >> 16) + z.r(-ext / 4, ext / 4);
		}
		emit("obj " + r + " " + a0 + " " + a1 + " " + a2 + " " + a3 + " " + x + " " + y + " " + zz, () -> {
			clear();
			reg[r].drawSimple(a0, a1, a2, a3, x, y, zz);
			return "h=" + Fz.hash(buf);
		});
	}

	public static void main(String[] args) throws Exception {
		int n = Integer.parseInt(args[0]);
		out = new PrintStream(new BufferedOutputStream(new FileOutputStream(args[1]), 1 << 20));
		z = new Fz(args.length > 2 ? Integer.parseInt(args[2]) : 0x2345678);
		extreme = args.length > 3 && args[3].equals("extreme");
		compact = args.length > 4 && args[4].equals("compact");
		Pix2D.bind(W, buf, H);
		Pix3D.init2D();
		for (int i = 0; i < 65536; i++) Pix3D.colourTable[i] = z.next() & 0xFFFFFF;
		for (int t = 0; t < 4; t++) {
			Pix3D.activeTexels[t] = new int[65536];
			for (int i = 0; i < 65536; i++) Pix3D.activeTexels[t][i] = (z.next() & 0x7) == 0 ? 0 : (z.next() & 0xF8F8FF);
			Pix3D.textureTranslucent[t] = (t & 1) == 1;
		}
		Pix3D.lowDetail = false;
		int[] mags = extreme ? new int[] { 2000, 40, 2000, 100 } : new int[] { 10, 40, 100, 60 };
		for (cs = 0; cs < n; cs++) {
			int tier = cs & 3, mag = mags[tier];
			dead = false;
			for (int i = 0; i < 8; i++) { reg[i] = null; bnd[i] = false; }
			// Every case starts from the same static state, so that cases can be
			// sampled out of a run.
			emit("origin", () -> { Model.baseX = 0; Model.baseY = 0; Model.baseZ = 0; return "ok"; });
			boolean ld = z.b();
			emit("jagged " + ld, () -> { Pix3D.jagged = ld; return "ok"; });
			try {
				for (int i = 0; i < 3; i++) genModel(i, mag, 40, 60);
				genFrames(6);
				int cnt = z.r(1, 3);
				if (cnt == 1 && z.b()) {
					emit("alias 3 0", () -> { reg[3] = reg[0]; return d(3); });
				} else {
					// Model(Model[], int)
					emit("merge 3 " + cnt, () -> { reg[3] = new Model(reg, cnt); return d(3); });
				}
				int rc = z.r(0, 2);
				for (int i = 0; i < rc; i++) {
					int fi = z.r(0, 59), to = z.r(0, 65535);
					emit("recolourface 3 " + fi + " " + to, () -> { Model m = reg[3]; m.recolor(m.faceColor[fi % m.faceCount], to); return d(3); });
				}
				int rot = z.r(0, 3);
				for (int i = 0; i < rot; i++) emit("rotatey90 3", () -> { reg[3].rotateY90(); return d(3); });
				if (z.b()) emit("rotatey180 3", () -> { reg[3].rotateY180(); return d(3); });
				if (z.b()) { int a = z.r(-mag, mag), b = z.r(-mag, mag), c = z.r(-mag, mag); emit("translate 3 " + a + " " + b + " " + c, () -> { reg[3].translate(a, b, c); return d(3); }); }
				if (z.b()) { int a = z.r(64, 256), b = z.r(64, 256), c = z.r(64, 256); emit("scale 3 " + a + " " + b + " " + c, () -> { reg[3].scale(a, b, c); return d(3); }); }
				if (z.r(0, 3) == 0) { int a = z.r(0, 2047); emit("rotatex 3 " + a, () -> { reg[3].rotateX(a); return d(3); }); }
				boolean anim = z.r(0, 2) != 0;
				if (anim) emit("labelrefs 3", () -> { reg[3].createLabelReferences(); return d(3); });
				boolean lit = z.r(0, 3) != 0;
				int amb = z.r(0, 100) + 64, con = z.r(0, 1200) + 768, lx0 = z.r(-60, 60), ly = z.r(-60, 60), lz = z.r(-60, 60);
				int lx = lx0 == 0 && ly == 0 && lz == 0 ? -50 : lx0;
				emit("normals 3 " + amb + " " + con + " " + lx + " " + ly + " " + lz + " " + lit, () -> { reg[3].calculateNormals(amb, con, lx, ly, lz, lit); bnd[3] = true; return d(3); });
				int lm = 3;
				if (!lit) {
					boolean cy = z.b(), cc = z.b();
					// Model(Model, boolean copyVertexY, boolean copyFaces)
					emit("copy5 4 3 " + cy + " " + cc, () -> { reg[4] = new Model(reg[3], cy, cc); bnd[4] = true; return d(4); });
					if (z.b()) emit("boundsy 4", () -> { reg[4].calculateBoundsY(); return d(4); });
					int lr = cc ? 4 : 3;
					emit("light " + lr + " " + amb + " " + (con * 6 >> 8) + " " + lx + " " + ly + " " + lz, () -> { reg[lr].applyLighting(amb, con * 6 >> 8, lx, ly, lz); return d(lr) + " | " + d(4); });
					lm = 4;
				}
				world(lm, mag);
				obj(lm, mag);
				if (anim && lit) {
					boolean share = z.b();
					// Model(Model, boolean shareAlpha): a new object at this revision
					emit("copy6 5 3 " + share, () -> { reg[5] = new Model(reg[3], share); bnd[5] = false; return d(5); });
					int mode = z.r(0, extreme ? 5 : 4);
					if (mode < 2) {
						int f = z.r(-1, 5);
						emit("transform 5 " + f, () -> { reg[5].applyTransform(f); return d(5) + " o=" + Model.baseX + "," + Model.baseY + "," + Model.baseZ; });
					} else if (mode < 4) {
						int[] mask = new int[z.r(1, 4) + 1];
						int acc = 0;
						for (int i = 0; i < mask.length - 1; i++) { acc += z.r(0, 3); mask[i] = acc; }
						mask[mask.length - 1] = 9999999;
						int f1 = z.r(0, 5), f2 = z.r(-1, 5);
						// applyTransforms(int, int, int[]). Without label references Java
						// throws a NullPointerException here (it tests labelVertices in
						// applyTransform(int) only); the port's nil slice makes it a no-op,
						// so that case is not compared.
						emit("transforms 5 " + f1 + " " + f2 + " " + a(mask), () -> { if (reg[5].labelVertices == null) return "skip"; reg[5].applyTransforms(f1, f2, mask); return d(5) + " o=" + Model.baseX + "," + Model.baseY + "," + Model.baseZ; });
					} else {
						int k = z.r(1, 6);
						emit("origin", () -> { Model.baseX = 0; Model.baseY = 0; Model.baseZ = 0; return "ok"; });
						for (int i = 0; i < k; i++) {
							int[] labels = new int[z.r(0, 4)];
							for (int j = 0; j < labels.length; j++) labels[j] = z.r(0, 7);
							int ty = z.r(0, 9) < 8 ? z.r(0, 3) : 5;
							int range = mode == 5 ? 20000 : 300;
							int a = z.r(-range, range), b = z.r(-range, range), c = z.r(-range, range);
							// applyTransform(type, labels, x, y, z)
							emit("transform2 5 " + ty + " " + a(labels) + " " + a + " " + b + " " + c, () -> { if (reg[5].labelVertices == null) return "skip"; reg[5].applyTransform(ty, labels, a, b, c); return d(5) + " o=" + Model.baseX + "," + Model.baseY + "," + Model.baseZ; });
						}
					}
					if (z.b()) { int a = z.r(64, 256), b = z.r(64, 256), c = z.r(64, 256); emit("scale 5 " + a + " " + b + " " + c, () -> { reg[5].scale(a, b, c); return d(5); }); }
					boolean pk = z.r(0, 4) == 0;
					emit("entitydone 5 " + pk, () -> {
						Model t = reg[5];
						t.calculateBoundsCylinder();
						t.labelFaces = null;
						t.labelVertices = null;
						if (pk) t.pickable = true;
						bnd[5] = true;
						return d(5);
					});
					world(5, mag);
					boolean sc = z.b(), sa = z.b(), sv = z.r(0, 3) == 0;
					int si = z.r(0, 2), up = z.r(0, 200);
					// Model(Model, boolean shareColours, boolean shareAlpha, boolean shareVertices)
					emit("copy4 6 " + si + " " + sc + " " + sa + " " + sv, () -> { reg[6] = new Model(reg[si], sc, sa, sv); bnd[6] = false; return d(6); });
					emit("translate 6 " + (-up) + " 0 0", () -> { reg[6].translate(-up, 0, 0); return d(6); });
					emit("normals 6 " + amb + " " + con + " " + lx + " " + ly + " " + lz + " true", () -> { reg[6].calculateNormals(amb, con, lx, ly, lz, true); bnd[6] = true; return d(6); });
					// Model(Model[], byte, int)
					emit("merge3 7 5 6", () -> { reg[7] = new Model(new Model[] { reg[5], reg[6] }, (byte) 0, 2); bnd[7] = true; return d(7); });
					world(7, mag);
					obj(7, mag);
				}
				emit("aabb 3", () -> { reg[3].calculateBoundsAABB(); bnd[3] = true; return d(3); });
			} catch (Throwable t) {
				if (!dead) out.println(cs + " harness => EXC:" + Fz.exc(t));
				dead = true;
			}
		}
		out.close();
	}
}
