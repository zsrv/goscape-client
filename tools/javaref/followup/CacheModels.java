import jagex2.config.*;
import jagex2.dash3d.*;
import jagex2.graphics.*;
import jagex2.io.*;
import java.io.*;
import java.util.zip.GZIPInputStream;

// CacheModels <cache dir> <out> [blocks]
//
// Builds, from a rev-245.2 cache, every obj icon (each stack count, outlined and
// cert-link variants) and every model the config classes build — obj (lit /
// unlit / worn / head), npc (plain, head, animated, with a walk merge), idk,
// spotanim, loc (all shapes and rotations, hill-skewed, animated), interface
// model components (plain and animated; also a component given each npc's
// head and each obj as its model) — and prints one line per item with a
// 64-bit hash of every pixel / every model array. With `blocks` the output is
// reduced to one String.hashCode per 64 lines of a kind (the committed
// fixture of the Go test, which prints the same lines).
public class CacheModels {
	// Pix3D.initColourTable (Pix3D.java:252-327 @176a85f) verbatim, without the Math.random() term of its first line.
	static void initColourTableNoJitter(double arg1) {
		double var3 = arg1;
		int var5 = 0;
		for (int var6 = 0; var6 < 512; var6++) {
			double var7 = (double) (var6 / 8) / 64.0D + 0.0078125D;
			double var9 = (double) (var6 & 0x7) / 8.0D + 0.0625D;
			for (int var11 = 0; var11 < 128; var11++) {
				double var12 = (double) var11 / 128.0D;
				double var14 = var12;
				double var16 = var12;
				double var18 = var12;
				if (var9 != 0.0D) {
					double var20;
					if (var12 < 0.5D) {
						var20 = var12 * (var9 + 1.0D);
					} else {
						var20 = var12 + var9 - var12 * var9;
					}
					double var22 = var12 * 2.0D - var20;
					double var24 = var7 + 0.3333333333333333D;
					if (var24 > 1.0D) {
						var24--;
					}
					double var28 = var7 - 0.3333333333333333D;
					if (var28 < 0.0D) {
						var28++;
					}
					if (var24 * 6.0D < 1.0D) {
						var14 = var22 + (var20 - var22) * 6.0D * var24;
					} else if (var24 * 2.0D < 1.0D) {
						var14 = var20;
					} else if (var24 * 3.0D < 2.0D) {
						var14 = var22 + (var20 - var22) * (0.6666666666666666D - var24) * 6.0D;
					} else {
						var14 = var22;
					}
					if (var7 * 6.0D < 1.0D) {
						var16 = var22 + (var20 - var22) * 6.0D * var7;
					} else if (var7 * 2.0D < 1.0D) {
						var16 = var20;
					} else if (var7 * 3.0D < 2.0D) {
						var16 = var22 + (var20 - var22) * (0.6666666666666666D - var7) * 6.0D;
					} else {
						var16 = var22;
					}
					if (var28 * 6.0D < 1.0D) {
						var18 = var22 + (var20 - var22) * 6.0D * var28;
					} else if (var28 * 2.0D < 1.0D) {
						var18 = var20;
					} else if (var28 * 3.0D < 2.0D) {
						var18 = var22 + (var20 - var22) * (0.6666666666666666D - var28) * 6.0D;
					} else {
						var18 = var22;
					}
				}
				int var30 = (int) (var14 * 256.0D);
				int var31 = (int) (var16 * 256.0D);
				int var32 = (int) (var18 * 256.0D);
				int var33 = (var30 << 16) + (var31 << 8) + var32;
				int var34 = Pix3D.gammaCorrect(var33, var3);
				Pix3D.colourTable[var5++] = var34;
			}
		}
		for (int var35 = 0; var35 < 50; var35++) {
			if (Pix3D.textures[var35] != null) {
				int[] var36 = Pix3D.textures[var35].bpal;
				Pix3D.texturePalette[var35] = new int[var36.length];
				for (int var37 = 0; var37 < var36.length; var37++) {
					Pix3D.texturePalette[var35][var37] = Pix3D.gammaCorrect(var36[var37], var3);
				}
			}
		}
		for (int var38 = 0; var38 < 50; var38++) {
			Pix3D.pushTexture(var38);
		}
	}

	static byte[] gunzip(byte[] raw) throws IOException {
		GZIPInputStream in = new GZIPInputStream(new ByteArrayInputStream(raw, 0, raw.length - 2));
		ByteArrayOutputStream out = new ByteArrayOutputStream();
		byte[] buf = new byte[65536];
		int n;
		while ((n = in.read(buf)) != -1) out.write(buf, 0, n);
		return out.toByteArray();
	}
	static String sp(Pix32 p) {
		if (p == null) return "~";
		long h = 17;
		for (int i = 0; i < p.pixels.length; i++) h = h * 31 + p.pixels[i];
		return "P(" + p.wi + "," + p.hi + "," + p.xof + "," + p.yof + "," + p.owi + "," + p.ohi + "," + h + ")";
	}
	static long hash(int[] v, int n) { if (v == null) return -1; long h = 17; for (int i = 0; i < n; i++) h = h * 31 + v[i]; return h; }
	static long hash(VertexNormal[] v, int n) {
		if (v == null) return -1;
		long h = 17;
		for (int i = 0; i < n; i++) { if (v[i] == null) { h = h * 31 - 7; continue; } h = h * 31 + v[i].x; h = h * 31 + v[i].y; h = h * 31 + v[i].z; h = h * 31 + v[i].w; }
		return h;
	}
	static String mdl(Model m) {
		if (m == null) return "~";
		return "M(" + m.vertexCount + "," + m.faceCount + "," + m.texturedFaceCount + ",x" + hash(m.vertexX, m.vertexCount) + ",y" + hash(m.vertexY, m.vertexCount) + ",z" + hash(m.vertexZ, m.vertexCount)
			+ ",f" + hash(m.faceVertexA, m.faceCount) + "," + hash(m.faceVertexB, m.faceCount) + "," + hash(m.faceVertexC, m.faceCount)
			+ ",t" + hash(m.texturedVertexA, m.texturedFaceCount) + "," + hash(m.texturedVertexB, m.texturedFaceCount) + "," + hash(m.texturedVertexC, m.texturedFaceCount)
			+ ",c" + hash(m.faceColour, m.faceCount) + ",a" + hash(m.faceColourA, m.faceCount) + ",b" + hash(m.faceColourB, m.faceCount) + ",c" + hash(m.faceColourC, m.faceCount)
			+ ",al" + hash(m.faceAlpha, m.faceCount) + ",rt" + hash(m.faceInfo, m.faceCount) + ",pr" + hash(m.facePriority, m.faceCount) + "," + m.priority
			+ ",vl" + hash(m.vertexLabel, m.vertexCount) + ",fl" + hash(m.faceLabel, m.faceCount)
			+ ",n" + hash(m.vertexNormal, m.vertexCount) + ",o" + hash(m.vertexNormalOriginal, m.vertexCount)
			+ ",minY" + m.minY + ",maxY" + m.maxY + ",r" + m.radius + ",d" + m.minDepth + "," + m.maxDepth + ",bb" + m.minX + "," + m.maxX + "," + m.minZ + "," + m.maxZ + ",raise" + m.objRaise + ",aabb" + m.picking + ")";
	}
	interface Mk { String run() throws Exception; }
	static String t(Mk f) { try { return f.run(); } catch (Exception e) { if (System.getProperty("trace") != null && traced++ < 3) e.printStackTrace(); return "EXC"; } }
	static int traced;

	static PrintStream o;
	static boolean blocks;
	static java.util.Map<String, int[]> open = new java.util.HashMap<>();
	static void flush(String k) {
		int[] b = open.remove(k);
		if (b != null && b[1] > 0) o.println(k + " " + b[0] + " +" + b[1] + " " + Integer.toHexString(b[2]));
	}
	// a line "<kind> <id> ..."; in blocks mode 64 lines of a kind become one hash
	static void line(String k, int id, String rest) {
		String s = k + " " + id + rest;
		if (!blocks) { o.println(s); return; }
		int[] b = open.get(k);
		if (b == null) open.put(k, b = new int[] { id, 0, 0 });
		b[2] = b[2] * 31 + s.hashCode();
		if (++b[1] == 64) flush(k);
	}

	public static void main(String[] a) throws Exception {
		String cache = a[0];
		o = new PrintStream(new BufferedOutputStream(new FileOutputStream(a[1])), false, "US-ASCII");
		blocks = a.length > 2 && a[2].equals("blocks");
		RandomAccessFile dat = new RandomAccessFile(cache + "/main_file_cache.dat", "r");
		FileStream fs0 = new FileStream(dat, 1, 2000000, new RandomAccessFile(cache + "/main_file_cache.idx0", "r"));
		RandomAccessFile idx1 = new RandomAccessFile(cache + "/main_file_cache.idx1", "r");
		FileStream fs1 = new FileStream(dat, 2, 2000000, idx1);
		Jagfile config = new Jagfile(fs0.read(2));
		SeqType.unpack(config);
		LocType.unpack(config);
		ObjType.unpack(config);
		NpcType.unpack(config);
		IdkType.unpack(config);
		SpotAnimType.unpack(config);
		Pix3D.lowMem = false;
		Pix3D.unpackTextures(new Jagfile(fs0.read(6)));
		initColourTableNoJitter(0.8D);
		Pix3D.initPool(20);
		int numModels = (int) (idx1.length() / 6);
		Model.init(numModels, new OnDemandProvider());
		int loaded = 0;
		for (int id = 0; id < numModels; id++) {
			byte[] raw = fs1.read(id);
			if (raw == null || raw.length < 2) continue;
			try { Model.unpack(id, gunzip(raw)); loaded++; } catch (Exception e) { }
		}
		AnimFrame.init(65535);
		RandomAccessFile idx2 = new RandomAccessFile(cache + "/main_file_cache.idx2", "r");
		FileStream fs2 = new FileStream(dat, 3, 2000000, idx2);
		int anims = 0;
		for (int id = 0; id < (int) (idx2.length() / 6); id++) {
			byte[] raw = fs2.read(id);
			if (raw == null || raw.length < 2) continue;
			try { AnimFrame.unpack(gunzip(raw)); anims++; } catch (Exception e) { }
		}
		Component.unpack(null, new Jagfile(fs0.read(4)), new Jagfile(fs0.read(3)));
		o.println("animfiles " + anims);
		o.println("models " + numModels + " loaded " + loaded + " palette " + hash(Pix3D.colourTable, 65536));
		Pix2D.bind(new int[1], 1, 1);
		for (int id = 0; id < ObjType.count; id++) {
			final int oid = id;
			ObjType ot = ObjType.get(id);
			int[] counts = ot.countobj == null ? new int[] { 1 } : new int[] { 1, 2, 3, 4, 5, 25, 100, 250, 1000, 10000, 100000 };
			StringBuilder b = new StringBuilder();
			for (int c : counts) {
				final int cc = c;
				b.append(" n" + c + "=" + t(() -> sp(ObjType.getIcon(0, cc, oid))) + " again=" + t(() -> sp(ObjType.getIcon(0, cc, oid))));
			}
			b.append(" white=" + t(() -> sp(ObjType.getIcon(16777215, 1, oid))) + " col=" + t(() -> sp(ObjType.getIcon(0x80ff01, 7, oid))) + " link=" + t(() -> sp(ObjType.getIcon(-1, 10, oid))));
			line("icon", id, b.toString());
			line("objm", id, " lit=" + t(() -> mdl(ObjType.get(oid).getModel(1))) + " lit50=" + t(() -> mdl(ObjType.get(oid).getModel(50))) + " unlit=" + t(() -> mdl(ObjType.get(oid).getInvModel(1))) + " unlit50=" + t(() -> mdl(ObjType.get(oid).getInvModel(50)))
				+ " wear0=" + t(() -> mdl(ObjType.get(oid).getWearModel(0))) + " wear1=" + t(() -> mdl(ObjType.get(oid).getWearModel(1)))
				+ " head0=" + t(() -> mdl(ObjType.get(oid).getHeadModel(0))) + " head1=" + t(() -> mdl(ObjType.get(oid).getHeadModel(1)))
				+ " cw=" + t(() -> ObjType.get(oid).checkWearModel(0) + "," + ObjType.get(oid).checkWearModel(1) + "," + ObjType.get(oid).checkHeadModel(0) + "," + ObjType.get(oid).checkHeadModel(1)));
		}
		for (int id = 0; id < NpcType.count; id++) {
			final int nid = id;
			line("npcm", id, " temp=" + t(() -> mdl(NpcType.get(nid).getModel(-1, null, -1))) + " head=" + t(() -> mdl(NpcType.get(nid).getHeadModel())));
		}
		for (int id = 0; id < IdkType.count; id++) {
			final int kid = id;
			line("idkm", id, " m=" + t(() -> mdl(IdkType.types[kid].getModel())) + " head=" + t(() -> mdl(IdkType.types[kid].getHeadModel())) + " c=" + t(() -> IdkType.types[kid].checkModel() + "," + IdkType.types[kid].checkHead()));
		}
		for (int id = 0; id < SpotAnimType.count; id++) {
			final int sid = id;
			line("spotm", id, " m=" + t(() -> mdl(SpotAnimType.types[sid].getModel())));
		}
		for (int id = 0; id < LocType.count; id++) {
			final int lid = id;
			StringBuilder b = new StringBuilder();
			for (int shape = 0; shape < 23; shape++) {
				final int sh = shape;
				for (int angle = 0; angle < 8; angle += (shape == 10 || shape == 0 || shape == 2 ? 1 : 3)) {
					final int an = angle;
					String r = t(() -> mdl(LocType.get(lid).getModel(sh, an, 10 + lid % 7, 40, -30, 5 * an, -1)));
					if (!r.equals("~")) b.append(" s" + shape + "a" + angle + "=" + r);
				}
			}
			b.append(" chk=" + t(() -> LocType.get(lid).checkModel(10) + "," + LocType.get(lid).checkModel(0) + "," + LocType.get(lid).checkModelAll()));
			line("locm", id, b.toString());
		}
		java.util.List<SeqType> merges = new java.util.ArrayList<>();
		for (int i = 0; i < SeqType.count && merges.size() < 6; i++) if (SeqType.types[i].walkmerge != null && SeqType.types[i].frames[0] != -1) merges.add(SeqType.types[i]);
		for (int id = 0; id < LocType.count; id++) {
			final int lid = id;
			int anim = LocType.get(id).anim;
			if (anim == -1) continue;
			StringBuilder b = new StringBuilder();
			for (int k = 0; k < 2; k++) {
				final int f = fr(anim, k == 0 ? 0 : 1000003);
				for (int shape : new int[] { 10, 0, 22, 4, 11 }) for (int angle : new int[] { 0, 5 }) {
					String r = t(() -> mdl(LocType.get(lid).getModel(shape, angle, 3, -8, 20, 0, f)));
					if (!r.equals("~")) b.append(" s" + shape + "a" + angle + "f" + f + "=" + r);
				}
			}
			line("loca", id, b.toString());
		}
		for (int id = 0; id < NpcType.count; id++) {
			final int nid = id;
			NpcType nt = NpcType.get(id);
			final int r0 = fr(nt.runanim, 0), w0 = fr(nt.walkanim, 0), wm = fr(nt.walkanim, 1000003);
			StringBuilder b = new StringBuilder(" ready=" + t(() -> mdl(NpcType.get(nid).getModel(r0, null, -1))) + " walk=" + t(() -> mdl(NpcType.get(nid).getModel(wm, null, -1))));
			for (int m = 0; m < merges.size(); m++) {
				final SeqType sq = merges.get(m);
				b.append(" merge" + m + "=" + t(() -> mdl(NpcType.get(nid).getModel(sq.frames[0], sq.walkmerge, w0))));
			}
			line("npca", id, b.toString());
		}
		for (int id = 0; id < Component.types.length; id++) {
			final Component c = Component.types[id];
			if (c == null || c.type != 6) continue;
			final int f1 = fr(c.anim, 0), f2 = fr(c.activeAnim, 1000003);
			line("ifa", id, " plain=" + t(() -> mdl(c.getModel(-1, false, -1))) + " plain2=" + t(() -> mdl(c.getModel(-1, true, -1)))
				+ " a=" + t(() -> mdl(c.getModel(f1, false, -1))) + " b=" + t(() -> mdl(c.getModel(f2, true, f1))) + " c=" + t(() -> mdl(c.getModel(-1, false, f2))));
		}
		// The model types a server packet gives a component: 2 an npc's head, 4
		// an obj, 3 the local player's head (there is none here: it must throw).
		for (int id = 0; id < NpcType.count; id++) line("ifm", id, ifm(2, id));
		for (int id = 0; id < ObjType.count; id++) line("ifm", id, ifm(4, id));
		line("ifm", 0, ifm(3, 0) + ifm(5, 0) + ifm(1, 0));
		for (String k : new String[] { "icon", "objm", "npcm", "idkm", "spotm", "locm", "loca", "npca", "ifa", "ifm" }) flush(k);
		o.close();
	}
	static Component scratch = new Component();
	static String ifm(int type, int id) {
		scratch.modelType = scratch.activeModelType = type;
		scratch.model = scratch.activeModel = id;
		final int f = fr(id % SeqType.count, 0);
		return " t" + type + " plain=" + t(() -> mdl(scratch.getModel(-1, false, -1))) + " anim=" + t(() -> mdl(scratch.getModel(f, false, -1))) + " active=" + t(() -> mdl(scratch.getModel(-1, true, f)));
	}
	static int fr(int seq, int k) {
		if (seq < 0 || seq >= SeqType.count) return -1;
		SeqType s = SeqType.types[seq];
		return s.frames[k % s.frameCount];
	}
}
