// ProjectileEntity.updateVelocity/update lifted verbatim from
// jagex2/dash3d/entity/ProjectileEntity.java:98-126 @cc3781d (seq branch dropped),
// then the three (int) casts of deob/client.java:6449 (pushProjectiles).
public class ProjNaN {
	int srcX, srcZ, srcY, lastCycle, peakPitch, arc;
	double x, y, z, velocityX, velocityY, velocityZ, velocity, accelerationY;
	boolean mobile = false;
	int yaw, pitch;

	void updateVelocity(int arg0, int arg1, int arg2, int arg4) {
		double var6;
		if (!mobile) {
			var6 = arg2 - srcX;
			double var8 = (double) (arg1 - srcZ);
			double var10 = Math.sqrt(var6 * var6 + var8 * var8);
			x = (double) srcX + var6 * (double) arc / var10;
			z = (double) srcZ + var8 * (double) arc / var10;
			y = srcY;
		}
		var6 = lastCycle + 1 - arg4;
		velocityX = ((double) arg2 - x) / var6;
		velocityZ = ((double) arg1 - z) / var6;
		velocity = Math.sqrt(velocityX * velocityX + velocityZ * velocityZ);
		if (!mobile) {
			velocityY = -velocity * Math.tan((double) peakPitch * 0.02454369D);
		}
		accelerationY = ((double) arg0 - y - velocityY * var6) * 2.0D / (var6 * var6);
	}

	void update(int arg1) {
		mobile = true;
		x += velocityX * (double) arg1;
		z += velocityZ * (double) arg1;
		y += velocityY * (double) arg1 + accelerationY * 0.5D * (double) arg1 * (double) arg1;
		velocityY += accelerationY * (double) arg1;
		yaw = (int) (Math.atan2(velocityX, velocityZ) * 325.949D) + 1024 & 0x7FF;
		pitch = (int) (Math.atan2(velocityY, velocity) * 325.949D) & 0x7FF;

	}

	static void run(String name, int srcX, int srcZ, int dstX, int dstZ) {
		ProjNaN p = new ProjNaN();
		p.srcX = srcX;
		p.srcZ = srcZ;
		p.srcY = -160;
		p.lastCycle = 130;
		p.peakPitch = 16;
		p.arc = 64;
		p.updateVelocity(-200, dstZ, dstX, 100);
		p.update(1);
		System.out.println(name + " x=" + p.x + " y=" + p.y + " z=" + p.z + " (int)x=" + (int) p.x + " (int)y=" + (int) p.y + " (int)z=" + (int) p.z + " yaw=" + p.yaw + " pitch=" + p.pitch);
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
