import jagex2.config.*;
import jagex2.dash3d.entity.PlayerEntity;
import jagex2.graphics.*;
import jagex2.io.Jagfile;
import java.io.IOException;
import java.nio.file.*;

// LocCache <packed client dir>
//
// 1. The capacity of every model and sprite cache of the config classes, read
//    from the running classes after their unpack. (Component.imageCache and
//    Component.modelCache, 50000 entries each, live only inside
//    Component.unpack: Component.java:194-195, 204-205.)
// 2. The 30-entry dynamic loc model cache at work (LocType.modelCacheDynamic,
//    LocType.java:88 @cc3781d): one frame of the first animated loc that is
//    handed out uncopied (no hillskew, no sharelight) is built, then the
//    models of <n> other locs, then the same frame is asked for again. One
//    line per <n>: whether the model that came back is the object built
//    first or a new one. This revision keeps every model file in memory, so
//    a model that has left the cache is simply built again.
public class LocCache {
	static byte[] read(String dir, String name) throws IOException {
		Path p = Paths.get(dir, name);
		return Files.exists(p) ? Files.readAllBytes(p) : null;
	}

	static Model get(int id, int shape, int frame) {
		try {
			return LocType.get(id).getModel(shape, 0, 0, 0, 0, 0, frame);
		} catch (Exception e) {
			return null;
		}
	}

	public static void main(String[] a) throws Exception {
		String dir = a[0];
		Jagfile config = new Jagfile(read(dir, "config"));
		Jagfile models = new Jagfile(read(dir, "models"));
		Model.unpack(models);
		AnimBase.unpack(models);
		AnimFrame.unpack(models);
		SeqType.unpack(config);
		LocType.unpack(config);
		ObjType.unpack(config);
		NpcType.unpack(config);
		SpotAnimType.unpack(config);
		System.out.println("capacity loc-static=" + LocType.modelCacheStatic.capacity + " loc-dynamic=" + LocType.modelCacheDynamic.capacity + " npc=" + NpcType.modelCache.capacity
			+ " spot=" + SpotAnimType.modelCache.capacity + " obj-model=" + ObjType.modelCache.capacity + " obj-sprite=" + ObjType.iconCache.capacity
			+ " player=" + PlayerEntity.modelCache.capacity);

		// the first animated loc with a centrepiece (shape 10) model that getModel hands out uncopied
		int loc = -1, frame = -1;
		for (int id = 0; id < LocType.count && loc == -1; id++) {
			LocType t = LocType.get(id);
			int anim = t.anim;
			if (anim < 0 || anim >= SeqType.count || t.hillskew || t.sharelight) continue;
			int f = SeqType.instances[anim].frames[0];
			if (f != -1 && get(id, 10, f) != null) {
				loc = id;
				frame = f;
			}
		}
		System.out.println("animated loc " + loc + " frame " + frame);

		for (int n : new int[] { 0, 29, 30, 255, 256 }) {
			LocType.modelCacheStatic.clear();
			LocType.modelCacheDynamic.clear();
			Model first = get(loc, 10, frame);
			int others = 0, last = -1;
			for (int id = 0; id < LocType.count && others < n; id++) {
				if (id == loc) continue;
				if (get(id, 10, -1) != null || get(id, 0, -1) != null) {
					others++;
					last = id;
				}
			}
			Model again = get(loc, 10, frame);
			System.out.println("after " + others + " other locs (last " + last + "): " + (again == null ? "nothing" : again == first ? "the cached model" : "a rebuilt model"));
		}
	}
}
