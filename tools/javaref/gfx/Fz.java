public class Fz {
	int s;
	Fz(int seed) { s = seed; }
	int next() { s ^= s << 13; s ^= s >>> 17; s ^= s << 5; return s; }
	int r(int lo, int hi) { return lo + (int) ((next() & 0x7fffffffL) % (long) (hi - lo + 1)); }
	boolean b() { return (next() & 0x10000) != 0; }
	static int hash(int[] a) { int h = 17; for (int v : a) h = h * 31 + v; return h; }
	static String exc(Throwable t) {
		if (t instanceof ArrayIndexOutOfBoundsException || t instanceof NullPointerException || t instanceof NegativeArraySizeException) return "IDX";
		if (t instanceof ArithmeticException) return "DIV";
		return t.getClass().getSimpleName();
	}
}
