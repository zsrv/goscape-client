import jagex2.config.*;
import jagex2.dash3d.*;
import jagex2.io.*;
import java.io.*;
import java.util.zip.GZIPInputStream;

// LocCache <cache dir>
//
// 1. The capacity of every model and sprite cache of the config classes, read
//    from the running classes after their init. (IfType.spriteCache, 50000
//    entries, lives only inside IfType.init: IfType.java:211, 220.)
// 2. What the 30-entry dynamic loc model cache (LocType.mc2, LocType.java:81
//    @32f3062) means for a low-memory client with a disk cache. After a scene
//    build that client clears the static cache and unloads the model files it
//    does not keep (Client.java:1653-1662), so a loc model that is no longer
//    in mc2 cannot be rebuilt: Model.load asks the provider for the file and
//    returns null, and the loc draws nothing until the file is back.
//    The harness builds one frame of the first animated loc, then the models
//    of <n> other locs, then does what the scene-build tail does (clears mc1,
//    unloads the animated loc's model files) and asks for the same frame
//    again. One line per <n>: what came back and how many files were
//    requested.
public class LocCache {
	static int requests;

	static byte[] gunzip(byte[] raw) throws IOException {
		GZIPInputStream in = new GZIPInputStream(new ByteArrayInputStream(raw, 0, raw.length - 2));
		ByteArrayOutputStream out = new ByteArrayOutputStream();
		byte[] buf = new byte[65536];
		int n;
		while ((n = in.read(buf)) != -1) out.write(buf, 0, n);
		return out.toByteArray();
	}

	static Model get(int id, int shape, int frame) {
		try {
			return LocType.list(id).getModel(shape, 0, 0, 0, 0, 0, frame);
		} catch (Exception e) {
			return null;
		}
	}

	public static void main(String[] a) throws Exception {
		String cache = a[0];
		RandomAccessFile dat = new RandomAccessFile(cache + "/main_file_cache.dat", "r");
		FileStream fs0 = new FileStream(dat, 29615, new RandomAccessFile(cache + "/main_file_cache.idx0", "r"), 1, 500000);
		RandomAccessFile idx1 = new RandomAccessFile(cache + "/main_file_cache.idx1", "r");
		FileStream fs1 = new FileStream(dat, 29615, idx1, 2, 500000);
		JagFile config = new JagFile(fs0.readFromFile(2));
		SeqType.init(config);
		LocType.init(config);
		ObjType.init(config);
		NpcType.init(config);
		SpotType.init(config);
		System.out.println("capacity loc-static=" + LocType.mc1.capacity + " loc-dynamic=" + LocType.mc2.capacity + " npc=" + NpcType.modelCache.capacity
			+ " spot=" + SpotType.modelCache.capacity + " obj-model=" + ObjType.modelcache.capacity + " obj-sprite=" + ObjType.spriteCache.capacity
			+ " if-model=" + IfType.modelCache.capacity + " player=" + ClientPlayer.modelCache.capacity);

		int numModels = (int) (idx1.length() / 6);
		Model.init(numModels, new OnDemandProvider() {
			public void requestModel(int id) { requests++; }
		});
		byte[][] files = new byte[numModels][];
		for (int id = 0; id < numModels; id++) {
			byte[] raw = fs1.readFromFile(id);
			if (raw == null || raw.length < 2) continue;
			try {
				files[id] = gunzip(raw);
				Model.unpack(id, files[id]);
			} catch (Exception e) {
				files[id] = null;
			}
		}
		AnimFrame.init(65535);
		RandomAccessFile idx2 = new RandomAccessFile(cache + "/main_file_cache.idx2", "r");
		FileStream fs2 = new FileStream(dat, 29615, idx2, 3, 500000);
		for (int id = 0; id < (int) (idx2.length() / 6); id++) {
			byte[] raw = fs2.readFromFile(id);
			if (raw == null || raw.length < 2) continue;
			try { AnimFrame.unpack(gunzip(raw)); } catch (Exception e) { }
		}

		// the first animated loc with a centrepiece (shape 10) model
		int loc = -1, frame = -1;
		for (int id = 0; id < LocType.numDefinitions && loc == -1; id++) {
			int anim = LocType.list(id).anim;
			if (anim < 0 || anim >= SeqType.numDefinitions) continue;
			int f = SeqType.list[anim].frames[0];
			if (f != -1 && get(id, 10, f) != null) {
				loc = id;
				frame = f;
			}
		}
		int[] locModels = LocType.list(loc).model.clone();
		System.out.println("animated loc " + loc + " frame " + frame + " models " + locModels.length);

		for (int n : new int[] { 0, 29, 30, 255, 256 }) {
			LocType.mc1.clear();
			LocType.mc2.clear();
			Model first = get(loc, 10, frame);
			int others = 0, last = -1;
			for (int id = 0; id < LocType.numDefinitions && others < n; id++) {
				if (id == loc) continue;
				if (get(id, 10, -1) != null || get(id, 0, -1) != null) {
					others++;
					last = id;
				}
			}
			// the scene-build tail of a low-memory client with a disk cache
			LocType.mc1.clear();
			for (int m : locModels) Model.unload(m & 0xFFFF);
			requests = 0;
			Model again = get(loc, 10, frame);
			System.out.println("after " + others + " other locs (last " + last + "): " + (again == null ? "nothing" : again == first ? "the cached model" : "a rebuilt model") + ", requests=" + requests);
			for (int m : locModels) Model.unpack(m & 0xFFFF, files[m & 0xFFFF]);
		}
	}
}
