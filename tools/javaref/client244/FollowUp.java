import jagex2.client.Client;
import jagex2.dash3d.ClientPlayer;
import jagex2.graphics.Pix2D;
import jagex2.graphics.PixFont;
import java.lang.reflect.Field;

// FollowUp (rev 244): three small runs of the reference Client class (@01f1608), allocated
// without its constructor.
//  1. drawPrivateMessages (Client.java:6615-6689) with a one-pixel stub font: the pixels drawn in
//     the text colour 65535, per line, for a "To" line (type 6) whose sender carries a crown tag.
//  2. saveWave (1467-1473) -> SignLink.wavesave (SignLink.java:299-314).
//  3. updateOrbitCamera (4391-4471) made to throw: what leaves the method.
public class FollowUp {
	static void set(Object o, String f, Object v) throws Exception { Field x = Client.class.getDeclaredField(f); x.setAccessible(true); x.set(o, v); }
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);

		PixFont f = (PixFont) u.allocateInstance(PixFont.class);
		byte[][] mask = new byte[94][];
		int[] one = new int[94], zero = new int[94], adv = new int[95];
		for (int i = 0; i < 94; i++) { mask[i] = new byte[] { 1 }; one[i] = 1; adv[i] = 2; }
		adv[94] = 2;
		f.charMask = mask; f.charMaskWidth = one; f.charMaskHeight = one; f.charOffsetX = zero; f.charOffsetY = zero; f.charAdvance = adv;
		f.drawWidth = new int[256]; f.height = 12;
		String[][] cases = { { "6", "@cr1@Bob", "hi" }, { "6", "@cr2@Bob", "hi" }, { "6", "Bob", "hi" }, { "6", "@cr1@@cr2@Bob", "hi" }, { "5", "", "Bob has logged in." }, { "3", "Al", "yo" } };
		for (String[] k : cases) {
			Client c = (Client) u.allocateInstance(Client.class);
			set(c, "fontPlain12", f);
			set(c, "messageType", new int[100]); set(c, "messageSender", new String[100]); set(c, "messageText", new String[100]);
			c.splitPrivateChat = 1;
			c.messageType[0] = Integer.parseInt(k[0]); c.messageSender[0] = k[1]; c.messageText[0] = k[2];
			int W = 300, H = 400;
			int[] data = new int[W * H];
			Pix2D.bind(W, data, H);
			c.drawPrivateMessages();
			int n = 0, maxX = -1;
			for (int i = 0; i < data.length; i++) if (data[i] == 65535) { n++; maxX = Math.max(maxX, i % W); }
			System.out.println("pm type=" + k[0] + " sender=" + k[1] + " text=" + k[2] + " pixels=" + n + " maxX=" + maxX);
		}

		Client c = (Client) u.allocateInstance(Client.class);
		System.out.println("saveWave(null, 3000000)=" + c.saveWave(null, 3000000));
		System.out.println("saveWave(byte[10], 2000001)=" + c.saveWave(new byte[10], 2000001));
		System.out.println("saveWave(byte[10], 2000000)=" + c.saveWave(new byte[10], 2000000));
		System.out.println("saveWave(byte[10], 10) again=" + c.saveWave(new byte[10], 10) + " (busy slot: savereq pending)");

		c = (Client) u.allocateInstance(Client.class);
		Client.localPlayer = new ClientPlayer();
		Client.localPlayer.x = 6464; Client.localPlayer.z = 6528;
		c.orbitCameraX = 6400; c.orbitCameraZ = 6500; c.sceneCenterZoneX = 400; c.sceneCenterZoneZ = 401; c.sceneBaseTileX = 3152; c.sceneBaseTileZ = 3160;
		try {
			c.updateOrbitCamera(); // levelHeightmap is null: NullPointerException inside the try
			System.out.println("updateOrbitCamera returned");
		} catch (Throwable t) {
			System.out.println("updateOrbitCamera threw " + t.getClass().getName() + ": " + t.getMessage());
		}
	}
}
