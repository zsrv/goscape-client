import jagex2.client.Client;
import java.lang.reflect.Field;

// TabInput (rev 244): runs the reference Client.handleTabInput (Client.java:4210-4283 @01f1608) for
// a click on every x in 530..769 at a set of y values, all 14 tabs present. Output, one line per y:
// "<y> <run-length list of selectedTab over x = 530..769 as tab*count>", tab 99 = no tab hit.
// A second block masks tab 1 and tab 8 (tabInterfaceId = -1) to show the fall-through.
public class TabInput {
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		Client c = (Client) u.allocateInstance(Client.class);
		Field fo = Client.class.getDeclaredField("out"); fo.setAccessible(true);
		jagex2.io.Packet out = new jagex2.io.Packet(new byte[5000]);
		out.random = new jagex2.io.Isaac(new int[] { 1, 2, 3, 4 });
		fo.set(c, out);
		for (int pass = 0; pass < 2; pass++) {
			c.tabInterfaceId = new int[15];
			if (pass == 1) { c.tabInterfaceId[1] = -1; c.tabInterfaceId[8] = -1; }
			for (int y : new int[] { 167, 168, 169, 180, 202, 203, 204, 205, 465, 466, 467, 480, 501, 502, 503 }) {
				StringBuilder sb = new StringBuilder(pass + " " + y);
				int prev = -2, n = 0;
				for (int x = 530; x < 770; x++) {
					out.pos = 0;
					c.selectedTab = 99;
					c.mouseClickButton = 1; c.mouseClickX = x; c.mouseClickY = y;
					c.handleTabInput();
					if (c.selectedTab != prev) { if (n > 0) sb.append(' ').append(prev).append('*').append(n); prev = c.selectedTab; n = 0; }
					n++;
				}
				sb.append(' ').append(prev).append('*').append(n);
				System.out.println(sb);
			}
		}
	}
}
