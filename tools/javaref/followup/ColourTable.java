// ColourTable
//
// Pix3D.initColourTable's HSL -> RGB loop and gammaCorrect (Pix3D.java:251-313,
// 329-340 @2e62978), bodies verbatim except that the Math.random() brightness
// jitter is removed so the brightness can be given. Prints, per brightness,
//   table <brightness bits> <h = h*31 + colourTable[i] over the 65536 entries>
public class ColourTable {
	static int[] colourTable = new int[65536];

	static void initColourTable(double arg1) {
		double var3 = arg1; // jitter removed: the caller passes the brightness to use
		int var5 = 0;
		for (int var7 = 0; var7 < 512; var7++) {
			double var8 = (double) (var7 / 8) / 64.0D + 0.0078125D;
			double var10 = (double) (var7 & 0x7) / 8.0D + 0.0625D;
			for (int var12 = 0; var12 < 128; var12++) {
				double var13 = (double) var12 / 128.0D;
				double var15 = var13;
				double var17 = var13;
				double var19 = var13;
				if (var10 != 0.0D) {
					double var21;
					if (var13 < 0.5D) {
						var21 = var13 * (var10 + 1.0D);
					} else {
						var21 = var13 + var10 - var13 * var10;
					}
					double var23 = var13 * 2.0D - var21;
					double var25 = var8 + 0.3333333333333333D;
					if (var25 > 1.0D) {
						var25--;
					}
					double var29 = var8 - 0.3333333333333333D;
					if (var29 < 0.0D) {
						var29++;
					}
					if (var25 * 6.0D < 1.0D) {
						var15 = var23 + (var21 - var23) * 6.0D * var25;
					} else if (var25 * 2.0D < 1.0D) {
						var15 = var21;
					} else if (var25 * 3.0D < 2.0D) {
						var15 = var23 + (var21 - var23) * (0.6666666666666666D - var25) * 6.0D;
					} else {
						var15 = var23;
					}
					if (var8 * 6.0D < 1.0D) {
						var17 = var23 + (var21 - var23) * 6.0D * var8;
					} else if (var8 * 2.0D < 1.0D) {
						var17 = var21;
					} else if (var8 * 3.0D < 2.0D) {
						var17 = var23 + (var21 - var23) * (0.6666666666666666D - var8) * 6.0D;
					} else {
						var17 = var23;
					}
					if (var29 * 6.0D < 1.0D) {
						var19 = var23 + (var21 - var23) * 6.0D * var29;
					} else if (var29 * 2.0D < 1.0D) {
						var19 = var21;
					} else if (var29 * 3.0D < 2.0D) {
						var19 = var23 + (var21 - var23) * (0.6666666666666666D - var29) * 6.0D;
					} else {
						var19 = var23;
					}
				}
				int var31 = (int) (var15 * 256.0D);
				int var32 = (int) (var17 * 256.0D);
				int var33 = (int) (var19 * 256.0D);
				int var34 = (var31 << 16) + (var32 << 8) + var33;
				int var35 = gammaCorrect(var34, var3);
				colourTable[var5++] = var35;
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
