import jagex2.client.Client;
import jagex2.dash3d.ClientPlayer;
import jagex2.graphics.PixFont;
import java.lang.reflect.Field;

// NullStrings
//
// Calls the reference Client's addPlayerOptions, isFriend, addChat and
// addChatOptions (Client.java @6834c72) on a Client allocated without its
// constructor, with the String fields that are null in Java: a player whose
// appearance has not arrived (name == null), a null chat username, a
// server-set EMPTY player option.
public class NullStrings {
	static sun.misc.Unsafe u;
	static void set(Object o, String f, Object v) throws Exception {
		Field fld = Client.class.getDeclaredField(f);
		fld.setAccessible(true);
		fld.set(o, v);
	}
	static String menu(Client c) {
		StringBuilder sb = new StringBuilder();
		for (int i = 0; i < c.menuNumEntries; i++) sb.append("[" + c.menuAction[i] + " " + c.menuOption[i] + "]");
		return sb.length() == 0 ? "(none)" : sb.toString();
	}
	static Client client() throws Exception {
		Client c = (Client) u.allocateInstance(Client.class);
		set(c, "menuOption", new String[500]);
		set(c, "menuAction", new int[500]);
		set(c, "menuParamA", new int[500]);
		set(c, "menuParamB", new int[500]);
		set(c, "menuParamC", new int[500]);
		set(c, "playerOp", new String[5]);
		set(c, "playerOpPriority", new boolean[5]);
		set(c, "chatType", new int[100]);
		set(c, "chatUsername", new String[100]);
		set(c, "chatText", new String[100]);
		set(c, "friendUsername", new String[200]);
		c.tutComId = -1;
		c.chatComId = -1;
		return c;
	}
	static ClientPlayer player(String name, int combat) {
		ClientPlayer p = new ClientPlayer();
		p.name = name;
		p.combatLevel = combat;
		return p;
	}
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		u = (sun.misc.Unsafe) uf.get(null);

		// (a) a player without a name
		Client c = client();
		Client.localPlayer = player("Me", 3);
		c.playerOp[0] = "Follow";
		c.playerOp[2] = "Attack";
		c.addPlayerOptions(3, new ClientPlayer(), 1, 2);
		System.out.println("unnamed player, level: " + menu(c));
		c.menuNumEntries = 0;
		ClientPlayer sk = new ClientPlayer();
		sk.skillLevel = 77;
		c.addPlayerOptions(3, sk, 1, 2);
		System.out.println("unnamed player, skill: " + menu(c));
		c.menuNumEntries = 0;
		c.addPlayerOptions(3, player("Bob", 10), 1, 2);
		System.out.println("named player: " + menu(c));

		// (c) empty and "null" player options
		c = client();
		c.playerOp[0] = "";
		c.playerOpPriority[0] = true;
		c.playerOp[1] = "Trade with";
		c.addPlayerOptions(3, player("Bob", 10), 1, 2);
		System.out.println("empty option in slot 0: " + menu(c));

		// isFriend with null names
		c = client();
		Client.localPlayer = new ClientPlayer(); // name null
		System.out.println("isFriend(null)=" + c.isFriend(null) + " isFriend(\"\")=" + c.isFriend("") + " isFriend(\"null\")=" + c.isFriend("null") + " isFriend(\"Null\")=" + c.isFriend("Null"));
		c.friendUsername[0] = "Null";
		c.friendCount = 1;
		System.out.println("friend named Null: isFriend(null)=" + c.isFriend(null) + " isFriend(\"null\")=" + c.isFriend("null"));
		Client.localPlayer = player("", 3);
		c.friendCount = 0;
		System.out.println("local name empty: isFriend(\"\")=" + c.isFriend(""));

		// chat line with a null username
		c = client();
		Client.localPlayer = player("Me", 3);
		c.addChat(2, "hello", null);
		c.addChat(2, "hi", "Bob");
		System.out.println("chatUsername[1]=" + c.chatUsername[1] + " concat=\"" + c.chatUsername[1] + ":\"");
		PixFont f = (PixFont) u.allocateInstance(PixFont.class);
		System.out.println("stringWidTag(null)=" + f.stringWidTag(null));
		c.addChatOptions(0, 70); // row 0: Bob
		System.out.println("options on Bob's row: " + menu(c));
		c.menuNumEntries = 0;
		try {
			c.addChatOptions(0, 60); // row 1: the null username
			System.out.println("options on the null row: " + menu(c));
		} catch (Exception e) {
			System.out.println("options on the null row: THROWS " + e.getClass().getSimpleName());
		}
		// local name null: equals(null) is false, so own-name lines get options
		c = client();
		Client.localPlayer = new ClientPlayer();
		c.addChat(2, "hi", "Bob");
		c.addChatOptions(0, 70);
		System.out.println("local name null, Bob's row: " + menu(c));
	}
}
