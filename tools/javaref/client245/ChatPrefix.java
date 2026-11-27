import jagex2.client.Client;
import jagex2.dash3d.ClientPlayer;
import jagex2.io.Isaac;
import jagex2.io.Packet;
import jagex2.wordenc.WordPack;

// ChatPrefix (rev 245.2)
//
// Calls the reference client's unmodified handleInputKey (Client.java:4585-4809
// @176a85f) with a typed chat line and the Enter key, and prints the colour and
// effect bytes and the text of the MESSAGE_PUBLIC packet it writes. At this pin
// the colour prefixes ("yellow:", "red:", ...) and the effect prefixes
// ("wave:", "scroll:") are tested in `else if` chains (4714-4759); the 225,
// 244, 254 and 274 sources test them with consecutive ifs.
//
// Run with -Djava.awt.headless=false: Client is an Applet.
public class ChatPrefix {
	public static void main(String[] a) throws Exception {
		String[] lines = { "hello", "red:hello", "yellow:red:hello", "red:green:hello", "green:red:hello", "glow1:glow2:hi", "wave:scroll:hi", "scroll:wave:hi", "red:wave:scroll:hi" };
		for (String line : lines) {
			Client c = new Client();
			Client.localPlayer = new ClientPlayer();
			Client.localPlayer.name = "Me";
			c.out.random = new Isaac(new int[] { 1, 2, 3, 4 });
			c.chatTyped = line;
			c.keyQueue[0] = 10;
			c.keyQueueWritePos = 1;
			String end = "ok";
			try {
				c.handleInputKey();
			} catch (Exception e) {
				end = e.getClass().getSimpleName() + " at " + e.getStackTrace()[0].getClassName() + "." + e.getStackTrace()[0].getMethodName();
			}
			// packet: opcode, size, colour, effect, packed text
			int size = c.out.data[1] & 0xFF;
			Packet p = new Packet(c.out.data);
			p.pos = 4;
			String text = WordPack.unpack(size - 2, p);
			System.out.println("\"" + line + "\" -> colour=" + c.out.data[2] + " effect=" + c.out.data[3] + " text=\"" + text + "\" (" + end + ")");
		}
	}
}
