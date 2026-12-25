import jagex2.client.Client;
import jagex2.client.ClientBuild;
import jagex2.config.FloType;
import jagex2.config.LocType;
import jagex2.config.SeqType;
import jagex2.config.VarbitType;
import jagex2.dash3d.*;
import jagex2.graphics.*;
import jagex2.io.FileStream;
import jagex2.io.JagFile;
import jagex2.io.OnDemandProvider;
import jagex2.io.Packet;
import java.io.*;
import java.util.*;
import java.util.zip.GZIPInputStream;

// MapRun <cache dir> <out> [mx_mz ...]
//
// Builds every map square of a rev-289 cache the way the client does (the
// square list of Client.java:8281-8325 and Client.mapBuild, Client.java:1588-
// 1651 @32f3062) — the 104x104 scene whose middle is that square, with the up
// to eight squares around it — in the unmodified
// ClientBuild / World / LocType / FloType / Model / CollisionMap, and prints
// hashes of everything the build leaves behind:
//
//   flo <id> => <colour> <texture> <overlay> <occlude> <hue> <saturation> <lightness> <underlayHue> <chroma> <overlayHsl> [<debugname>]
//   map <mx> <mz> <lowmem> <level> <hue> <light> => ok | EXC:<class>
//   ready => <checkLocations of every loc file of the scene>
//   shade|occlude|heights|flags|collision|scene => <hash>
//   frame <x> <z> <y> <yaw> <pitch> <topLevel> <mouseX> <mouseY> <loopCycle>
//       => h=<frame hash> picked=<n>:<hash> ground=<x>,<z> left=<fillLeft> occl=<active> pool=<free texel buffers> anim=<hash of the animated locs' frames>
//   dyn <seed> => <exceptions> <scene hash> <collision hash>
//
// lowmem / level are World.lowMem (with ClientBuild's, which the client clears
// for three squares, with Pix3D's) and ClientBuild.minusedlevel; hue / light are what
// ClientBuild.hueOff / ligOff are set to before the build (the client draws
// them at start-up and finishBuild lets them drift). A build that throws is
// hashed as it was left, which is what the client goes on with (its catch is
// empty). "dyn" is forty calls of the static ClientBuild.addLoc on
// the built scene (what a loc packet does).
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
	// An animated loc starts on a random frame (ClientLocAnim.java:52-55 @32f3062): every
	// one in the scene is put back on frame 0 at cycle 0. With hash set, the frame each
	// one has reached is hashed instead (anim is null once a sequence has ended).
	static int animHash;
	static void settle(ModelSource s, boolean hash) {
		if (!(s instanceof ClientLocAnim)) return;
		ClientLocAnim e = (ClientLocAnim) s;
		if (hash) { animHash = h(h(animHash, e.anim == null ? -1 : e.animFrame), e.animCycle); }
		else { e.animFrame = 0; e.animCycle = 0; }
	}
	static void settle(World scene, boolean hash) {
		animHash = 17;
		for (int l = 0; l < 4; l++) for (int x = 0; x < 104; x++) for (int z = 0; z < 104; z++) {
			for (Square s = scene.squares[l][x][z]; s != null; s = s.linkedSquare) {
				if (s.wall != null) { settle(s.wall.field269, hash); settle(s.wall.field270, hash); }
				if (s.decor != null) settle(s.decor.model, hash);
				if (s.groundDecor != null) settle(s.groundDecor.model, hash);
				for (int i = 0; i < s.field373; i++) settle(s.sprites[i].model, hash);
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
			// Client.java:5133
			fs[i] = new FileStream(dat, 500000, idx[i], i + 1, (byte) 0);
		}
		JagFile config = new JagFile(fs[0].readFromFile(2), 0);
		JagFile versionlist = new JagFile(fs[0].readFromFile(5), 0);
		Pix3D.lowMem = false;
		Pix3D.unpackTextures(new JagFile(fs[0].readFromFile(6), 0), true);
		// initColourTable jitters the gamma with Math.random; the palettes are taken as stored
		for (int i = 0; i < 50; i++) if (Pix3D.textures[i] != null) Pix3D.texPal[i] = Pix3D.textures[i].bpal.clone();
		// the table sizes of OnDemand.init (OnDemand.java:139-189), Client.java:5162-5163
		int numModels = versionlist.read("model_version", null).length / 2;
		Model.init(numModels, new OnDemandProvider());
		for (int id = 0; id < numModels; id++) {
			byte[] raw = gunzip(fs[1].readFromFile(id));
			if (raw != null) try { Model.unpack(raw, id); } catch (Exception e) { }
		}
		AnimFrame.init(versionlist.read("anim_index", null).length / 2);
		for (int id = 0; id < (int) (idx[2].length() / 6); id++) {
			byte[] raw = gunzip(fs[2].readFromFile(id));
			if (raw != null) try { AnimFrame.unpack(raw); } catch (Exception e) { }
		}
		SeqType.init(config);
		LocType.init(config);
		// A loc with a multiloc asks the client for the value of its varbit.
		VarbitType.init(config);
		java.lang.reflect.Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		Client client = (Client) ((sun.misc.Unsafe) uf.get(null)).allocateInstance(Client.class);
		client.var = new int[2000];
		for (int i = 0; i < 2000; i++) client.var[i] = i * 0x9E3779B1;
		ClientLocAnim.app = client;
		FloType.init(config);
		// The minimap colours come from the colour table: an index-revealing fill
		// instead of initColourTable's jittered palette. FloType jitters each
		// floor's hsl with Math.random (FloType.java:148-166); it is recomputed
		// without the jitter.
		for (int i = 0; i < 65536; i++) Pix3D.colourTable[i] = i * 0x9E3779B1 >>> 8;
		for (int i = 0; i < FloType.numDefinitions; i++) {
			FloType f = FloType.list[i];
			f.underlayHsl = f.getTable(f.hue, f.saturation, f.lightness);
			out.println("flo " + i + " => " + f.colour + " " + f.texture + " " + f.overlay + " " + f.occlude + " " + f.hue + " " + f.saturation + " " + f.lightness + " " + f.underlayHue + " " + f.chroma + " " + f.underlayHsl + " [" + f.debugname + "]");
		}

		// the viewport, as the client sets it up (Client.java:5456-5465)
		int[] frame = new int[512 * 334];
		Pix2D.setPixels(frame, 512, 334);
		Pix3D.setClipping(334, 512);
		int[] dist = new int[9];
		for (int i = 0; i < 9; i++) {
			int angle = i * 32 + 128 + 15;
			dist[i] = (angle * 3 + 600) * Pix3D.sinTable[angle] >> 16;
		}
		World.resetVisCalc(dist);
		Pix3D.lowDetail = false;

		// the map index (versionlist archive): square -> land file, loc file
		byte[] mapIndex = versionlist.read("map_index", null);
		Packet mi = new Packet(mapIndex, 15787);
		TreeMap<Integer, int[]> squares = new TreeMap<>();
		for (int i = 0; i < mapIndex.length / 7; i++) {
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
				int v = h(h(h(h(h(h(h(17, e.id), e.shape), e.angle), e.heightSW), e.heightSE), e.heightNE), e.heightNW);
				return h(h(h(v, e.anim == null ? -1 : e.anim.numFrames), e.anim == null ? -1 : e.anim.loops), e.multiloc == null ? -1 : e.multivarbit);
			}
			return -9;
		};

		byte[][][] flags = new byte[4][104][104];
		int[][][] heights = new int[4][105][105];
		CollisionMap[] collision = new CollisionMap[4];
		for (int i = 0; i < 4; i++) collision[i] = new CollisionMap(99, 104, 104);
		World scene = new World(104, 4, heights, 104, 1);
		int n = 0;
		for (int sq : squares.keySet()) {
			int mx = sq >> 8, mz = sq & 0xFF;
			n++;
			if (!only.isEmpty() && !only.contains(mx + "_" + mz)) continue;
			// every square in high memory; every third one again in low memory on one of the four levels
			for (int pass = 0; pass < (n % 3 == 0 ? 2 : 1); pass++) {
				boolean lowmem = pass == 1;
				int level = lowmem ? n / 3 % 4 : 0;
				// finishBuild moves both offsets by a random -2..2 and clamps them to +-8 / +-16:
				// starting far outside, they end on one of the four corners
				int hue = (n & 1) == 0 ? -100 : 100, light = (n & 2) == 0 ? -100 : 100;
				ClientBuild.hueOff = hue;
				ClientBuild.ligOff = light;
				World.lowMem = lowmem;
				Pix3D.lowMem = lowmem;
				ClientBuild.minusedlevel = level;
				Client.loopCycle = 0;
				int centerZoneX = mx * 8 + 4, centerZoneZ = mz * 8 + 4;
				int baseX = (centerZoneX - 6) * 8, baseZ = (centerZoneZ - 6) * 8;
				seen.clear();
				String res = "ok";
				ClientBuild cb = null;
				boolean ready = true;
				try {
					// the square list, as the REBUILD packet makes it (Client.java:8281-8325):
					// around the tutorial island some squares are left out
					boolean tutorial = (centerZoneX / 8 == 48 || centerZoneX / 8 == 49) && centerZoneZ / 8 == 48 || centerZoneX / 8 == 48 && centerZoneZ / 8 == 148;
					byte[][] land = new byte[9][], locs = new byte[9][];
					int[] index = new int[9];
					int cnt = 0;
					for (int x = (centerZoneX - 6) / 8; x <= (centerZoneX + 6) / 8; x++) {
						for (int z = (centerZoneZ - 6) / 8; z <= (centerZoneZ + 6) / 8; z++) {
							index[cnt] = (x << 8) + z;
							int[] files = squares.get(index[cnt]);
							if (files != null && !(tutorial && (z == 49 || z == 149 || z == 147 || x == 50 || x == 49 && z == 47))) {
								land[cnt] = gunzip(fs[4].readFromFile(files[0]));
								locs[cnt] = gunzip(fs[4].readFromFile(files[1]));
							}
							cnt++;
						}
					}
					// what the client waits for before it builds (Client.java:3265-3273);
					// there ClientBuild.lowMem is still what the last build left
					ClientBuild.lowMem = World.lowMem;
					for (int i = 0; i < cnt; i++) {
						int ox = (index[i] >> 8) * 64 - baseX, oz = (index[i] & 0xFF) * 64 - baseZ;
						if (locs[i] != null) ready &= ClientBuild.checkLocations(oz, ox, locs[i]);
					}
					// Client.mapBuild
					Pix3D.clearTexels();
					LocType.mc1.clear();
					LocType.mc2.clear();
					scene.resetMap();
					for (int i = 0; i < 4; i++) collision[i].reset();
					cb = new ClientBuild(heights, 104, (byte) 9, flags, 104);
					ClientBuild.lowMem = World.lowMem;
					for (int i = 0; i < cnt; i++) {
						int x = index[i] >> 8, z = index[i] & 0xFF;
						if (x == 33 && z >= 71 && z <= 73) ClientBuild.lowMem = false;
					}
					scene.fillBaseLevel(ClientBuild.lowMem ? level : 0);
					for (int i = 0; i < cnt; i++) {
						int ox = (index[i] >> 8) * 64 - baseX, oz = (index[i] & 0xFF) * 64 - baseZ;
						if (land[i] != null) cb.loadGround((centerZoneZ - 6) * 8, (centerZoneX - 6) * 8, land[i], oz, ox);
					}
					for (int i = 0; i < cnt; i++) {
						int ox = (index[i] >> 8) * 64 - baseX, oz = (index[i] & 0xFF) * 64 - baseZ;
						if (land[i] == null && centerZoneZ < 800) cb.fadeAdjacent(ox, oz);
					}
					for (int i = 0; i < cnt; i++) {
						if (locs[i] == null) continue;
						int ox = (index[i] >> 8) * 64 - baseX, oz = (index[i] & 0xFF) * 64 - baseZ;
						cb.loadLocations(oz, ox, locs[i], scene, collision);
					}
					cb.finishBuild(collision, scene);
				} catch (Exception e) {
					res = "EXC:" + Fz.exc(e);
				}
				out.println("map " + mx + " " + mz + " " + lowmem + " " + level + " " + hue + " " + light + " => " + res);
				out.println("ready => " + ready);
				settle(scene, false);
				if (cb != null) {
					int hs = 17, ho = 17;
					for (int l = 0; l < 4; l++) for (int x = 0; x < 105; x++) for (int z = 0; z < 105; z++) { hs = h(hs, cb.shadow[l][x][z]); ho = h(ho, cb.mapo[l][x][z]); }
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
				// Client.mapBuild's tail
				LocType.mc1.clear();
				Pix3D.initPool();
				// Three frames of the built scene from generated camera positions over
				// the middle square, with the mouse somewhere on the viewport and the
				// client's cycle counter moved on (it drives the animated locs): the
				// frame hash, the picked typecodes and the clicked tile. Textures are
				// drawn through getTexels and its pool of twenty.
				if (res.equals("ok")) {
					Fz g = new Fz(sq * 31337 + pass + 1);
					for (int k = 0; k < 3; k++) {
						int cx = g.r(16 * 128, 80 * 128 - 1), cz = g.r(16 * 128, 80 * 128 - 1), top = ClientBuild.lowMem ? level : g.r(0, 3);
						int cy = heights[top][cx >> 7][cz >> 7] - g.r(200, 1200), yaw = g.r(0, 2047), pitch = g.r(128, 383);
						int mouseX = g.r(0, 511), mouseY = g.r(0, 333);
						Client.loopCycle += g.r(0, 40);
						String r;
						try {
							for (int i = 0; i < frame.length; i++) frame[i] = 0;
							Model.mouseCheck = true;
							Model.mouseX = mouseX;
							Model.mouseY = mouseY;
							Model.pickedCount = 0;
							scene.method88(mouseY, 0, mouseX);
							scene.renderAll(cx, pitch, cz, top, cy, yaw);
							int ph = 17;
							for (int i = 0; i < Model.pickedCount; i++) ph = ph * 31 + Model.pickedEntityTypecode[i];
							settle(scene, true);
							r = "h=" + Fz.hash(frame) + " picked=" + Model.pickedCount + ":" + ph + " ground=" + World.groundX + "," + World.groundZ + " left=" + World.field291 + " occl=" + World.field320 + " pool=" + Pix3D.poolSize + " anim=" + animHash;
						} catch (Exception e) {
							r = "EXC:" + Fz.exc(e);
						}
						out.println("frame " + cx + " " + cz + " " + cy + " " + yaw + " " + pitch + " " + top + " " + mouseX + " " + mouseY + " " + Client.loopCycle + " => " + r);
						if (r.startsWith("EXC")) break;
					}
				}
				// Then, as the server's loc packets do: forty locs put into the built
				// scene with the static ClientBuild.addLoc. The arguments
				// come from this generator, which the Go test repeats; half the shapes
				// are ones the loc type has a model for.
				if (!lowmem && res.equals("ok")) {
					int seed = sq * 7919 + 12345;
					Fz g = new Fz(seed);
					int exc = 0;
					for (int k = 0; k < 40; k++) {
						int x = g.r(1, 102), z = g.r(1, 102), angle = g.r(0, 3), lv = g.r(0, 3), id = g.r(0, LocType.numDefinitions - 1);
						int shape = g.r(0, 22);
						int[] shapes = LocType.list(id).shape;
						if (shapes != null && shapes.length > 0 && g.b()) shape = shapes[g.r(0, shapes.length - 1)];
						// the height level differs from the scene level under a bridge
						int hgt = g.r(0, 7) == 0 && lv < 3 ? lv + 1 : lv;
						try {
							// addLoc(angle, scene level, z, shape, heights, height level, x, collision, scene, id)
							ClientBuild.addLoc(angle, lv, z, shape, heights, hgt, x, collision[lv], scene, id);
						} catch (Exception e) {
							exc++;
						}
					}
					settle(scene, false);
					hc = 17;
					for (int l = 0; l < 4; l++) for (int x = 0; x < 104; x++) for (int z = 0; z < 104; z++) hc = h(hc, collision[l].flags[x][z]);
					out.println("dyn " + seed + " => " + exc + " " + FuzzWorld.wdump() + " " + hc);
				}
			}
		}
		out.close();
	}
}
