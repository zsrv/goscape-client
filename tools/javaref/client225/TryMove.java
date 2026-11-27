import deob.client;
import jagex2.client.GameShell;
import jagex2.dash3d.CollisionMap;
import jagex2.io.Isaac;
import jagex2.io.Packet;
import java.lang.reflect.Field;

// TryMove (rev 225): runs the reference client's tryMove (deob/client.java:7640-7832 @cc3781d) on a client
// allocated without its constructor, over pseudo-random collision maps and requests, and prints one line per
// case:
//   <mapSeed> <srcX> <srcZ> <dstX> <dstZ> <nearest> <type> <a1> <a7> <a9> <a10> <a11> <shift> | <ret> <flagX> <flagZ> <tryMoveNearest> <out bytes hex>
// Collision map: flags[x][z] from the 32-bit LCG  s = s * 1103515245 + 12345  seeded with mapSeed, one draw per
// cell in x-major order, v = (s >>> 16) & 0xFF:  v < 150 -> 0,  v < 190 -> 1 << (v & 7) (a wall bit),
// v < 200 -> 0x100,  v < 210 -> 0x200000,  v < 215 -> 0x20000,  else (v & 0xFF) * 0x101.
// A fresh Isaac seeded {1, 2, 3, 4} and out.pos = 0 for every case.
public class TryMove {
	static int s;
	static int next() { s = s * 1103515245 + 12345; return s >>> 16; }
	static void set(Class<?> k, Object o, String f, Object v) throws Exception {
		Field fld = k.getDeclaredField(f);
		fld.setAccessible(true);
		fld.set(o, v);
	}
	static int[][] map(int seed) {
		s = seed;
		int[][] f = new int[104][104];
		for (int x = 0; x < 104; x++) {
			for (int z = 0; z < 104; z++) {
				int v = next() & 0xFF;
				if (v < 150) f[x][z] = 0;
				else if (v < 190) f[x][z] = 1 << (v & 7);
				else if (v < 200) f[x][z] = 0x100;
				else if (v < 210) f[x][z] = 0x200000;
				else if (v < 215) f[x][z] = 0x20000;
				else f[x][z] = (v & 0xFF) * 0x101;
			}
		}
		return f;
	}
	public static void main(String[] a) throws Exception {
		int cases = Integer.parseInt(a[0]);
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		client c = (client) u.allocateInstance(client.class);
		set(client.class, c, "bfsDirection", new int[104][104]);
		set(client.class, c, "bfsCost", new int[104][104]);
		set(client.class, c, "bfsStepX", new int[4000]);
		set(client.class, c, "bfsStepZ", new int[4000]);
		set(client.class, c, "levelCollisionMap", new CollisionMap[4]);
		set(GameShell.class, c, "actionKey", new int[128]);
		set(client.class, c, "out", new Packet(new byte[5000]));
		c.levelCollisionMap[0] = new CollisionMap(104, 104);
		c.sceneBaseTileX = 3200;
		c.sceneBaseTileZ = 3136;
		int rs = 12345;
		for (int n = 0; n < cases; n++) {
			int mapSeed = n / 8 + 1;
			c.levelCollisionMap[0].flags = map(mapSeed);
			s = rs;
			int srcX = 1 + next() % 102, srcZ = 1 + next() % 102;
			int shift = next() % 4 == 0 ? 60 : 12; // most targets near the start, some far away
			int dstX = Math.max(0, Math.min(103, srcX + next() % (2 * shift + 1) - shift));
			int dstZ = Math.max(0, Math.min(103, srcZ + next() % (2 * shift + 1) - shift));
			boolean nearest = next() % 2 == 0;
			int type = next() % 3;
			int a10 = new int[] { 0, 0, 0, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 23 }[next() % 16];
			int a9 = next() % 4;
			int a1 = next() % 4, a7 = next() % 4, a11 = next() % 16;
			rs = s;
			c.levelCollisionMap[0].flags[srcX][srcZ] = 0;
			c.actionKey[5] = n % 5 == 0 ? 1 : 0;
			c.out.pos = 0;
			c.out.random = new Isaac(new int[] { 1, 2, 3, 4 });
			c.flagSceneTileX = -1;
			c.flagSceneTileZ = -1;
			c.tryMoveNearest = 0;
			String res;
			try {
				boolean ret = c.tryMove(srcX, a1, nearest, dstX, srcZ, type, a7, dstZ, a9, a10, a11);
				StringBuilder sb = new StringBuilder();
				for (int i = 0; i < c.out.pos; i++) sb.append(String.format("%02x", c.out.data[i] & 0xFF));
				res = (ret ? 1 : 0) + " " + c.flagSceneTileX + " " + c.flagSceneTileZ + " " + c.tryMoveNearest + " " + (sb.length() == 0 ? "-" : sb.toString());
			} catch (Exception e) {
				res = "THROWS " + e.getClass().getSimpleName();
			}
			System.out.println(mapSeed + " " + srcX + " " + srcZ + " " + dstX + " " + dstZ + " " + (nearest ? 1 : 0) + " " + type + " " + a1 + " " + a7 + " " + a9 + " " + a10 + " " + a11 + " " + shift + " | " + res);
		}
	}
}
