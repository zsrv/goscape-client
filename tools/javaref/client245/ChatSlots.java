import jagex2.client.Client;
import jagex2.dash3d.ClientPlayer;
import jagex2.graphics.PixFont;
import java.lang.reflect.Field;

// ChatSlots (rev 245.2)
//
// Calls the reference client's unmodified draw2DEntityElements
// (Client.java:6178-6397 @176a85f) with one chatting player and the overhead
// chat table shrunk to one slot, so that the line lands in the LAST slot: the
// wave/scroll adjustment at 6254-6261 indexes with the already-incremented
// chatCount and throws.
//
// Run with -Djava.awt.headless=false: Client is an Applet.
public class ChatSlots {
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		for (int slots = 1; slots <= 2; slots++) {
			for (int effect = 0; effect <= 2; effect++) {
				Client c = new Client();
				c.MAX_CHATS = slots;
				c.chatX = new int[slots];
				c.chatY = new int[slots];
				c.chatWidth = new int[slots];
				c.chatHeight = new int[slots];
				c.chatColour = new int[slots];
				c.chatEffect = new int[slots];
				c.chatTimer = new int[slots];
				c.chatMessage = new String[slots];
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
				Client.loopCycle = 1000;
				ClientPlayer p = new ClientPlayer();
				p.visible = true;
				p.x = 6464;
				p.z = 6464;
				p.chatMessage = " ";
				p.chatEffect = effect;
				p.chatTimer = 100;
				Client.localPlayer = p;
				c.cameraX = 6464;
				c.cameraZ = 6464 - 500;
				String r;
				try {
					c.draw2DEntityElements();
					r = "ok chatCount=" + c.chatCount;
				} catch (Exception e) {
					r = e.getClass().getSimpleName() + " (" + e.getMessage() + ") at Client.java:" + e.getStackTrace()[0].getLineNumber();
				}
				System.out.println("slots=" + slots + " effect=" + effect + ": " + r);
			}
		}
	}
}
