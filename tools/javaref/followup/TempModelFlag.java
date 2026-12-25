import jagex2.config.*;
import jagex2.dash3d.*;
import jagex2.graphics.*;
import jagex2.io.*;
import java.io.*;
import java.util.zip.GZIPInputStream;

// TempModelFlag <cache dir> high|low|lowmog|highmog
//
// Prints Model.tempModel.useAABBMouseCheck across npc and player builds: a
// size-2 npc, a player (high / low memory, plain or transmogged into that npc),
// the npc again through NpcType.getTempModel and through ClientNpc.getTempModel.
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
	static ClientPlayer player(boolean lowMem, int transmog) {
		Packet p = new Packet(new byte[200], 15787);
		p.p1(0); p.p1(0);
		if (transmog >= 0) {
			p.p2(65535); p.p2(transmog);
		} else {
			int[] kit = { 0, 0, 0, 0, 256 + 18, 0, 256 + 26, 256 + 36, 256 + 0, 256 + 33, 256 + 42, 256 + 10 };
			for (int k : kit) { if (k == 0) p.p1(0); else p.p2(k); }
		}
		for (int i = 0; i < 5; i++) p.p1(0);
		for (int i = 0; i < 7; i++) p.p2(65535);
		p.p8(0L); p.p1(3); p.p2(0);
		ClientPlayer pl = new ClientPlayer();
		pl.field477 = lowMem;
		pl.setAppearance(p);
		return pl;
	}
	public static void main(String[] a) throws Exception {
		String cache = a[0];
		RandomAccessFile dat = new RandomAccessFile(cache + "/main_file_cache.dat", "r");
		FileStream fs0 = new FileStream(dat, 500000, new RandomAccessFile(cache + "/main_file_cache.idx0", "r"), 1, (byte) 4);
		RandomAccessFile idx1 = new RandomAccessFile(cache + "/main_file_cache.idx1", "r");
		FileStream fs1 = new FileStream(dat, 500000, idx1, 2, (byte) 4);
		JagFile config = new JagFile(fs0.readFromFile(2), 0);
		SeqType.init(config);
		NpcType.init(config);
		IdkType.init(config);
		ObjType.init(config);
		SpotType.init(config);
		int numModels = (int) (idx1.length() / 6);
		Model.init(numModels, new OnDemandProvider());
		for (int id = 0; id < numModels; id++) {
			byte[] raw = fs1.readFromFile(id);
			if (raw == null || raw.length < 2) continue;
			try { Model.unpack(gunzip(raw), id); } catch (Exception e) { }
		}
		int big = 49, small = 0;
		String mode = a[1];
		System.out.println("mode " + mode + " big size=" + NpcType.list(big).size + " small size=" + NpcType.list(small).size);
		System.out.println("initial " + Model.tempModel.useAABBMouseCheck);
		System.out.println("npc big   -> " + NpcType.list(big).getTempModel(-1, -1, null).useAABBMouseCheck);
		ClientPlayer pl;
		if (mode.equals("high")) pl = player(false, -1);
		else if (mode.equals("low")) pl = player(true, -1);
		else if (mode.equals("lowmog")) pl = player(true, big);
		else pl = player(false, big);
		Model m = pl.getTempModel();
		System.out.println("player    -> " + (m == null ? "null" : m.useAABBMouseCheck + " isTemp=" + (m == Model.tempModel)) + " temp=" + Model.tempModel.useAABBMouseCheck);
		System.out.println("npc big   -> " + NpcType.list(big).getTempModel(-1, -1, null).useAABBMouseCheck);
		// ClientNpc with a size-2 type
		ClientNpc n = new ClientNpc();
		n.type = NpcType.list(big);
		System.out.println("ClientNpc big -> " + n.getTempModel().useAABBMouseCheck);
	}
}
