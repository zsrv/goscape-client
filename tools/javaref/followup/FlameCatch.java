import jagex2.client.Client;

// FlameCatch
//
// Client.runFlames (Client.java:11569-11599 @176a85f) on the unmodified
// client, with the loop condition set and no flame buffers: updateFlames
// throws a NullPointerException on its first write to flameBuffer2 (11607),
// the catch-all around the loop (11597) swallows it, and the statement after
// the try (11598) still clears flameThread. flameActive is left as it was, so
// nothing restarts the flames. flameCycle (11576) has counted the one pass the
// loop began.
public class FlameCatch {
	public static void main(String[] a) throws Exception {
		java.lang.reflect.Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		Client c = (Client) ((sun.misc.Unsafe) uf.get(null)).allocateInstance(Client.class);
		c.flameActive = true;
		String escaped = "nothing";
		try {
			c.runFlames();
		} catch (Throwable t) {
			escaped = t.toString();
		}
		System.out.println("runFlames, no flame buffers: escaped=" + escaped + " flameThread=" + c.flameThread + " flameActive=" + c.flameActive + " flameCycle=" + c.flameCycle);
	}
}
