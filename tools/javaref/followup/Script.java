import jagex2.client.Client;
import jagex2.config.IfType;
import jagex2.config.ObjType;
import jagex2.config.VarBitType;
import jagex2.dash3d.ClientPlayer;
import java.lang.reflect.Field;

// Script (rev-254)
//
// Runs the reference Client's getIfVar, getIntString and getIfActive
// (Client.java:9783-9909, 9751-9753, 9756-9780 @2e62978) on a Client allocated
// without its constructor, for interface scripts whose 32-bit arithmetic wraps.
// One line per case: name | script ints | getIfVar | getIntString | getIfActive
// with comparator 2 and operand 0 (i.e. "value < 0").
//
// Fixed state: statXP[i] = 200000000, statEffectiveLevel[i] = statBaseLevel[i]
// = 99 for i < 25; varps = {30000000, 2000000000, 2, -5, -2147483648, 21474837,
// 7, 65536, 3}; runenergy = runweight = 2000000000; combat level 126; local
// player at (384, 640) with scene base (3200, 3400); IfType.list[0] holds objs
// {7, 7, 9} with counts {2147483647, 1, 5}; objs 6..9 are non-members;
// varbit 0 = bits 0..31 of varp 3, varbit 1 = bits 2..5 of varp 6.
//
//	javac -nowarn -d <classes> $(find <Client-Java>/src/main/java -name '*.java')
//	javac -nowarn -cp <classes> -d <classes> tools/javaref/followup/Script.java
//	java -Djava.awt.headless=true -cp <classes> Script
public class Script {
	static void set(Object o, String f, Object v) throws Exception {
		Field fld = Client.class.getDeclaredField(f);
		fld.setAccessible(true);
		fld.set(o, v);
	}
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		Client c = (Client) u.allocateInstance(Client.class);
		set(c, "statEffectiveLevel", new int[50]);
		set(c, "statBaseLevel", new int[50]);
		set(c, "statXP", new int[50]);
		set(c, "varps", new int[2000]);
		for (int i = 0; i < 25; i++) {
			c.statXP[i] = 200000000;
			c.statEffectiveLevel[i] = 99;
			c.statBaseLevel[i] = 99;
		}
		int[] varps = { 30000000, 2000000000, 2, -5, -2147483648, 21474837, 7, 65536, 3 };
		System.arraycopy(varps, 0, c.varps, 0, varps.length);
		c.runenergy = 2000000000;
		c.runweight = 2000000000;
		Client.localPlayer = new ClientPlayer();
		Client.localPlayer.combatLevel = 126;
		Client.localPlayer.x = 384;
		Client.localPlayer.z = 640;
		c.sceneBaseTileX = 3200;
		c.sceneBaseTileZ = 3400;
		IfType inv = (IfType) u.allocateInstance(IfType.class);
		inv.linkObjType = new int[] { 7, 7, 9 };
		inv.linkObjCount = new int[] { 2147483647, 1, 5 };
		IfType.list = new IfType[] { inv };
		ObjType.count = 100;
		ObjType.cache = new ObjType[10];
		for (int i = 0; i < 10; i++) {
			ObjType.cache[i] = new ObjType();
			ObjType.cache[i].id = i < 4 ? 6 + i : -1;
		}
		VarBitType v0 = new VarBitType();
		v0.basevar = 3; v0.startbit = 0; v0.endbit = 31;
		VarBitType v1 = new VarBitType();
		v1.basevar = 6; v1.startbit = 2; v1.endbit = 5;
		VarBitType.list = new VarBitType[] { v0, v1 };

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
			{ "op4 obj 6 then halve", new int[] { 4, 0, 6, 16, 20, 2, 0 } },
			{ "op10 once", new int[] { 10, 0, 6, 0 } },
			{ "op10 twice", new int[] { 10, 0, 6, 10, 0, 8, 0 } },
			{ "op10 three times", new int[] { 10, 0, 6, 10, 0, 8, 10, 0, 6, 0 } },
			{ "op11 + op12", new int[] { 11, 12, 0 } },
			{ "sum wraps then divide by 2", new int[] { 5, 1, 5, 1, 16, 20, 2, 0 } },
			{ "sum wraps then times 3", new int[] { 5, 1, 5, 1, 17, 20, 3, 0 } },
			{ "2e9 times 2e9", new int[] { 5, 1, 17, 5, 1, 0 } },
			{ "65536 times 65536", new int[] { 5, 7, 17, 5, 7, 0 } },
			{ "minus 2e9 minus 2e9", new int[] { 15, 5, 1, 15, 5, 1, 0 } },
			{ "MIN divided by -1", new int[] { 5, 4, 16, 20, -1, 0 } },
			{ "MIN minus 1", new int[] { 5, 4, 15, 20, 1, 0 } },
			{ "divide by zero is skipped", new int[] { 20, 9, 16, 20, 0, 0 } },
			{ "-7 divided by 2", new int[] { 20, -7, 16, 20, 2, 0 } },
			{ "op13 varp 2 bit 1", new int[] { 13, 2, 1, 0 } },
			{ "op13 varp 2 bit 33", new int[] { 13, 2, 33, 0 } },
			{ "op13 varp 2 bit 65", new int[] { 13, 2, 65, 0 } },
			{ "op13 varp 2 bit -31", new int[] { 13, 2, -31, 0 } },
			{ "op13 varp MIN bit 31", new int[] { 13, 4, 31, 0 } },
			{ "op13 varp MIN bit 63", new int[] { 13, 4, 63, 0 } },
			{ "op13 varp -5 bit 40", new int[] { 13, 3, 40, 0 } },
			{ "op14 full-width varbit of -5", new int[] { 14, 0, 0 } },
			{ "op14 bits 2..5 of 7", new int[] { 14, 1, 0 } },
			{ "op9 total level + op8 combat", new int[] { 9, 8, 0 } },
			{ "op6 level xp", new int[] { 6, 0, 0 } },
			{ "op18 + op19 world tile", new int[] { 18, 19, 0 } },
			{ "runs off the end", new int[] { 5, 1 } },
			{ "bad varp index", new int[] { 5, 5000, 0 } },
		};
		for (int i = 0; i < cases.length; i++) {
			IfType one = (IfType) u.allocateInstance(IfType.class);
			one.scripts = new int[][] { (int[]) cases[i][1] };
			one.scriptComparator = new int[] { 2 };
			one.scriptOperand = new int[] { 0 };
			int v = c.getIfVar(0, one);
			System.out.println(cases[i][0] + " | " + java.util.Arrays.toString((int[]) cases[i][1]) + " | " + v + " | " + c.getIntString(v) + " | " + c.getIfActive(one));
			if (i == 0) System.out.println("out of range script index: " + c.getIfVar(1, one));
		}
	}
}
