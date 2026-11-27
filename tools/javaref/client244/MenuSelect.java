import jagex2.client.Client;
import jagex2.config.Component;
import jagex2.config.ObjType;
import java.lang.reflect.Field;

// MenuSelect (rev 244): runs the reference Client.useMenuOption (Client.java:9669 ff. @01f1608) for
// the two "select" actions - 188 (use an inventory obj) and 930 (select a spell) - on a Client
// allocated without its constructor, and prints the flags they leave behind.
public class MenuSelect {
	static sun.misc.Unsafe u;
	static Client mk() throws Exception {
		Client c = (Client) u.allocateInstance(Client.class);
		for (String f : new String[] { "menuAction", "menuParamA", "menuParamB", "menuParamC" }) { Field x = Client.class.getDeclaredField(f); x.setAccessible(true); x.set(c, new int[500]); }
		return c;
	}
	static String st(Client c) {
		return "objSelected=" + c.objSelected + " spellSelected=" + c.spellSelected + " redrawSidebar=" + c.redrawSidebar + " redrawSideicons=" + c.redrawSideicons + " selectedTab=" + c.selectedTab;
	}
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		u = (sun.misc.Unsafe) uf.get(null);

		ObjType.cache = new ObjType[10];
		for (int i = 0; i < 10; i++) { ObjType.cache[i] = (ObjType) u.allocateInstance(ObjType.class); ObjType.cache[i].id = -1; }
		ObjType.cache[0].id = 7; ObjType.cache[0].name = "Bucket";

		Client c = mk();
		c.spellSelected = 1; c.selectedTab = 5;
		c.menuAction[0] = 188; c.menuParamA[0] = 7; c.menuParamB[0] = 3; c.menuParamC[0] = 149;
		c.useMenuOption(0);
		System.out.println("188: " + st(c) + " objSelectedSlot=" + c.objSelectedSlot + " objSelectedInterface=" + c.objSelectedInterface + " objInterface=" + c.objInterface + " objSelectedName=" + c.objSelectedName);

		for (int mask : new int[] { 4, 16 }) {
			Component com = (Component) u.allocateInstance(Component.class);
			com.targetVerb = "Cast on"; com.targetText = "@gre@Wind Strike"; com.targetMask = mask;
			Component.types = new Component[] { null, com };
			c = mk();
			c.objSelected = 1; c.selectedTab = 5;
			c.menuAction[0] = 930; c.menuParamC[0] = 1;
			c.useMenuOption(0);
			System.out.println("930 mask " + mask + ": " + st(c) + " activeSpellId=" + c.activeSpellId + " activeSpellFlags=" + c.activeSpellFlags + " spellCaption=" + c.spellCaption);
		}
	}
}
