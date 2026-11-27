import jagex2.dash3d.*;
import jagex2.graphics.*;
import java.io.*;

// Scene-graph harness: builds a small World3D (ground, walls, decor, scenery,
// ground decor, obj stacks, occluders, bridges), adds entities for a few
// frames, renders, and prints a script the Go interpreter replays.
public class FuzzWorld {
	static final int W = 512, H = 334;
	static int N = 20; // tiles per side; MapRun hashes full-size scenes with wdump
	// set by MapRun, whose sources come from the cache: a hash of the source's contents
	static java.util.function.ToIntFunction<ModelSource> sourceHash;
	static Fz z;
	static PrintStream out;
	static int[] buf = new int[W * H];
	static int cs;
	static boolean dead;
	static World3D world;
	static boolean extreme;
	static int[][][] heights;
	static Model[] models = new Model[8];
	static Src[] srcs = new Src[8];

	// A ModelSource that is not a Model, like the client's entities.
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
	static int pickRef(boolean allowNull, boolean allowSrc) {
		int k = z.r(0, 9);
		if (allowNull && k == 0) return -1;
		if (allowSrc && k >= 8) return 100 + z.r(0, 5);
		return z.r(0, 5);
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
		if (q == null) h = mix(h, 2); else { h = mix(h, q.field258); h = mix(h, q.field259); h = mix(h, q.neColour); h = mix(h, q.field261); h = mix(h, q.textureId); h = mix(h, q.field263 ? 1 : 0); h = mix(h, q.rgb); }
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
		if (depth == 0) h = hashSquare(h, s.linkBelow, 1);
		return h;
	}
	static String wdump() {
		int h = 17;
		for (int l = 0; l < 4; l++) for (int x = 0; x < N; x++) for (int zz = 0; zz < N; zz++) h = hashSquare(h, world.levelTiles[l][x][zz], 0);
		h = mix(h, world.minLevel); h = mix(h, world.changedLocCount);
		for (int l = 0; l < 4; l++) {
			h = mix(h, World3D.levelOccluderCount[l]);
			for (int i = 0; i < World3D.levelOccluderCount[l]; i++) {
				Occlude o = World3D.levelOccluders[l][i];
				h = mix(h, o.minGridX); h = mix(h, o.maxGridX); h = mix(h, o.minGridZ); h = mix(h, o.maxGridZ); h = mix(h, o.type); h = mix(h, o.minX); h = mix(h, o.maxX); h = mix(h, o.minZ); h = mix(h, o.maxZ); h = mix(h, o.minY); h = mix(h, o.maxY);
			}
		}
		return Integer.toHexString(h);
	}
	static String mdump(int slot) {
		String s = FuzzModel.dump(models[slot], true);
		return Integer.toHexString(s.hashCode());
	}

	public static void main(String[] args) throws Exception {
		int n = Integer.parseInt(args[0]);
		out = new PrintStream(new BufferedOutputStream(new FileOutputStream(args[1]), 1 << 20));
		z = new Fz(args.length > 2 ? Integer.parseInt(args[2]) : 0x3456789);
		extreme = args.length > 3 && args[3].equals("extreme");
		FuzzModel.z = z;
		Pix2D.bind(buf, W, H);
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
		World3D.init(800, W, vh, H, 500);
		for (cs = 0; cs < n; cs++) {
			dead = false;
			try {
				boolean wlm = z.r(0, 3) == 0, ld = z.b();
				int ha = z.r(0, 40), hb = z.r(0, 40), hm = z.r(1, 120);
				emit("world " + wlm + " " + ld + " " + ha + " " + hb + " " + hm, () -> {
					World3D.lowMem = wlm;
					Pix3D.jagged = ld;
					heights = new int[4][N + 1][N + 1];
					for (int l = 0; l < 4; l++) for (int x = 0; x <= N; x++) for (int zz = 0; zz <= N; zz++) heights[l][x][zz] = -(l * 240) - (((x * ha) ^ (zz * hb)) % hm);
					for (int i = 0; i < 8; i++) { models[i] = null; srcs[i] = null; }
					// World3D's occluder table is static; a new World3D resets it.
					world = new World3D(heights, N, N, 4);
					world.setMinLevel(0);
					return wdump();
				});
				for (int i = 0; i < 6; i++) {
					byte[] dt = FuzzModel.genModel(z.r(8, 50), 16, 24);
					boolean lit = z.r(0, 2) != 0;
					int id = i;
					emit("model " + i + " " + lit + " " + FuzzModel.hex(dt), () -> {
						Model.unpack(id, dt);
						Model m = Model.tryGet(id);
						m.calculateNormals(64, 768, -50, -10, -50, lit);
						if (lit) m.objRaise = m.minY;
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
						// like getUCol / getOCol: one hue and saturation per tile layer, a light per corner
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
				int[] angles = { 1, 2, 4, 8, 16, 32, 64, 128 };
				int nw = z.r(10, 40);
				for (int i = 0; i < nw; i++) {
					int l = z.r(0, 9) == 0 ? z.r(1, 3) : 0, x = z.r(0, N - 1), zz = z.r(0, N - 1);
					int a1 = angles[z.r(0, 7)], a2 = z.b() ? 0 : angles[z.r(0, 7)];
					int m1 = pickRef(false, true), m2 = a2 == 0 ? -1 : pickRef(false, true);
					int tc = z.r(1, 0x7FFFFFFF), tc2 = z.r(0, 255);
					emit("wall " + l + " " + x + " " + zz + " " + a1 + " " + a2 + " " + m1 + " " + m2 + " " + tc + " " + tc2, () -> {
						world.addWall(heights[l][x][zz], (byte) tc2, zz, ref(m1), x, a2, tc, l, a1, ref(m2));
						return "ok";
					});
				}
				int[] shapes = { 1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 768 };
				int nd = z.r(5, 25);
				for (int i = 0; i < nd; i++) {
					int l = z.r(0, 9) == 0 ? z.r(1, 3) : 0, x = z.r(0, N - 1), zz = z.r(0, N - 1);
					int ws = shapes[z.r(0, 10)], ang = z.r(0, 3), xo = z.r(-40, 40), zo = z.r(-40, 40);
					int m = pickRef(false, true), tc = z.r(1, 0x7FFFFFFF), tc2 = z.r(0, 255);
					emit("decor " + l + " " + x + " " + zz + " " + ws + " " + ang + " " + xo + " " + zo + " " + m + " " + tc + " " + tc2, () -> {
						world.addDecor(zz, zo, ws, l, x, (byte) tc2, tc, ang, xo, ref(m), heights[l][x][zz]);
						return "ok";
					});
				}
				int ng = z.r(3, 15);
				for (int i = 0; i < ng; i++) {
					int l = z.r(0, 9) == 0 ? z.r(1, 3) : 0, x = z.r(0, N - 2), zz = z.r(0, N - 2);
					int m = pickRef(false, true), tc = z.r(1, 0x7FFFFFFF), tc2 = z.r(0, 255);
					emit("gdecor " + l + " " + x + " " + zz + " " + m + " " + tc + " " + tc2, () -> {
						world.addGroundDecor(zz, x, l, tc, (byte) tc2, ref(m), heights[l][x][zz]);
						return "ok";
					});
				}
				int ns = z.r(10, 40);
				for (int i = 0; i < ns; i++) {
					int l = z.r(0, 9) == 0 ? z.r(1, 3) : 0, x = z.r(-1, N - 1), zz = z.r(-1, N - 1);
					int sx = z.r(0, 3) == 0 ? z.r(2, 3) : 1, sz = z.r(0, 3) == 0 ? z.r(2, 3) : 1, yaw = z.r(0, 3) * 512;
					int m = pickRef(false, true), tc = (z.r(0, 3) == 0 ? z.r(0, 3) : 2) << 29 | z.r(1, 0xFFFFFFF), tc2 = z.r(0, 255);
					emit("scenery " + l + " " + x + " " + zz + " " + sx + " " + sz + " " + yaw + " " + m + " " + tc + " " + tc2, () -> {
						int hx = Math.max(0, Math.min(N, x)), hz = Math.max(0, Math.min(N, zz));
						return "" + world.addLoc(tc, x, ref(m), heights[l][hx][hz], sx, zz, yaw, (byte) tc2, sz, l);
					});
				}
				int no = z.r(3, 15);
				for (int i = 0; i < no; i++) {
					int l = z.r(0, 9) == 0 ? z.r(1, 3) : 0, x = z.r(0, N - 1), zz = z.r(0, N - 1);
					int top = pickRef(true, true), bot = pickRef(true, true), mid = pickRef(true, true), tc = z.r(1, 0x7FFFFFFF);
					emit("obj " + l + " " + x + " " + zz + " " + top + " " + bot + " " + mid + " " + tc, () -> {
						world.addGroundObject(tc, x, heights[l][x][zz], l, zz, ref(bot), ref(mid), ref(top));
						return "ok";
					});
				}
				int nc = z.r(0, 12);
				for (int i = 0; i < nc; i++) {
					int l = z.r(0, 3), ty = 1 << z.r(0, 2), a = z.r(0, N - 1), b = z.r(0, N - 1), c2 = z.r(0, N - 1);
					int lo = Math.min(b, c2), hi = Math.max(b, c2);
					int y0 = -(l * 240) - z.r(100, 400), y1 = -(l * 240) + z.r(0, 60);
					emit("occlude " + l + " " + ty + " " + a + " " + lo + " " + hi + " " + y0 + " " + y1, () -> {
						if (ty == 1) World3D.addOccluder(a * 128, a * 128, y0, 1, lo * 128, l, y1, hi * 128 + 128);
						else if (ty == 2) World3D.addOccluder(lo * 128, hi * 128 + 128, y0, 2, a * 128, l, y1, a * 128);
						else World3D.addOccluder(lo * 128, hi * 128 + 128, y0, 4, lo * 128, l, y0, hi * 128 + 128);
						return "ok";
					});
				}
				int nl = z.r(0, 10);
				for (int i = 0; i < nl; i++) {
					int l = z.r(0, 3), x = z.r(0, N - 1), zz = z.r(0, N - 1), dl = z.r(0, 3);
					emit("layer " + l + " " + x + " " + zz + " " + dl, () -> { world.setDrawLevel(l, x, zz, dl); return "ok"; });
				}
				emit("wdump", () -> wdump());
				emit("sharelight -50 64 -10 -50 768", () -> {
					world.buildModels(768, -10, 64, -50, -50);
					StringBuilder sb = new StringBuilder();
					for (int i = 0; i < 6; i++) sb.append(mdump(i)).append(',');
					return sb.toString();
				});
				int np = z.r(0, 3) == 0 ? z.r(1, 3) : 0;
				for (int i = 0; i < np; i++) {
					int x = z.r(0, N - 1), zz = z.r(0, N - 1);
					emit("pushdown " + x + " " + zz, () -> { world.setLinkBelow(x, zz); return "ok"; });
				}
				emit("wdump", () -> wdump());
				for (int i = 0; i < 6; i++) {
					int l = z.r(0, 3), x = z.r(0, N - 1), zz = z.r(0, N - 1);
					emit("query " + l + " " + x + " " + zz, () -> {
						int tc = world.getLocTypecode(l, x, zz);
						Wall w = world.getWall(zz, l, x);
						Decor d = world.getDecor(zz, l, x);
						Sprite s = world.getSprite(zz, x, l);
						GroundDecor g = world.getGroundDecor(zz, l, x);
						return world.getWallTypecode(l, x, zz) + "," + world.getDecorTypecode(l, x, zz) + "," + tc + "," + world.getGroundDecorTypecode(l, x, zz) + "," + world.getInfo(l, x, zz, tc) + "," + (w == null ? -1 : w.typecode1) + "," + (d == null ? -1 : d.typecode) + "," + (s == null ? -1 : s.typecode) + "," + (g == null ? -1 : g.typecode);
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
					emit("removesprites", () -> { world.clearLocChanges(); return Integer.toString(world.changedLocCount); });
					if (frame > 0) {
						for (int i = 0; i < 3; i++) {
							int kind = z.r(0, 5), l = z.r(0, 1), x = z.r(0, N - 1), zz = z.r(0, N - 1), amt = z.r(0, 16);
							emit("edit " + kind + " " + l + " " + x + " " + zz + " " + amt, () -> {
								if (kind == 0) world.removeWall(zz, l, x);
								else if (kind == 1) world.removeDecor(x, l, zz);
								else if (kind == 2) world.removeLoc(zz, l, x);
								else if (kind == 3) world.removeGroundDecor(x, l, zz);
								else if (kind == 4) world.removeGroundObj(l, x, zz);
								else world.setDecorOffset(zz, l, amt, -23232, x);
								return wdump();
							});
						}
						int si = z.r(0, 5), slot = z.r(0, 5);
						emit("srcset " + si + " " + slot, () -> { srcs[si].m = models[slot]; return "ok"; });
					}
					int ne = z.r(4, 14);
					for (int i = 0; i < ne; i++) {
						int si = 100 + z.r(0, 5), l = z.r(0, 9) == 0 ? 1 : 0, x = z.r(0, N * 128 - 1), zz = z.r(0, N * 128 - 1);
						int yaw = z.r(0, 2047), tc = z.r(0, 3) << 29 | z.r(1, 0xFFFFFFF);
						boolean pad = z.b();
						emit("dyn " + l + " " + x + " " + zz + " " + yaw + " " + pad + " " + si + " " + tc, () ->
							"" + world.addTemporary(60, zz, yaw, x, tc, l, pad, heights[l][x >> 7][zz >> 7], ref(si)));
					}
					int cx = z.r(-200, N * 128 + 200), cz = z.r(-200, N * 128 + 200), cy0 = -z.r(150, 1400), yaw = z.r(0, 2047), pitch0 = z.r(128, 383), ml = z.r(0, 3);
					// "extreme": a camera far above the scene, as a server-driven
					// cutscene camera can be (its height is an unsigned short,
					// Client.java:8051), mostly looking steeply down so that
					// tiles are still in view: the eye-relative heights times a
					// 16.16 sine pass 2^31.
					int cy = !extreme ? cy0 : -z.r(1400, 65535);
					int pitch = !extreme ? pitch0 : z.r(0, 2) == 0 ? z.r(128, 383) : z.r(340, 383);
					boolean click = z.b(), mc = z.r(0, 3) != 0;
					int mx = z.r(0, W - 1), my = z.r(0, H - 1);
					emit("render " + cx + " " + cz + " " + yaw + " " + cy + " " + ml + " " + pitch + " " + click + " " + mc + " " + mx + " " + my, () -> {
						for (int k = 0; k < W * H; k++) buf[k] = 0;
						Model.checkHover = mc;
						Model.mouseX = mx;
						Model.mouseY = my;
						Model.pickedCount = 0;
						if (click) world.click(mx, my);
						world.draw(pitch, cx, cy, yaw, cz, ml);
						int ph = 17;
						for (int k = 0; k < Model.pickedCount; k++) ph = ph * 31 + Model.pickedBitsets[k];
						StringBuilder sb = new StringBuilder();
						for (int k = 0; k < 6; k++) sb.append(srcs[k].minY).append(',');
						return "h=" + Fz.hash(buf) + " picked=" + Model.pickedCount + ":" + ph + " ground=" + World3D.clickTileX + "," + World3D.clickTileZ + " click=" + World3D.takingInput + " left=" + World3D.tilesRemaining + " occl=" + World3D.activeOccluderCount + " miny=" + sb;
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
