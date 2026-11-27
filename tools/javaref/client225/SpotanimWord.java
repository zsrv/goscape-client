import deob.client;
import jagex2.dash3d.entity.NpcEntity;
import jagex2.dash3d.entity.PlayerEntity;
import jagex2.io.Packet;

// SpotanimWord
//
// client.getPlayerExtended (client.java:10532-10545 @cc3781d) and
// getNpcPosExtended (1598-1611) on the unmodified client: the spotanim word is
// read with g4(), a signed int, so `word >> 16` (the height, spotanimOffset)
// is negative when the word's top bit is set, while the delay is its low 16
// bits. One line per word, for a player and an npc; loopCycle is 1000.
public class SpotanimWord {
	public static void main(String[] a) throws Exception {
		java.lang.reflect.Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		client c = (client) u.allocateInstance(client.class);
		client.loopCycle = 1000;
		int[] words = { 0x00640005, 0x00000000, 0x0000FFFF, 0x00010000, 0x7FFFFFFF, 0x80000000, 0x80000001, 0xFF9C0003, 0xFFFF0000, 0xFFFFFFFF };
		for (int k = 0; k < words.length; k++) {
			int w = words[k];
			int id = k == 1 ? 65535 : 5;
			byte[] word = { (byte) (id >> 8), (byte) id, (byte) (w >> 24), (byte) (w >> 16), (byte) (w >> 8), (byte) w };

			PlayerEntity player = (PlayerEntity) u.allocateInstance(PlayerEntity.class);
			c.getPlayerExtended(0, 0x100, new Packet(word), player);

			NpcEntity npc = (NpcEntity) u.allocateInstance(NpcEntity.class);
			byte[] nb = new byte[7];
			nb[0] = 0x40;
			System.arraycopy(word, 0, nb, 1, 6);
			c.entityUpdateCount = 1;
			c.entityUpdateIds = new int[] { 0 };
			c.npcs = new NpcEntity[] { npc };
			c.getNpcPosExtended(new Packet(nb));

			System.out.println(String.format("word %08X id %d: player id %d height %d lastCycle %d frame %d cycle %d | npc id %d height %d lastCycle %d frame %d cycle %d", w, id,
				player.spotanimId, player.spotanimOffset, player.spotanimLastCycle, player.spotanimFrame, player.spotanimCycle,
				npc.spotanimId, npc.spotanimOffset, npc.spotanimLastCycle, npc.spotanimFrame, npc.spotanimCycle));
		}
	}
}
