// CrownStrip — the chat sender's crown-tag strip, lifted from Client.java
// @2e62978. The same two statements stand at all four sites that read a chat
// line's sender: handlePrivateChatInput (3490-3497), handleChatMouseInput
// (3546-3553), drawPrivateMessages (6005-6012, which keeps the icon) and
// drawChat (10692-10699, likewise). Prints the name and the icon they leave.
public class CrownStrip {
	public static void main(String[] a) {
		String[] in = { "Bob", "@cr1@Bob", "@cr2@Bob", "@cr1@@cr2@Bob", "@cr2@@cr1@Bob", "@cr1@@cr1@Bob", "@cr2@@cr2@Bob", "@cr1@", "", null };
		for (String s : in) {
			String var7 = s;
			byte var8 = 0;
			if (var7 != null && var7.startsWith("@cr1@")) {
				var7 = var7.substring(5);
				var8 = 1;
			}
			if (var7 != null && var7.startsWith("@cr2@")) {
				var7 = var7.substring(5);
				var8 = 2;
			}
			System.out.println((s == null ? "null" : "\"" + s + "\"") + " -> " + (var7 == null ? "null" : "\"" + var7 + "\"") + " icon " + var8);
		}
	}
}
