import deob.client;
import jagex2.dash3d.entity.PlayerEntity;
import jagex2.graphics.PixFont;
import java.lang.reflect.Field;

// NullStrings (rev 225)
//
// Calls the reference client's addPlayerOptions, isFriend, addMessage,
// handleChatMouseInput and addFriend (deob/client.java @cc3781d) on a client
// allocated without its constructor, with the String fields that are null in
// Java: a player whose appearance has not arrived (name == null) and a null
// chat sender.
public class NullStrings {
	static sun.misc.Unsafe u;
	static void set(Object o, String f, Object v) throws Exception {
		Field fld = client.class.getDeclaredField(f);
		fld.setAccessible(true);
		fld.set(o, v);
	}
	static String menu(client c) {
		StringBuilder sb = new StringBuilder();
		for (int i = 0; i < c.menuSize; i++) sb.append("[" + c.menuAction[i] + " " + c.menuOption[i] + "]");
		return sb.length() == 0 ? "(none)" : sb.toString();
	}
	static client mk() throws Exception {
		client c = (client) u.allocateInstance(client.class);
		set(c, "menuOption", new String[500]);
		set(c, "menuAction", new int[500]);
		set(c, "menuParamA", new int[500]);
		set(c, "menuParamB", new int[500]);
		set(c, "menuParamC", new int[500]);
		set(c, "messageType", new int[100]);
		set(c, "messageSender", new String[100]);
		set(c, "messageText", new String[100]);
		set(c, "friendName", new String[100]);
		set(c, "friendName37", new long[100]);
		set(c, "friendWorld", new int[100]);
		set(c, "ignoreName37", new long[100]);
		c.stickyChatInterfaceId = -1;
		c.chatInterfaceId = -1;
		return c;
	}
	static PlayerEntity player(String name, int combat) {
		PlayerEntity p = new PlayerEntity();
		p.name = name;
		p.combatLevel = combat;
		return p;
	}
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		u = (sun.misc.Unsafe) uf.get(null);

		// a player without a name
		client c = mk();
		c.localPlayer = player("Me", 3);
		c.wildernessLevel = 1;
		c.addPlayerOptions(3, 2, new PlayerEntity(), 1);
		System.out.println("unnamed player: " + menu(c));
		c.menuSize = 0;
		c.addPlayerOptions(3, 2, player("Bob", 10), 1);
		System.out.println("named player: " + menu(c));

		// isFriend with null names
		c = mk();
		c.localPlayer = new PlayerEntity(); // name null
		System.out.println("isFriend(null)=" + c.isFriend(null) + " isFriend(\"\")=" + c.isFriend("") + " isFriend(\"null\")=" + c.isFriend("null") + " isFriend(\"Null\")=" + c.isFriend("Null"));
		c.friendName[0] = "Null";
		c.friendCount = 1;
		System.out.println("friend named Null: isFriend(null)=" + c.isFriend(null) + " isFriend(\"null\")=" + c.isFriend("null"));
		c.localPlayer = player("", 3);
		c.friendCount = 0;
		System.out.println("local name empty: isFriend(\"\")=" + c.isFriend(""));

		// chat line with a null sender
		c = mk();
		c.localPlayer = player("Me", 3);
		c.addMessage(2, "hello", null);
		c.addMessage(2, "hi", "Bob");
		System.out.println("messageSender[1]=" + c.messageSender[1] + " concat=\"" + c.messageSender[1] + ":\"");
		PixFont f = (PixFont) u.allocateInstance(PixFont.class);
		System.out.println("stringWidth(null)=" + f.stringWidth(null));
		c.handleChatMouseInput(70, 0); // row 0: Bob
		System.out.println("options on Bob's row: " + menu(c));
		c.menuSize = 0;
		try {
			c.handleChatMouseInput(60, 0); // row 1: the null sender
			System.out.println("options on the null row: " + menu(c));
		} catch (Exception e) {
			System.out.println("options on the null row: THROWS " + e.getClass().getSimpleName());
		}
		// friends-only public chat: isFriend(null) hides the row, so the mouse never reaches equals()
		c.menuSize = 0;
		c.publicChatSetting = 1;
		c.handleChatMouseInput(60, 0);
		System.out.println("friends-only, y=60: " + menu(c));
		c.handleChatMouseInput(70, 0);
		System.out.println("friends-only, y=70: " + menu(c));

		// local name null: equals(null) is false, so every row gets options
		c = mk();
		c.localPlayer = new PlayerEntity();
		c.addMessage(2, "hi", "Bob");
		c.handleChatMouseInput(70, 0);
		System.out.println("local name null, Bob's row: " + menu(c));
		c.menuSize = 0;
		c.addMessage(2, "hi", "null");
		c.handleChatMouseInput(70, 0);
		System.out.println("local name null, row from \"null\": " + menu(c));

		// addFriend: "Null".equals(null) is false
		c = mk();
		c.localPlayer = new PlayerEntity();
		set(c, "out", new jagex2.io.Packet(new byte[100]));
		c.out.random = new jagex2.io.Isaac(new int[] { 1, 2, 3, 4 });
		c.addFriend(jagex2.datastruct.JString.toBase37("null"));
		System.out.println("addFriend(\"null\") with a null local name: friendCount=" + c.friendCount + " friendName[0]=" + c.friendName[0]);
		c = mk();
		c.localPlayer = player("Null", 3);
		set(c, "out", new jagex2.io.Packet(new byte[100]));
		c.out.random = new jagex2.io.Isaac(new int[] { 1, 2, 3, 4 });
		c.addFriend(jagex2.datastruct.JString.toBase37("null"));
		System.out.println("addFriend(\"null\") with local name Null: friendCount=" + c.friendCount);
	}
}
