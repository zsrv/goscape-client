// ColourTable
//
// Pix3D.setBrightness's HSL -> RGB loop and setGamma (Pix3D.java:254-316,
// 333-345 @cc3781d), bodies verbatim except that the Math.random() brightness
// jitter is removed so the brightness can be given, and the texture palettes
// (which need the cache) are left out. Prints, per brightness,
//   table <brightness bits> <h = h*31 + colourTable[i] over the 65536 entries>
public class ColourTable {
	static int[] colourTable = new int[65536];

	static void setBrightness(double arg1) {
		double var28 = arg1; // jitter removed: the caller passes the brightness to use
		int var3 = 0;
		for (int var4 = 0; var4 < 512; var4++) {
			double var5 = (double) (var4 / 8) / 64.0D + 0.0078125D;
			double var7 = (double) (var4 & 0x7) / 8.0D + 0.0625D;
			for (int var9 = 0; var9 < 128; var9++) {
				double var10 = (double) var9 / 128.0D;
				double var12 = var10;
				double var14 = var10;
				double var16 = var10;
				if (var7 != 0.0D) {
					double var18;
					if (var10 < 0.5D) {
						var18 = var10 * (var7 + 1.0D);
					} else {
						var18 = var10 + var7 - var10 * var7;
					}
					double var20 = var10 * 2.0D - var18;
					double var22 = var5 + 0.3333333333333333D;
					if (var22 > 1.0D) {
						var22--;
					}
					double var26 = var5 - 0.3333333333333333D;
					if (var26 < 0.0D) {
						var26++;
					}
					if (var22 * 6.0D < 1.0D) {
						var12 = var20 + (var18 - var20) * 6.0D * var22;
					} else if (var22 * 2.0D < 1.0D) {
						var12 = var18;
					} else if (var22 * 3.0D < 2.0D) {
						var12 = var20 + (var18 - var20) * (0.6666666666666666D - var22) * 6.0D;
					} else {
						var12 = var20;
					}
					if (var5 * 6.0D < 1.0D) {
						var14 = var20 + (var18 - var20) * 6.0D * var5;
					} else if (var5 * 2.0D < 1.0D) {
						var14 = var18;
					} else if (var5 * 3.0D < 2.0D) {
						var14 = var20 + (var18 - var20) * (0.6666666666666666D - var5) * 6.0D;
					} else {
						var14 = var20;
					}
					if (var26 * 6.0D < 1.0D) {
						var16 = var20 + (var18 - var20) * 6.0D * var26;
					} else if (var26 * 2.0D < 1.0D) {
						var16 = var18;
					} else if (var26 * 3.0D < 2.0D) {
						var16 = var20 + (var18 - var20) * (0.6666666666666666D - var26) * 6.0D;
					} else {
						var16 = var20;
					}
				}
				int var32 = (int) (var12 * 256.0D);
				int var19 = (int) (var14 * 256.0D);
				int var33 = (int) (var16 * 256.0D);
				int var21 = (var32 << 16) + (var19 << 8) + var33;
				int var34 = setGamma(var21, var28);
				colourTable[var3++] = var34;
			}
		}
	}

	public static int setGamma(int arg0, double arg1) {
		double var3 = (double) (arg0 >> 16) / 256.0D;
		double var5 = (double) (arg0 >> 8 & 0xFF) / 256.0D;
		double var7 = (double) (arg0 & 0xFF) / 256.0D;
		double var12 = Math.pow(var3, arg1);
		double var13 = Math.pow(var5, arg1);
		double var14 = Math.pow(var7, arg1);
		int var9 = (int) (var12 * 256.0D);
		int var10 = (int) (var13 * 256.0D);
		int var11 = (int) (var14 * 256.0D);
		return (var9 << 16) + (var10 << 8) + var11;
	}

	public static void main(String[] a) {
		double[] bs = { 0.6D, 0.7D, 0.8D, 0.9D, 0.5850000000000001D, 0.6149999999999999D, 0.7937295751438643D, 0.9140112233445566D, 1.0D };
		for (double b : bs) {
			setBrightness(b);
			int h = 0;
			for (int v : colourTable) h = h * 31 + v;
			System.out.println("table " + Long.toHexString(Double.doubleToRawLongBits(b)) + " " + h);
		}
	}
}
