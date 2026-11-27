// Lifted from deob/client.java:8477-8490 @cc3781d (sortObjStacks top-of-pile selection), arithmetic verbatim.
public class ShowObject {
	// each obj: {id, cost, stackable(0/1), count}
	static String top(int[][] objs) {
		int var4 = -99999999;
		int[] var5 = null;
		for (int[] var6 : objs) {
			int var8 = var6[1];
			if (var6[2] == 1) {
				var8 *= var6[3] + 1;
			}
			if (var8 > var4) {
				var4 = var8;
				var5 = var6;
			}
		}
		if (var5 == null) {
			return "NPE(addHead(null)) best=" + var4; // LinkList.addHead dereferences arg1.prev
		}
		return "top=" + var5[0] + " value=" + var4;
	}

	public static void main(String[] a) {
		System.out.println("normal " + top(new int[][] { { 1, 10, 1, 100 }, { 2, 500, 0, 1 } }));
		System.out.println("wrap-negative-vs-cheap " + top(new int[][] { { 1, 65000, 1, 33040 }, { 2, 1, 0, 1 } }));
		System.out.println("wrap-negative-alone " + top(new int[][] { { 1, 65000, 1, 33040 } }));
		System.out.println("wrap-g2max " + top(new int[][] { { 1, 40000, 1, 65535 }, { 2, 1, 0, 1 } }));
		System.out.println("wrap-positive " + top(new int[][] { { 1, 131073, 1, 32767 }, { 2, 40000, 0, 1 } }));
		System.out.println("no-wrap-just-below " + top(new int[][] { { 1, 65000, 1, 33037 }, { 2, 1, 0, 1 } }));
	}
}
