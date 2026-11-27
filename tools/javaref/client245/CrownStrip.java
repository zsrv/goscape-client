import jagex2.client.Client;
import jagex2.config.Component;
import jagex2.dash3d.ClientPlayer;
import jagex2.graphics.Pix2D;
import jagex2.graphics.Pix8;
import jagex2.graphics.PixFont;
import jagex2.graphics.PixMap;
import java.lang.reflect.Field;

// CrownStrip (rev 245.2)
//
// Calls the reference client's unmodified drawPrivateMessages and drawChat
// (Client.java:6566-6629, 11151-11277 @176a85f) with chat senders that carry
// the @cr1@ / @cr2@ crown tags, using a font whose only glyph is a single
// pixel for '@': every '@' the method draws leaves one pixel behind, so the
// count of pixels written tells whether the tag was stripped from the text
// that was drawn. Also calls saveWave (Client.java:1453-1459) for the three
// outcomes of signlink.wavesave.
//
// Run with -Djava.awt.headless=false: Client is an Applet.
public class CrownStrip {
	static sun.misc.Unsafe u;
	static final int SENTINEL = 0x123456;

	static PixFont font() throws Exception {
		PixFont f = (PixFont) u.allocateInstance(PixFont.class);
		f.charMask = new byte[94][];
		for (int i = 0; i < 94; i++) {
			f.charMask[i] = new byte[0];
		}
		f.charMaskWidth = new int[94];
		f.charMaskHeight = new int[94];
		f.charOffsetX = new int[94];
		f.charOffsetY = new int[94];
		f.charAdvance = new int[95];
		f.drawWidth = new int[256];
		java.util.Arrays.fill(f.charAdvance, 1);
		java.util.Arrays.fill(f.drawWidth, 1);
		int at = PixFont.CHAR_LOOKUP['@'];
		f.charMask[at] = new byte[] { 1 };
		f.charMaskWidth[at] = 1;
		f.charMaskHeight[at] = 1;
		return f;
	}

	static Pix8 emptySprite() throws Exception {
		Pix8 p = (Pix8) u.allocateInstance(Pix8.class);
		p.pixels = new byte[0];
		p.bpal = new int[1];
		return p;
	}

	static Client mk() throws Exception {
		Client c = new Client();
		c.fontPlain12 = font();
		c.fontBold12 = c.fontPlain12;
		c.imageModIcons = new Pix8[] { emptySprite(), emptySprite() };
		c.imageChatback = emptySprite();
		c.imageScrollbar0 = emptySprite();
		c.imageScrollbar1 = emptySprite();
		Client.localPlayer = new ClientPlayer();
		Client.localPlayer.name = "Me";
		return c;
	}

	static int written(int[] buf, int w, int maxX, int maxY) {
		int n = 0;
		for (int y = 0; y < maxY; y++) {
			for (int x = 0; x < maxX; x++) {
				if (buf[y * w + x] != SENTINEL) {
					n++;
				}
			}
		}
		return n;
	}

	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		u = (sun.misc.Unsafe) uf.get(null);

		String[][] cases = {
			{ "6", "Bob" }, { "6", "@cr1@Bob" }, { "6", "@cr2@Bob" }, { "6", "@cr1@@cr2@Bob" }, { "6", "@cr2@@cr1@Bob" },
			{ "3", "Bob" }, { "3", "@cr1@Bob" }, { "3", "@cr2@Bob" }, { "3", "@cr1@@cr2@Bob" }, { "3", "@cr2@@cr1@Bob" },
		};
		for (String[] cs : cases) {
			Client c = mk();
			c.splitPrivateChat = 1;
			c.addMessage(cs[1], Integer.parseInt(cs[0]), "hi");
			int[] buf = new int[512 * 334];
			java.util.Arrays.fill(buf, SENTINEL);
			Pix2D.bind(buf, 512, 334);
			c.drawPrivateMessages();
			System.out.println("drawPrivateMessages type=" + cs[0] + " sender=" + cs[1] + " pixels=" + written(buf, 512, 512, 334));
		}
		String[][] chat = {
			{ "1", "Bob" }, { "1", "@cr1@Bob" }, { "1", "@cr2@Bob" }, { "1", "@cr1@@cr2@Bob" }, { "1", "@cr2@@cr1@Bob" },
			{ "3", "@cr1@@cr2@Bob" }, { "6", "@cr1@Bob" }, { "4", "@cr1@Bob" },
		};
		for (String[] cs : chat) {
			Client c = mk();
			c.addMessage(cs[1], Integer.parseInt(cs[0]), "hi");
			c.areaChatback = (PixMap) u.allocateInstance(PixMap.class);
			c.areaChatback.width = 479;
			c.areaChatback.height = 96;
			c.areaChatback.data = new int[479 * 96];
			java.util.Arrays.fill(c.areaChatback.data, SENTINEL);
			String end = "returned";
			try {
				c.drawChat();
			} catch (NullPointerException e) {
				end = "NPE at " + e.getStackTrace()[0].getClassName() + "." + e.getStackTrace()[0].getMethodName();
			}
			// text rows only: left of the scrollbar, above the hline at y = 77
			System.out.println("drawChat type=" + cs[0] + " sender=" + cs[1] + " pixels=" + written(c.areaChatback.data, 479, 463, 77) + " (" + end + ")");
		}

		Client c = mk();
		System.out.println("saveWave(null)=" + c.saveWave(5, null) + " saveWave(2000001 bytes)=" + c.saveWave(2000001, new byte[2000001]) + " saveWave(2000000 bytes)=" + c.saveWave(2000000, new byte[2000000]) + " saveWave(again, slot busy)=" + c.saveWave(10, new byte[10]));
	}
}
