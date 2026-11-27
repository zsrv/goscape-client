import deob.client;
import jagex2.dash3d.entity.PlayerEntity;
import jagex2.graphics.PixFont;
import java.lang.reflect.Field;

// EmptyChat (rev 225): runs the reference client's draw2DEntityElements and
// updateEntityChats (deob/client.java:1266-1430, 8615-8641 @cc3781d) on a client
// allocated without its constructor, with a local player whose overhead chat
// is the EMPTY string, then after the chat timer has run out.
public class EmptyChat {
	static void set(Object o, String f, Object v) throws Exception {
		Field fld = client.class.getDeclaredField(f);
		fld.setAccessible(true);
		fld.set(o, v);
	}
	static void setF(Object o, Class<?> k, String f, Object v) throws Exception {
		Field fld = k.getDeclaredField(f);
		fld.setAccessible(true);
		fld.set(o, v);
	}
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		client c = (client) u.allocateInstance(client.class);
		int n = 4;
		set(c, "MAX_CHATS", n);
		for (String f : new String[] { "chatX", "chatY", "chatWidth", "chatHeight", "chatColors", "chatStyles", "chatTimers" }) set(c, f, new int[n]);
		set(c, "chats", new String[n]);
		set(c, "CHAT_COLORS", new int[] { 16776960, 16711680, 65280, 65535, 16711935, 16777215 });
		set(c, "players", new PlayerEntity[2048]);
		set(c, "playerIds", new int[2048]);
		set(c, "npcs", new jagex2.dash3d.entity.NpcEntity[8192]);
		set(c, "npcIds", new int[8192]);
		set(c, "LOCAL_PLAYER_INDEX", 2047);
		set(c, "levelTileFlags", new byte[4][104][104]);
		set(c, "levelHeightmap", new int[4][105][105]);
		PixFont f = (PixFont) u.allocateInstance(PixFont.class);
		setF(f, PixFont.class, "drawWidth", new int[256]);
		set(c, "fontBold12", f);
		jagex2.graphics.Pix2D.bind(64, new int[64 * 64], 64);
		PlayerEntity p = new PlayerEntity();
		p.visible = true;
		p.x = 6464;
		p.z = 6464;
		p.chat = "";
		p.chatTimer = 2;
		c.localPlayer = p;
		c.players[2047] = p;
		c.cameraX = 6464;
		c.cameraZ = 6464 - 500;
		c.draw2DEntityElements();
		System.out.println("empty chat: chatCount=" + c.chatCount + " chats[0]=\"" + c.chats[0] + "\" chatWidth[0]=" + c.chatWidth[0] + " projectX=" + c.projectX + " projectY=" + c.projectY);
		c.updateEntityChats();
		c.updateEntityChats();
		System.out.println("after two ticks: chat==null " + (p.chat == null) + " chatTimer=" + p.chatTimer);
		c.draw2DEntityElements();
		System.out.println("expired: chatCount=" + c.chatCount);
	}
}
