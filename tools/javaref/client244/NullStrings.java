import jagex2.client.Client;
import jagex2.dash3d.ClientPlayer;
import jagex2.graphics.PixFont;
import java.lang.reflect.Field;

// NullStrings (rev 244): calls the reference Client's addPlayerOptions, isFriend, addMessage,
// handleChatMouseInput and addFriend (Client.java @01f1608) on a Client allocated without its
// constructor, with the String fields that are null in Java.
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
	static Client mk() throws Exception {
		Client c = (Client) u.allocateInstance(Client.class);
		set(c, "menuOption", new String[500]);
		set(c, "menuAction", new int[500]);
		set(c, "menuParamA", new int[500]);
		set(c, "menuParamB", new int[500]);
		set(c, "menuParamC", new int[500]);
		set(c, "messageType", new int[100]);
		set(c, "messageSender", new String[100]);
		set(c, "messageText", new String[100]);
		set(c, "friendName", new String[200]);
		set(c, "friendName37", new long[200]);
		set(c, "friendWorld", new int[200]);
		set(c, "ignoreName37", new long[100]);
		c.stickyChatInterfaceId = -1;
		c.chatInterfaceId = -1;
		return c;
	}
	static ClientPlayer player(String name, int combat) {
		ClientPlayer p = new ClientPlayer();
		p.name = name;
		p.vislevel = combat;
		return p;
	}
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		u = (sun.misc.Unsafe) uf.get(null);

		Client c = mk();
		Client.localPlayer = player("Me", 3);
		c.wildernessLevel = 1;
		c.addPlayerOptions(3, 2, 1, new ClientPlayer());
		System.out.println("unnamed player: " + menu(c));
		c.menuSize = 0;
		c.addPlayerOptions(3, 2, 1, player("Bob", 10));
		System.out.println("named player: " + menu(c));

		c = mk();
		Client.localPlayer = new ClientPlayer(); // name null
		System.out.println("isFriend(null)=" + c.isFriend(null) + " isFriend(\"\")=" + c.isFriend("") + " isFriend(\"null\")=" + c.isFriend("null") + " isFriend(\"Null\")=" + c.isFriend("Null"));
		c.friendName[0] = "Null";
		c.friendCount = 1;
		System.out.println("friend named Null: isFriend(null)=" + c.isFriend(null) + " isFriend(\"null\")=" + c.isFriend("null"));
		Client.localPlayer = player("", 3);
		c.friendCount = 0;
		System.out.println("local name empty: isFriend(\"\")=" + c.isFriend(""));

		c = mk();
		Client.localPlayer = player("Me", 3);
		c.addMessage("hello", null, 2);
		c.addMessage("hi", "Bob", 2);
		System.out.println("messageSender[1]=" + c.messageSender[1] + " concat=\"" + c.messageSender[1] + ":\"");
		PixFont f = (PixFont) u.allocateInstance(PixFont.class);
		System.out.println("stringWid(null)=" + f.stringWid(null));
		c.handleChatMouseInput(0, 70); // row 0: Bob
		System.out.println("options on Bob's row: " + menu(c));
		c.menuSize = 0;
		try {
			c.handleChatMouseInput(0, 60); // row 1: the null sender
			System.out.println("options on the null row: " + menu(c));
		} catch (Exception e) {
			System.out.println("options on the null row: THROWS " + e.getClass().getSimpleName());
		}
		c.menuSize = 0;
		c.chatPublicMode = 1;
		c.handleChatMouseInput(0, 60);
		System.out.println("friends-only, y=60: " + menu(c));
		c.handleChatMouseInput(0, 70);
		System.out.println("friends-only, y=70: " + menu(c));

		c = mk();
		Client.localPlayer = new ClientPlayer();
		c.addMessage("hi", "Bob", 2);
		c.handleChatMouseInput(0, 70);
		System.out.println("local name null, Bob's row: " + menu(c));
		c.menuSize = 0;
		c.addMessage("hi", "null", 2);
		c.handleChatMouseInput(0, 70);
		System.out.println("local name null, row from \"null\": " + menu(c));
		// the crowned form concatenates: "@cr1@" + null
		c = mk();
		Client.localPlayer = player("Me", 3);
		String nul = null;
		c.addMessage("hi", "@cr1@" + nul, 2);
		c.handleChatMouseInput(0, 70);
		System.out.println("crowned null sender row: " + menu(c));

		c = mk();
		Client.localPlayer = new ClientPlayer();
		set(c, "out", new jagex2.io.Packet(new byte[100]));
		c.out.random = new jagex2.io.Isaac(new int[] { 1, 2, 3, 4 });
		c.addFriend(jagex2.datastruct.JString.toBase37("null"));
		System.out.println("addFriend(\"null\") with a null local name: friendCount=" + c.friendCount + " friendName[0]=" + c.friendName[0]);
		c = mk();
		Client.localPlayer = player("Null", 3);
		set(c, "out", new jagex2.io.Packet(new byte[100]));
		c.out.random = new jagex2.io.Isaac(new int[] { 1, 2, 3, 4 });
		c.addFriend(jagex2.datastruct.JString.toBase37("null"));
		System.out.println("addFriend(\"null\") with local name Null: friendCount=" + c.friendCount);
	}
}
