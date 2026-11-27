import jagex2.client.Client;
import jagex2.dash3d.ClientPlayer;
import jagex2.graphics.Pix2D;
import jagex2.graphics.PixFont;
import java.lang.reflect.Field;

// EmptyChat (rev 245.2)
//
// Calls the reference client's unmodified draw2DEntityElements and
// updateEntityChats (Client.java:6178-6397, 4369-4400 @176a85f) with a local
// player whose overhead chat is the EMPTY string, then after the chat timer
// has run out.
//
// Run with -Djava.awt.headless=false: Client is an Applet.
public class EmptyChat {
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		Client c = new Client();
		int n = 4;
		c.MAX_CHATS = n;
		c.chatX = new int[n];
		c.chatY = new int[n];
		c.chatWidth = new int[n];
		c.chatHeight = new int[n];
		c.chatColour = new int[n];
		c.chatEffect = new int[n];
		c.chatTimer = new int[n];
		c.chatMessage = new String[n];
		c.fontBold12 = (PixFont) u.allocateInstance(PixFont.class);
		c.fontBold12.drawWidth = new int[256];
		c.fontBold12.charMask = new byte[94][];
		c.fontBold12.charMaskWidth = new int[94];
		c.fontBold12.charMaskHeight = new int[94];
		c.fontBold12.charOffsetX = new int[94];
		c.fontBold12.charOffsetY = new int[94];
		c.fontBold12.charAdvance = new int[95];
		c.levelTileFlags = new byte[4][104][104];
		c.levelHeightmap = new int[4][105][105];
		Pix2D.bind(new int[64 * 64], 64, 64);
		Client.loopCycle = 1000;
		ClientPlayer p = new ClientPlayer();
		p.visible = true;
		p.x = 6464;
		p.z = 6464;
		p.chatMessage = "";
		p.chatTimer = 2;
		Client.localPlayer = p;
		c.players[c.LOCAL_PLAYER_INDEX] = p;
		c.cameraX = 6464;
		c.cameraZ = 6464 - 500;
		c.draw2DEntityElements();
		System.out.println("empty line: chatCount=" + c.chatCount + " chatMessage[0]=\"" + c.chatMessage[0] + "\" chatWidth[0]=" + c.chatWidth[0]);
		c.updateEntityChats();
		c.updateEntityChats();
		System.out.println("after two ticks: chatMessage==null " + (p.chatMessage == null) + " chatTimer=" + p.chatTimer);
		c.draw2DEntityElements();
		System.out.println("expired line: chatCount=" + c.chatCount);
		System.out.println("new player: chatMessage==null " + (new ClientPlayer().chatMessage == null));
	}
}
