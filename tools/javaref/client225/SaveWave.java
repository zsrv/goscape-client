import deob.client;
import sign.signlink;

// SaveWave
//
// client.saveWave (client.java:5772-5774 @cc3781d) on the unmodified client,
// with signlink.wavesave behind it (signlink.java:317-330): a null buffer, a
// null buffer with an oversize length, and lengths on both sides of the
// 2,000,000-byte limit. The request slot is emptied between calls, as the
// signlink thread would; the last line shows the busy-slot reject, which the
// port's in-memory audio seam has no counterpart for.
public class SaveWave {
	public static void main(String[] a) throws Exception {
		java.lang.reflect.Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		client c = (client) ((sun.misc.Unsafe) uf.get(null)).allocateInstance(client.class);
		System.out.println("saveWave(null, 5) = " + c.saveWave(null, 5) + " savereq=" + signlink.savereq);
		System.out.println("saveWave(null, 2000001) = " + c.saveWave(null, 2000001) + " savereq=" + signlink.savereq);
		System.out.println("saveWave(2000001 bytes) = " + c.saveWave(new byte[2000001], 2000001) + " savereq=" + signlink.savereq);
		System.out.println("saveWave(2000000 bytes) = " + c.saveWave(new byte[2000000], 2000000) + " savereq=" + signlink.savereq);
		signlink.savereq = null;
		System.out.println("saveWave(1 byte) = " + c.saveWave(new byte[1], 1) + " savereq=" + signlink.savereq);
		System.out.println("saveWave(1 byte), slot busy = " + c.saveWave(new byte[1], 1) + " savereq=" + signlink.savereq);
	}
}
