import jagex2.client.Client;
import jagex2.config.FloType;
import jagex2.config.LocType;
import jagex2.config.SeqType;
import jagex2.dash3d.*;
import jagex2.graphics.*;
import jagex2.io.FileStream;
import jagex2.io.Jagfile;
import jagex2.io.OnDemandProvider;
import jagex2.io.Packet;
import java.io.*;
import java.util.*;
import java.util.zip.GZIPInputStream;

// MapRun <cache dir> <out> [mx_mz ...]
//
// Builds every map square of a rev-245.2 cache the way Client.buildScene does
// (Client.java:3303-3373 @176a85f) — the 104x104 scene whose middle is that
// square, with the up to eight squares around it — in the unmodified
// World (the map loader) / World3D / LocType / FloType / Model / CollisionMap,
// and prints hashes of everything the build leaves behind:
//
//   flo <id> => <rgb> <texture> <overlay> <occlude> <hue> <saturation> <lightness> <luminance> <chroma> <hsl> [<name>]
//   map <mx> <mz> <lowmem> <level> <hue> <light> => ok | EXC:<class>
//   shade|occlude|heights|flags|collision|scene => <hash>
//   frame <x> <z> <y> <yaw> <pitch> <topLevel> <mouseX> <mouseY> <loopCycle>
//       => h=<frame hash> picked=<n>:<hash> ground=<x>,<z> left=<fillLeft> occl=<active> pool=<free texel buffers>
//   dyn <seed> => <exceptions> <scene hash> <collision hash>
//
// lowmem / level are World3D.lowMem (with World's, which the client clears for
// three squares) and World.levelBuilt; hue / light are what
// World.randomHueOffset / randomLightnessOffset are set to before the build
// (the client draws them at start-up and build lets them drift). A build that
// throws is hashed as it was left, which is what the client goes on with (its
// catch is empty). The first two frames of a scene are drawn as the client
// draws them (Pix3D.jagged, which only the icon renderer clears), the third
// with jagged off. "dyn" is forty calls of the static World.addLoc on the
// built scene (what a loc packet does).
public class MapRun {
	static int h(int h, int v) { return h * 31 + v; }
	static byte[] gunzip(byte[] raw) throws IOException {
		if (raw == null || raw.length < 2) return null;
		GZIPInputStream in = new GZIPInputStream(new ByteArrayInputStream(raw, 0, raw.length - 2));
		ByteArrayOutputStream out = new ByteArrayOutputStream();
		byte[] buf = new byte[65536];
		int n;
		while ((n = in.read(buf)) != -1) out.write(buf, 0, n);
		return out.toByteArray();
	}
	// An animated loc starts on a random frame (ClientLocAnim.java:53-56 @176a85f): every
	// one in the scene is put back on frame 0 at cycle 0.
	static void settle(ModelSource s) {
		if (s instanceof ClientLocAnim) { ((ClientLocAnim) s).seqFrame = 0; ((ClientLocAnim) s).seqCycle = 0; }
	}
	static void settle(World3D scene) {
		for (int l = 0; l < 4; l++) for (int x = 0; x < 104; x++) for (int z = 0; z < 104; z++) {
			for (Square s = scene.levelTiles[l][x][z]; s != null; s = s.linkBelow) {
				if (s.wall != null) { settle(s.wall.model1); settle(s.wall.model2); }
				if (s.decor != null) settle(s.decor.model);
				if (s.groundDecor != null) settle(s.groundDecor.model);
				for (int i = 0; i < s.primaryCount; i++) settle(s.sprite[i].model);
			}
		}
	}

	public static void main(String[] a) throws Exception {
		String dir = a[0];
		PrintStream out = new PrintStream(new BufferedOutputStream(new FileOutputStream(a[1]), 1 << 20));
		Set<String> only = new HashSet<>();
		for (int i = 2; i < a.length; i++) only.add(a[i]);
		System.setOut(new PrintStream(OutputStream.nullOutputStream()));

		RandomAccessFile dat = new RandomAccessFile(dir + "/main_file_cache.dat", "r");
		FileStream[] fs = new FileStream[5];
		RandomAccessFile[] idx = new RandomAccessFile[5];
		for (int i = 0; i < 5; i++) {
			idx[i] = new RandomAccessFile(dir + "/main_file_cache.idx" + i, "r");
			fs[i] = new FileStream(dat, i + 1, 2000000, idx[i]);
		}
		Jagfile config = new Jagfile(fs[0].read(2));
		Pix3D.lowMem = false;
		Pix3D.unpackTextures(new Jagfile(fs[0].read(6)));
		// initColourTable jitters the gamma with Math.random; the palettes are taken as stored
		for (int i = 0; i < 50; i++) if (Pix3D.textures[i] != null) Pix3D.texturePalette[i] = Pix3D.textures[i].bpal.clone();
		int numModels = (int) (idx[1].length() / 6);
		Model.init(numModels, new OnDemandProvider());
		for (int id = 0; id < numModels; id++) {
			byte[] raw = gunzip(fs[1].read(id));
			if (raw != null) try { Model.unpack(id, raw); } catch (Exception e) { }
		}
		AnimFrame.init(65535);
		for (int id = 0; id < (int) (idx[2].length() / 6); id++) {
			byte[] raw = gunzip(fs[2].read(id));
			if (raw != null) try { AnimFrame.unpack(raw); } catch (Exception e) { }
		}
		SeqType.unpack(config);
		LocType.unpack(config);
		FloType.unpack(config);
		// The minimap colours come from the colour table: an index-revealing fill
		// instead of initColourTable's jittered palette. FloType jitters each
		// floor's hsl with Math.random (FloType.java:167-188); it is recomputed
		// without the jitter.
		for (int i = 0; i < 65536; i++) Pix3D.colourTable[i] = i * 0x9E3779B1 >>> 8;
		for (int i = 0; i < FloType.count; i++) {
			FloType f = FloType.types[i];
			f.hsl = f.hsl24to16(f.hue, f.saturation, f.lightness);
			out.println("flo " + i + " => " + f.rgb + " " + f.texture + " " + f.overlay + " " + f.occlude + " " + f.hue + " " + f.saturation + " " + f.lightness + " " + f.luminance + " " + f.chroma + " " + f.hsl + " [" + f.debugname + "]");
		}

		// the viewport, as the client sets it up
		int[] frame = new int[512 * 334];
		Pix2D.bind(frame, 512, 334);
		Pix3D.init2D();
		int[] dist = new int[9];
		for (int i = 0; i < 9; i++) {
			int angle = i * 32 + 128 + 15;
			dist[i] = (angle * 3 + 600) * Pix3D.sinTable[angle] >> 16;
		}
		World3D.init(800, 512, dist, 334, 500);

		// the map index (versionlist archive): square -> land file, loc file
		Packet mi = new Packet(new Jagfile(fs[0].read(5)).read("map_index", null));
		TreeMap<Integer, int[]> squares = new TreeMap<>();
		for (int i = 0; i < mi.data.length / 7; i++) {
			int sq = mi.g2(), land = mi.g2(), loc = mi.g2();
			mi.g1();
			squares.put(sq, new int[] { land, loc });
		}
		IdentityHashMap<ModelSource, Integer> seen = new IdentityHashMap<>();
		FuzzWorld.N = 104;
		FuzzWorld.sourceHash = s -> {
			if (s instanceof Model) return seen.computeIfAbsent(s, k -> FuzzModel.dump((Model) k, true).hashCode());
			if (s instanceof ClientLocAnim) {
				ClientLocAnim e = (ClientLocAnim) s;
				int v = h(h(h(h(h(h(h(17, e.index), e.shape), e.angle), e.heightSW), e.heightSE), e.heightNE), e.heightNW);
				return h(h(v, e.seq == null ? -1 : e.seq.frameCount), e.seq == null ? -1 : e.seq.loops);
			}
			return -9;
		};

		byte[][][] flags = new byte[4][104][104];
		int[][][] heights = new int[4][105][105];
		CollisionMap[] collision = new CollisionMap[4];
		for (int i = 0; i < 4; i++) collision[i] = new CollisionMap(104, 104);
		World3D scene = new World3D(heights, 104, 104, 4);
		int n = 0;
		for (int sq : squares.keySet()) {
			int mx = sq >> 8, mz = sq & 0xFF;
			n++;
			if (!only.isEmpty() && !only.contains(mx + "_" + mz)) continue;
			// every square in high memory; every third one again in low memory on one of the four levels
			for (int pass = 0; pass < (n % 3 == 0 ? 2 : 1); pass++) {
				boolean lowmem = pass == 1;
				int level = lowmem ? n / 3 % 4 : 0;
				// build moves both offsets by a random -2..2 and clamps them to +-8 / +-16:
				// starting far outside, they end on one of the four corners
				int hue = (n & 1) == 0 ? -100 : 100, light = (n & 2) == 0 ? -100 : 100;
				World.randomHueOffset = hue;
				World.randomLightnessOffset = light;
				World3D.lowMem = lowmem;
				World.levelBuilt = level;
				Client.loopCycle = 0;
				int centerZoneX = mx * 8 + 4, centerZoneZ = mz * 8 + 4;
				int baseX = (centerZoneX - 6) * 8, baseZ = (centerZoneZ - 6) * 8;
				seen.clear();
				String res = "ok";
				World cb = null;
				try {
					// Client.buildScene
					Pix3D.clearTexels();
					LocType.modelCacheStatic.clear();
					LocType.modelCacheDynamic.clear();
					scene.reset();
					for (int i = 0; i < 4; i++) collision[i].reset();
					cb = new World(flags, heights, 104, 104);
					byte[][] land = new byte[9][], locs = new byte[9][];
					int[] index = new int[9];
					int cnt = 0;
					World.lowMem = World3D.lowMem;
					for (int x = (centerZoneX - 6) / 8; x <= (centerZoneX + 6) / 8; x++) {
						for (int z = (centerZoneZ - 6) / 8; z <= (centerZoneZ + 6) / 8; z++) {
							index[cnt] = (x << 8) + z;
							int[] files = squares.get(index[cnt]);
							if (files != null) {
								land[cnt] = gunzip(fs[4].read(files[0]));
								locs[cnt] = gunzip(fs[4].read(files[1]));
							}
							if (x == 33 && z >= 71 && z <= 73) World.lowMem = false;
							cnt++;
						}
					}
					scene.setMinLevel(World.lowMem ? level : 0);
					for (int i = 0; i < cnt; i++) {
						int ox = (index[i] >> 8) * 64 - baseX, oz = (index[i] & 0xFF) * 64 - baseZ;
						if (land[i] != null) cb.loadGround(land[i], (centerZoneX - 6) * 8, oz, ox, (centerZoneZ - 6) * 8);
					}
					for (int i = 0; i < cnt; i++) {
						int ox = (index[i] >> 8) * 64 - baseX, oz = (index[i] & 0xFF) * 64 - baseZ;
						if (land[i] == null && centerZoneZ < 800) cb.spreadHeight(64, oz, ox, 64);
					}
					for (int i = 0; i < cnt; i++) {
						if (locs[i] == null) continue;
						int ox = (index[i] >> 8) * 64 - baseX, oz = (index[i] & 0xFF) * 64 - baseZ;
						cb.loadLocations(collision, oz, locs[i], ox, scene);
					}
					cb.build(collision, scene);
				} catch (Exception e) {
					res = "EXC:" + Fz.exc(e);
				}
				out.println("map " + mx + " " + mz + " " + lowmem + " " + level + " " + hue + " " + light + " => " + res);
				settle(scene);
				if (cb != null) {
					int hs = 17, ho = 17;
					for (int l = 0; l < 4; l++) for (int x = 0; x < 105; x++) for (int z = 0; z < 105; z++) { hs = h(hs, cb.shadow[l][x][z]); ho = h(ho, cb.occlusion[l][x][z]); }
					out.println("shade => " + hs);
					out.println("occlude => " + ho);
				}
				int hh = 17, hf = 17, hc = 17;
				for (int l = 0; l < 4; l++) for (int x = 0; x < 105; x++) for (int z = 0; z < 105; z++) hh = h(hh, heights[l][x][z]);
				for (int l = 0; l < 4; l++) for (int x = 0; x < 104; x++) for (int z = 0; z < 104; z++) { hf = h(hf, flags[l][x][z]); hc = h(hc, collision[l].flags[x][z]); }
				out.println("heights => " + hh);
				out.println("flags => " + hf);
				out.println("collision => " + hc);
				FuzzWorld.world = scene;
				out.println("scene => " + FuzzWorld.wdump());
				// Client.buildScene's tail
				LocType.modelCacheStatic.clear();
				Pix3D.initPool(20);
				// Three frames of the built scene from generated camera positions over
				// the middle square, with the mouse somewhere on the viewport and the
				// client's cycle counter moved on (it drives the animated locs): the
				// frame hash, the picked typecodes and the clicked tile. Textures are
				// drawn through getTexels and its pool of twenty.
				if (res.equals("ok")) {
					Fz g = new Fz(sq * 31337 + pass + 1);
					for (int k = 0; k < 3; k++) {
						int cx = g.r(16 * 128, 80 * 128 - 1), cz = g.r(16 * 128, 80 * 128 - 1), top = World.lowMem ? level : g.r(0, 3);
						int cy = heights[top][cx >> 7][cz >> 7] - g.r(200, 1200), yaw = g.r(0, 2047), pitch = g.r(128, 383);
						int mouseX = g.r(0, 511), mouseY = g.r(0, 333);
						Client.loopCycle += g.r(0, 40);
						String r;
						try {
							for (int i = 0; i < frame.length; i++) frame[i] = 0;
							Pix3D.jagged = k < 2;
							Model.checkHover = true;
							Model.mouseX = mouseX;
							Model.mouseY = mouseY;
							Model.pickedCount = 0;
							scene.click(mouseX, mouseY);
							scene.draw(pitch, cx, cy, yaw, cz, top);
							int ph = 17;
							for (int i = 0; i < Model.pickedCount; i++) ph = ph * 31 + Model.pickedBitsets[i];
							r = "h=" + Fz.hash(frame) + " picked=" + Model.pickedCount + ":" + ph + " ground=" + World3D.clickTileX + "," + World3D.clickTileZ + " left=" + World3D.tilesRemaining + " occl=" + World3D.activeOccluderCount + " pool=" + Pix3D.poolSize;
						} catch (Exception e) {
							r = "EXC:" + Fz.exc(e);
						}
						out.println("frame " + cx + " " + cz + " " + cy + " " + yaw + " " + pitch + " " + top + " " + mouseX + " " + mouseY + " " + Client.loopCycle + " => " + r);
						if (r.startsWith("EXC")) break;
					}
				}
				// Then, as the server's loc packets do: forty locs put into the built
				// scene with the static World.addLoc. The arguments
				// come from this generator, which the Go test repeats; half the shapes
				// are ones the loc type has a model for.
				if (!lowmem && res.equals("ok")) {
					int seed = sq * 7919 + 12345;
					Fz g = new Fz(seed);
					int exc = 0;
					for (int k = 0; k < 40; k++) {
						int x = g.r(1, 102), z = g.r(1, 102), angle = g.r(0, 3), lv = g.r(0, 3), id = g.r(0, LocType.count - 1);
						int shape = g.r(0, 22);
						int[] shapes = LocType.get(id).shapes;
						if (shapes != null && shapes.length > 0 && g.b()) shape = shapes[g.r(0, shapes.length - 1)];
						// the height level differs from the scene level under a bridge
						int hgt = g.r(0, 7) == 0 && lv < 3 ? lv + 1 : lv;
						try {
							World.addLoc(heights, scene, lv, z, x, id, hgt, shape, collision[lv], angle);
						} catch (Exception e) {
							exc++;
						}
					}
					settle(scene);
					hc = 17;
					for (int l = 0; l < 4; l++) for (int x = 0; x < 104; x++) for (int z = 0; z < 104; z++) hc = h(hc, collision[l].flags[x][z]);
					out.println("dyn " + seed + " => " + exc + " " + FuzzWorld.wdump() + " " + hc);
				}
			}
		}
		out.close();
	}
}
