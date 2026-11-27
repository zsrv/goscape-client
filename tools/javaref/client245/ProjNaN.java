import jagex2.client.Client;
import jagex2.config.SpotAnimType;
import jagex2.dash3d.ClientProj;
import jagex2.dash3d.Sprite;
import jagex2.dash3d.Square;
import jagex2.dash3d.World3D;

// ProjNaN (rev 245.2)
//
// Calls the reference client's unmodified pushProjectiles
// (Client.java:5991-6023 @176a85f) with a projectile whose target point is its
// own source point: ClientProj.updateVelocity (ClientProj.java:99-116) divides
// 0 by 0, x/y/z are NaN, and the (int) casts at Client.java:6020 hand
// World3D.addTemporary (0, 0, 0). Prints the projectile and the sprite the
// scene holds for it, then Java's (int) cast of a few doubles.
//
// Run with -Djava.awt.headless=false: Client is an Applet.
public class ProjNaN {
	static void run(String name, int srcX, int srcZ, int dstX, int dstZ) {
		SpotAnimType.types = new SpotAnimType[] { new SpotAnimType() };
		Client c = new Client();
		c.levelTileFlags = new byte[4][104][104];
		c.levelHeightmap = new int[4][105][105];
		c.scene = new World3D(c.levelHeightmap, 104, 104, 4);
		c.sceneDelta = 1;
		Client.loopCycle = 100;
		// srcY, arc, level, srcZ, endCycle, dstHeight, graphic, peak, target, srcX, startCycle
		ClientProj p = new ClientProj(-160, 64, 0, srcZ, 130, 0, 0, 16, 0, srcX, 90);
		p.updateVelocity(dstX, dstZ, 100, -200);
		c.projectiles.push(p);
		c.pushProjectiles();
		StringBuilder sb = new StringBuilder();
		for (int x = 0; x < 104; x++) {
			for (int z = 0; z < 104; z++) {
				Square sq = c.scene.levelTiles[0][x][z];
				if (sq != null) {
					for (int i = 0; i < sq.primaryCount; i++) {
						Sprite s = sq.sprite[i];
						sb.append(" tile(" + x + "," + z + ") sprite x=" + s.x + " y=" + s.y + " z=" + s.z + " angle=" + s.angle);
					}
				}
			}
		}
		System.out.println(name + " x=" + p.x + " y=" + p.y + " z=" + p.z + " yaw=" + p.yaw + " pitch=" + p.pitch + " ->" + (sb.length() == 0 ? " (no sprite)" : sb.toString()));
	}

	public static void main(String[] a) {
		run("src==dst", 6464, 6464, 6464, 6464);
		run("src!=dst", 6464, 6464, 6720, 6592);
		double[] vs = { Double.NaN, Double.POSITIVE_INFINITY, Double.NEGATIVE_INFINITY, 1e10, -1e10, 2147483647.5, -2147483648.5, 2.9, -2.9, 0.0, -0.0 };
		for (double v : vs) {
			System.out.println("d2i " + v + " -> " + (int) v);
		}
	}
}
