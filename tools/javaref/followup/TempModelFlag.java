import jagex2.config.*;
import jagex2.dash3d.*;
import jagex2.graphics.*;
import jagex2.io.*;
import java.io.*;
import java.util.zip.GZIPInputStream;

// TempModelFlag <cache dir> high|low|npcs
//
// Prints Model.empty.picking (the shared temp model) across npc and player builds: a
// size-2 npc, a player (high / low memory), the npc again through NpcType.getModel
// and through ClientNpc.getModel. Revision 244 has no npc-shaped players.
// Expected values of TestPlayerSetsTempModelMouseCheck (playerentity).
public class TempModelFlag {
	static byte[] gunzip(byte[] raw) throws IOException {
		GZIPInputStream in = new GZIPInputStream(new ByteArrayInputStream(raw, 0, raw.length - 2));
		ByteArrayOutputStream out = new ByteArrayOutputStream();
		byte[] buf = new byte[65536];
		int n;
		while ((n = in.read(buf)) != -1) out.write(buf, 0, n);
		return out.toByteArray();
	}
	static ClientPlayer player(boolean lowMem) {
		Packet p = new Packet(new byte[200]);
		p.p1(0); p.p1(0);
		int[] kit = { 0, 0, 0, 0, 256 + 18, 0, 256 + 26, 256 + 36, 256 + 0, 256 + 33, 256 + 42, 256 + 10 };
		for (int k : kit) { if (k == 0) p.p1(0); else p.p2(k); }
		for (int i = 0; i < 5; i++) p.p1(0);
		for (int i = 0; i < 7; i++) p.p2(65535);
		p.p8(0L); p.p1(3); p.p2(0);
		ClientPlayer pl = new ClientPlayer();
		pl.lowMemory = lowMem;
		pl.read(p);
		return pl;
	}
	public static void main(String[] a) throws Exception {
		String cache = a[0];
		RandomAccessFile dat = new RandomAccessFile(cache + "/main_file_cache.dat", "r");
		FileStream fs0 = new FileStream(1, new RandomAccessFile(cache + "/main_file_cache.idx0", "r"), dat, 2000000);
		RandomAccessFile idx1 = new RandomAccessFile(cache + "/main_file_cache.idx1", "r");
		FileStream fs1 = new FileStream(2, idx1, dat, 2000000);
		Jagfile config = new Jagfile(fs0.read(2));
		SeqType.unpack(config);
		NpcType.unpack(config);
		IdkType.unpack(config);
		ObjType.unpack(config);
		SpotAnimType.unpack(config);
		int numModels = (int) (idx1.length() / 6);
		Model.init(numModels, new OnDemandProvider());
		for (int id = 0; id < numModels; id++) {
			byte[] raw = fs1.read(id);
			if (raw == null || raw.length < 2) continue;
			try { Model.unpack(id, gunzip(raw)); } catch (Exception e) { }
		}
		int big = 49, small = 0;
		String mode = a[1];
		System.out.println("mode " + mode + " big size=" + NpcType.get(big).size + " small size=" + NpcType.get(small).size);
		if (mode.equals("npcs")) {
			int[] seq = { 49, 50, 0, 49, 50 };
			for (int id : seq) System.out.println("npc " + id + " size=" + NpcType.get(id).size + " -> " + NpcType.get(id).getModel(-1, -1, null).picking);
			return;
		}
		System.out.println("initial " + Model.empty.picking);
		System.out.println("npc big   -> " + NpcType.get(big).getModel(-1, -1, null).picking);
		ClientPlayer pl;
		pl = player(mode.equals("low"));
		Model m = pl.getModel();
		System.out.println("player    -> " + (m == null ? "null" : m.picking + " isTemp=" + (m == Model.empty)) + " temp=" + Model.empty.picking);
		System.out.println("npc big   -> " + NpcType.get(big).getModel(-1, -1, null).picking);
		// ClientNpc with a size-2 type
		ClientNpc n = new ClientNpc();
		n.type = NpcType.get(big);
		System.out.println("ClientNpc big -> " + n.getModel().picking);
	}
}
