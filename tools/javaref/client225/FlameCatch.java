import deob.client;

// FlameCatch
//
// client.runFlames (client.java:6695-6724 @cc3781d) on the unmodified client,
// with the loop condition set and no flame buffers: updateFlames throws a
// NullPointerException on its first write to flameBuffer3 (3225 / 3234), the
// catch-all around the loop (6722) swallows it, and the statement after the
// try (6723) still clears flameThread. flameActive is left as it was, so
// nothing restarts the flames.
public class FlameCatch {
	public static void main(String[] a) throws Exception {
		java.lang.reflect.Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		client c = (client) ((sun.misc.Unsafe) uf.get(null)).allocateInstance(client.class);
		c.flameActive = true;
		String escaped = "nothing";
		try {
			c.runFlames();
		} catch (Throwable t) {
			escaped = t.toString();
		}
		System.out.println("runFlames, no flame buffers: escaped=" + escaped + " flameThread=" + c.flameThread + " flameActive=" + c.flameActive);
	}
}
