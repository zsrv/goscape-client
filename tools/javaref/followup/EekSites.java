import jagex2.client.Client;
import jagex2.dash3d.ClientNpc;
import jagex2.dash3d.ClientPlayer;
import jagex2.io.Packet;
import jagex2.client.sign.SignLink;
import java.io.*;
import java.lang.reflect.Field;

// EekSites
//
// The six protocol checks of the npc and player position packets, on the
// unmodified Client (allocated without its constructor). Each reports a line
// through SignLink.reporterror and throws RuntimeException("eek"):
//
//   getNpcPosOldVis     Client.java:9348-9351 @01f1608   "<user> Too many npcs"
//   getNpcPos           9323-9326     "<user> size mismatch in getnpcpos - pos:<pos> psize:<psize>"
//   getNpcPos           9328-9333     "<user> null entry in npc list - pos:<i> size:<n>"
//   getPlayerOldVis     9020-9023     "<user> Too many players"
//   getPlayerPos        8949-8952     "Error packet size mismatch in getplayer pos:<pos> psize:<psize>"
//   getPlayerPos        8954-8959     "<user> null entry in pl list - pos:<i> size:<n>"
//
// One line per case: what the call printed and what it threw. The two "null
// entry" checks cannot fail on a packet alone — every id the packet keeps is
// stamped with the current cycle, and only ids with another stamp are dropped
// — so those cases give the client one array for both the id list and the
// removal list: removing the third entity then overwrites the first slot of
// the id list with an id that is dropped.
public class EekSites {
	static sun.misc.Unsafe u;

	static Client mk() throws Exception {
		Client c = (Client) u.allocateInstance(Client.class);
		c.username = "tester";
		c.players = new ClientPlayer[2048];
		c.playerIds = new int[2048];
		c.entityUpdateIds = new int[2048];
		c.entityRemovalIds = new int[1000];
		c.npcs = new ClientNpc[8192];
		c.npcIds = new int[8192];
		Client.loopCycle = 100;
		return c;
	}

	interface Body { void run() throws Exception; }

	static void run(String name, Body b) {
		PrintStream std = System.out;
		ByteArrayOutputStream printed = new ByteArrayOutputStream();
		System.setOut(new PrintStream(printed, true));
		String left;
		try {
			b.run();
			left = "returned";
		} catch (Throwable e) {
			left = "threw " + e.getClass().getName() + ": " + e.getMessage();
		}
		System.setOut(std);
		std.println(name + ": printed [" + printed.toString().trim() + "] and " + left);
	}

	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		u = (sun.misc.Unsafe) uf.get(null);
		// reporterror prints only while SignLink is active, and then waits for
		// its request to be picked up: a thread stands in for the request loop.
		SignLink.active = true;
		Thread t = new Thread(() -> { while (true) { if (SignLink.urlreq != null) SignLink.urlreq = null; try { Thread.sleep(5); } catch (Exception e) { } } });
		t.setDaemon(true);
		t.start();

		// npc list of 2, the packet keeps 3
		Client c1 = mk();
		c1.npcCount = 2;
		c1.npcIds[0] = 5;
		c1.npcIds[1] = 6;
		c1.npcs[5] = new ClientNpc();
		c1.npcs[6] = new ClientNpc();
		run("npc-too-many", () -> c1.getNpcPos(1, new Packet(new byte[] { 0x03 })));

		// empty npc packet of 1 byte, told it is 3 long
		Client c2 = mk();
		run("npc-size", () -> c2.getNpcPos(3, new Packet(new byte[] { 0x00 })));

		// npcs 7, 8, 9; bits: count 3 | keep | keep | remove
		Client c3 = mk();
		c3.entityRemovalIds = c3.npcIds;
		c3.npcCount = 3;
		for (int i = 0; i < 3; i++) {
			c3.npcIds[i] = 7 + i;
			c3.npcs[7 + i] = new ClientNpc();
		}
		run("npc-null-entry", () -> c3.getNpcPos(2, new Packet(new byte[] { 0x03, 0x38 })));

		// player list of 1, the packet keeps 5; bits: local unchanged | count 5
		Client c4 = mk();
		c4.playerCount = 1;
		c4.playerIds[0] = 5;
		c4.players[5] = new ClientPlayer();
		run("player-too-many", () -> c4.getPlayerPos(2, new Packet(new byte[] { 0x02, (byte) 0x80 })));

		// empty player packet of 2 bytes, told it is 1 long
		Client c5 = mk();
		run("player-size", () -> c5.getPlayerPos(1, new Packet(new byte[] { 0x00, 0x00 })));

		// players 7, 8, 9; bits: local unchanged | count 3 | keep | keep | remove
		Client c6 = mk();
		c6.entityRemovalIds = c6.playerIds;
		c6.playerCount = 3;
		for (int i = 0; i < 3; i++) {
			c6.playerIds[i] = 7 + i;
			c6.players[7 + i] = new ClientPlayer();
		}
		run("player-null-entry", () -> c6.getPlayerPos(2, new Packet(new byte[] { 0x01, (byte) 0x9C })));
	}
}
