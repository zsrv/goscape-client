import jagex2.client.Client;
import jagex2.dash3d.ClientPlayer;
import jagex2.graphics.PixFont;
import java.lang.reflect.Field;

// NullStrings
//
// Calls the reference Client's addPlayerOptions, isFriend, addChat and
// handleChatMouseInput (Client.java @2e62978, rev-254) on a Client allocated
// without its constructor, with the String fields that are null in Java: a
// player whose appearance has not arrived (name == null), a null chat sender,
// a server-set EMPTY player option.
//
//	javac -nowarn -d <classes> $(find <Client-Java>/src/main/java -name '*.java')
//	javac -nowarn -cp <classes> -d <classes> tools/javaref/followup/NullStrings.java
//	java -cp <classes> NullStrings
public class NullStrings {
	static sun.misc.Unsafe u;
	static void set(Object o, String f, Object v) throws Exception {
		Field fld = Client.class.getDeclaredField(f);
		fld.setAccessible(true);
		fld.set(o, v);
	}
	static String menu(Client c) {
		StringBuilder sb = new StringBuilder();
		for (int i = 0; i < c.menuSize; i++) sb.append("[" + c.menuAction[i] + " " + c.menuOption[i] + "]");
		return sb.length() == 0 ? "(none)" : sb.toString();
	}
	static Client client() throws Exception {
		Client c = (Client) u.allocateInstance(Client.class);
		set(c, "menuOption", new String[500]);
		set(c, "menuAction", new int[500]);
		set(c, "menuParamA", new int[500]);
		set(c, "menuParamB", new int[500]);
		set(c, "menuParamC", new int[500]);
		set(c, "playerOptions", new String[5]);
		set(c, "playerOptionsPushDown", new boolean[5]);
		set(c, "messageType", new int[100]);
		set(c, "messageSender", new String[100]);
		set(c, "messageText", new String[100]);
		set(c, "friendName", new String[200]);
		c.tutLayerId = -1;
		c.chatLayerId = -1;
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
		c.playerOptions[0] = "Follow";
		c.playerOptions[2] = "Attack";
		c.addPlayerOptions(1, 2, 3, new ClientPlayer());
		System.out.println("unnamed player, level: " + menu(c));
		c.menuSize = 0;
		c.addPlayerOptions(1, 2, 3, player("Bob", 10));
		System.out.println("named player: " + menu(c));

		// (c) empty and "null" player options
		c = client();
		c.playerOptions[0] = "";
		c.playerOptionsPushDown[0] = true;
		c.playerOptions[1] = "Trade with";
		c.addPlayerOptions(1, 2, 3, player("Bob", 10));
		System.out.println("empty option in slot 0: " + menu(c));

		// isFriend with null names
		c = client();
		Client.localPlayer = new ClientPlayer(); // name null
		System.out.println("isFriend(null)=" + c.isFriend(null) + " isFriend(\"\")=" + c.isFriend("") + " isFriend(\"null\")=" + c.isFriend("null") + " isFriend(\"Null\")=" + c.isFriend("Null"));
		c.friendName[0] = "Null";
		c.friendCount = 1;
		System.out.println("friend named Null: isFriend(null)=" + c.isFriend(null) + " isFriend(\"null\")=" + c.isFriend("null"));
		Client.localPlayer = player("", 3);
		c.friendCount = 0;
		System.out.println("local name empty: isFriend(\"\")=" + c.isFriend(""));

		// chat line with a null sender
		c = client();
		Client.localPlayer = player("Me", 3);
		c.addChat(null, 2, "hello");
		c.addChat("Bob", 2, "hi");
		System.out.println("messageSender[1]=" + c.messageSender[1] + " concat=\"" + c.messageSender[1] + ":\"");
		PixFont f = (PixFont) u.allocateInstance(PixFont.class);
		System.out.println("stringWid(null)=" + f.stringWid(null));
		c.handleChatMouseInput(70, 0); // row 0: Bob
		System.out.println("options on Bob's row: " + menu(c));
		c.menuSize = 0;
		try {
			c.handleChatMouseInput(60, 0); // row 1: the null sender
			System.out.println("options on the null row: " + menu(c));
		} catch (Exception e) {
			System.out.println("options on the null row: THROWS " + e.getClass().getSimpleName());
		}
		// local name null: equals(null) is false, so own-name lines get options
		c = client();
		Client.localPlayer = new ClientPlayer();
		c.addChat("Bob", 2, "hi");
		c.handleChatMouseInput(70, 0);
		System.out.println("local name null, Bob's row: " + menu(c));
	}
}
