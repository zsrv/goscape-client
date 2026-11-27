import jagex2.config.FloType;
import jagex2.config.LocType;
import jagex2.config.SeqType;
import jagex2.dash3d.*;
import jagex2.dash3d.entity.LocEntity;
import jagex2.datastruct.LinkList;
import jagex2.graphics.*;
import jagex2.io.BZip2;
import jagex2.io.Jagfile;
import jagex2.io.Packet;
import java.io.*;
import java.nio.file.*;
import java.util.*;

// MapRun <packed client cache dir> <out> [detail] [mx_mz ...]
//
// Builds every map square of the packed 225 cache the way client.buildScene
// does (client.java:8519-8598 @cc3781d) — the 104x104 scene whose middle is
// that square, with the up to eight squares around it — in the unmodified
// World / World3D / LocType / FloType / Model / CollisionMap, and prints
// hashes of everything the build leaves behind:
//
//   flo <id> => <rgb> <texture> <overlay> <occlude> <hue> <saturation> <lightness> <luminance> <chroma> <hsl> [<name>]
//   map <mx> <mz> <lowmem> <level> <hue> <light> => ok | EXC:<class>
//   heights|flags|shade|occlude|collision|scene|locs => <hash>
//   frame <x> <z> <y> <yaw> <pitch> <topLevel> <mouseX> <mouseY>
//       => h=<frame hash> picked=<n>:<hash> click=<x>,<z> left=<tilesRemaining> occl=<active> pool=<free texel buffers>
//   dyn <seed> => <exceptions> <scene hash> <collision hash> <animated locs>
//
// lowmem / level are World.lowMemory (with World3D's) and World.levelBuilt;
// hue / light are what World.randomHueOffset / randomLightnessOffset are set
// to before the build (the client draws them at start-up and build() lets them
// drift). "flo" lines list the floor types first. A build that throws is hashed as it was left,
// which is what the client goes on with (its catch is empty). With "detail"
// one line per tile is added ("tile <level> <x> <z> => <hash>"). "dyn" is
// forty calls of the static World.addLoc on the built scene (see below).
public class MapRun {
	static byte[] read(String dir, String name) throws IOException {
		Path p = Paths.get(dir, name);
		return Files.exists(p) ? Files.readAllBytes(p) : null;
	}
	static int h(int h, int v) { return h * 31 + v; }

	public static void main(String[] a) throws Exception {
		String dir = a[0];
		PrintStream out = new PrintStream(new BufferedOutputStream(new FileOutputStream(a[1]), 1 << 20));
		boolean detail = a.length > 2 && a[2].equals("detail");
		Set<String> only = new HashSet<>();
		for (int i = detail ? 3 : 2; i < a.length; i++) only.add(a[i]);
		System.setOut(new PrintStream(OutputStream.nullOutputStream()));

		Jagfile config = new Jagfile(read(dir, "config"));
		Jagfile models = new Jagfile(read(dir, "models"));
		Jagfile textures = new Jagfile(read(dir, "textures"));
		Pix3D.lowDetail = false;
		Pix3D.unpackTextures(textures);
		// setBrightness jitters the gamma with Math.random; World only needs the
		// palettes for getAverageTextureRGB, and takes them as stored
		for (int i = 0; i < 50; i++) if (Pix3D.textures[i] != null) Pix3D.texturePalette[i] = Pix3D.textures[i].palette.clone();
		Model.unpack(models);
		AnimBase.unpack(models);
		AnimFrame.unpack(models);
		SeqType.unpack(config);
		LocType.unpack(config);
		FloType.unpack(config);
		// The minimap colours come from the colour table: an index-revealing fill
		// instead of setBrightness's jittered palette. FloType.setColor jitters
		// each floor's hsl with Math.random; it is recomputed without the jitter.
		for (int i = 0; i < 65536; i++) Pix3D.colourTable[i] = i * 0x9E3779B1 >>> 8;
		for (int i = 0; i < FloType.count; i++) {
			FloType f = FloType.instances[i];
			f.hsl = f.hsl24to16(f.hue, f.saturation, f.lightness);
			out.println("flo " + i + " => " + f.rgb + " " + f.texture + " " + f.overlay + " " + f.occlude + " " + f.hue + " " + f.saturation + " " + f.lightness + " " + f.luminance + " " + f.chroma + " " + f.hsl + " [" + f.name + "]");
		}

		// the viewport, as client.load sets it up (client.java:6209-6218)
		int[] frame = new int[512 * 334];
		Pix2D.bind(512, frame, 334);
		Pix3D.init3D(334, 512);
		int[] dist = new int[9];
		for (int i = 0; i < 9; i++) {
			int angle = i * 32 + 128 + 15;
			dist[i] = (angle * 3 + 600) * Pix3D.sinTable[angle] >> 16;
		}
		World3D.init(dist, 800, 512, 334, 500);
		Pix3D.jagged = false;

		// every square that has a land file, in order
		TreeSet<Integer> squares = new TreeSet<>();
		for (String f : new File(dir, "maps").list()) {
			if (!f.startsWith("m")) continue;
			String[] p = f.substring(1).split("_");
			squares.add(Integer.parseInt(p[0]) << 8 | Integer.parseInt(p[1]));
		}
		IdentityHashMap<Model, Integer> seen = new IdentityHashMap<>();
		FuzzWorld.N = 104;
		FuzzWorld.modelHash = m -> seen.computeIfAbsent(m, k -> FuzzModel.dump(k, true).hashCode());

		byte[][][] flags = new byte[4][104][104];
		int[][][] heights = new int[4][105][105];
		CollisionMap[] collision = new CollisionMap[4];
		for (int i = 0; i < 4; i++) collision[i] = new CollisionMap(104, 104);
		World3D scene = new World3D(heights, 104, 4, 104);
		LinkList locList = new LinkList();
		byte[] buf = new byte[100000];
		int n = 0;
		for (int sq : squares) {
			int mx = sq >> 8, mz = sq & 0xFF;
			n++;
			if (!only.isEmpty() && !only.contains(mx + "_" + mz)) continue;
			// every square in high memory; every third one again in low memory on one of the four levels
			for (int pass = 0; pass < (n % 3 == 0 ? 2 : 1); pass++) {
				boolean lowmem = pass == 1;
				int level = lowmem ? n / 3 % 4 : 0;
				// build() moves both offsets by a random -2..2 and clamps them to +-8 / +-16:
				// starting far outside, they end on one of the four corners
				int hue = (n & 1) == 0 ? -100 : 100, light = (n & 2) == 0 ? -100 : 100;
				World.randomHueOffset = hue;
				World.randomLightnessOffset = light;
				World.lowMemory = lowmem;
				World3D.lowMemory = lowmem;
				World.levelBuilt = level;
				int centerZoneX = mx * 8 + 4, centerZoneZ = mz * 8 + 4;
				int baseX = (centerZoneX - 6) * 8, baseZ = (centerZoneZ - 6) * 8;
				seen.clear();
				String res = "ok";
				try {
					// client.buildScene
					Pix3D.clearTexels();
					locList.clear();
					scene.reset();
					for (int i = 0; i < 4; i++) collision[i].reset();
					World world = new World(104, flags, 104, heights);
					scene.setMinLevel(lowmem ? level : 0);
					byte[][] land = new byte[9][], locs = new byte[9][];
					int[] index = new int[9];
					int cnt = 0;
					for (int x = (centerZoneX - 6) / 8; x <= (centerZoneX + 6) / 8; x++) {
						for (int z = (centerZoneZ - 6) / 8; z <= (centerZoneZ + 6) / 8; z++) {
							index[cnt] = (x << 8) + z;
							land[cnt] = read(dir, "maps/m" + x + "_" + z);
							locs[cnt] = read(dir, "maps/l" + x + "_" + z);
							cnt++;
						}
					}
					for (int i = 0; i < cnt; i++) {
						int ox = (index[i] >> 8) * 64 - baseX, oz = (index[i] & 0xFF) * 64 - baseZ;
						if (land[i] != null) {
							int len = new Packet(land[i]).g4();
							BZip2.read(buf, len, land[i], land[i].length - 4, 4);
							world.loadGround(buf, baseX, oz, ox, baseZ);
						} else if (centerZoneZ < 800) {
							world.clearLandscape(ox, oz, 64, 64);
						}
					}
					for (int i = 0; i < cnt; i++) {
						if (locs[i] == null) continue;
						int len = new Packet(locs[i]).g4();
						BZip2.read(buf, len, locs[i], locs[i].length - 4, 4);
						int ox = (index[i] >> 8) * 64 - baseX, oz = (index[i] & 0xFF) * 64 - baseZ;
						world.loadLocations(buf, scene, collision, locList, oz, ox);
					}
					world.build(scene, collision);
					out.println("map " + mx + " " + mz + " " + lowmem + " " + level + " " + hue + " " + light + " => ok");
					dumpWorld(out, world);
				} catch (Exception e) {
					res = "EXC:" + Fz.exc(e);
					out.println("map " + mx + " " + mz + " " + lowmem + " " + level + " " + hue + " " + light + " => " + res);
				}
				int hh = 17, hf = 17, hc = 17;
				for (int l = 0; l < 4; l++) for (int x = 0; x < 105; x++) for (int z = 0; z < 105; z++) hh = h(hh, heights[l][x][z]);
				for (int l = 0; l < 4; l++) for (int x = 0; x < 104; x++) for (int z = 0; z < 104; z++) { hf = h(hf, flags[l][x][z]); hc = h(hc, collision[l].flags[x][z]); }
				out.println("heights => " + hh);
				out.println("flags => " + hf);
				out.println("collision => " + hc);
				FuzzWorld.world = scene;
				out.println("scene => " + FuzzWorld.wdump());
				int hl = 17;
				for (LocEntity e = (LocEntity) locList.head(); e != null; e = (LocEntity) locList.next()) {
					hl = h(hl, e.level); hl = h(hl, e.type); hl = h(hl, e.x); hl = h(hl, e.z); hl = h(hl, e.index); hl = h(hl, e.seq.frameCount); hl = h(hl, e.seq.replayoff);
					// the start frame is random; -1 when the sequence does not loop
					hl = h(hl, e.seqFrame == -1 ? 1 : 0);
				}
				out.println("locs => " + hl);
				if (detail) {
					for (int l = 0; l < 4; l++) for (int x = 0; x < 104; x++) for (int z = 0; z < 104; z++) {
						if (scene.levelTiles[l][x][z] != null) out.println("tile " + l + " " + x + " " + z + " => " + FuzzWorld.hashGround(17, scene.levelTiles[l][x][z], 0));
					}
				}
				// client.buildScene's tail
				LocType.modelCacheStatic.clear();
				Pix3D.initPool(20);
				// Three frames of the built scene from generated camera positions over
				// the middle square, with the mouse somewhere on the viewport: the frame
				// hash, the picked bitsets and the clicked tile. Textures are drawn
				// through getTexels and its pool of twenty.
				if (res.equals("ok")) {
					Fz g = new Fz(sq * 31337 + pass);
					for (int k = 0; k < 3; k++) {
						int cx = g.r(16 * 128, 80 * 128 - 1), cz = g.r(16 * 128, 80 * 128 - 1), top = lowmem ? level : g.r(0, 3);
						int cy = heights[top][cx >> 7][cz >> 7] - g.r(200, 1200), yaw = g.r(0, 2047), pitch = g.r(128, 383);
						int mouseX = g.r(0, 511), mouseY = g.r(0, 333);
						String r;
						try {
							for (int i = 0; i < frame.length; i++) frame[i] = 0;
							Model.checkHover = true;
							Model.mouseX = mouseX;
							Model.mouseZ = mouseY;
							Model.pickedCount = 0;
							scene.click(mouseY, mouseX);
							scene.draw(yaw, cx, top, pitch, cy, cz);
							int ph = 17;
							for (int i = 0; i < Model.pickedCount; i++) ph = ph * 31 + Model.pickedBitsets[i];
							r = "h=" + Fz.hash(frame) + " picked=" + Model.pickedCount + ":" + ph + " click=" + World3D.clickTileX + "," + World3D.clickTileZ + " left=" + World3D.tilesRemaining + " occl=" + World3D.activeOccluderCount + " pool=" + Pix3D.poolSize;
						} catch (Exception e) {
							r = "EXC:" + Fz.exc(e);
							while (World3D.drawTileQueue.removeHead() != null) { }
						}
						out.println("frame " + cx + " " + cz + " " + cy + " " + yaw + " " + pitch + " " + top + " " + mouseX + " " + mouseY + " => " + r);
					}
				}
				// Then, as the server's loc packets do through client.addLoc
				// (client.java:7075): forty locs put into the built scene with the
				// static World.addLoc. The arguments come from this generator, which
				// the Go test repeats; half the shapes are ones the loc type has a
				// model for.
				if (!lowmem && res.equals("ok")) {
					int seed = sq * 7919 + 12345;
					Fz g = new Fz(seed);
					int exc = 0;
					for (int k = 0; k < 40; k++) {
						int x = g.r(1, 102), z = g.r(1, 102), angle = g.r(0, 3), lv = g.r(0, 3), id = g.r(0, LocType.count - 1);
						int shape = g.r(0, 22);
						int[] shapes = LocType.get(id).shapes;
						if (shapes.length > 0 && g.b()) shape = shapes[g.r(0, shapes.length - 1)];
						// the height level differs from the scene level under a bridge
						int hgt = g.r(0, 7) == 0 && lv < 3 ? lv + 1 : lv;
						try {
							World.addLoc(x, locList, collision[lv], z, angle, heights, lv, id, shape, scene, hgt);
						} catch (Exception e) {
							exc++;
						}
					}
					hc = 17;
					for (int l = 0; l < 4; l++) for (int x = 0; x < 104; x++) for (int z = 0; z < 104; z++) hc = h(hc, collision[l].flags[x][z]);
					int count = 0;
					for (LocEntity e = (LocEntity) locList.head(); e != null; e = (LocEntity) locList.next()) count++;
					out.println("dyn " + seed + " => " + exc + " " + FuzzWorld.wdump() + " " + hc + " " + count);
				}
			}
		}
		out.close();
	}

	// the World's own arrays; only reachable when the constructor returned
	static void dumpWorld(PrintStream out, World w) {
		int hs = 17, ho = 17;
		for (int l = 0; l < 4; l++) for (int x = 0; x < 105; x++) for (int z = 0; z < 105; z++) { hs = h(hs, w.levelShademap[l][x][z]); ho = h(ho, w.levelOccludemap[l][x][z]); }
		out.println("shade => " + hs);
		out.println("occlude => " + ho);
	}
}
