import jagex2.dash3d.*;
import jagex2.graphics.*;
import java.io.*;

public class FuzzModel {
	static final int W = 96, H = 64;
	static Fz z;
	static PrintStream out;
	static int[] buf = new int[W * H];

	// ---- byte builders -------------------------------------------------
	static void smart(ByteArrayOutputStream o, int v) {
		if (v >= -64 && v < 64) {
			o.write(v + 64);
		} else {
			int w = v + 49152;
			o.write(w >> 8);
			o.write(w);
		}
	}
	static void p2(ByteArrayOutputStream o, int v) { o.write(v >> 8); o.write(v); }

	static byte[] genModel(int mag) { return genModel(mag, 40, 60); }

	static byte[] genModel(int mag, int maxPoints, int maxFaces) {
		int np = z.r(3, maxPoints), nf = z.r(1, maxFaces), nt = z.r(0, 3);
		boolean hasInfo = z.r(0, 2) != 0, hasPri = z.b(), hasAlpha = z.r(0, 3) == 0, hasFL = z.b(), hasVL = z.b();
		ByteArrayOutputStream order = new ByteArrayOutputStream(), xs = new ByteArrayOutputStream(), ys = new ByteArrayOutputStream(), zs = new ByteArrayOutputStream(), vl = new ByteArrayOutputStream();
		int step = mag < 64 ? mag : (z.b() ? 63 : mag);
		for (int i = 0; i < np; i++) {
			int f = z.r(0, 7);
			order.write(f);
			if ((f & 1) != 0) smart(xs, z.r(-step, step));
			if ((f & 2) != 0) smart(ys, z.r(-step, step));
			if ((f & 4) != 0) smart(zs, z.r(-step, step));
			vl.write(z.r(0, 5));
		}
		ByteArrayOutputStream ford = new ByteArrayOutputStream(), fidx = new ByteArrayOutputStream(), fcol = new ByteArrayOutputStream(), finfo = new ByteArrayOutputStream(), fpri = new ByteArrayOutputStream(), falpha = new ByteArrayOutputStream(), flab = new ByteArrayOutputStream();
		int a = 0, b = 0, c = 0, last = 0;
		for (int i = 0; i < nf; i++) {
			int t = i == 0 ? 1 : z.r(1, 4);
			ford.write(t);
			if (t == 1) {
				int na = z.r(0, np - 1), nb = z.r(0, np - 1), nc = z.r(0, np - 1);
				smart(fidx, na - last); smart(fidx, nb - na); smart(fidx, nc - nb);
				a = na; b = nb; c = nc; last = c;
			} else if (t == 2) {
				int nc = z.r(0, np - 1);
				smart(fidx, nc - last);
				b = c; c = nc; last = c;
			} else if (t == 3) {
				int nc = z.r(0, np - 1);
				smart(fidx, nc - last);
				a = c; c = nc; last = c;
			} else {
				int nc = z.r(0, np - 1);
				smart(fidx, nc - last);
				int tmp = a; a = b; b = tmp; c = nc; last = c;
			}
			int kind = z.r(0, 9);
			int info, col;
			if (nt > 0 && kind >= 8) {
				info = (z.r(0, nt - 1) << 2) | (kind == 8 ? 2 : 3);
				col = z.r(0, 3);
			} else {
				info = kind == 7 ? 1 : 0;
				col = z.r(0, 65535);
			}
			finfo.write(info);
			p2(fcol, col);
			fpri.write(z.r(0, 11));
			falpha.write(z.r(0, 2) == 0 ? z.r(0, 255) : 0);
			flab.write(z.r(0, 5));
		}
		ByteArrayOutputStream tex = new ByteArrayOutputStream();
		for (int i = 0; i < nt; i++) { p2(tex, z.r(0, np - 1)); p2(tex, z.r(0, np - 1)); p2(tex, z.r(0, np - 1)); }
		int pri = hasPri ? 255 : z.r(0, 11);
		ByteArrayOutputStream o = new ByteArrayOutputStream();
		try {
			order.writeTo(o); ford.writeTo(o);
			if (hasPri) fpri.writeTo(o);
			if (hasFL) flab.writeTo(o);
			if (hasInfo) finfo.writeTo(o);
			if (hasVL) vl.writeTo(o);
			if (hasAlpha) falpha.writeTo(o);
			fidx.writeTo(o); fcol.writeTo(o); tex.writeTo(o); xs.writeTo(o); ys.writeTo(o); zs.writeTo(o);
		} catch (IOException e) { throw new RuntimeException(e); }
		p2(o, np); p2(o, nf); o.write(nt); o.write(hasInfo ? 1 : 0); o.write(pri); o.write(hasAlpha ? 1 : 0); o.write(hasFL ? 1 : 0); o.write(hasVL ? 1 : 0);
		p2(o, xs.size()); p2(o, ys.size()); p2(o, zs.size()); p2(o, fidx.size());
		return o.toByteArray();
	}

	// one base of nb groups + nfr frames with ids base..base+nfr-1
	static byte[] genAnim(int firstId, int nfr) {
		int nb = z.r(1, 12);
		int[] types = new int[nb];
		ByteArrayOutputStream base = new ByteArrayOutputStream();
		base.write(nb);
		for (int i = 0; i < nb; i++) { types[i] = z.r(0, 9) < 8 ? z.r(0, 3) : 5; base.write(types[i]); }
		for (int i = 0; i < nb; i++) { int n = z.r(0, 4); base.write(n); for (int j = 0; j < n; j++) base.write(z.r(0, 7)); }
		ByteArrayOutputStream head = new ByteArrayOutputStream(), t1 = new ByteArrayOutputStream(), t2 = new ByteArrayOutputStream(), del = new ByteArrayOutputStream();
		p2(head, nfr);
		for (int f = 0; f < nfr; f++) {
			p2(head, firstId + f);
			int gc = z.r(0, nb);
			head.write(gc);
			del.write(z.r(1, 9));
			for (int g = 0; g < gc; g++) {
				int fl = z.r(0, 2) == 0 ? 0 : z.r(1, 7);
				t1.write(fl);
				int range = types[g] == 2 ? 255 : types[g] == 3 ? 200 : types[g] == 5 ? 20 : 300;
				if ((fl & 1) != 0) smart(t2, z.r(-range, range));
				if ((fl & 2) != 0) smart(t2, z.r(-range, range));
				if ((fl & 4) != 0) smart(t2, z.r(-range, range));
			}
		}
		ByteArrayOutputStream o = new ByteArrayOutputStream();
		try { head.writeTo(o); t1.writeTo(o); t2.writeTo(o); del.writeTo(o); base.writeTo(o); } catch (IOException e) { throw new RuntimeException(e); }
		p2(o, head.size() - 2); p2(o, t1.size()); p2(o, t2.size()); p2(o, del.size());
		return o.toByteArray();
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
	static String hn(PointNormal[] a, int n) {
		if (a == null) return "-";
		if (a.length < n) return "short";
		int x = 17;
		for (int i = 0; i < n; i++) { PointNormal p = a[i]; x = x * 31 + p.x; x = x * 31 + p.y; x = x * 31 + p.z; x = x * 31 + p.w; }
		return Integer.toString(x);
	}
	static String dump(Model m, boolean bounded) {
		if (m == null) return "null";
		StringBuilder s = new StringBuilder();
		int np = m.numPoints, nf = m.numFaces, nt = m.numT;
		s.append("n=").append(np).append(',').append(nf).append(',').append(nt);
		s.append(" p=").append(h(m.pointX, np)).append('/').append(h(m.pointY, np)).append('/').append(h(m.pointZ, np));
		s.append(" f=").append(h(m.faceVertexA, nf)).append('/').append(h(m.faceVertexB, nf)).append('/').append(h(m.faceVertexC, nf));
		s.append(" c=").append(h(m.faceColour, nf)).append('/').append(h(m.faceColourA, nf)).append('/').append(h(m.faceColourB, nf)).append('/').append(h(m.faceColourC, nf));
		s.append(" t=").append(h(m.faceRenderType, nf)).append('/').append(h(m.facePriority, nf)).append('/').append(h(m.faceAlpha, nf)).append('/').append(m.priority);
		s.append(" x=").append(h(m.faceTextureP, nt)).append('/').append(h(m.faceTextureM, nt)).append('/').append(h(m.faceTextureN, nt));
		s.append(" l=").append(h(m.vertexLabel, np)).append('/').append(h(m.faceLabel, nf)).append('/').append(hj(m.labelVertices)).append('/').append(hj(m.labelFaces));
		s.append(" pn=").append(hn(m.pointNormal, np)).append('/').append(hn(m.sharedPointNormal, np));
		if (bounded) s.append(" b=").append(m.minY).append(',').append(m.maxY).append(',').append(m.radius).append(',').append(m.minDepth).append(',').append(m.maxDepth).append(',').append(m.minX).append(',').append(m.maxX).append(',').append(m.minZ).append(',').append(m.maxZ);
		return s.toString();
	}
	static String hex(byte[] b) {
		StringBuilder s = new StringBuilder();
		for (byte x : b) { s.append(Character.forDigit((x >> 4) & 15, 16)).append(Character.forDigit(x & 15, 16)); }
		return s.toString();
	}

	static int cs;
	static boolean dead;
	static Model[] reg = new Model[8];
	static boolean[] bnd = new boolean[8];

	interface Op { String run() throws Exception; }

	// One script line per operation: "<case> <op and arguments> => <result>".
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
		emit("world " + r + " " + yaw + " " + pitch + " " + cam + " " + x + " " + y + " " + zz + " " + tc + " " + mc + " " + mx + " " + my, () -> {
			Model m = reg[r];
			Model.mouseCheck = mc;
			Model.mouseX = mx;
			Model.mouseY = my;
			Model.pickedCount = 0;
			clear();
			m.worldRender(yaw, Pix3D.sinTable[pitch], Pix3D.cosTable[pitch], Pix3D.sinTable[cam], Pix3D.cosTable[cam], x, y, zz, tc);
			StringBuilder pk = new StringBuilder();
			for (int i = 0; i < Model.pickedCount; i++) pk.append(Model.pickedEntityTypecode[i]).append(';');
			return "h=" + Fz.hash(buf) + " picked=" + Model.pickedCount + ":" + pk;
		});
	}

	static void obj(int r, int mag) {
		// objRender's first angle (Go's arg0) is the constant 0 in 289: drawn, to keep the other inputs, and not used
		if (z.r(0, 2) != 0) z.r(0, 2047);
		int a1 = z.r(0, 2) == 0 ? 0 : z.r(0, 2047), a2 = z.r(0, 2) == 0 ? 0 : z.r(0, 2047);
		int ext = mag * 6 + 50;
		int a3, x, y, zz;
		if (z.r(0, extreme ? 1 : 4) == 0) {
			a3 = z.r(0, 2047); x = z.r(-ext, ext); y = z.r(-ext * 3, ext * 3); zz = z.r(-ext * 3, ext * 3);
		} else {
			a3 = z.r(0, 400); x = z.r(-ext / 4, ext / 4);
			int zoom = z.r(ext * 2, ext * 16 + 300);
			y = (Pix3D.sinTable[a3] * zoom >> 16) + z.r(-ext / 2, ext / 2); zz = (Pix3D.cosTable[a3] * zoom >> 16) + z.r(-ext / 4, ext / 4);
		}
		emit("obj " + r + " 0 " + a1 + " " + a2 + " " + a3 + " " + x + " " + y + " " + zz, () -> {
			clear();
			reg[r].objRender(a1, a2, a3, x, y, zz);
			return "h=" + Fz.hash(buf);
		});
	}

	public static void main(String[] args) throws Exception {
		int n = Integer.parseInt(args[0]);
		out = new PrintStream(new BufferedOutputStream(new FileOutputStream(args[1]), 1 << 20));
		z = new Fz(args.length > 2 ? Integer.parseInt(args[2]) : 0x2345678);
		extreme = args.length > 3 && args[3].equals("extreme");
		compact = args.length > 4 && args[4].equals("compact");
		Pix2D.setPixels(buf, W, H);
		Pix3D.setRenderClipping();
		for (int i = 0; i < 65536; i++) Pix3D.colourTable[i] = z.next() & 0xFFFFFF;
		for (int t = 0; t < 4; t++) {
			Pix3D.activeTexels[t] = new int[65536];
			for (int i = 0; i < 65536; i++) Pix3D.activeTexels[t][i] = (z.next() & 0x7) == 0 ? 0 : (z.next() & 0xF8F8FF);
			Pix3D.texTrans[t] = (t & 1) == 1;
		}
		Pix3D.lowMem = false;
		Model.init(8, null);
		AnimFrame.init(64);
		int[] mags = extreme ? new int[] { 2000, 40, 2000, 100 } : new int[] { 10, 40, 100, 60 };
		for (cs = 0; cs < n; cs++) {
			int tier = cs & 3, mag = mags[tier];
			dead = false;
			for (int i = 0; i < 8; i++) { reg[i] = null; bnd[i] = false; }
			// Extreme runs are sampled case by case, so each case starts from
			// the same static state.
			if (extreme) emit("reset", () -> { Model.tempModel.useAABBMouseCheck = false; Model.oX = 0; Model.oY = 0; Model.oZ = 0; return "ok"; });
			boolean ld = z.b();
			emit("lowdetail " + ld, () -> { Pix3D.lowDetail = ld; return "ok"; });
			try {
				for (int i = 0; i < 3; i++) {
					byte[] dt = genModel(mag);
					int id = i;
					emit("model " + i + " " + hex(dt), () -> { Model.unpack(dt, id); reg[id] = Model.load(id, (byte) 4); return d(id); });
				}
				byte[] ad = genAnim(0, 6);
				emit("anim " + hex(ad), () -> {
					AnimFrame.unpack(ad);
					StringBuilder sb = new StringBuilder();
					for (int f = 0; f < 6; f++) {
						AnimFrame fr = AnimFrame.get(f, (byte) 4);
						sb.append(fr.delay + "," + fr.size + "," + h(fr.ti, fr.size) + "," + h(fr.tx, fr.size) + "," + h(fr.ty, fr.size) + "," + h(fr.tz, fr.size) + "," + fr.base.size + "," + h(fr.base.type, fr.base.size) + "," + hj(fr.base.labels) + ";");
					}
					return compact ? Integer.toHexString(sb.toString().hashCode()) : sb.toString();
				});
				int cnt = z.r(1, 3);
				if (cnt == 1 && z.b()) {
					emit("alias 3 0", () -> { reg[3] = reg[0]; return d(3); });
				} else {
					emit("merge 3 " + cnt, () -> { reg[3] = new Model(reg, cnt, -33019); return d(3); });
				}
				int rc = z.r(0, 2);
				for (int i = 0; i < rc; i++) {
					int fi = z.r(0, 59), to = z.r(0, 65535);
					emit("recolourface 3 " + fi + " " + to, () -> { Model m = reg[3]; m.recolour(m.faceColour[fi % m.numFaces], to); return d(3); });
				}
				int rot = z.r(0, 3);
				for (int i = 0; i < rot; i++) emit("rotate90 3", () -> { reg[3].rotate90(); return d(3); });
				if (z.b()) emit("mirror 3", () -> { reg[3].mirror(); return d(3); });
				if (z.b()) { int a = z.r(-mag, mag), b = z.r(-mag, mag), c = z.r(-mag, mag); emit("translate 3 " + a + " " + b + " " + c, () -> { reg[3].translate(b, a, c); return d(3); }); }
				if (z.b()) { int a = z.r(64, 256), b = z.r(64, 256), c = z.r(64, 256); emit("resize 3 " + a + " " + b + " " + c, () -> { reg[3].resize(b, a, c); return d(3); }); }
				if (z.r(0, 3) == 0) { int a = z.r(0, 2047); emit("rotatex 3 " + a, () -> { reg[3].rotateXAxis(a); return d(3); }); }
				boolean anim = z.r(0, 2) != 0;
				if (anim) emit("prepareanim 3", () -> { reg[3].prepareAnim(); return d(3); });
				boolean lit = z.r(0, 3) != 0;
				int amb = z.r(0, 100) + 64, con = z.r(0, 1200) + 768, lx0 = z.r(-60, 60), ly = z.r(-60, 60), lz = z.r(-60, 60);
				int lx = lx0 == 0 && ly == 0 && lz == 0 ? -50 : lx0;
				emit("normals 3 " + amb + " " + con + " " + lx + " " + ly + " " + lz + " " + lit, () -> { reg[3].calculateNormals(amb, con, lx, ly, lz, lit); bnd[3] = true; return d(3); });
				int lm = 3;
				if (!lit) {
					boolean own = z.b(), cy = z.b();
					emit("copy5 4 3 " + own + " " + cy, () -> { reg[4] = new Model(own, 0, reg[3], cy); bnd[4] = true; return d(4); });
					if (z.b()) emit("recalc 4", () -> { reg[4].recalcBoundingCylinder(-1); return d(4); });
					int lr = own ? 4 : 3;
					emit("light " + lr + " " + amb + " " + (con * 6 >> 8) + " " + lx + " " + ly + " " + lz, () -> { reg[lr].light(amb, con * 6 >> 8, lx, ly, lz); return d(lr) + " | " + d(4); });
					lm = 4;
				}
				world(lm, mag);
				obj(lm, mag);
				if (anim && lit) {
					boolean share = z.b();
					emit("set 5 3 " + share, () -> { reg[5] = Model.tempModel; reg[5].set(share, reg[3]); bnd[5] = false; return d(5) + " aabb=" + reg[5].useAABBMouseCheck; });
					int mode = z.r(0, extreme ? 5 : 4);
					if (mode < 2) {
						int f = z.r(0, 5);
						emit("animate 5 " + f, () -> { reg[5].animate(f); return d(5); });
					} else if (mode < 4) {
						int[] mask = new int[z.r(1, 4) + 1];
						int acc = 0;
						StringBuilder ms = new StringBuilder();
						for (int i = 0; i < mask.length - 1; i++) { acc += z.r(0, 3); mask[i] = acc; }
						mask[mask.length - 1] = 9999999;
						for (int v : mask) ms.append(' ').append(v);
						int f1 = z.r(0, 5), f2 = z.r(-1, 5);
						emit("maskanimate 5 " + f1 + " " + f2 + ms, () -> { if (reg[5].labelVertices == null) return "skip"; reg[5].maskAnimate(f1, f2, mask); return d(5); });
					} else {
						int k = z.r(1, 6);
						for (int i = 0; i < k; i++) {
							int[] labels = new int[z.r(0, 4)];
							StringBuilder ls = new StringBuilder();
							for (int j = 0; j < labels.length; j++) { labels[j] = z.r(0, 7); ls.append(' ').append(labels[j]); }
							int ty = z.r(0, 9) < 8 ? z.r(0, 3) : 5;
							int range = mode == 5 ? 20000 : 300;
							int a = z.r(-range, range), b = z.r(-range, range), c = z.r(-range, range);
							emit("animate2 5 " + ty + " " + a + " " + b + " " + c + ls, () -> { if (reg[5].labelVertices == null) return "skip"; reg[5].animate2(ty, labels, a, b, c); return d(5) + " o=" + Model.oX + "," + Model.oY + "," + Model.oZ; });
						}
					}
					if (z.b()) { int a = z.r(64, 256), b = z.r(64, 256), c = z.r(64, 256); emit("resize 5 " + a + " " + b + " " + c, () -> { reg[5].resize(b, a, c); return d(5); }); }
					boolean aabb = z.r(0, 4) == 0;
					emit("tempdone 5 " + aabb, () -> {
						Model t = reg[5];
						t.calcBoundingCylinder();
						t.labelFaces = null;
						t.labelVertices = null;
						if (aabb) t.useAABBMouseCheck = true;
						bnd[5] = true;
						return d(5) + " aabb=" + t.useAABBMouseCheck;
					});
					world(5, mag);
					boolean sc = z.b(), sa = z.b();
					int si = z.r(0, 2), up = z.r(0, 200);
					emit("copy4 6 " + si + " " + sc + " " + sa + " false", () -> { reg[6] = new Model(reg[si], sa, false, 0, sc); bnd[6] = false; return d(6); });
					emit("translate 6 0 " + (-up) + " 0", () -> { reg[6].translate(-up, 0, 0); return d(6); });
					emit("normals 6 " + amb + " " + con + " " + lx + " " + ly + " " + lz + " true", () -> { reg[6].calculateNormals(amb, con, lx, ly, lz, true); bnd[6] = true; return d(6); });
					emit("merge3 7 5 6", () -> { reg[7] = new Model(true, 0, new Model[] { reg[5], reg[6] }, 2); bnd[7] = true; return d(7) + " aabb=" + reg[7].useAABBMouseCheck; });
					world(7, mag);
					obj(7, mag);
				}
				emit("cube 3", () -> { reg[3].calcBoundingCube(); bnd[3] = true; return d(3); });
			} catch (Throwable t) {
				if (!dead) out.println(cs + " harness => EXC:" + Fz.exc(t));
				dead = true;
			}
		}
		out.close();
	}
}
