import jagex2.config.*;
import jagex2.io.*;
import java.io.*;

// EmptyOps <cache dir>: counts config op / iop entries that are non-null but
// empty (Java: a menu entry with no verb) in the cache.
public class EmptyOps {
	static int empty(String[] a) { int n = 0; if (a != null) for (String s : a) if (s != null && s.length() == 0) n++; return n; }
	static int set(String[] a) { int n = 0; if (a != null) for (String s : a) if (s != null) n++; return n; }
	public static void main(String[] a) throws Exception {
		String cache = a[0];
		RandomAccessFile dat = new RandomAccessFile(cache + "/main_file_cache.dat", "r");
		FileStream fs0 = new FileStream(new RandomAccessFile(cache + "/main_file_cache.idx0", "r"), 2000000, 1, dat);
		JagFile config = new JagFile(fs0.read(2));
		ObjType.unpack(config); LocType.unpack(config); NpcType.unpack(config);
		int e = 0, s = 0;
		for (int i = 0; i < ObjType.count; i++) { ObjType t = ObjType.get(i); e += empty(t.op) + empty(t.iop); s += set(t.op) + set(t.iop); }
		System.out.println("obj op/iop: set=" + s + " empty=" + e);
		e = 0; s = 0;
		for (int i = 0; i < LocType.count; i++) { LocType t = LocType.get(i); e += empty(t.op); s += set(t.op); }
		System.out.println("loc op: set=" + s + " empty=" + e);
		e = 0; s = 0;
		for (int i = 0; i < NpcType.count; i++) { NpcType t = NpcType.get(i); e += empty(t.op); s += set(t.op); }
		System.out.println("npc op: set=" + s + " empty=" + e);
	}
}
