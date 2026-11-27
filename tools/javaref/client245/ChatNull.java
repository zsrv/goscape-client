import jagex2.client.Client;
import jagex2.dash3d.ClientPlayer;
import jagex2.graphics.PixFont;
import java.lang.reflect.Field;

// ChatNull (rev 245.2)
//
// Calls the reference client's addMessage, handleChatMouseInput and
// handlePrivateChatInput (jagex2/client/Client.java @176a85f) with a chat
// line whose text is the empty string, which Java tells apart from a slot
// that was never filled (null).
//
// Run with -Djava.awt.headless=false: Client is an Applet.
public class ChatNull {
	static String menu(Client c) {
		StringBuilder sb = new StringBuilder();
		for (int i = 0; i < c.menuSize; i++) {
			sb.append('[').append(c.menuAction[i]).append(' ').append(c.menuOption[i]).append(']');
		}
		return sb.length() == 0 ? "(none)" : sb.toString();
	}

	static Client mk() throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		Client c = new Client();
		Client.localPlayer = new ClientPlayer();
		Client.localPlayer.name = "Me";
		c.fontPlain12 = (PixFont) u.allocateInstance(PixFont.class);
		c.fontPlain12.drawWidth = new int[256];
		return c;
	}

	public static void main(String[] a) throws Exception {
		Client c = mk();
		c.addMessage("Bob", 1, "hello");
		c.addMessage("", 0, "");
		c.menuSize = 0;
		c.handleChatMouseInput(0, 50);
		System.out.println("chat-options y=50 " + menu(c));
		c.menuSize = 0;
		c.handleChatMouseInput(0, 70);
		System.out.println("chat-options y=70 " + menu(c));

		c = mk();
		c.splitPrivateChat = 1;
		c.addMessage("Bob", 3, "pm");
		c.addMessage("", 5, "");
		c.mouseX = 10;
		c.mouseY = 329 - 13 + 4;
		c.handlePrivateChatInput();
		System.out.println("private-options row2 " + menu(c));
		c.menuSize = 0;
		c.mouseY = 329 + 4;
		c.handlePrivateChatInput();
		System.out.println("private-options row1 " + menu(c));

		c = mk();
		c.menuSize = 0;
		c.handleChatMouseInput(0, 70);
		System.out.println("empty-history y=70 " + menu(c));

		c = mk();
		c.stickyChatInterfaceId = 5;
		c.mouseClickButton = 1;
		c.addMessage("", 0, "");
		System.out.println("sticky after addMessage: modalMessage!=null " + (c.modalMessage != null) + " mouseClickButton=" + c.mouseClickButton);
	}
}
