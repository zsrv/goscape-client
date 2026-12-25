import jagex2.client.Client;
import jagex2.client.GameShell;
import jagex2.config.IfType;
import jagex2.config.LocType;
import jagex2.config.NpcType;
import jagex2.config.ObjType;
import jagex2.config.VarbitType;
import jagex2.dash3d.ClientPlayer;
import jagex2.dash3d.Model;
import jagex2.dash3d.World;
import jagex2.io.ClientStream;
import jagex2.io.Isaac;
import jagex2.io.Packet;
import jagex2.io.Protocol;
import jagex2.sound.JagFX;
import jagex2.wordfilter.WordFilter;
import jagex2.wordfilter.WordPack;
import java.lang.reflect.Field;
import java.net.InetAddress;
import java.net.ServerSocket;
import java.net.Socket;

// Rev289
//
// What 289 changed in the client, run on the unmodified Client (allocated
// without its constructor). One line per case, "<kind> <input> => <result>";
// texts stand between square brackets.
//
//   sanitize [text]        WordPack.method306, the text as the other players
//                          will read it
//   say <staff> [text]     Client.handleInputKey (Client.java:4258 @6834c72)
//                          with the text typed and Enter in the key queue: the
//                          bytes sent (ISAAC keyed with zeros), then the local
//                          player's chatMessage, chatColour and chatEffect.
//                          The word filter has no words.
//   sound <x> <z> <hex>    Client.zonePacket for SOUND_AREA (91): the player on
//                          tile x,z, the zone at 40,48; the number of sounds
//                          queued, then id,loops,delay of the first
//   attack <level> <team> <level> <team>
//                          Client.addPlayerOptions for the local player's and
//                          the other one's level and team, with the options
//                          Attack and Follow: the options, and whether each is
//                          put behind the others (an action from 2000 up)
//   ignore <row> <status> <count>
//                          Client's text for a row of the ignore list, by the
//                          friend server's status and the length of the list
//   packet <type> <hex>    Client.tcpIn for one packet read from a socket. The
//                          player "aa" is on the ignore list; component 1 is a
//                          model, 2 an inventory of 200 slots that held 7 x 9
//                          in slots 0, 1 and 199. The last chat line, the
//                          model's type, id, angles and zoom, a hash of the
//                          inventory, and its slots 0, 1, 127, 128 and 199
//   head <npc>             the model a component gets for the player's head
//                          (packet 30) while the player looks like the npc
//   speak <own> [text]     the say block of Client.getPlayerPosExtended: what
//                          the player says and what the chat box gets
//   team <obj> <obj> <obj> ClientPlayer.setAppearance for three worn objs, of
//                          which obj n (0 to 9) is of team n % 4: the team
//   multiloc <variable>    Client.addWorldOptions over loc 1, which shows as
//                          loc 2, 3, nothing or 4 by bits 2 to 4 of the
//                          variable: the menu, as action, its three
//                          parameters and the option
public class Rev289 {
	static sun.misc.Unsafe u;

	static void put(Object o, Class<?> k, String field, Object v) throws Exception {
		u.putObject(o, u.objectFieldOffset(k.getDeclaredField(field)), v);
	}

	static Client client() throws Exception {
		Client c = (Client) u.allocateInstance(Client.class);
		put(c, GameShell.class, "keyQueue", new int[128]);
		put(c, Client.class, "chatType", new int[100]);
		put(c, Client.class, "chatUsername", new String[100]);
		put(c, Client.class, "chatText", new String[100]);
		c.mainModalId = c.reportAbuseComId = c.chatComId = c.tutComId = -1;
		c.reportAbuseInput = "";
		return c;
	}

	static ClientPlayer player(int level, int team) {
		ClientPlayer p = new ClientPlayer();
		p.name = "Bob";
		p.combatLevel = level;
		p.team = team;
		return p;
	}

	static void say(int staff, String text) throws Exception {
		Client c = client();
		Client.localPlayer = player(3, 0);
		c.keyQueue[0] = 10;
		c.keyQueueWritePos = 1;
		c.chatInput = text;
		c.staffmodlevel = staff;
		c.out = Packet.alloc(-1, 1);
		c.out.random = new Isaac(new int[4], (byte) -23);
		c.handleInputKey(-1);
		StringBuilder b = new StringBuilder();
		for (int i = 0; i < c.out.pos; i++) b.append(String.format("%02x", c.out.data[i] & 0xFF));
		ClientPlayer p = Client.localPlayer;
		System.out.println("say " + staff + " [" + text + "] => " + b + " [" + p.chatMessage + "] " + p.chatColour + " " + p.chatEffect + " [" + c.chatUsername[0] + "]");
	}

	static void sound(int x, int z, int coord, int id, int info) throws Exception {
		Client c = client();
		put(c, Client.class, "waveIds", new int[50]);
		put(c, Client.class, "waveLoops", new int[50]);
		put(c, Client.class, "waveDelay", new int[50]);
		c.waveEnabled = true;
		Client.lowMem = false;
		c.field1458 = 40;
		c.field1459 = 48;
		Client.localPlayer = player(3, 0);
		Client.localPlayer.routeX[0] = x;
		Client.localPlayer.routeZ[0] = z;
		byte[] b = { (byte) coord, (byte) (id >> 8), (byte) id, (byte) info };
		c.zonePacket(new Packet(b, 15787), 91);
		System.out.println("sound " + x + " " + z + " " + String.format("%02x%02x%02x%02x", b[0], b[1], b[2], b[3]) + " => " + c.waveCount + " " + c.waveIds[0] + "," + c.waveLoops[0] + "," + c.waveDelay[0]);
	}

	static void attack(int level, int team, int level2, int team2) throws Exception {
		Client c = client();
		put(c, Client.class, "menuOption", new String[500]);
		put(c, Client.class, "menuAction", new int[500]);
		put(c, Client.class, "menuParamA", new int[500]);
		put(c, Client.class, "menuParamB", new int[500]);
		put(c, Client.class, "menuParamC", new int[500]);
		put(c, Client.class, "playerOp", new String[5]);
		put(c, Client.class, "playerOpPriority", new boolean[5]);
		c.playerOp[1] = "Attack";
		c.playerOp[2] = "Follow";
		Client.localPlayer = player(level, team);
		c.addPlayerOptions(3, player(level2, team2), 1, 2);
		StringBuilder b = new StringBuilder();
		for (int i = 0; i < c.menuNumEntries; i++) b.append(" [" + c.menuOption[i] + "] " + (c.menuAction[i] >= 2000));
		System.out.println("attack " + level + " " + team + " " + level2 + " " + team2 + " =>" + b);
	}

	static void ignore(int row, int status, int count) throws Exception {
		Client c = client();
		put(c, Client.class, "ignoreUserhash", new long[100]);
		c.ignoreUserhash[0] = 38; // "aa"
		c.ignoreUserhash[1] = 2; // "b"
		c.ignoreCount = count;
		c.friendServerStatus = status;
		IfType t = new IfType();
		t.clientCode = 401 + row;
		t.text = "?";
		t.buttonType = 9;
		c.clientComponent(t);
		System.out.println("ignore " + row + " " + status + " " + count + " => [" + t.text + "] " + t.buttonType);
	}

	static Client connected(byte[] frame) throws Exception {
		Client c = client();
		put(c, Client.class, "in", Packet.alloc(-1, 1));
		put(c, Client.class, "ignoreUserhash", new long[100]);
		c.ignoreUserhash[0] = 38; // "aa"
		c.ignoreCount = 1;
		c.ptype = -1;
		Client.localPlayer = player(3, 0);
		IfType.list = new IfType[] { null, new IfType(), new IfType() };
		IfType inv = IfType.list[2];
		inv.linkObjType = new int[200];
		inv.linkObjNumber = new int[200];
		for (int i : new int[] { 0, 1, 199 }) { inv.linkObjType[i] = 7; inv.linkObjNumber[i] = 9; }
		ServerSocket ss = new ServerSocket(0, 1, InetAddress.getLoopbackAddress());
		Socket near = new Socket(InetAddress.getLoopbackAddress(), ss.getLocalPort());
		Socket far = ss.accept();
		far.getOutputStream().write(frame);
		far.getOutputStream().flush();
		c.stream = new ClientStream(near, 0, c);
		while (c.stream.available() < frame.length) Thread.sleep(1);
		return c;
	}

	static byte[] frame(int type, byte[] body) {
		int size = Protocol.SERVERPROT_SIZE[type];
		int head = size == -2 ? 3 : size == -1 ? 2 : 1;
		if (size >= 0 && size != body.length) throw new IllegalArgumentException("packet " + type + " has " + size + " bytes");
		byte[] f = new byte[head + body.length];
		f[0] = (byte) type;
		if (head == 2) f[1] = (byte) body.length;
		if (head == 3) { f[1] = (byte) (body.length >> 8); f[2] = (byte) body.length; }
		System.arraycopy(body, 0, f, head, body.length);
		return f;
	}

	static void packet(int type, Packet p) throws Exception {
		byte[] body = java.util.Arrays.copyOf(p.data, p.pos);
		Client c = connected(frame(type, body));
		String error = c.tcpIn() && c.ptype == -1 ? "" : " NOT CONSUMED";
		StringBuilder hex = new StringBuilder();
		for (byte b : body) hex.append(String.format("%02x", b & 0xFF));
		IfType m = IfType.list[1], inv = IfType.list[2];
		int h = 17;
		for (int i = 0; i < 200; i++) h = (h * 31 + inv.linkObjType[i]) * 31 + inv.linkObjNumber[i];
		StringBuilder slots = new StringBuilder();
		for (int i : new int[] { 0, 1, 127, 128, 199 }) slots.append(" " + inv.linkObjType[i] + "x" + inv.linkObjNumber[i]);
		System.out.println("packet " + type + " " + hex + " => " + c.chatType[0] + " [" + c.chatUsername[0] + "] [" + c.chatText[0] + "] " + m.model1Type + "," + m.model1Id + "," + m.modelXAn + "," + m.modelYAn + "," + m.modelZoom + " " + h + slots + error);
	}

	static Packet body() { return new Packet(new byte[5000], 15787); }

	static void text(String s) throws Exception {
		Packet p = body();
		p.pjstr(s);
		packet(196, p);
	}

	static void speak(boolean own, String s) throws Exception {
		Client c = client();
		Client.localPlayer = player(3, 0);
		ClientPlayer p = own ? Client.localPlayer : player(3, 0);
		Packet b = body();
		b.pjstr(s);
		b.pos = 0;
		c.getPlayerPosExtended(8, b, 1, p);
		System.out.println("speak " + own + " [" + s + "] => [" + p.chatMessage + "] " + p.chatColour + " " + p.chatEffect + " " + p.chatTimer + " " + c.chatType[0] + " [" + c.chatText[0] + "]");
	}

	static void team(int a, int b, int c) {
		Packet p = body();
		p.p1(0);
		p.p1(0);
		for (int id : new int[] { -1, a, -1, b, -1, -1, c, -1, -1, -1, -1, -1 }) {
			if (id == -1) p.p1(0); else p.p2(512 + id);
		}
		for (int i = 0; i < 5; i++) p.p1(0);
		for (int i = 0; i < 7; i++) p.p2(65535);
		p.p8(38L);
		p.p1(3);
		p.p2(0);
		ClientPlayer pl = new ClientPlayer();
		pl.team = 9;
		pl.setAppearance(p);
		System.out.println("team " + a + " " + b + " " + c + " => " + pl.team);
	}

	static void multiloc(int value) throws Exception {
		Client c = client();
		put(c, Client.class, "menuOption", new String[500]);
		put(c, Client.class, "menuAction", new int[500]);
		put(c, Client.class, "menuParamA", new int[500]);
		put(c, Client.class, "menuParamB", new int[500]);
		put(c, Client.class, "menuParamC", new int[500]);
		World w = new World(104, 4, new int[4][105][105], 104, 1);
		put(c, Client.class, "world", w);
		put(c, Client.class, "var", new int[] { 0, value });
		LocType.recent = new LocType[20];
		for (int i = 0; i < 20; i++) {
			LocType t = LocType.recent[i] = new LocType();
			t.reset();
			t.id = i;
			t.name = "Loc " + i;
		}
		LocType.recent[1].multivarbit = 0;
		LocType.recent[1].multiloc = new int[] { 2, 3, -1, 4 };
		LocType.recent[2].op = new String[] { "Open", null, null, null, null };
		LocType.recent[4].op = new String[] { null, "Close", null, null, "Pick-lock" };
		VarbitType v = new VarbitType();
		v.basevar = 1;
		v.startbit = 2;
		v.endbit = 4;
		VarbitType.list = new VarbitType[] { v };
		int typecode = 0x40000000 + (1 << 14) + (21 << 7) + 20;
		w.setGroundDecor((byte) 10, typecode, 0, 21, 0, new Model(MODEL, 0), 20);
		Model.pickedCount = 1;
		Model.pickedEntityTypecode[0] = typecode;
		c.addWorldOptions();
		StringBuilder b = new StringBuilder();
		for (int i = 0; i < c.menuNumEntries; i++) b.append(" [" + c.menuAction[i] + " " + c.menuParamA[i] + " " + c.menuParamB[i] + " " + c.menuParamC[i] + " " + c.menuOption[i] + "]");
		System.out.println("multiloc " + value + " =>" + b);
	}
	static final byte MODEL = 91;

	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		u = (sun.misc.Unsafe) uf.get(null);
		WordFilter.fragments = new int[0];
		WordFilter.badWords = new char[0][];
		WordFilter.badCombinations = new byte[0][][];
		WordFilter.field1228 = new char[0][];
		WordFilter.field1229 = new char[0][];
		WordFilter.tldType = new int[0];

		for (String s : new String[] { "hello", "HELLO THERE", "i am. here! you? ok", "a  b", "it's 5% of #3 = {x} ~ `q`", "tab|bar <b> ^", "mail@x.org", "", " lead", "1st. second",
			"abcdefghijklmnopqrstuvwxyz abcdefghijklmnopqrstuvwxyz abcdefghijklmnopqrstuvwxyz abcdefghijk" })
			System.out.println("sanitize [" + s + "] => [" + WordPack.method306(s, 0) + "]");

		for (String s : new String[] { "hi", "WAVE:hi there", "wave2:x", "Shake:x. y", "scroll:x", "SLIDE:x", "red:hi", "GLOW3:hi", "Red:Shake:hi", "slide:glow1:hi", "yellow:red:hi", "wave:wave2:hi",
			"purple:", "flash2:scroll:HELLO", "red :hi", "it's {me} ~" })
			say(0, s);
		say(1, "hi");
		say(2, "hi");

		for (int[] p : new int[][] { { 43, 53 }, { 40, 53 }, { 39, 53 }, { 46, 50 }, { 47, 50 }, { 43, 56 }, { 43, 57 } }) sound(p[0], p[1], 0x35, 300, 0x32);
		sound(43, 53, 0x35, 300, 0x00);
		sound(44, 53, 0x35, 300, 0x07);
		sound(57, 63, 0x20, 1, 0xFF);

		for (int[] p : new int[][] { { 50, 0, 40, 0 }, { 50, 0, 60, 0 }, { 50, 1, 40, 1 }, { 50, 1, 60, 1 }, { 50, 1, 60, 2 }, { 50, 1, 40, 2 }, { 50, 0, 60, 2 }, { 50, 1, 60, 0 } }) attack(p[0], p[1], p[2], p[3]);

		for (int status = 0; status < 3; status++) for (int row = 0; row < 4; row++) ignore(row, status, 2);

		text("Welcome to the game.");
		text("bob:tradereq:");
		text("aa:tradereq:");
		text("bob:duelreq:");
		text("bob:wishes to fight you: now:chalreq:");
		text("bob::chalreq:");
		text("aa:wishes to fight you:chalreq:");
		text("bob:wishes to fight you:chalreq: ");

		ObjType obj = new ObjType();
		obj.reset();
		obj.xan2d = 100;
		obj.yan2d = 200;
		obj.zoom2d = 2000;
		ObjType.recent = new ObjType[] { obj, obj, obj, obj, obj, obj, obj, obj, obj, obj };
		obj.id = 5;
		for (int id : new int[] { 5, 65535 }) {
			Packet p = body();
			p.p2(1);
			p.p2(id);
			p.p2(250);
			packet(18, p);
		}

		for (int count : new int[] { 0, 1, 130 }) {
			Packet p = body();
			p.p2(2);
			p.p2(count);
			for (int i = 0; i < count; i++) {
				p.p2(1000 + i);
				if (i % 3 == 0) { p.p1(255); p.p4(70000 + i); } else p.p1(i);
			}
			packet(107, p);
		}
		Packet p = body();
		p.p2(2);
		for (int slot : new int[] { 0, 5, 127, 128, 199, 200 }) {
			if (slot < 128) p.p1(slot); else p.p2(slot + 32768);
			p.p2(3000 + slot);
			if (slot == 5 || slot == 128) { p.p1(255); p.p4(-5 + slot); } else p.p1(254);
		}
		packet(76, p);

		for (int id : new int[] { 0, 1234 }) {
			Client c = connected(frame(30, new byte[] { 0, 1 }));
			NpcType npc = new NpcType();
			npc.id = id;
			Client.localPlayer.transmog = npc;
			c.tcpIn();
			System.out.println("head " + id + " => " + IfType.list[1].model1Type + " " + IfType.list[1].model1Id);
		}

		speak(false, "Hello");
		speak(false, "~Hello");
		speak(false, "~");
		speak(true, "Hello");
		speak(true, "~Hello ~x");

		ObjType.recent = new ObjType[10];
		ObjType.numDefinitions = 10;
		for (int i = 0; i < 10; i++) {
			ObjType.recent[i] = new ObjType();
			ObjType.recent[i].reset();
			ObjType.recent[i].id = i;
			ObjType.recent[i].team = i % 4;
		}
		team(0, 4, 8);
		team(1, 4, 8);
		team(1, 2, 8);
		team(4, 3, 5);
		team(2, 0, 0);

		Model.init(1, null);
		Model.unpack(null, 0);
		for (int value = 0; value < 8; value++) multiloc((value << 2) + 0x7FFFFFE3);
	}
}
