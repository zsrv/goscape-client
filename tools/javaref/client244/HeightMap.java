import jagex2.client.Client;
import java.lang.reflect.Field;

// HeightMap (rev 244): calls the reference Client.getHeightmapY (Client.java:6486-6504 @01f1608) on a
// Client allocated without its constructor, over a formula-filled height map, for in-scene and
// out-of-scene coordinates. Output: "<level> <sceneX> <sceneZ> <result>".
public class HeightMap {
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		Client c = (Client) u.allocateInstance(Client.class);
		int[][][] h = new int[4][105][105];
		byte[][][] f = new byte[4][104][104];
		for (int l = 0; l < 4; l++) for (int x = 0; x < 105; x++) for (int z = 0; z < 105; z++) {
			h[l][x][z] = -((x * 37 + z * 91 + l * 113) % 480) * 8;
			if (x < 104 && z < 104) f[l][x][z] = (byte) (((x + 2 * z) % 7 == 0) ? 2 : 0);
		}
		Field fh = Client.class.getDeclaredField("levelHeightmap"); fh.setAccessible(true); fh.set(c, h);
		Field ff = Client.class.getDeclaredField("levelTileFlags"); ff.setAccessible(true); ff.set(c, f);
		int[][] pts = { { 0, 0 }, { 64, 64 }, { 6464, 6464 }, { 13311, 13311 }, { 13311, 0 }, { 0, 13311 }, { 900, 1795 }, { 127, 128 }, { 5000, 9999 },
			{ -1, 64 }, { 64, -1 }, { -128, -128 }, { 13312, 64 }, { 64, 13312 }, { 13440, 13440 }, { -100000, 5 }, { 5, 2000000 }, { 13312, -1 } };
		for (int l = 0; l < 4; l++) for (int[] p : pts) System.out.println(l + " " + p[0] + " " + p[1] + " " + c.getHeightmapY(p[1], l, p[0]));
	}
}
