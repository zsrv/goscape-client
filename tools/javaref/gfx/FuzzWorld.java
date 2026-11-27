import jagex2.dash3d.*;
import jagex2.graphics.*;
import java.io.*;
import java.util.ArrayList;

// Scene-graph harness for revision 244: builds a small World3D (ground, walls,
// wall decoration, ground decoration, locs, obj stacks, occluders, bridges),
// adds temporary locs for a few frames, draws, and prints a script the Go
// interpreter replays. Script arguments are in an order of their own; every
// call below puts them where the 244 method takes them.
public class FuzzWorld {
	static final int W = 512, H = 334;
	static int N = 20; // tiles per side; MapRun hashes full-size scenes with wdump
	// set by MapRun, whose sources come from the cache: a hash of the source's contents
	static java.util.function.ToIntFunction<ModelSource> sourceHash;
	static boolean extreme;
	static Fz z;
	static PrintStream out;
	static int[] buf = new int[W * H];
	static int cs;
	static boolean dead;
	static World3D world;
	static int[][][] heights;
	static Model[] models = new Model[8];
	static Src[] srcs = new Src[8];

	// A ModelSource that is not a Model, like the client's players, npcs,
	// projectiles, spotanims, obj stacks and animated locs: the scene asks it
	// for a model when it draws the node, and keeps minY on it.
	static final class Src extends ModelSource {
		Model m;
		@Override
		public Model getModel() { return m; }
	}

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

	// model reference: -1 null, 0..7 a Model, 100..107 a Src
	static ModelSource ref(int r) { return r < 0 ? null : r >= 100 ? srcs[r - 100] : models[r]; }
	static Model modelOf(int r) { return r >= 100 ? srcs[r - 100].m : models[r]; }
	// slots 0..2 are free-form models, 3..5 lattice models (see genLattice); one
	// static piece in eight is a non-Model source, as an animated loc is
	static int pickRef(boolean allowNull, boolean allowSrc) {
		if (allowNull && z.r(0, 9) == 0) return -1;
		if (allowSrc && z.r(0, 7) == 0) return 100 + z.r(0, 5);
		return z.b() ? z.r(3, 5) : z.r(0, 5);
	}
	// a tile for the next piece of a kind: half the time next to the previous one, as walls and
	// fences run, so that neighbouring models meet
	static int[] run(int[] prev, int max) {
		if (prev != null && z.b()) {
			int[] p = { prev[0], prev[1], prev[2] };
			if (z.b()) p[1] = Math.min(max, p[1] + 1); else p[2] = Math.min(max, p[2] + 1);
			return p;
		}
		return new int[] { z.r(0, 9) == 0 ? z.r(1, 3) : 0, z.r(0, max), z.r(0, max) };
	}
	static int[] place(ArrayList<int[]> list, int maxLevel) {
		if (!list.isEmpty() && z.r(0, 4) != 0) return list.get(z.r(0, list.size() - 1));
		return new int[] { z.r(0, maxLevel), z.r(0, N - 1), z.r(0, N - 1) };
	}

	static int mix(int h, int v) { return h * 31 + v; }
	static int hashSource(ModelSource s) {
		if (s == null) return -7;
		if (sourceHash != null) return sourceHash.applyAsInt(s);
		for (int i = 0; i < 8; i++) if (models[i] == s) return i;
		for (int i = 0; i < 8; i++) if (srcs[i] == s) return 100 + i;
		return -9;
	}
	static int hashSquare(int h, Square s, int depth) {
		if (s == null) return mix(h, 0);
		h = mix(h, 1); h = mix(h, s.level); h = mix(h, s.x); h = mix(h, s.z); h = mix(h, s.originalLevel); h = mix(h, s.drawLevel);
		QuickGround q = s.quickGround;
		// QuickGround(sw, se, ne, nw, textureId, rgb, flat): field259, field260, neColour, field262
		if (q == null) h = mix(h, 2); else { h = mix(h, q.field259); h = mix(h, q.field260); h = mix(h, q.neColour); h = mix(h, q.field262); h = mix(h, q.textureId); h = mix(h, q.field264 ? 1 : 0); h = mix(h, q.rgb); }
		Ground g = s.ground;
		if (g == null) h = mix(h, 3); else {
			for (int v : g.vertexX) h = mix(h, v);
			for (int v : g.vertexY) h = mix(h, v);
			for (int v : g.vertexZ) h = mix(h, v);
			for (int v : g.triangleColourA) h = mix(h, v);
			for (int v : g.triangleColourB) h = mix(h, v);
			for (int v : g.triangleColourC) h = mix(h, v);
			for (int v : g.triangleVertexA) h = mix(h, v);
			for (int v : g.triangleVertexB) h = mix(h, v);
			for (int v : g.triangleVertexC) h = mix(h, v);
			if (g.triangleTexture == null) h = mix(h, 4); else for (int v : g.triangleTexture) h = mix(h, v);
			h = mix(h, g.flat ? 1 : 0); h = mix(h, g.shape); h = mix(h, g.angle); h = mix(h, g.underlayColour); h = mix(h, g.overlayColour);
		}
		Wall w = s.wall;
		if (w == null) h = mix(h, 5); else { h = mix(h, w.x); h = mix(h, w.y); h = mix(h, w.z); h = mix(h, w.angle1); h = mix(h, w.angle2); h = mix(h, hashSource(w.model1)); h = mix(h, hashSource(w.model2)); h = mix(h, w.typecode1); h = mix(h, w.typecode2); }
		Decor d = s.decor;
		if (d == null) h = mix(h, 6); else { h = mix(h, d.x); h = mix(h, d.y); h = mix(h, d.z); h = mix(h, d.angle1); h = mix(h, d.angle2); h = mix(h, hashSource(d.model)); h = mix(h, d.typecode); h = mix(h, d.typecode2); }
		GroundDecor gd = s.groundDecor;
		if (gd == null) h = mix(h, 7); else { h = mix(h, gd.x); h = mix(h, gd.y); h = mix(h, gd.z); h = mix(h, hashSource(gd.model)); h = mix(h, gd.typecode); h = mix(h, gd.typecode2); }
		GroundObject o = s.groundObject;
		if (o == null) h = mix(h, 8); else { h = mix(h, o.x); h = mix(h, o.y); h = mix(h, o.z); h = mix(h, hashSource(o.top)); h = mix(h, hashSource(o.bottom)); h = mix(h, hashSource(o.middle)); h = mix(h, o.typecode); h = mix(h, o.height); }
		h = mix(h, s.primaryCount); h = mix(h, s.combinedPrimaryExtendDirections);
		for (int i = 0; i < s.primaryCount; i++) {
			Sprite p = s.sprite[i];
			h = mix(h, s.primaryExtendDirections[i]); h = mix(h, p.level); h = mix(h, p.x); h = mix(h, p.y); h = mix(h, p.z); h = mix(h, hashSource(p.model)); h = mix(h, p.angle);
			h = mix(h, p.minGridX); h = mix(h, p.maxGridX); h = mix(h, p.minGridZ); h = mix(h, p.maxGridZ); h = mix(h, p.typecode); h = mix(h, p.typecode2);
		}
		for (int i = s.primaryCount; i < 5; i++) h = mix(h, s.sprite[i] == null ? 0 : 1);
		if (depth == 0) h = hashSquare(h, s.linkedSquare, 1);
		return h;
	}
	static String wdump() {
		int h = 17;
		for (int l = 0; l < 4; l++) for (int x = 0; x < N; x++) for (int zz = 0; zz < N; zz++) h = hashSquare(h, world.levelTiles[l][x][zz], 0);
		h = mix(h, world.minLevel); h = mix(h, world.changedLocCount);
		for (int l = 0; l < 4; l++) {
			h = mix(h, World3D.levelOccluderCunt[l]);
			for (int i = 0; i < World3D.levelOccluderCunt[l]; i++) {
				Occlude o = World3D.levelOccluders[l][i];
				h = mix(h, o.minGridX); h = mix(h, o.maxGridX); h = mix(h, o.minGridZ); h = mix(h, o.maxGridZ); h = mix(h, o.type); h = mix(h, o.minX); h = mix(h, o.maxX); h = mix(h, o.minZ); h = mix(h, o.maxZ); h = mix(h, o.minY); h = mix(h, o.maxY);
			}
		}
		return Integer.toHexString(h);
	}
	// what a draw leaves on the tiles, the locs and the occlusion cache
	static int drawState() {
		int h = 17;
		for (int l = 0; l < 4; l++) for (int x = 0; x < N; x++) for (int zz = 0; zz < N; zz++) {
			Square s = world.levelTiles[l][x][zz];
			if (s == null) continue;
			h = mix(h, s.drawFront ? 1 : 0); h = mix(h, s.drawBack ? 1 : 0); h = mix(h, s.drawPrimaries ? 1 : 0);
			h = mix(h, s.cornerSides); h = mix(h, s.sidesBeforeCorner); h = mix(h, s.sidesAfterCorner); h = mix(h, s.backWallTypes);
			for (int i = 0; i < s.primaryCount; i++) { h = mix(h, s.sprite[i].distance); h = mix(h, s.sprite[i].cycle == World3D.cycle ? 1 : 0); }
		}
		for (int l = 0; l < 4; l++) for (int x = 0; x <= N; x++) for (int zz = 0; zz <= N; zz++) {
			int c = world.levelTileOcclusionCycles[l][x][zz];
			h = mix(h, c == World3D.cycle ? 1 : c == -World3D.cycle ? 2 : 0);
		}
		return h;
	}
	// A model file whose vertices lie on a lattice that repeats from tile to
	// tile (x and z on -64 / 0 / 64, y on multiples of 60), as wall and roof
	// pieces do: on level ground the vertices of neighbouring pieces coincide,
	// which is what mergeNormals looks for.
	static byte[] genLattice() {
		int np = z.r(4, 12), nf = z.r(2, 14);
		// without face info mergeNormals throws as soon as it has a face to hide
		boolean hasInfo = z.r(0, 9) != 0;
		ByteArrayOutputStream order = new ByteArrayOutputStream(), xs = new ByteArrayOutputStream(), ys = new ByteArrayOutputStream(), zs = new ByteArrayOutputStream();
		int px = 0, py = 0, pz = 0;
		for (int i = 0; i < np; i++) {
			int x = z.r(-1, 1) * 64, y = -z.r(0, 3) * 60, zz = z.r(-1, 1) * 64;
			order.write(7);
			FuzzModel.smart(xs, x - px); FuzzModel.smart(ys, y - py); FuzzModel.smart(zs, zz - pz);
			px = x; py = y; pz = zz;
		}
		ByteArrayOutputStream ford = new ByteArrayOutputStream(), fidx = new ByteArrayOutputStream(), fcol = new ByteArrayOutputStream(), finfo = new ByteArrayOutputStream();
		int last = 0;
		for (int i = 0; i < nf; i++) {
			int a = z.r(0, np - 1), b = z.r(0, np - 1), c = z.r(0, np - 1);
			ford.write(1);
			FuzzModel.smart(fidx, a - last); FuzzModel.smart(fidx, b - a); FuzzModel.smart(fidx, c - b);
			last = c;
			FuzzModel.p2(fcol, z.r(0, 65535));
			finfo.write(z.r(0, 9) == 0 ? 1 : 0);
		}
		int priority = z.r(0, 11);
		ByteArrayOutputStream o = new ByteArrayOutputStream();
		try {
			order.writeTo(o); ford.writeTo(o);
			if (hasInfo) finfo.writeTo(o);
			fidx.writeTo(o); fcol.writeTo(o); xs.writeTo(o); ys.writeTo(o); zs.writeTo(o);
		} catch (IOException e) { throw new RuntimeException(e); }
		FuzzModel.p2(o, np); FuzzModel.p2(o, nf); o.write(0); o.write(hasInfo ? 1 : 0); o.write(priority); o.write(0); o.write(0); o.write(0);
		FuzzModel.p2(o, xs.size()); FuzzModel.p2(o, ys.size()); FuzzModel.p2(o, zs.size()); FuzzModel.p2(o, fidx.size());
		return o.toByteArray();
	}
	static String mdump(int slot) {
		return Integer.toHexString(FuzzModel.dump(models[slot], true).hashCode());
	}

	public static void main(String[] args) throws Exception {
		int n = Integer.parseInt(args[0]);
		out = new PrintStream(new BufferedOutputStream(new FileOutputStream(args[1]), 1 << 20));
		z = new Fz(args.length > 2 ? Integer.parseInt(args[2]) : 0x3456789);
		extreme = args.length > 3 && args[3].equals("extreme");
		FuzzModel.z = z;
		// isTileSideOccluded reports an unsupported wall type on System.out
		System.setOut(new PrintStream(OutputStream.nullOutputStream()));
		Pix2D.bind(W, buf, H);
		Pix3D.init2D();
		for (int i = 0; i < 65536; i++) Pix3D.colourTable[i] = z.next() & 0xFFFFFF;
		for (int t = 0; t < 4; t++) {
			Pix3D.activeTexels[t] = new int[65536];
			for (int i = 0; i < 65536; i++) Pix3D.activeTexels[t][i] = (z.next() & 0x7) == 0 ? 0 : (z.next() & 0xF8F8FF);
			Pix3D.textureTranslucent[t] = (t & 1) == 1;
		}
		Pix3D.lowMem = false;
		Model.init(8, null);
		int[] vh = new int[9];
		for (int i = 0; i < 9; i++) {
			int a = i * 32 + 128 + 15;
			vh[i] = (a * 3 + 600) * Pix3D.sinTable[a] >> 16;
		}
		// init(maxDistance, viewportBottom, minDistance, viewportRight, pitchDistance)
		World3D.init(800, H, 500, W, vh);
		for (cs = 0; cs < n; cs++) {
			dead = false;
			ArrayList<int[]> walls = new ArrayList<>(), decors = new ArrayList<>(), gdecors = new ArrayList<>(), locs = new ArrayList<>(), objs = new ArrayList<>();
			try {
				boolean wlm = z.r(0, 3) == 0, ld = z.b();
				// every other scene is level, so that lattice models on neighbouring tiles line up
				int ha = z.r(0, 40), hb = z.r(0, 40), hm = z.b() ? 1 : z.r(1, 120);
				emit("world " + wlm + " " + ld + " " + ha + " " + hb + " " + hm, () -> {
					World3D.lowMem = wlm;
					Pix3D.jagged = ld;
					heights = new int[4][N + 1][N + 1];
					for (int l = 0; l < 4; l++) for (int x = 0; x <= N; x++) for (int zz = 0; zz <= N; zz++) heights[l][x][zz] = -(l * 240) - (((x * ha) ^ (zz * hb)) % hm);
					for (int i = 0; i < 8; i++) { models[i] = null; srcs[i] = null; }
					// the occluder table is static; a new World3D resets it. The click state and the
					// draw queue (left non-empty by a draw that throws) are reset here, so that a case
					// does not depend on the ones before it.
					world = new World3D(N, heights, N, 4); // (maxTileZ, heightmaps, maxTileX, maxLevel)
					World3D.clickTileX = -1;
					World3D.clickTileZ = -1;
					World3D.takingInput = false;
					World3D.mouseX = 0;
					World3D.mouseY = 0;
					while (World3D.drawTileQueue.pop() != null) { }
					world.setMinLevel(0);
					return wdump();
				});
				for (int i = 0; i < 6; i++) {
					boolean lattice = i >= 3;
					byte[] dt = lattice ? genLattice() : FuzzModel.genModel(z.r(8, 50), 16, 24);
					boolean lit = lattice ? i == 5 && z.b() : z.r(0, 2) != 0;
					int id = i;
					// LocType.getModel: lit now, or left for World3D.buildModels to light with its neighbours
					emit("model " + i + " " + lit + " " + FuzzModel.hex(dt), () -> {
						Model.unpack(id, dt);
						Model m = Model.tryGet(id);
						m.calculateNormals(64, 768, -50, -10, -50, lit);
						if (lit) m.objRaise = m.minY; // LocType.java:506
						models[id] = m;
						return mdump(id);
					});
				}
				for (int i = 0; i < 6; i++) {
					int id = i, slot = z.r(0, 5);
					emit("src " + i + " " + slot, () -> { srcs[id] = new Src(); srcs[id].m = models[slot]; return "ok"; });
				}
				// ground: generated on both sides from a seed, to keep the script short
				int gseed = z.next();
				emit("grounds " + gseed, () -> {
					Fz g = new Fz(gseed);
					for (int l = 0; l < 4; l++) for (int x = 0; x < N; x++) for (int zz = 0; zz < N; zz++) {
						if (g.r(0, 99) >= (l == 0 ? 92 : 12)) continue;
						int kind = g.r(0, 99);
						int shape = kind < 60 ? 0 : kind < 75 ? 1 : g.r(2, 12);
						int rot = g.r(0, 3);
						int tex = -1;
						if (shape != 0 && g.r(0, 2) == 0) tex = g.r(0, 3);
						boolean hideU = g.r(0, 19) == 0, hideO = g.r(0, 19) == 0;
						// one hue and saturation per tile layer, a light per corner
						int hu = g.r(0x400, 0xEC00) & 0xFF80, ho = g.r(0x400, 0xEC00) & 0xFF80;
						int[] c = new int[8];
						for (int i = 0; i < 8; i++) {
							int light = g.r(10, 118);
							c[i] = (i < 4 ? hideU : hideO) ? 12345678 : (i < 4 ? hu : ho) + light;
						}
						if (tex != -1) for (int i = 4; i < 8; i++) c[i] = g.r(0, 127);
						int ru = g.next() & 0xFFFFFF, ro = g.next() & 0xFFFFFF;
						if (g.r(0, 3) == 0) ru = 0;
						if (g.r(0, 3) == 0) ro = 0;
						world.setTile(l, x, zz, shape, rot, tex, heights[l][x][zz], heights[l][x + 1][zz], heights[l][x + 1][zz + 1], heights[l][x][zz + 1], c[0], c[1], c[2], c[3], c[4], c[5], c[6], c[7], ru, ro);
					}
					return wdump();
				});
				int[] types = { 1, 2, 4, 8, 16, 32, 64, 128 };
				int nw = z.r(10, 40);
				int[] prev = null;
				for (int i = 0; i < nw; i++) {
					prev = run(prev, N - 1);
					int l = prev[0], x = prev[1], zz = prev[2];
					int ta = types[z.r(0, 7)], tb = z.b() ? 0 : types[z.r(0, 7)];
					// two different models: buildModels lights model2 first and then needs model1's normals
					int m1 = pickRef(false, true), m2 = tb == 0 ? -1 : m1 >= 100 ? pickRef(false, false) : (m1 + z.r(1, 5)) % 6;
					int tc = z.r(1, 0x7FFFFFFF), info = z.r(0, 255);
					walls.add(new int[] { l, x, zz });
					emit("wall " + l + " " + x + " " + zz + " " + ta + " " + tb + " " + m1 + " " + m2 + " " + tc + " " + info, () -> {
						// addWall(tileX, typecode1, level, angle2, angle1, y, model2, model1, typecode2, tileZ)
						world.addWall(x, tc, l, tb, ta, heights[l][x][zz], ref(m2), ref(m1), (byte) info, zz);
						return "ok";
					});
				}
				int[] dtypes = { 1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 768 };
				int nd = z.r(5, 25);
				for (int i = 0; i < nd; i++) {
					int l = z.r(0, 9) == 0 ? z.r(1, 3) : 0, x = z.r(0, N - 1), zz = z.r(0, N - 1);
					int ty = dtypes[z.r(0, 10)], ang = z.r(0, 3), xo = z.r(-40, 40), zo = z.r(-40, 40);
					int m = pickRef(false, true), tc = z.r(1, 0x7FFFFFFF), info = z.r(0, 255);
					decors.add(new int[] { l, x, zz });
					emit("decor " + l + " " + x + " " + zz + " " + ty + " " + ang + " " + xo + " " + zo + " " + m + " " + tc + " " + info, () -> {
						// addDecor(typecode2, model, xOffset, x, z, angle1 (the type mask), zOffset, angle2 (the rotation), level, y, typecode)
						world.addDecor((byte) info, ref(m), xo, x, zz, ty, zo, ang, l, heights[l][x][zz], tc);
						return "ok";
					});
				}
				// not on the last row or column: buildModels reads the next tile there and throws
				int ng = z.r(3, 15);
				prev = null;
				for (int i = 0; i < ng; i++) {
					prev = run(prev, N - 2);
					int l = prev[0], x = prev[1], zz = prev[2];
					int m = pickRef(false, true), tc = z.r(1, 0x7FFFFFFF), info = z.r(0, 255);
					gdecors.add(new int[] { l, x, zz });
					emit("gdecor " + l + " " + x + " " + zz + " " + m + " " + tc + " " + info, () -> {
						// addGroundDecor(z, level, x, typecode, y, model, typecode2)
						world.addGroundDecor(zz, l, x, tc, heights[l][x][zz], ref(m), (byte) info);
						return "ok";
					});
				}
				int ns = z.r(10, 40);
				prev = null;
				for (int i = 0; i < ns; i++) {
					prev = run(prev, N - 1);
					int l = prev[0], x = z.r(0, 19) == 0 ? -1 : prev[1], zz = z.r(0, 19) == 0 ? -1 : prev[2];
					int sx = z.r(0, 3) == 0 ? z.r(2, 3) : 1, sz = z.r(0, 3) == 0 ? z.r(2, 3) : 1, yaw = z.r(0, 3) * 512;
					int m = pickRef(true, true), tc = (z.r(0, 3) == 0 ? z.r(0, 3) : 2) << 29 | z.r(1, 0xFFFFFFF), info = z.r(0, 255);
					if (x >= 0 && zz >= 0) locs.add(new int[] { l, x, zz });
					emit("loc " + l + " " + x + " " + zz + " " + sx + " " + sz + " " + yaw + " " + m + " " + tc + " " + info, () -> {
						int hx = Math.max(0, Math.min(N, x)), hz = Math.max(0, Math.min(N, zz));
						// addLoc(typecode2, typecode, x, level, y, sizeX, yaw, model, sizeZ, z)
						return "" + world.addLoc((byte) info, tc, x, l, heights[l][hx][hz], sx, yaw, ref(m), sz, zz);
					});
				}
				int no = z.r(3, 15);
				for (int i = 0; i < no; i++) {
					int l = z.r(0, 9) == 0 ? z.r(1, 3) : 0, x = z.r(0, N - 1), zz = z.r(0, N - 1);
					if (z.r(0, 2) == 0 && !locs.isEmpty()) { int[] p = locs.get(z.r(0, locs.size() - 1)); l = p[0]; x = p[1]; zz = p[2]; }
					int top = pickRef(true, true), bot = pickRef(true, true), mid = pickRef(true, true), tc = z.r(1, 0x7FFFFFFF);
					int fl = l, fx = x, fz = zz;
					objs.add(new int[] { l, x, zz });
					emit("obj " + l + " " + x + " " + zz + " " + top + " " + bot + " " + mid + " " + tc, () -> {
						// addGroundObject(typecode, y, x, z, middle, top, level, bottom)
						world.addGroundObject(tc, heights[fl][fx][fz], fx, fz, ref(mid), ref(top), fl, ref(bot));
						return "ok";
					});
				}
				int nc = z.r(0, 12);
				for (int i = 0; i < nc; i++) {
					int l = z.r(0, 3), ty = 1 << z.r(0, 2), a = z.r(0, N - 1), b = z.r(0, N - 1), c2 = z.r(0, N - 1);
					int lo = Math.min(b, c2), hi = Math.max(b, c2);
					int y0 = -(l * 240) - z.r(100, 400), y1 = -(l * 240) + z.r(0, 60);
					// addOccluder(minX, type, maxY, maxZ, level, maxX, minY, minZ), in World.build's three shapes
					emit("occlude " + l + " " + ty + " " + a + " " + lo + " " + hi + " " + y0 + " " + y1, () -> {
						if (ty == 1) World3D.addOccluder(a * 128, 1, y1, hi * 128 + 128, l, a * 128, y0, lo * 128);
						else if (ty == 2) World3D.addOccluder(lo * 128, 2, y1, a * 128, l, hi * 128 + 128, y0, a * 128);
						else World3D.addOccluder(lo * 128, 4, y0, hi * 128 + 128, l, hi * 128 + 128, y0, lo * 128);
						return "ok";
					});
				}
				int nl = z.r(0, 10);
				for (int i = 0; i < nl; i++) {
					int l = z.r(0, 3), x = z.r(0, N - 1), zz = z.r(0, N - 1), dl = z.r(0, 3);
					emit("layer " + l + " " + x + " " + zz + " " + dl, () -> { world.setDrawLevel(l, x, zz, dl); return "ok"; });
				}
				emit("wdump", () -> wdump());
				// light source x y z, ambient, attenuation: buildModels(y, z, x, ambient, attenuation). The client
				// passes -50 -10 -50; z differs here so that a transposed x and z shows.
				emit("buildmodels -50 -10 -30 64 768", () -> {
					world.buildModels(-10, -30, -50, 64, 768);
					StringBuilder sb = new StringBuilder();
					for (int i = 0; i < 6; i++) sb.append(mdump(i)).append(',');
					return sb.toString();
				});
				int np = z.r(0, 3) == 0 ? z.r(1, 3) : 0;
				for (int i = 0; i < np; i++) {
					int x = z.r(0, N - 1), zz = z.r(0, N - 1);
					emit("bridge " + x + " " + zz, () -> { world.setBridge(zz, x); return "ok"; });
				}
				emit("wdump", () -> wdump());
				for (int i = 0; i < 8; i++) {
					ArrayList<int[]> from = i < 2 ? walls : i < 4 ? decors : i < 5 ? gdecors : locs;
					int[] p = place(from, 3);
					int l = p[0], x = p[1], zz = p[2];
					emit("query " + l + " " + x + " " + zz, () -> {
						int w = world.getWallTypecode(l, x, zz), d = world.getDecorTypecode(zz, l, x), s = world.getLocTypecode(l, x, zz), g = world.getGroundDecorTypecode(l, x, zz);
						Wall wn = world.getWall(x, zz, l);
						Decor dn = world.getDecor(x, l, zz);
						Sprite sn = world.getSprite(l, zz, x);
						GroundDecor gn = world.getGroundDecor(x, zz, l);
						return w + "," + d + "," + s + "," + g + "," + world.getInfo(l, x, zz, w) + "," + world.getInfo(l, x, zz, d) + "," + world.getInfo(l, x, zz, s) + "," + world.getInfo(l, x, zz, g) + "," + world.getInfo(l, x, zz, 0)
							+ "," + (wn == null ? -1 : wn.typecode1) + "," + (dn == null ? -1 : dn.typecode) + "," + (sn == null ? -1 : sn.typecode) + "," + (gn == null ? -1 : gn.typecode);
					});
				}
				int[] mini = new int[4 * 64];
				for (int i = 0; i < 8; i++) {
					int l = z.r(0, 1), x = z.r(0, N - 1), zz = z.r(0, N - 1);
					emit("mini " + l + " " + x + " " + zz, () -> {
						for (int k = 0; k < mini.length; k++) mini[k] = 0x123456;
						world.drawMinimapTile(mini, 8, 64, l, x, zz);
						return Integer.toString(Fz.hash(mini));
					});
				}
				for (int frame = 0; frame < 3; frame++) {
					emit("cleartemp", () -> { world.clearLocChanges(); return wdump(); });
					if (frame > 0) {
						for (int i = 0; i < 4; i++) {
							int kind = z.r(0, 5), amt = z.r(0, 16);
							ArrayList<int[]> from = kind == 0 ? walls : kind == 1 || kind == 5 ? decors : kind == 2 ? locs : kind == 3 ? gdecors : objs;
							int[] p = place(from, 1);
							int l = p[0], x = p[1], zz = p[2];
							emit("edit " + kind + " " + l + " " + x + " " + zz + " " + amt, () -> {
								if (kind == 0) world.removeWall(x, l, zz);
								else if (kind == 1) world.removeDecor(zz, x, l);
								else if (kind == 2) world.removeLoc(x, zz, l);
								else if (kind == 3) world.removeGroundDecor(zz, l, x);
								else if (kind == 4) world.removeGroundObj(l, x, zz);
								else world.setDecorOffset(amt, x, zz, l);
								return wdump();
							});
						}
						int si = z.r(0, 5), slot = z.r(0, 5);
						emit("srcset " + si + " " + slot, () -> { srcs[si].m = models[slot]; return "ok"; });
					}
					int ne = z.r(4, 14);
					ArrayList<int[]> temps = new ArrayList<>();
					for (int i = 0; i < ne; i++) {
						int ref = z.r(0, 7) == 0 ? z.r(0, 5) : 100 + z.r(0, 5), l = z.r(0, 9) == 0 ? 1 : 0, x = z.r(0, N * 128 - 1), zz = z.r(0, N * 128 - 1);
						int yaw = z.r(0, 2047), tc = z.r(0, 3) << 29 | z.r(1, 0xFFFFFFF), rad = z.r(0, 3) == 0 ? z.r(1, 3) * 64 + 60 : 60;
						boolean pad = z.b();
						temps.add(new int[] { x, heights[l][x >> 7][zz >> 7], zz, ref, yaw });
						if (z.r(0, 5) != 0) {
							// addTemporary(radius, forwardPadding, y, yaw, z, model, x, typecode, level)
							emit("temp " + l + " " + x + " " + zz + " " + yaw + " " + pad + " " + ref + " " + tc + " " + rad, () ->
								"" + world.addTemporary(rad, pad, heights[l][x >> 7][zz >> 7], yaw, zz, ref(ref), x, tc, l));
						} else {
							// a player standing in a loc it was attached to: explicit tile bounds.
							// addTemporary(level, model, z, maxTileX, maxTileZ, y, yaw, x, minTileX, unused, typecode, minTileZ)
							int x0 = (x >> 7) - z.r(0, 1), z0 = (zz >> 7) - z.r(0, 1), x1 = (x >> 7) + z.r(0, 1), z1 = (zz >> 7) + z.r(0, 1);
							emit("temp2 " + l + " " + x + " " + zz + " " + yaw + " " + ref + " " + tc + " " + x0 + " " + z0 + " " + x1 + " " + z1, () ->
								"" + world.addTemporary(l, ref(ref), zz, x1, z1, heights[l][x >> 7][zz >> 7], yaw, x, x0, 0, tc, z0));
						}
					}
					int cx = z.r(-200, N * 128 + 200), cz = z.r(-200, N * 128 + 200), cy0 = -z.r(150, 1400), yaw = z.r(0, 2047), pitch0 = z.r(128, 383), top = z.r(0, 3);
					// "extreme": a camera far above the scene, as a server-driven
					// cutscene camera can be (its height is an unsigned short),
					// mostly looking steeply down: from 32768 units up the
					// eye-relative heights times a 16.16 sine pass 2^31.
					int cy = !extreme ? cy0 : -z.r(1400, 65535);
					int pitch = !extreme ? pitch0 : z.r(0, 2) == 0 ? z.r(128, 383) : z.r(340, 383);
					boolean click = z.b(), mc = z.r(0, 3) != 0;
					int mx = z.r(0, W - 1), my = z.r(0, H - 1);
					// two times in three the mouse goes to the middle of the first face of one of this frame's
					// temporary locs, if one is in view
					if (z.r(0, 2) != 0) {
						int sp = Pix3D.sinTable[pitch], cp = Pix3D.cosTable[pitch], sy = Pix3D.sinTable[yaw], cyw = Pix3D.cosTable[yaw];
						for (int[] t : temps) {
							Model m = modelOf(t[3]);
							int a = m.faceVertexA[0], b = m.faceVertexB[0], c = m.faceVertexC[0];
							int vx = (m.vertexX[a] + m.vertexX[b] + m.vertexX[c]) / 3, vy = (m.vertexY[a] + m.vertexY[b] + m.vertexY[c]) / 3, vz = (m.vertexZ[a] + m.vertexZ[b] + m.vertexZ[c]) / 3;
							int rs = Pix3D.sinTable[t[4]], rc = Pix3D.cosTable[t[4]];
							int dx = t[0] + (vz * rs + vx * rc >> 16) - cx, dy = t[1] + vy - cy, dz = t[2] + (vz * rc - vx * rs >> 16) - cz;
							int d = dz * cyw - dx * sy >> 16, depth = dy * sp + d * cp >> 16;
							if (depth < 50) continue;
							int px = W / 2 + ((dz * sy + dx * cyw >> 16) << 9) / depth, py = H / 2 + ((dy * cp - d * sp >> 16) << 9) / depth;
							if (px >= 0 && px < W && py >= 0 && py < H) { mx = px; my = py; break; }
						}
					}
					int fmx = mx, fmy = my;
					emit("render " + cx + " " + cz + " " + yaw + " " + cy + " " + top + " " + pitch + " " + click + " " + mc + " " + mx + " " + my, () -> {
						for (int k = 0; k < W * H; k++) buf[k] = 0;
						Model.checkHover = mc;
						Model.mouseX = fmx;
						Model.mouseY = fmy;
						Model.pickedCount = 0;
						if (click) world.click(fmy, fmx);
						// draw(eyeX, topLevel, yaw, pitch, eyeZ, eyeY)
						world.draw(cx, top, yaw, pitch, cz, cy);
						int ph = 17;
						for (int k = 0; k < Model.pickedCount; k++) ph = ph * 31 + Model.pickedBitsets[k];
						StringBuilder sb = new StringBuilder();
						for (int k = 0; k < 6; k++) sb.append(srcs[k].minY).append(',');
						return "h=" + Fz.hash(buf) + " picked=" + Model.pickedCount + ":" + ph + " click=" + World3D.clickTileX + "," + World3D.clickTileZ + " taking=" + World3D.takingInput + " left=" + World3D.tilesRemaining + " occl=" + World3D.activeOccluderCount + " st=" + drawState() + " miny=" + sb;
					});
				}
			} catch (Throwable t) {
				if (!dead) out.println(cs + " harness => EXC:" + Fz.exc(t));
				dead = true;
			}
		}
		out.close();
	}
}
