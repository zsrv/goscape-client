import jagex2.client.Client;
import jagex2.config.Component;
import jagex2.dash3d.ClientPlayer;
import java.lang.reflect.Field;

// Script (rev 245.2)
//
// Calls the reference client's unmodified executeClientScript, getIntString and
// executeInterfaceScript (Client.java:10345-10421, 10313-10315, 10318-10342 @176a85f)
// for scripts whose 32-bit arithmetic wraps.
// Each case: name, then script ints. Fixed state: skillExperience[i] = 200000000 for i < 21,
// skillLevel[i] = skillBaseLevel[i] = 99, varps[0] = 30000000, varps[1] = 2000000000,
// varps[2] = 2, varps[3] = -5, varps[4] = -2147483648, varps[5] = 21474837,
// runenergy = runweight = 2000000000, combat level 126,
// Component.types[0].invSlotObjId = {7, 7, 9}, invSlotObjCount = {2147483647, 1, 5}.
//
// Run with -Djava.awt.headless=false: Client is an Applet.
public class Script {
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		Client c = new Client();
		for (int i = 0; i < 21; i++) {
			c.skillExperience[i] = 200000000;
			c.skillLevel[i] = 99;
			c.skillBaseLevel[i] = 99;
		}
		c.varps[0] = 30000000;
		c.varps[1] = 2000000000;
		c.varps[2] = 2;
		c.varps[3] = -5;
		c.varps[4] = -2147483648;
		c.varps[5] = 21474837;
		c.runenergy = 2000000000;
		c.runweight = 2000000000;
		Client.localPlayer = new ClientPlayer();
		Client.localPlayer.vislevel = 126;
		Component inv = (Component) u.allocateInstance(Component.class);
		inv.invSlotObjId = new int[] { 7, 7, 9 };
		inv.invSlotObjCount = new int[] { 2147483647, 1, 5 };
		Component.types = new Component[] { inv };

		Object[][] cases = {
			{ "op7 varp 30000000", new int[] { 7, 0, 0 } },
			{ "op7 varp 21474837", new int[] { 7, 5, 0 } },
			{ "op7 varp -5", new int[] { 7, 3, 0 } },
			{ "op7 varp MIN", new int[] { 7, 4, 0 } },
			{ "op5 varp 2e9 twice", new int[] { 5, 1, 5, 1, 0 } },
			{ "op5 varp 2e9 three times", new int[] { 5, 1, 5, 1, 5, 1, 0 } },
			{ "op3 xp of 11 skills", new int[] { 3, 0, 3, 1, 3, 2, 3, 3, 3, 4, 3, 5, 3, 6, 3, 7, 3, 8, 3, 9, 3, 10, 0 } },
			{ "op3 xp of 10 skills", new int[] { 3, 0, 3, 1, 3, 2, 3, 3, 3, 4, 3, 5, 3, 6, 3, 7, 3, 8, 3, 9, 0 } },
			{ "op4 inv count of obj 6", new int[] { 4, 0, 6, 0 } },
			{ "op4 inv count of obj 8", new int[] { 4, 0, 8, 0 } },
			{ "op10 once", new int[] { 10, 0, 6, 0 } },
			{ "op10 twice", new int[] { 10, 0, 6, 10, 0, 8, 0 } },
			{ "op10 three times", new int[] { 10, 0, 6, 10, 0, 8, 10, 0, 6, 0 } },
			{ "op11 + op12", new int[] { 11, 12, 0 } },
			{ "op13 varp 2 bit 1", new int[] { 13, 2, 1, 0 } },
			{ "op13 varp 2 bit 33", new int[] { 13, 2, 33, 0 } },
			{ "op13 varp 2 bit 65", new int[] { 13, 2, 65, 0 } },
			{ "op13 varp 2 bit -31", new int[] { 13, 2, -31, 0 } },
			{ "op13 varp MIN bit 31", new int[] { 13, 4, 31, 0 } },
			{ "op13 varp MIN bit 63", new int[] { 13, 4, 63, 0 } },
			{ "op13 varp -5 bit 40", new int[] { 13, 3, 40, 0 } },
			{ "op9 total level + op8 combat", new int[] { 9, 8, 0 } },
			{ "op6 level xp", new int[] { 6, 0, 0 } },
			{ "runs off the end", new int[] { 5, 1 } },
			{ "bad varp index", new int[] { 5, 5000, 0 } },
		};
		Component comp = (Component) u.allocateInstance(Component.class);
		comp.scripts = new int[cases.length][];
		comp.scriptComparator = new int[1];
		comp.scriptOperand = new int[1];
		for (int i = 0; i < cases.length; i++) comp.scripts[i] = (int[]) cases[i][1];
		for (int i = 0; i < cases.length; i++) {
			int v = c.executeClientScript(comp, i);
			// executeInterfaceScript evaluates scripts[0] against the operand: test "value < 0" via comparator 2 (>= fails)
			Component one = (Component) u.allocateInstance(Component.class);
			one.scripts = new int[][] { (int[]) cases[i][1] };
			one.scriptComparator = new int[] { 2 };
			one.scriptOperand = new int[] { 0 };
			System.out.println(cases[i][0] + " | " + java.util.Arrays.toString((int[]) cases[i][1]) + " | " + v + " | " + c.getIntString(v) + " | lessThanZero=" + c.executeInterfaceScript(one));
		}
		System.out.println("out of range script index: " + c.executeClientScript(comp, cases.length));
	}
}
