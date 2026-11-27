import jagex2.client.Client;
import jagex2.config.Component;
import jagex2.dash3d.ClientPlayer;
import java.lang.reflect.Field;
import java.util.Random;

// Script (rev 244): runs the reference Client.executeClientScript (Client.java:10966-11036 @01f1608)
// on a Client allocated without its constructor over generated interface scripts.
// State: skillLevel[i] = i*7+1, skillBaseLevel[i] = (i*5)%99+1, skillExperience[i] = 200000000-i,
// varps[0..7] = {2147483647, -2147483648, 50000000, 46875, -1, 21474837, 1073741824, 0},
// Component.types[1] = inventory {5,6,5,0} x {2147483647,10,2147483647,3}, combat level 126,
// runenergy 10000, runweight -32768.
// Output per line: "<script ints, space separated> => <result>".
public class Script {
	static void set(Object o, String f, Object v) throws Exception { Field x = Client.class.getDeclaredField(f); x.setAccessible(true); x.set(o, v); }
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		Client c = (Client) u.allocateInstance(Client.class);
		int[] sl = new int[50], sb = new int[50], sx = new int[50], vp = new int[2000];
		for (int i = 0; i < 50; i++) { sl[i] = i * 7 + 1; sb[i] = (i * 5) % 99 + 1; sx[i] = 200000000 - i; }
		int[] v = { 2147483647, -2147483648, 50000000, 46875, -1, 21474837, 1073741824, 0 };
		System.arraycopy(v, 0, vp, 0, v.length);
		set(c, "skillLevel", sl); set(c, "skillBaseLevel", sb); set(c, "skillExperience", sx); set(c, "varps", vp);
		c.runenergy = 10000; c.runweight = -32768;
		Client.localPlayer = new ClientPlayer(); Client.localPlayer.vislevel = 126;
		Component inv = (Component) u.allocateInstance(Component.class);
		inv.invSlotObjId = new int[] { 5, 6, 5, 0 }; inv.invSlotObjCount = new int[] { 2147483647, 10, 2147483647, 3 };
		Component.types = new Component[] { null, inv };
		Component com = (Component) u.allocateInstance(Component.class);
		Random r = new Random(244);
		int[][] hand = {
			{ 0 }, { 10, 1, 4, 10, 1, 4, 10, 1, 4, 0 }, { 3, 0, 3, 1, 3, 2, 3, 3, 3, 4, 3, 5, 3, 6, 3, 7, 3, 8, 3, 9, 3, 10, 0 },
			{ 7, 0, 0 }, { 7, 1, 0 }, { 7, 2, 0 }, { 7, 5, 0 }, { 7, 6, 0 }, { 7, 4, 0 }, { 5, 0, 5, 0, 0 }, { 5, 1, 5, 1, 0 }, { 5, 0, 7, 0, 5, 6, 0 },
			{ 4, 1, 4, 0 }, { 4, 1, 4, 4, 1, 4, 0 }, { 4, 1, 5, 0 }, { 4, 0, 5, 0 }, { 4, 7, 5, 0 }, { 13, 1, 31, 0 }, { 13, 1, 63, 0 }, { 13, 0, 31, 0 }, { 13, 6, 30, 0 },
			{ 13, 6, 62, 0 }, { 13, 4, 37, 0 }, { 9, 0 }, { 8, 11, 12, 0 }, { 6, 0, 0 }, { 6, 20, 0 }, { 1, 49, 0 }, { 1, 50, 0 }, { 1, -1, 0 }, { 14, 15, 99, 8, 0 }, { 8 }, { 5 } };
		for (int n = 0; n < 400; n++) {
			int[] s;
			if (n < hand.length) s = hand[n];
			else {
				int len = 1 + r.nextInt(6);
				int[] t = new int[len * 3 + 1]; int p = 0;
				for (int k = 0; k < len; k++) {
					int op = 1 + r.nextInt(13);
					t[p++] = op;
					if (op == 1 || op == 2 || op == 3) t[p++] = r.nextInt(25);
					else if (op == 6) t[p++] = r.nextInt(21);
					else if (op == 5 || op == 7) t[p++] = r.nextInt(8);
					else if (op == 4 || op == 10) { t[p++] = 1; t[p++] = 3 + r.nextInt(4); }
					else if (op == 13) { t[p++] = r.nextInt(8); t[p++] = r.nextInt(70); }
				}
				t[p++] = 0;
				s = java.util.Arrays.copyOf(t, p);
			}
			com.scripts = new int[][] { s };
			StringBuilder sb2 = new StringBuilder();
			for (int x : s) sb2.append(x).append(' ');
			System.out.println(sb2 + "=> " + c.executeClientScript(com, 0));
		}
		com.scripts = new int[][] { { 8, 0 } };
		System.out.println("# scriptId 1 of 1 => " + c.executeClientScript(com, 1));
		com.scripts = null;
		System.out.println("# scripts null => " + c.executeClientScript(com, 0));
	}
}
