import jagex2.config.*;
import jagex2.dash3d.*;
import jagex2.graphics.*;
import jagex2.io.*;
import java.io.*;
import java.util.zip.GZIPInputStream;

// CacheModels <cache dir> <out> [blocks]
//
// Builds, from a rev-289 cache, every obj icon (each stack count, outlined and
// cert-link variants) and every model the config classes build — obj (lit /
// unlit / worn / head), npc (plain, head, animated, with a walk merge), idk,
// spotanim, loc (all shapes and rotations, hill-skewed, animated), interface
// model components (plain and animated; also a component given each npc's
// head and each obj as its model) — and prints one line per item with a
// 64-bit hash of every pixel / every model array. With `blocks` the output is
// reduced to one String.hashCode per 64 lines of a kind (the committed
// fixture of the Go test, which prints the same lines).
public class CacheModels {
	// Pix3D.initColourTable (Pix3D.java:134-214 @6834c72) verbatim, without the Math.random() term of its first line.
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
					double var26 = var7 - 0.3333333333333333D;
					if (var26 < 0.0D) {
						var26++;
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
					if (var26 * 6.0D < 1.0D) {
						var18 = var22 + (var20 - var22) * 6.0D * var26;
					} else if (var26 * 2.0D < 1.0D) {
						var18 = var20;
					} else if (var26 * 3.0D < 2.0D) {
						var18 = var22 + (var20 - var22) * (0.6666666666666666D - var26) * 6.0D;
					} else {
						var18 = var22;
					}
				}
				int var28 = (int) (var14 * 256.0D);
				int var29 = (int) (var16 * 256.0D);
				int var30 = (int) (var18 * 256.0D);
				int var31 = (var28 << 16) + (var29 << 8) + var30;
				int var32 = Pix3D.gammaCorrect(var31, var3);
				Pix3D.colourTable[var5++] = var32;
			}
		}
		for (int var33 = 0; var33 < 50; var33++) {
			if (Pix3D.textures[var33] != null) {
				int[] var34 = Pix3D.textures[var33].bpal;
				Pix3D.texPal[var33] = new int[var34.length];
				for (int var35 = 0; var35 < var34.length; var35++) {
					Pix3D.texPal[var33][var35] = Pix3D.gammaCorrect(var34[var35], var3);
					if ((Pix3D.texPal[var33][var35] & 0xF8F8FF) == 0 && var35 != 0) {
						Pix3D.texPal[var33][var35] = 1;
					}
				}
			}
		}
		for (int var36 = 0; var36 < 50; var36++) {
			Pix3D.pushTexture(var36);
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
		for (int i = 0; i < p.data.length; i++) h = h * 31 + p.data[i];
		return "P(" + p.wi + "," + p.hi + "," + p.xof + "," + p.yof + "," + p.owi + "," + p.ohi + "," + h + ")";
	}
	static long hash(int[] v, int n) { if (v == null) return -1; long h = 17; for (int i = 0; i < n; i++) h = h * 31 + v[i]; return h; }
	static long hash(PointNormal[] v, int n) {
		if (v == null) return -1;
		long h = 17;
		for (int i = 0; i < n; i++) { if (v[i] == null) { h = h * 31 - 7; continue; } h = h * 31 + v[i].x; h = h * 31 + v[i].y; h = h * 31 + v[i].z; h = h * 31 + v[i].w; }
		return h;
	}
	static String mdl(Model m) {
		if (m == null) return "~";
		return "M(" + m.numPoints + "," + m.numFaces + "," + m.numT + ",x" + hash(m.pointX, m.numPoints) + ",y" + hash(m.pointY, m.numPoints) + ",z" + hash(m.pointZ, m.numPoints)
			+ ",f" + hash(m.faceVertexA, m.numFaces) + "," + hash(m.faceVertexB, m.numFaces) + "," + hash(m.faceVertexC, m.numFaces)
			+ ",t" + hash(m.faceTextureP, m.numT) + "," + hash(m.faceTextureM, m.numT) + "," + hash(m.faceTextureN, m.numT)
			+ ",c" + hash(m.faceColour, m.numFaces) + ",a" + hash(m.faceColourA, m.numFaces) + ",b" + hash(m.faceColourB, m.numFaces) + ",c" + hash(m.faceColourC, m.numFaces)
			+ ",al" + hash(m.faceAlpha, m.numFaces) + ",rt" + hash(m.faceRenderType, m.numFaces) + ",pr" + hash(m.facePriority, m.numFaces) + "," + m.priority
			+ ",vl" + hash(m.vertexLabel, m.numPoints) + ",fl" + hash(m.faceLabel, m.numFaces)
			+ ",n" + hash(m.pointNormal, m.numPoints) + ",o" + hash(m.sharedPointNormal, m.numPoints)
			+ ",minY" + m.minY + ",maxY" + m.maxY + ",r" + m.radius + ",d" + m.minDepth + "," + m.maxDepth + ",bb" + m.minX + "," + m.maxX + "," + m.minZ + "," + m.maxZ + ",raise" + m.objRaise + ",aabb" + m.useAABBMouseCheck + ")";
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
		FileStream fs0 = new FileStream(dat, 500000, new RandomAccessFile(cache + "/main_file_cache.idx0", "r"), 1, (byte) 4);
		RandomAccessFile idx1 = new RandomAccessFile(cache + "/main_file_cache.idx1", "r");
		FileStream fs1 = new FileStream(dat, 500000, idx1, 2, (byte) 4);
		JagFile config = new JagFile(fs0.readFromFile(2), 0);
		SeqType.init(config);
		LocType.init(config);
		ObjType.init(config);
		NpcType.init(config);
		IdkType.init(config);
		SpotType.init(config);
		Pix3D.lowMem = false;
		Pix3D.unpackTextures(new JagFile(fs0.readFromFile(6), 0), true);
		initColourTableNoJitter(0.8D);
		Pix3D.initPool();
		int numModels = (int) (idx1.length() / 6);
		Model.init(numModels, new OnDemandProvider());
		int loaded = 0;
		for (int id = 0; id < numModels; id++) {
			byte[] raw = fs1.readFromFile(id);
			if (raw == null || raw.length < 2) continue;
			try { Model.unpack(gunzip(raw), id); loaded++; } catch (Exception e) { }
		}
		AnimFrame.init(65535);
		RandomAccessFile idx2 = new RandomAccessFile(cache + "/main_file_cache.idx2", "r");
		FileStream fs2 = new FileStream(dat, 500000, idx2, 3, (byte) 4);
		int anims = 0;
		for (int id = 0; id < (int) (idx2.length() / 6); id++) {
			byte[] raw = fs2.readFromFile(id);
			if (raw == null || raw.length < 2) continue;
			try { AnimFrame.unpack(gunzip(raw)); anims++; } catch (Exception e) { }
		}
		IfType.unpack(null, new JagFile(fs0.readFromFile(4), 0), new JagFile(fs0.readFromFile(3), 0));
		o.println("animfiles " + anims);
		o.println("models " + numModels + " loaded " + loaded + " palette " + hash(Pix3D.colourTable, 65536));
		Pix2D.setPixels(new int[1], 1, 1);
		for (int id = 0; id < ObjType.numDefinitions; id++) {
			final int oid = id;
			ObjType ot = ObjType.list(id);
			int[] counts = ot.countobj == null ? new int[] { 1 } : new int[] { 1, 2, 3, 4, 5, 25, 100, 250, 1000, 10000, 100000 };
			StringBuilder b = new StringBuilder();
			for (int c : counts) {
				final int cc = c;
				b.append(" n" + c + "=" + t(() -> sp(ObjType.getSprite(oid, 0, cc))) + " again=" + t(() -> sp(ObjType.getSprite(oid, 0, cc))));
			}
			b.append(" white=" + t(() -> sp(ObjType.getSprite(oid, 16777215, 1))) + " col=" + t(() -> sp(ObjType.getSprite(oid, 0x80ff01, 7))) + " link=" + t(() -> sp(ObjType.getSprite(oid, -1, 10))));
			line("icon", id, b.toString());
			line("objm", id, " lit=" + t(() -> mdl(ObjType.list(oid).getModelLit(1))) + " lit50=" + t(() -> mdl(ObjType.list(oid).getModelLit(50))) + " unlit=" + t(() -> mdl(ObjType.list(oid).getModelUnlit(1))) + " unlit50=" + t(() -> mdl(ObjType.list(oid).getModelUnlit(50)))
				+ " wear0=" + t(() -> mdl(ObjType.list(oid).getWearModelNoCheck(0))) + " wear1=" + t(() -> mdl(ObjType.list(oid).getWearModelNoCheck(1)))
				+ " head0=" + t(() -> mdl(ObjType.list(oid).getHeadModelNoCheck(0))) + " head1=" + t(() -> mdl(ObjType.list(oid).getHeadModelNoCheck(1)))
				+ " cw=" + t(() -> ObjType.list(oid).checkWearModel(0) + "," + ObjType.list(oid).checkWearModel(1) + "," + ObjType.list(oid).checkHeadModel(0) + "," + ObjType.list(oid).checkHeadModel(1)));
		}
		for (int id = 0; id < NpcType.numDefinitions; id++) {
			final int nid = id;
			line("npcm", id, " temp=" + t(() -> mdl(NpcType.list(nid).getTempModel(-1, -1, null))) + " head=" + t(() -> mdl(NpcType.list(nid).getHeadModel())));
		}
		for (int id = 0; id < IdkType.numDefinitions; id++) {
			final int kid = id;
			line("idkm", id, " m=" + t(() -> mdl(IdkType.list[kid].getModelNoCheck())) + " head=" + t(() -> mdl(IdkType.list[kid].getHeadNoCheck())) + " c=" + t(() -> IdkType.list[kid].checkModel() + "," + IdkType.list[kid].checkHead()));
		}
		for (int id = 0; id < SpotType.numDefinitions; id++) {
			final int sid = id;
			line("spotm", id, " m=" + t(() -> mdl(SpotType.list[sid].getTempModel2())));
		}
		for (int id = 0; id < LocType.numDefinitions; id++) {
			final int lid = id;
			StringBuilder b = new StringBuilder();
			for (int shape = 0; shape < 23; shape++) {
				final int sh = shape;
				for (int angle = 0; angle < 8; angle += (shape == 10 || shape == 0 || shape == 2 ? 1 : 3)) {
					final int an = angle;
					String r = t(() -> mdl(LocType.list(lid).getModel(sh, an, 10 + lid % 7, 40, -30, 5 * an, -1)));
					if (!r.equals("~")) b.append(" s" + shape + "a" + angle + "=" + r);
				}
			}
			b.append(" chk=" + t(() -> LocType.list(lid).checkModel(10) + "," + LocType.list(lid).checkModel(0) + "," + LocType.list(lid).checkModelAll()));
			line("locm", id, b.toString());
		}
		java.util.List<SeqType> merges = new java.util.ArrayList<>();
		for (int i = 0; i < SeqType.numDefinitions && merges.size() < 6; i++) if (SeqType.list[i].walkmerge != null && SeqType.list[i].frames[0] != -1) merges.add(SeqType.list[i]);
		for (int id = 0; id < LocType.numDefinitions; id++) {
			final int lid = id;
			int anim = LocType.list(id).anim;
			if (anim == -1) continue;
			StringBuilder b = new StringBuilder();
			for (int k = 0; k < 2; k++) {
				final int f = fr(anim, k == 0 ? 0 : 1000003);
				for (int shape : new int[] { 10, 0, 22, 4, 11 }) for (int angle : new int[] { 0, 5 }) {
					String r = t(() -> mdl(LocType.list(lid).getModel(shape, angle, 3, -8, 20, 0, f)));
					if (!r.equals("~")) b.append(" s" + shape + "a" + angle + "f" + f + "=" + r);
				}
			}
			line("loca", id, b.toString());
		}
		for (int id = 0; id < NpcType.numDefinitions; id++) {
			final int nid = id;
			NpcType nt = NpcType.list(id);
			final int r0 = fr(nt.readyanim, 0), w0 = fr(nt.walkanim, 0), wm = fr(nt.walkanim, 1000003);
			StringBuilder b = new StringBuilder(" ready=" + t(() -> mdl(NpcType.list(nid).getTempModel(-1, r0, null))) + " walk=" + t(() -> mdl(NpcType.list(nid).getTempModel(-1, wm, null))));
			for (int m = 0; m < merges.size(); m++) {
				final SeqType sq = merges.get(m);
				b.append(" merge" + m + "=" + t(() -> mdl(NpcType.list(nid).getTempModel(w0, sq.frames[0], sq.walkmerge))));
			}
			line("npca", id, b.toString());
		}
		for (int id = 0; id < IfType.list.length; id++) {
			final IfType c = IfType.list[id];
			if (c == null || c.type != 6) continue;
			final int f1 = fr(c.modelAnim, 0), f2 = fr(c.modelAnim2, 1000003);
			line("ifa", id, " plain=" + t(() -> mdl(c.getTempModel(-1, -1, false))) + " plain2=" + t(() -> mdl(c.getTempModel(-1, -1, true)))
				+ " a=" + t(() -> mdl(c.getTempModel(-1, f1, false))) + " b=" + t(() -> mdl(c.getTempModel(f1, f2, true))) + " c=" + t(() -> mdl(c.getTempModel(f2, -1, false))));
		}
		// The model types a server packet gives a component: 2 an npc's head, 4
		// an obj, 3 the local player's head (there is none here: it must throw).
		for (int id = 0; id < NpcType.numDefinitions; id++) line("ifm", id, ifm(2, id));
		for (int id = 0; id < ObjType.numDefinitions; id++) line("ifm", id, ifm(4, id));
		line("ifm", 0, ifm(3, 0) + ifm(5, 0) + ifm(1, 0));
		for (String k : new String[] { "icon", "objm", "npcm", "idkm", "spotm", "locm", "loca", "npca", "ifa", "ifm" }) flush(k);
		o.close();
	}
	static IfType scratch = new IfType();
	static String ifm(int type, int id) {
		scratch.model1Type = scratch.model2Type = type;
		scratch.model1Id = scratch.model2Id = id;
		final int f = fr(id % SeqType.numDefinitions, 0);
		return " t" + type + " plain=" + t(() -> mdl(scratch.getTempModel(-1, -1, false))) + " anim=" + t(() -> mdl(scratch.getTempModel(-1, f, false))) + " active=" + t(() -> mdl(scratch.getTempModel(f, -1, true)));
	}
	static int fr(int seq, int k) {
		if (seq < 0 || seq >= SeqType.numDefinitions) return -1;
		SeqType s = SeqType.list[seq];
		return s.frames[k % s.numFrames];
	}
}
