// Lifted verbatim from deob/client.java @cc3781d: handleChatMouseInput (2525-2591),
// handlePrivateChatInput (5552-5591), addMessage (7909-7925). `this.`/`super.` removed.
public class ChatNull {
	static class P { String name; }
	int[] messageType = new int[100];
	String[] messageSender = new String[100];
	String[] messageText = new String[100];
	String modalMessage;
	int stickyChatInterfaceId = -1, chatInterfaceId = -1, mouseClickButton, chatScrollOffset, packetSize;
	boolean redrawChatback, rights;
	int publicChatSetting, privateChatSetting, tradeChatSetting, splitPrivateChat, systemUpdateTimer;
	int mouseX, mouseY;
	P localPlayer = new P();
	String[] menuOption = new String[500];
	int[] menuAction = new int[500];
	int menuSize;

	boolean isFriend(String s) { return false; }

	void handleChatMouseInput(int arg0, int arg1) {
		int var4 = 0;
		for (int i = 0; i < 100; i++) {
			if (messageText[i] != null) {
				int var6 = messageType[i];
				int var7 = 70 - var4 * 14 + chatScrollOffset + 4;
				if (var7 < -20) {
					break;
				}
				if (var6 == 0) {
					var4++;
				}
				if ((var6 == 1 || var6 == 2) && (var6 == 1 || publicChatSetting == 0 || publicChatSetting == 1 && isFriend(messageSender[i]))) {
					if (arg0 > var7 - 14 && arg0 <= var7 && !messageSender[i].equals(localPlayer.name)) {
						if (rights) {
							menuOption[menuSize] = "Report abuse @whi@" + messageSender[i];
							menuAction[menuSize] = 34;
							menuSize++;
						}
						menuOption[menuSize] = "Add ignore @whi@" + messageSender[i];
						menuAction[menuSize] = 436;
						menuSize++;
						menuOption[menuSize] = "Add friend @whi@" + messageSender[i];
						menuAction[menuSize] = 406;
						menuSize++;
					}
					var4++;
				}
				if ((var6 == 3 || var6 == 7) && splitPrivateChat == 0 && (var6 == 7 || privateChatSetting == 0 || privateChatSetting == 1 && isFriend(messageSender[i]))) {
					if (arg0 > var7 - 14 && arg0 <= var7) {
						if (rights) {
							menuOption[menuSize] = "Report abuse @whi@" + messageSender[i];
							menuAction[menuSize] = 34;
							menuSize++;
						}
						menuOption[menuSize] = "Add ignore @whi@" + messageSender[i];
						menuAction[menuSize] = 436;
						menuSize++;
						menuOption[menuSize] = "Add friend @whi@" + messageSender[i];
						menuAction[menuSize] = 406;
						menuSize++;
					}
					var4++;
				}
				if (var6 == 4 && (tradeChatSetting == 0 || tradeChatSetting == 1 && isFriend(messageSender[i]))) {
					if (arg0 > var7 - 14 && arg0 <= var7) {
						menuOption[menuSize] = "Accept trade @whi@" + messageSender[i];
						menuAction[menuSize] = 903;
						menuSize++;
					}
					var4++;
				}
				if ((var6 == 5 || var6 == 6) && splitPrivateChat == 0 && privateChatSetting < 2) {
					var4++;
				}
				if (var6 == 8 && (tradeChatSetting == 0 || tradeChatSetting == 1 && isFriend(messageSender[i]))) {
					if (arg0 > var7 - 14 && arg0 <= var7) {
						menuOption[menuSize] = "Accept duel @whi@" + messageSender[i];
						menuAction[menuSize] = 363;
						menuSize++;
					}
					var4++;
				}
			}
		}
		packetSize += arg1;
	}

	void handlePrivateChatInput(int arg2) {
		if (splitPrivateChat == 0) {
			return;
		}
		int var4 = 0;
		if (systemUpdateTimer != 0) {
			var4 = 1;
		}
		for (int i = 0; i < 100; i++) {
			if (messageText[i] != null) {
				int var6 = messageType[i];
				if ((var6 == 3 || var6 == 7) && (var6 == 7 || privateChatSetting == 0 || privateChatSetting == 1 && isFriend(messageSender[i]))) {
					int var7 = 329 - var4 * 13;
					if (mouseX > 8 && mouseX < 520 && arg2 - 11 > var7 - 10 && arg2 - 11 <= var7 + 3) {
						if (rights) {
							menuOption[menuSize] = "Report abuse @whi@" + messageSender[i];
							menuAction[menuSize] = 2034;
							menuSize++;
						}
						menuOption[menuSize] = "Add ignore @whi@" + messageSender[i];
						menuAction[menuSize] = 2436;
						menuSize++;
						menuOption[menuSize] = "Add friend @whi@" + messageSender[i];
						menuAction[menuSize] = 2406;
						menuSize++;
					}
					var4++;
					if (var4 >= 5) {
						return;
					}
				}
				if ((var6 == 5 || var6 == 6) && privateChatSetting < 2) {
					var4++;
					if (var4 >= 5) {
						return;
					}
				}
			}
		}
	}

	void addMessage(int arg0, String arg1, String arg3) {
		if (arg0 == 0 && stickyChatInterfaceId != -1) {
			modalMessage = arg1;
			mouseClickButton = 0;
		}
		if (chatInterfaceId == -1) {
			redrawChatback = true;
		}
		for (int i = 99; i > 0; i--) {
			messageType[i] = messageType[i - 1];
			messageSender[i] = messageSender[i - 1];
			messageText[i] = messageText[i - 1];
		}
		messageType[0] = arg0;
		messageSender[0] = arg3;
		messageText[0] = arg1;
	}

	String menu() {
		StringBuilder sb = new StringBuilder();
		for (int i = 0; i < menuSize; i++) {
			sb.append('[').append(menuAction[i]).append(' ').append(menuOption[i]).append(']');
		}
		return sb.length() == 0 ? "(none)" : sb.toString();
	}

	static ChatNull mk() { ChatNull c = new ChatNull(); c.localPlayer.name = "Me"; return c; }

	public static void main(String[] a) {
		// 1. an empty game message occupies a chat row: Bob's line is the SECOND row.
		ChatNull c = mk();
		c.addMessage(1, "hello", "Bob");
		c.addMessage(0, "", "");
		c.menuSize = 0;
		c.handleChatMouseInput(50, 0);
		System.out.println("chat-options y=50 " + c.menu());
		c.menuSize = 0;
		c.handleChatMouseInput(70, 0);
		System.out.println("chat-options y=70 " + c.menu());

		// 2. split private chat: an empty type-5 line occupies a row.
		c = mk();
		c.splitPrivateChat = 1;
		c.addMessage(3, "pm", "Bob");
		c.addMessage(5, "", "");
		c.mouseX = 10;
		c.menuSize = 0;
		c.handlePrivateChatInput(329 - 13 + 11); // second row
		System.out.println("private-options row2 " + c.menu());
		c.menuSize = 0;
		c.handlePrivateChatInput(329 + 11); // first row
		System.out.println("private-options row1 " + c.menu());

		// 3. nothing until a slot is filled
		c = mk();
		c.handleChatMouseInput(70, 0);
		System.out.println("empty-history " + c.menu());
		c.addMessage(0, "", "");
		System.out.println("slot0!=null " + (c.messageText[0] != null) + " slot1!=null " + (c.messageText[1] != null));

		// 4. an empty modal (tutorial) message is still a message
		c = mk();
		c.stickyChatInterfaceId = 5;
		c.mouseClickButton = 1;
		c.addMessage(0, "", "");
		System.out.println("modalMessage!=null " + (c.modalMessage != null) + " mouseClickButton=" + c.mouseClickButton);

		// 5. rights: the report-abuse entry
		c = mk();
		c.rights = true;
		c.addMessage(2, "hi", "Bob");
		c.addMessage(0, "", "");
		c.handleChatMouseInput(50, 0);
		System.out.println("rights y=50 " + c.menu());
	}
}
