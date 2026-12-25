import jagex2.client.Client;
import jagex2.client.GameShell;
import jagex2.dash3d.ClientPlayer;
import sign.signlink;
import java.io.*;
import java.lang.reflect.Field;

// OrbitHeight [<out>]
//
// Two runs of the unmodified Client, allocated without its constructor.
//  1. getAvH (Client.java:5819-5834 @6834c72) over a formula-filled height
//     map, for points inside and outside the 104x104 scene: a tile outside
//     it has height 0 (3808-3810). "<level> <sceneX> <sceneZ> <result>",
//     written to <out> (standard output without it).
//  2. followCamera (Client.java:10081-10151) made to throw inside its try
//     block (there is no height map): the catch reports "glfc_ex ..." through
//     signlink.reporterror and throws RuntimeException("eek"). signlink is
//     marked active and a thread stands in for its request loop, so that
//     reporterror prints its line and its doomed request returns.
public class OrbitHeight {
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		PrintStream std = System.out;
		PrintStream out = a.length > 0 ? new PrintStream(new FileOutputStream(a[0])) : std;

		Client c = (Client) u.allocateInstance(Client.class);
		int[][][] h = new int[4][105][105];
		byte[][][] f = new byte[4][104][104];
		for (int l = 0; l < 4; l++) for (int x = 0; x < 105; x++) for (int z = 0; z < 105; z++) {
			h[l][x][z] = -((x * 37 + z * 91 + l * 113) % 480) * 8;
			if (x < 104 && z < 104) f[l][x][z] = (byte) (((x + 2 * z) % 7 == 0) ? 2 : 0);
		}
		c.groundh = h;
		c.mapl = f;
		int[][] pts = { { 0, 0 }, { 64, 64 }, { 6464, 6464 }, { 13311, 13311 }, { 13311, 0 }, { 0, 13311 }, { 900, 1795 }, { 127, 128 }, { 5000, 9999 },
			{ -1, 64 }, { 64, -1 }, { -128, -128 }, { 13312, 64 }, { 64, 13312 }, { 13440, 13440 }, { -100000, 5 }, { 5, 2000000 }, { 13312, -1 } };
		out.println("# Client.getAvH (Client.java:5819-5834 @6834c72) RUN on the reference Client class");
		out.println("# (tools/javaref/followup/OrbitHeight.java); height map h[l][x][z] = -((x*37 + z*91 + l*113) % 480) * 8,");
		out.println("# bridge flag (mapl value 2) set on every level where (x + 2*z) % 7 == 0.");
		out.println("# level sceneX sceneZ result");
		for (int l = 0; l < 4; l++) for (int[] p : pts) out.println(l + " " + p[0] + " " + p[1] + " " + c.getAvH(p[1], p[0], l));
		out.flush();

		c = (Client) u.allocateInstance(Client.class);
		u.putObject(c, u.objectFieldOffset(GameShell.class.getDeclaredField("keyHeld")), new int[128]);
		Client.localPlayer = new ClientPlayer();
		Client.localPlayer.x = 6464;
		Client.localPlayer.z = 6528;
		c.orbitCameraX = 6400;
		c.orbitCameraZ = 6500;
		c.mapBuildCentreZoneX = 400;
		c.mapBuildCentreZoneZ = 401;
		c.mapBuildBaseX = 3152;
		c.mapBuildBaseZ = 3160;
		signlink.active = true;
		Thread t = new Thread(() -> { while (true) { if (signlink.urlreq != null) signlink.urlreq = null; try { Thread.sleep(5); } catch (Exception e) { } } });
		t.setDaemon(true);
		t.start();
		ByteArrayOutputStream printed = new ByteArrayOutputStream();
		System.setOut(new PrintStream(printed, true));
		String left;
		try {
			c.followCamera(); // groundh is null: NullPointerException inside the try
			left = "returned";
		} catch (Throwable e) {
			left = "threw " + e.getClass().getName() + ": " + e.getMessage();
		}
		System.setOut(std);
		std.println("followCamera printed [" + printed.toString().trim() + "] and " + left);
	}
}
