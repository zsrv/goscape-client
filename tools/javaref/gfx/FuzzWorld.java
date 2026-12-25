import jagex2.dash3d.*;
import jagex2.graphics.*;
import java.io.*;

// Scene-graph harness: builds a small World (ground, walls, decor, scenery,
// ground decor, obj stacks, occluders, bridges), adds entities for a few
// frames, renders, and prints a script the Go interpreter replays.
public class FuzzWorld {
	static final int W = 512, H = 334;
	static final int S = 104; // tiles per side: 289 has the size of the scene as a constant
	static int N = 20; // tiles per side that get something; MapRun hashes full-size scenes with wdump
	// set by MapRun, whose sources come from the cache: a hash of the source's contents
	static java.util.function.ToIntFunction<ModelSource> sourceHash;
	static boolean extreme, throwing;
	static Fz z;
	static PrintStream out;
	static int[] buf = new int[W * H];
	static int cs;
	static boolean dead;
	static World world;
	static int[][][] heights;
	static Model[] models = new Model[8];
	static Src[] srcs = new Src[8];

	// A ModelSource that is not a Model, like the client's entities.
	static final class Src extends ModelSource {
		Model m;
		boolean fails; // "throws": getTempModel throws, as a loc with broken data does
		@Override
		public Model getTempModel() {
			if (fails) throw new ArrayIndexOutOfBoundsException();
			return m;
		}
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
		h = mix(h, 1); h = mix(h, s.level); h = mix(h, s.x); h = mix(h, s.z); h = mix(h, s.originalLevel); h = mix(h, s.field377);
		QuickGround q = s.quickGround;
		if (q == null) h = mix(h, 2); else { h = mix(h, q.colourSW); h = mix(h, q.colourSE); h = mix(h, q.colourNE); h = mix(h, q.colourNW); h = mix(h, q.texture); h = mix(h, q.flat ? 1 : 0); h = mix(h, q.minimapRgb); }
		Ground g = s.ground;
		if (g == null) h = mix(h, 3); else {
			for (int v : g.vertexX) h = mix(h, v);
			for (int v : g.vertexY) h = mix(h, v);
			for (int v : g.vertexZ) h = mix(h, v);
			for (int v : g.faceColourA) h = mix(h, v);
			for (int v : g.faceColourB) h = mix(h, v);
			for (int v : g.faceColourC) h = mix(h, v);
			for (int v : g.faceVertexA) h = mix(h, v);
			for (int v : g.faceVertexB) h = mix(h, v);
			for (int v : g.faceVertexC) h = mix(h, v);
			if (g.faceTexture == null) h = mix(h, 4); else for (int v : g.faceTexture) h = mix(h, v);
			h = mix(h, g.flat ? 1 : 0); h = mix(h, g.overlayShape); h = mix(h, g.overlayRotation); h = mix(h, g.minimapOverlay); h = mix(h, g.minimapUnderlay);
		}
		Wall w = s.wall;
		if (w == null) h = mix(h, 5); else { h = mix(h, w.field265); h = mix(h, w.field264); h = mix(h, w.field266); h = mix(h, w.field267); h = mix(h, w.field268); h = mix(h, hashSource(w.field269)); h = mix(h, hashSource(w.field270)); h = mix(h, w.field271); h = mix(h, w.field272); }
		Decor d = s.decor;
		if (d == null) h = mix(h, 6); else { h = mix(h, d.field157); h = mix(h, d.field156); h = mix(h, d.field158); h = mix(h, d.field159); h = mix(h, d.field160); h = mix(h, hashSource(d.model)); h = mix(h, d.field162); h = mix(h, d.field163); }
		GroundDecor gd = s.groundDecor;
		if (gd == null) h = mix(h, 7); else { h = mix(h, gd.field191); h = mix(h, gd.field190); h = mix(h, gd.field192); h = mix(h, hashSource(gd.model)); h = mix(h, gd.field194); h = mix(h, gd.field195); }
		GroundObject o = s.groundObject;
		if (o == null) h = mix(h, 8); else { h = mix(h, o.field197); h = mix(h, o.field196); h = mix(h, o.field198); h = mix(h, hashSource(o.field199)); h = mix(h, hashSource(o.field200)); h = mix(h, hashSource(o.field201)); h = mix(h, o.field202); h = mix(h, o.field203); }
		h = mix(h, s.field373); h = mix(h, s.field376);
		for (int i = 0; i < s.field373; i++) {
			Sprite p = s.sprites[i];
			h = mix(h, s.spriteSpan[i]); h = mix(h, p.field250); h = mix(h, p.field252); h = mix(h, p.field251); h = mix(h, p.field253); h = mix(h, hashSource(p.model)); h = mix(h, p.field255);
			h = mix(h, p.field256); h = mix(h, p.field257); h = mix(h, p.field258); h = mix(h, p.field259); h = mix(h, p.field262); h = mix(h, p.field263);
		}
		if (depth == 0) h = hashSquare(h, s.linkedSquare, 1);
		return h;
	}
	static String wdump() {
		int h = 17;
		for (int l = 0; l < 4; l++) for (int x = 0; x < N; x++) for (int zz = 0; zz < N; zz++) h = hashSquare(h, world.squares[l][x][zz], 0);
		h = mix(h, world.minLevel); h = mix(h, world.dynamicCount);
		for (int l = 0; l < 4; l++) {
			h = mix(h, World.numOccluders[l]);
			for (int i = 0; i < World.numOccluders[l]; i++) {
				Occlude o = World.occluders[l][i];
				h = mix(h, o.field221); h = mix(h, o.field222); h = mix(h, o.field223); h = mix(h, o.field224); h = mix(h, o.field225); h = mix(h, o.field226); h = mix(h, o.field227); h = mix(h, o.field228); h = mix(h, o.field229); h = mix(h, o.field230); h = mix(h, o.field231);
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
		throwing = args.length > 3 && args[3].equals("throws");
		FuzzModel.z = z;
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
		int[] vh = new int[9];
		for (int i = 0; i < 9; i++) {
			int a = i * 32 + 128 + 15;
			vh[i] = (a * 3 + 600) * Pix3D.sinTable[a] >> 16;
		}
		World.resetVisCalc(vh);
		for (cs = 0; cs < n; cs++) {
			dead = false;
			try {
				boolean wlm = z.r(0, 3) == 0, ld = z.b();
				int ha = z.r(0, 40), hb = z.r(0, 40), hm = z.r(1, 120);
				emit("world " + wlm + " " + ld + " " + ha + " " + hb + " " + hm, () -> {
					World.lowMem = wlm;
					Pix3D.lowDetail = ld;
					heights = new int[4][S + 1][S + 1];
					for (int l = 0; l < 4; l++) for (int x = 0; x <= S; x++) for (int zz = 0; zz <= S; zz++) heights[l][x][zz] = -(l * 240) - (((x * ha) ^ (zz * hb)) % hm);
					for (int i = 0; i < 8; i++) { models[i] = null; srcs[i] = null; }
					// World's occluder table is static; a new World resets it.
					world = new World(S, 4, heights, S, 1);
					world.fillBaseLevel(0);
					return wdump();
				});
				for (int i = 0; i < 6; i++) {
					byte[] dt = FuzzModel.genModel(z.r(8, 50), 16, 24);
					boolean lit = z.r(0, 2) != 0;
					int id = i;
					emit("model " + i + " " + lit + " " + FuzzModel.hex(dt), () -> {
						Model.unpack(dt, id);
						Model m = Model.load(id, (byte) 4);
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
						world.method55(l, x, zz, shape, rot, tex, heights[l][x][zz], heights[l][x + 1][zz], heights[l][x + 1][zz + 1], heights[l][x][zz + 1], c[0], c[1], c[2], c[3], c[4], c[5], c[6], c[7], ru, ro);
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
						world.setWall((byte) tc2, a1, heights[l][x][zz], tc, x, ref(m1), a2, ref(m2), l, zz);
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
						world.setDecor(zz, l, heights[l][x][zz], ref(m), (byte) tc2, ws, ang, tc, xo, 30967, x, zo);
						return "ok";
					});
				}
				int ng = z.r(3, 15);
				for (int i = 0; i < ng; i++) {
					int l = z.r(0, 9) == 0 ? z.r(1, 3) : 0, x = z.r(0, N - 2), zz = z.r(0, N - 2);
					int m = pickRef(false, true), tc = z.r(1, 0x7FFFFFFF), tc2 = z.r(0, 255);
					emit("gdecor " + l + " " + x + " " + zz + " " + m + " " + tc + " " + tc2, () -> {
						world.setGroundDecor((byte) tc2, tc, l, zz, heights[l][x][zz], ref(m), x);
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
						return "" + world.addScenery(zz, x, heights[l][hx][hz], (byte) tc2, tc, yaw, sx, l, ref(m), sz);
					});
				}
				int no = z.r(3, 15);
				for (int i = 0; i < no; i++) {
					int l = z.r(0, 9) == 0 ? z.r(1, 3) : 0, x = z.r(0, N - 1), zz = z.r(0, N - 1);
					int top = pickRef(true, true), bot = pickRef(true, true), mid = pickRef(true, true), tc = z.r(1, 0x7FFFFFFF);
					emit("obj " + l + " " + x + " " + zz + " " + top + " " + bot + " " + mid + " " + tc, () -> {
						world.method57(zz, tc, ref(bot), x, ref(mid), l, heights[l][x][zz], ref(top));
						return "ok";
					});
				}
				int nc = z.r(0, 12);
				for (int i = 0; i < nc; i++) {
					int l = z.r(0, 3), ty = 1 << z.r(0, 2), a = z.r(0, N - 1), b = z.r(0, N - 1), c2 = z.r(0, N - 1);
					int lo = Math.min(b, c2), hi = Math.max(b, c2);
					int y0 = -(l * 240) - z.r(100, 400), y1 = -(l * 240) + z.r(0, 60);
					emit("occlude " + l + " " + ty + " " + a + " " + lo + " " + hi + " " + y0 + " " + y1, () -> {
						if (ty == 1) World.setOcclude(lo * 128, l, y0, a * 128, a * 128, y1, hi * 128 + 128, 1);
						else if (ty == 2) World.setOcclude(a * 128, l, y0, hi * 128 + 128, lo * 128, y1, a * 128, 2);
						else World.setOcclude(lo * 128, l, y0, hi * 128 + 128, lo * 128, y0, hi * 128 + 128, 4);
						return "ok";
					});
				}
				int nl = z.r(0, 10);
				for (int i = 0; i < nl; i++) {
					int l = z.r(0, 3), x = z.r(0, N - 1), zz = z.r(0, N - 1), dl = z.r(0, 3);
					emit("layer " + l + " " + x + " " + zz + " " + dl, () -> { world.setLayer(l, x, zz, dl); return "ok"; });
				}
				emit("wdump", () -> wdump());
				emit("sharelight -50 64 -10 -50 768", () -> {
					world.method81();
					StringBuilder sb = new StringBuilder();
					for (int i = 0; i < 6; i++) sb.append(mdump(i)).append(',');
					return sb.toString();
				});
				int np = z.r(0, 3) == 0 ? z.r(1, 3) : 0;
				for (int i = 0; i < np; i++) {
					int x = z.r(0, N - 1), zz = z.r(0, N - 1);
					emit("pushdown " + x + " " + zz, () -> { world.pushDown(zz, x); return "ok"; });
				}
				emit("wdump", () -> wdump());
				for (int i = 0; i < 6; i++) {
					int l = z.r(0, 3), x = z.r(0, N - 1), zz = z.r(0, N - 1);
					emit("query " + l + " " + x + " " + zz, () -> {
						int tc = world.sceneType(l, x, zz);
						Wall w = world.getWall(l, x, zz);
						Decor d = world.method73(zz, l, x);
						Sprite s = world.method74(x, zz, l);
						GroundDecor g = world.method75(l, zz, x);
						return world.wallType(l, x, zz) + "," + world.decorType(zz, l, x) + "," + tc + "," + world.gdType(l, x, zz) + "," + world.typeCode2(l, x, zz, tc) + "," + (w == null ? -1 : w.field271) + "," + (d == null ? -1 : d.field162) + "," + (s == null ? -1 : s.field262) + "," + (g == null ? -1 : g.field194);
					});
				}
				int[] mini = new int[4 * 512];
				for (int i = 0; i < 8; i++) {
					int l = z.r(0, 1), x = z.r(0, N - 1), zz = z.r(0, N - 1);
					emit("mini " + l + " " + x + " " + zz, () -> {
						for (int k = 0; k < mini.length; k++) mini[k] = 0x123456;
						world.render2DGround(mini, 8, l, x, zz);
						return Integer.toString(Fz.hash(mini));
					});
				}
				if (throwing) {
					for (int i = 6; i < 8; i++) {
						final int id = i;
						emit("srcthrow " + i, () -> { srcs[id] = new Src(); srcs[id].fails = true; return "ok"; });
					}
				}
				for (int frame = 0; frame < 3; frame++) {
					emit("removesprites", () -> { world.removeSprites(); return Integer.toString(world.dynamicCount); });
					if (frame > 0) {
						for (int i = 0; i < 3; i++) {
							int kind = z.r(0, 5), l = z.r(0, 1), x = z.r(0, N - 1), zz = z.r(0, N - 1), amt = z.r(0, 16);
							emit("edit " + kind + " " + l + " " + x + " " + zz + " " + amt, () -> {
								if (kind == 0) world.delWall(zz, x, l);
								else if (kind == 1) world.delDecor(l, zz, x);
								else if (kind == 2) world.delLoc(l, zz, x);
								else if (kind == 3) world.delGroundDecor(x, zz, l);
								else if (kind == 4) world.delObj(l, x, zz);
								else world.moveDecor(zz, amt, x, l);
								return wdump();
							});
						}
						int si = z.r(0, 5), slot = z.r(0, 5);
						emit("srcset " + si + " " + slot, () -> { srcs[si].m = models[slot]; return "ok"; });
					}
					int ne = z.r(4, 14);
					for (int i = 0; i < ne; i++) {
						int si = 100 + z.r(0, throwing ? 7 : 5), l = z.r(0, 9) == 0 ? 1 : 0, x = z.r(0, N * 128 - 1), zz = z.r(0, N * 128 - 1);
						int yaw = z.r(0, 2047), tc = z.r(0, 3) << 29 | z.r(1, 0xFFFFFFF);
						boolean pad = z.b();
						emit("dyn " + l + " " + x + " " + zz + " " + yaw + " " + pad + " " + si + " " + tc, () ->
							"" + world.addDynamic(60, tc, heights[l][x >> 7][zz >> 7], x, ref(si), yaw, pad, zz, l));
					}
					int cx = z.r(-200, N * 128 + 200), cz = z.r(-200, N * 128 + 200), cy0 = -z.r(150, 1400), yaw = z.r(0, 2047), pitch0 = z.r(128, 383), ml = z.r(0, 3);
					// "extreme": a camera far above the scene, as a server-driven
					// cutscene camera can be (its height is an unsigned short,
					// Client.java:8517), mostly looking steeply down: from 32768
					// units up the eye-relative heights times a 16.16 sine pass 2^31.
					int cy = !extreme ? cy0 : -z.r(1400, 65535);
					int pitch = !extreme ? pitch0 : z.r(0, 2) == 0 ? z.r(128, 383) : z.r(340, 383);
					boolean click = z.b(), mc = z.r(0, 3) != 0;
					int mx = z.r(0, W - 1), my = z.r(0, H - 1);
					emit("render " + cx + " " + cz + " " + yaw + " " + cy + " " + ml + " " + pitch + " " + click + " " + mc + " " + mx + " " + my, () -> {
						for (int k = 0; k < W * H; k++) buf[k] = 0;
						Model.mouseCheck = mc;
						Model.mouseX = mx;
						Model.mouseY = my;
						Model.pickedCount = 0;
						if (click) world.method88(my, 0, mx);
						world.renderAll(cx, pitch, cz, ml, cy, yaw);
						int ph = 17;
						for (int k = 0; k < Model.pickedCount; k++) ph = ph * 31 + Model.pickedEntityTypecode[k];
						StringBuilder sb = new StringBuilder();
						for (int k = 0; k < 6; k++) sb.append(srcs[k].minY).append(',');
						return "h=" + Fz.hash(buf) + " picked=" + Model.pickedCount + ":" + ph + " ground=" + World.groundX + "," + World.groundZ + " click=" + World.field312 + " left=" + World.field291 + " occl=" + World.field320 + " miny=" + sb;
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
