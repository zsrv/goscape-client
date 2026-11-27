// CrownStrip — the chat sender's crown-tag strip, lifted from Client.java
// @01f1608. Three of the four sites that read a chat line's sender have two
// independent statements: handlePrivateChatInput (3738-3746),
// handleChatMouseInput (3794-3802) and drawPrivateMessages (6635-6642, which
// keeps the icon). drawChat (11842-11848) chains them with `else if`. Prints
// the name and the icon each form leaves.
public class CrownStrip {
	public static void main(String[] a) {
		String[] in = { "Bob", "@cr1@Bob", "@cr2@Bob", "@cr1@@cr2@Bob", "@cr2@@cr1@Bob", "@cr1@@cr1@Bob", "@cr2@@cr2@Bob", "@cr1@", "", null };
		for (String s : in) {
			// Client.java:6632-6642
			String sender = s;
			byte modlevel = 0;
			if (sender != null && sender.startsWith("@cr1@")) {
				sender = sender.substring(5);
				modlevel = 1;
			}
			if (sender != null && sender.startsWith("@cr2@")) {
				sender = sender.substring(5);
				modlevel = 2;
			}
			System.out.println("two ifs  " + q(s) + " -> " + q(sender) + " icon " + modlevel);
		}
		for (String s : in) {
			// Client.java:11839-11848
			String sender = s;
			byte modicon = 0;
			if (sender != null && sender.startsWith("@cr1@")) {
				sender = sender.substring(5);
				modicon = 1;
			} else if (sender != null && sender.startsWith("@cr2@")) {
				sender = sender.substring(5);
				modicon = 2;
			}
			System.out.println("drawChat " + q(s) + " -> " + q(sender) + " icon " + modicon);
		}
	}
	static String q(String s) { return s == null ? "null" : "\"" + s + "\""; }
}
