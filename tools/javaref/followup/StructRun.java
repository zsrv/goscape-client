import jagex2.datastruct.*;

// StructRun <ops>
//
// Drives the reference LinkList, DoublyLinkList, HashTable and LruCache
// (jagex2/datastruct @cc3781d) with generated operations and prints each one
// with its result. Twenty nodes are shared by the LinkList and the
// DoublyLinkList (two independent pointer pairs); the HashTable and the
// LruCache have nodes of their own. The LruCache is used the way every caller
// uses it: get, and put on a miss.
//   ll addtail|addhead|unlink <id>     ll removehead|iter|riter|clear => <ids>
//   dl push|uncache <id>               dl pop => <id>
//   ht put <key> <id>                  ht get <key> => <id>
//   lru get <key> => hit <id> | miss <id>   lru clear
public class StructRun {
	static final class N extends DoublyLinkable { final int id; N(int id) { this.id = id; } }
	static int seed = 0x13579BDF;
	static int rnd(int n) { seed ^= seed << 13; seed ^= seed >>> 17; seed ^= seed << 5; return (int) ((seed & 0x7FFFFFFFL) % n); }
	static String id(Linkable l) { return l == null ? "-" : String.valueOf(((N) l).id); }

	public static void main(String[] a) {
		int ops = Integer.parseInt(a[0]);
		N[] nodes = new N[20];
		for (int i = 0; i < 20; i++) nodes[i] = new N(i);
		LinkList ll = new LinkList();
		DoublyLinkList dl = new DoublyLinkList();
		HashTable ht = new HashTable(8);
		N[] hn = new N[40];
		for (int i = 0; i < 40; i++) hn[i] = new N(i);
		LruCache lru = new LruCache(6);
		int next = 0;
		for (int op = 0; op < ops; op++) {
			int k = rnd(100);
			if (k < 12) { int i = rnd(20); ll.addTail(nodes[i]); System.out.println("ll addtail " + i); }
			else if (k < 20) { int i = rnd(20); ll.addHead(nodes[i]); System.out.println("ll addhead " + i); }
			else if (k < 26) { System.out.println("ll removehead => " + id(ll.removeHead())); }
			else if (k < 30) { int i = rnd(20); nodes[i].unlink(); System.out.println("ll unlink " + i); }
			else if (k < 35) {
				StringBuilder sb = new StringBuilder();
				for (Linkable n = ll.head(); n != null; n = ll.next()) sb.append(id(n)).append(',');
				System.out.println("ll iter => " + sb);
			} else if (k < 39) {
				StringBuilder sb = new StringBuilder();
				for (Linkable n = ll.tail(); n != null; n = ll.prev()) sb.append(id(n)).append(',');
				System.out.println("ll riter => " + sb);
			} else if (k < 40) { ll.clear(); System.out.println("ll clear"); }
			else if (k < 54) { int i = rnd(20); dl.push(nodes[i]); System.out.println("dl push " + i); }
			else if (k < 62) { System.out.println("dl pop => " + id(dl.pop())); }
			else if (k < 68) { int i = rnd(20); nodes[i].uncache(); System.out.println("dl uncache " + i); }
			else if (k < 76) { int i = rnd(40); long key = rnd(64) - 16; ht.put(key, hn[i]); System.out.println("ht put " + key + " " + i); }
			else if (k < 84) { long key = rnd(64) - 16; System.out.println("ht get " + key + " => " + id(ht.get(key))); }
			else if (k < 99) {
				long key = rnd(14);
				DoublyLinkable hit = lru.get(key);
				if (hit == null) { lru.put(key, new N(next)); System.out.println("lru get " + key + " => miss " + next); next++; }
				else System.out.println("lru get " + key + " => hit " + id(hit));
			} else { lru.clear(); System.out.println("lru clear"); }
		}
	}
}
