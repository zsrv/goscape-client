import deob.client;
import jagex2.dash3d.entity.NpcEntity;
import jagex2.dash3d.entity.PlayerEntity;
import jagex2.io.Packet;
import sign.signlink;
import java.io.*;
import java.lang.reflect.Field;

// EekSites
//
// The six protocol checks of the npc and player position packets, on the
// unmodified client (allocated without its constructor). Each reports a line
// through signlink.reporterror and throws RuntimeException("eek"):
//
//   getNpcPosOldVis     client.java:8355-8358 @cc3781d   "<user> Too many npcs"
//   getNpcPos           3599-3602     "<user> size mismatch in getnpcpos - pos:<pos> psize:<psize>"
//   getNpcPos           3603-3608     "<user> null entry in npc list - pos:<i> size:<n>"
//   getPlayerOldVis     3697-3700     "<user> Too many players"
//   getPlayer           7859-7862     "Error packet size mismatch in getplayer pos:<pos> psize:<psize>"
//   getPlayer           7863-7868     "<user> null entry in pl list - pos:<i> size:<n>"
//
// One line per case: what the call printed and what it threw. The two "null
// entry" checks cannot fail on a packet alone — every id the packet keeps is
// stamped with the current cycle, and only ids with another stamp are dropped
// — so those cases give the client one array for both the id list and the
// removal list: removing the third entity then overwrites the first slot of
// the id list with an id that is dropped.
public class EekSites {
	static sun.misc.Unsafe u;

	static client mk() throws Exception {
		client c = (client) u.allocateInstance(client.class);
		c.username = "tester";
		c.players = new PlayerEntity[2048];
		c.playerIds = new int[2048];
		c.entityUpdateIds = new int[2048];
		c.entityRemovalIds = new int[1000];
		c.npcs = new NpcEntity[8192];
		c.npcIds = new int[8192];
		client.loopCycle = 100;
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
		// reporterror prints only while signlink is active, and then waits for
		// its request to be picked up: a thread stands in for the request loop.
		signlink.active = true;
		Thread t = new Thread(() -> { while (true) { if (signlink.urlreq != null) signlink.urlreq = null; try { Thread.sleep(5); } catch (Exception e) { } } });
		t.setDaemon(true);
		t.start();

		// npc list of 2, the packet keeps 3
		client c1 = mk();
		c1.npcCount = 2;
		c1.npcIds[0] = 5;
		c1.npcIds[1] = 6;
		c1.npcs[5] = new NpcEntity();
		c1.npcs[6] = new NpcEntity();
		run("npc-too-many", () -> c1.getNpcPos(new Packet(new byte[] { 0x03 }), 1));

		// empty npc packet of 1 byte, told it is 3 long
		client c2 = mk();
		run("npc-size", () -> c2.getNpcPos(new Packet(new byte[] { 0x00 }), 3));

		// npcs 7, 8, 9; bits: count 3 | keep | keep | remove
		client c3 = mk();
		c3.entityRemovalIds = c3.npcIds;
		c3.npcCount = 3;
		for (int i = 0; i < 3; i++) {
			c3.npcIds[i] = 7 + i;
			c3.npcs[7 + i] = new NpcEntity();
		}
		run("npc-null-entry", () -> c3.getNpcPos(new Packet(new byte[] { 0x03, 0x38 }), 2));

		// player list of 1, the packet keeps 5; bits: local unchanged | count 5
		client c4 = mk();
		c4.playerCount = 1;
		c4.playerIds[0] = 5;
		c4.players[5] = new PlayerEntity();
		run("player-too-many", () -> c4.getPlayer(new Packet(new byte[] { 0x02, (byte) 0x80 }), 2));

		// empty player packet of 2 bytes, told it is 1 long
		client c5 = mk();
		run("player-size", () -> c5.getPlayer(new Packet(new byte[] { 0x00, 0x00 }), 1));

		// players 7, 8, 9; bits: local unchanged | count 3 | keep | keep | remove
		client c6 = mk();
		c6.entityRemovalIds = c6.playerIds;
		c6.playerCount = 3;
		for (int i = 0; i < 3; i++) {
			c6.playerIds[i] = 7 + i;
			c6.players[7 + i] = new PlayerEntity();
		}
		run("player-null-entry", () -> c6.getPlayer(new Packet(new byte[] { 0x01, (byte) 0x9C }), 2));
	}
}
