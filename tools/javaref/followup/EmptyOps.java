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
		FileStream fs0 = new FileStream(dat, 500000, new RandomAccessFile(cache + "/main_file_cache.idx0", "r"), 1, (byte) 4);
		JagFile config = new JagFile(fs0.readFromFile(2), 0);
		ObjType.init(config); LocType.init(config); NpcType.init(config);
		int e = 0, s = 0;
		for (int i = 0; i < ObjType.numDefinitions; i++) { ObjType t = ObjType.list(i); e += empty(t.op) + empty(t.iop); s += set(t.op) + set(t.iop); }
		System.out.println("obj op/iop: set=" + s + " empty=" + e);
		e = 0; s = 0;
		for (int i = 0; i < LocType.numDefinitions; i++) { LocType t = LocType.list(i); e += empty(t.op); s += set(t.op); }
		System.out.println("loc op: set=" + s + " empty=" + e);
		e = 0; s = 0;
		for (int i = 0; i < NpcType.numDefinitions; i++) { NpcType t = NpcType.list(i); e += empty(t.op); s += set(t.op); }
		System.out.println("npc op: set=" + s + " empty=" + e);
	}
}
