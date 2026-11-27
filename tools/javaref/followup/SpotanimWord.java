import jagex2.client.Client;
import jagex2.dash3d.ClientNpc;
import jagex2.dash3d.ClientPlayer;
import jagex2.io.Packet;

// SpotanimWord
//
// Client.getPlayerExtendedInfo (Client.java:8234-8247 @2e62978) and
// getNpcPosExtended (8458-8471) on the unmodified client: the spotanim word is
// read with g4(), a signed int, so `word >> 16` (the height, spotanimHeight)
// is negative when the word's top bit is set, while the delay is its low 16
// bits. One line per word, for a player and an npc; loopCycle is 1000.
public class SpotanimWord {
	public static void main(String[] a) throws Exception {
		java.lang.reflect.Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		Client c = (Client) u.allocateInstance(Client.class);
		Client.loopCycle = 1000;
		int[] words = { 0x00640005, 0x00000000, 0x0000FFFF, 0x00010000, 0x7FFFFFFF, 0x80000000, 0x80000001, 0xFF9C0003, 0xFFFF0000, 0xFFFFFFFF };
		for (int k = 0; k < words.length; k++) {
			int w = words[k];
			int id = k == 1 ? 65535 : 5;
			byte[] word = { (byte) (id >> 8), (byte) id, (byte) (w >> 24), (byte) (w >> 16), (byte) (w >> 8), (byte) w };

			ClientPlayer player = (ClientPlayer) u.allocateInstance(ClientPlayer.class);
			c.getPlayerExtendedInfo(0x100, new Packet(word), 0, player);

			ClientNpc npc = (ClientNpc) u.allocateInstance(ClientNpc.class);
			byte[] nb = new byte[7];
			nb[0] = 0x40;
			System.arraycopy(word, 0, nb, 1, 6);
			c.entityUpdateCount = 1;
			c.entityUpdateIds = new int[] { 0 };
			c.npcs = new ClientNpc[] { npc };
			c.getNpcPosExtended(0, new Packet(nb));

			System.out.println(String.format("word %08X id %d: player id %d height %d lastCycle %d frame %d cycle %d | npc id %d height %d lastCycle %d frame %d cycle %d", w, id,
				player.spotanimId, player.spotanimHeight, player.spotanimLastCycle, player.spotanimFrame, player.spotanimCycle,
				npc.spotanimId, npc.spotanimHeight, npc.spotanimLastCycle, npc.spotanimFrame, npc.spotanimCycle));
		}
	}
}
