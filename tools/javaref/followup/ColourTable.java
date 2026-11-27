// ColourTable
//
// Pix3D.initColourTable's HSL -> RGB loop and gammaCorrect (Pix3D.java:260-332,
// 349-362 @01f1608), bodies verbatim except that the Math.random() brightness
// jitter is removed so the brightness can be given. Prints, per brightness,
//   table <brightness bits> <h = h*31 + colourTable[i] over the 65536 entries>
public class ColourTable {
	static int[] colourTable = new int[65536];

	static void initColourTable(double arg1) {
		double var3 = arg1; // jitter removed: the caller passes the brightness to use
		int var5 = 0;
		for (int var6 = 0; var6 < 512; var6++) {
			double var11 = (double) (var6 / 8) / 64.0D + 0.0078125D;
			double var13 = (double) (var6 & 0x7) / 8.0D + 0.0625D;
			for (int var15 = 0; var15 < 128; var15++) {
				double var16 = (double) var15 / 128.0D;
				double var18 = var16;
				double var20 = var16;
				double var22 = var16;
				if (var13 != 0.0D) {
					double var24;
					if (var16 < 0.5D) {
						var24 = (var13 + 1.0D) * var16;
					} else {
						var24 = var13 + var16 - var13 * var16;
					}
					double var26 = var16 * 2.0D - var24;
					double var28 = var11 + 0.3333333333333333D;
					if (var28 > 1.0D) {
						var28--;
					}
					double var32 = var11 - 0.3333333333333333D;
					if (var32 < 0.0D) {
						var32++;
					}
					if (var28 * 6.0D < 1.0D) {
						var18 = (var24 - var26) * 6.0D * var28 + var26;
					} else if (var28 * 2.0D < 1.0D) {
						var18 = var24;
					} else if (var28 * 3.0D < 2.0D) {
						var18 = (var24 - var26) * (0.6666666666666666D - var28) * 6.0D + var26;
					} else {
						var18 = var26;
					}
					if (var11 * 6.0D < 1.0D) {
						var20 = (var24 - var26) * 6.0D * var11 + var26;
					} else if (var11 * 2.0D < 1.0D) {
						var20 = var24;
					} else if (var11 * 3.0D < 2.0D) {
						var20 = (var24 - var26) * (0.6666666666666666D - var11) * 6.0D + var26;
					} else {
						var20 = var26;
					}
					if (var32 * 6.0D < 1.0D) {
						var22 = (var24 - var26) * 6.0D * var32 + var26;
					} else if (var32 * 2.0D < 1.0D) {
						var22 = var24;
					} else if (var32 * 3.0D < 2.0D) {
						var22 = (var24 - var26) * (0.6666666666666666D - var32) * 6.0D + var26;
					} else {
						var22 = var26;
					}
				}
				int var34 = (int) (var18 * 256.0D);
				int var35 = (int) (var20 * 256.0D);
				int var36 = (int) (var22 * 256.0D);
				int var37 = (var34 << 16) + (var35 << 8) + var36;
				int var38 = gammaCorrect(var37, var3);
				colourTable[var5++] = var38;
			}
		}
	}

	public static int gammaCorrect(int arg0, double arg1) {
		double var3 = (double) (arg0 >> 16) / 256.0D;
		double var5 = (double) (arg0 >> 8 & 0xFF) / 256.0D;
		double var7 = (double) (arg0 & 0xFF) / 256.0D;
		double var9 = Math.pow(var3, arg1);
		double var11 = Math.pow(var5, arg1);
		double var13 = Math.pow(var7, arg1);
		int var15 = (int) (var9 * 256.0D);
		int var16 = (int) (var11 * 256.0D);
		int var17 = (int) (var13 * 256.0D);
		return (var15 << 16) + (var16 << 8) + var17;
	}

	public static void main(String[] a) {
		double[] bs = { 0.6D, 0.7D, 0.8D, 0.9D, 0.5850000000000001D, 0.6149999999999999D, 0.7937295751438643D, 0.9140112233445566D, 1.0D };
		for (double b : bs) {
			initColourTable(b);
			int h = 0;
			for (int v : colourTable) h = h * 31 + v;
			System.out.println("table " + Long.toHexString(Double.doubleToRawLongBits(b)) + " " + h);
		}
	}
}
