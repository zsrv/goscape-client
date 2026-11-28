import jagex2.client.Client;

// FlameCatch
//
// Client.renderFlames (Client.java:11083-11114 @2e62978) on the unmodified
// client, with the loop condition set and no flame buffers: updateFlames
// throws a NullPointerException on its first write to flameBuffer2 (11122 /
// 11129), the catch-all around the loop (11112) swallows it, and the
// statement after the try (11113) still clears flameThread. flameActive is
// left as it was, so nothing restarts the flames. flameCycle (11091) has
// counted the one pass the loop began.
public class FlameCatch {
	public static void main(String[] a) throws Exception {
		java.lang.reflect.Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		Client c = (Client) ((sun.misc.Unsafe) uf.get(null)).allocateInstance(Client.class);
		c.flameActive = true;
		String escaped = "nothing";
		try {
			c.renderFlames();
		} catch (Throwable t) {
			escaped = t.toString();
		}
		System.out.println("renderFlames, no flame buffers: escaped=" + escaped + " flameThread=" + c.flameThread + " flameActive=" + c.flameActive + " flameCycle=" + c.flameCycle);
	}
}
