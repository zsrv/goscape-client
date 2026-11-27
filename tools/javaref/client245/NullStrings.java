import jagex2.client.Client;
import jagex2.dash3d.ClientPlayer;
import jagex2.datastruct.JString;
import jagex2.graphics.PixFont;
import jagex2.io.Isaac;
import java.lang.reflect.Field;

// NullStrings (rev 245.2)
//
// Calls the reference client's unmodified addPlayerOptions, isFriend,
// addMessage, handleChatMouseInput and addFriend (jagex2/client/Client.java
// @176a85f) with the String fields that are null in Java: a player whose
// appearance has not arrived (name == null) and a null chat sender.
//
// Run with -Djava.awt.headless=false: Client is an Applet.
public class NullStrings {
	static sun.misc.Unsafe u;

	static String menu(Client c) {
		StringBuilder sb = new StringBuilder();
		for (int i = 0; i < c.menuSize; i++) {
			sb.append("[" + c.menuAction[i] + " " + c.menuOption[i] + " a=" + c.menuParamA[i] + " b=" + c.menuParamB[i] + " c=" + c.menuParamC[i] + "]");
		}
		return sb.length() == 0 ? "(none)" : sb.toString();
	}

	static Client mk() throws Exception {
		Client c = new Client();
		c.fontPlain12 = (PixFont) u.allocateInstance(PixFont.class);
		c.fontPlain12.drawWidth = new int[256];
		c.out.random = new Isaac(new int[] { 1, 2, 3, 4 });
		return c;
	}

	static ClientPlayer player(String name, int level) {
		ClientPlayer p = new ClientPlayer();
		p.name = name;
		p.vislevel = level;
		return p;
	}

	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		u = (sun.misc.Unsafe) uf.get(null);

		// a player without a name
		Client c = mk();
		Client.localPlayer = player("Me", 3);
		c.wildernessLevel = 1;
		c.addPlayerOptions(new ClientPlayer(), 1, 2, 3);
		System.out.println("unnamed player: " + menu(c));
		c.menuSize = 0;
		c.addPlayerOptions(player("Bob", 10), 1, 2, 3);
		System.out.println("named player: " + menu(c));

		// isFriend with null names
		c = mk();
		Client.localPlayer = new ClientPlayer(); // name null
		System.out.println("isFriend(null)=" + c.isFriend(null) + " isFriend(\"\")=" + c.isFriend("") + " isFriend(\"null\")=" + c.isFriend("null") + " isFriend(\"Null\")=" + c.isFriend("Null"));
		c.friendName[0] = "Null";
		c.friendCount = 1;
		System.out.println("friend named Null: isFriend(null)=" + c.isFriend(null) + " isFriend(\"null\")=" + c.isFriend("null"));
		Client.localPlayer = player("", 3);
		c.friendCount = 0;
		System.out.println("local name empty: isFriend(\"\")=" + c.isFriend(""));

		// chat line with a null sender
		c = mk();
		Client.localPlayer = player("Me", 3);
		c.addMessage(null, 2, "hello");
		c.addMessage("Bob", 2, "hi");
		System.out.println("messageSender[1]=" + c.messageSender[1] + " concat=\"" + c.messageSender[1] + ":\" stringWid(null)=" + c.fontPlain12.stringWid(null));
		c.handleChatMouseInput(0, 70); // row 0: Bob
		System.out.println("options on Bob's row: " + menu(c));
		c.menuSize = 0;
		try {
			c.handleChatMouseInput(0, 60); // row 1: the null sender
			System.out.println("options on the null row: " + menu(c));
		} catch (Exception e) {
			System.out.println("options on the null row: THROWS " + e.getClass().getSimpleName() + " at Client.java:" + e.getStackTrace()[0].getLineNumber());
		}
		// friends-only public chat: isFriend(null) hides the row, so the mouse never reaches equals()
		c.menuSize = 0;
		c.chatPublicMode = 1;
		c.handleChatMouseInput(0, 60);
		System.out.println("friends-only, y=60: " + menu(c));
		c.handleChatMouseInput(0, 70);
		System.out.println("friends-only, y=70: " + menu(c));

		// local name null: equals(null) is false, so every row gets options
		c = mk();
		Client.localPlayer = new ClientPlayer();
		c.addMessage("Bob", 2, "hi");
		c.handleChatMouseInput(0, 70);
		System.out.println("local name null, Bob's row: " + menu(c));
		c.menuSize = 0;
		c.addMessage("null", 2, "hi");
		c.handleChatMouseInput(0, 70);
		System.out.println("local name null, row from \"null\": " + menu(c));

		// addFriend: "Null".equals(null) is false
		c = mk();
		Client.localPlayer = new ClientPlayer();
		c.addFriend(JString.toBase37("null"));
		System.out.println("addFriend(\"null\") with a null local name: friendCount=" + c.friendCount + " friendName[0]=" + c.friendName[0] + " out.pos=" + c.out.pos);
		c = mk();
		Client.localPlayer = player("Null", 3);
		c.addFriend(JString.toBase37("null"));
		System.out.println("addFriend(\"null\") with local name Null: friendCount=" + c.friendCount + " out.pos=" + c.out.pos);
	}
}
