import jagex2.client.Client;
import jagex2.graphics.Pix3D;

// BuildFail (rev 245.2)
//
// Calls the reference client's unmodified buildScene (Client.java:3303-3439
// @176a85f) on a client that has no scene and no on-demand loader: the build
// throws inside the try block on scene.reset(), the empty catch swallows it,
// the tail runs, and the tail's onDemand.clearPrefetches() - outside the try -
// throws out of the method.
//
// Run with -Djava.awt.headless=false: Client is an Applet.
public class BuildFail {
	public static void main(String[] a) {
		Client c = new Client();
		c.minimapLevel = 3;
		Pix3D.poolSize = 0;
		Pix3D.texelPool = null;
		String escaped = "none";
		try {
			c.buildScene();
		} catch (Exception e) {
			escaped = e.getClass().getSimpleName() + " at Client.java:" + e.getStackTrace()[0].getLineNumber();
		}
		System.out.println("minimapLevel=" + c.minimapLevel + " poolSize=" + Pix3D.poolSize + " texelPool=" + (Pix3D.texelPool == null ? "null" : Pix3D.texelPool.length + "x" + Pix3D.texelPool[0].length) + " escaped=" + escaped);
	}
}
