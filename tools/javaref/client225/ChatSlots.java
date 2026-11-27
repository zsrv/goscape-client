// Fragment of draw2DEntityElements lifted from deob/client.java:1307-1323 @cc3781d
// (`this.` removed; var3 is a stand-in entity; fontBold12 replaced by fixed width/height).
public class ChatSlots {
	static class E { String chat; int chatColor, chatStyle, chatTimer = 100; }
	static int MAX_CHATS = 50;
	static int[] chatX = new int[MAX_CHATS], chatY = new int[MAX_CHATS], chatHeight = new int[MAX_CHATS], chatWidth = new int[MAX_CHATS];
	static int[] chatColors = new int[MAX_CHATS], chatStyles = new int[MAX_CHATS], chatTimers = new int[MAX_CHATS];
	static String[] chats = new String[MAX_CHATS];
	static int chatCount, chatEffects = 0, projectX = 100, projectY = 100;

	static void add(E var3) {
					if (projectX > -1 && chatCount < MAX_CHATS) {
						chatWidth[chatCount] = 40;
						chatHeight[chatCount] = 12;
						chatX[chatCount] = projectX;
						chatY[chatCount] = projectY;
						chatColors[chatCount] = var3.chatColor;
						chatStyles[chatCount] = var3.chatStyle;
						chatTimers[chatCount] = var3.chatTimer;
						chats[chatCount++] = var3.chat;
						if (chatEffects == 0 && var3.chatStyle == 1) {
							chatHeight[chatCount] += 10;
							chatY[chatCount] += 5;
						}
						if (chatEffects == 0 && var3.chatStyle == 2) {
							chatWidth[chatCount] = 60;
						}
					}
	}

	public static void main(String[] a) {
		for (int effect = 1; effect <= 2; effect++) {
			chatCount = 0;
			try {
				for (int i = 0; i < 50; i++) { E e = new E(); e.chat = "m" + i; e.chatStyle = i == 49 ? effect : 0; add(e); }
				System.out.println("style " + effect + " in slot 49: ok chatCount=" + chatCount);
			} catch (Exception e) {
				System.out.println("style " + effect + " in slot 49: " + e + " chatCount=" + chatCount);
			}
		}
		chatCount = 0;
		E e = new E(); e.chat = "wave"; e.chatStyle = 1; add(e);
		System.out.println("style 1 in slot 0: height[0]=" + chatHeight[0] + " y[0]=" + chatY[0] + " height[1]=" + chatHeight[1] + " y[1]=" + chatY[1]);
	}
}
