// ColourTable
//
// Pix3D.initColourTable's HSL -> RGB loop and gammaCorrect (Pix3D.java:252-314,
// 330-342 @176a85f), bodies verbatim except that the Math.random() brightness
// jitter is removed so the brightness can be given (and the texture-palette
// tail, which needs loaded textures, is left out). Prints, per brightness,
//   table <brightness bits> <h = h*31 + colourTable[i] over the 65536 entries>
// and checks the lifted gammaCorrect against the real class on the way.
public class ColourTable {
	static int[] colourTable = new int[65536];

	static void initColourTable(double arg1) {
		double var3 = arg1; // jitter removed: the caller passes the brightness to use
		int var5 = 0;
		for (int var6 = 0; var6 < 512; var6++) {
			double var7 = (double) (var6 / 8) / 64.0D + 0.0078125D;
			double var9 = (double) (var6 & 0x7) / 8.0D + 0.0625D;
			for (int var11 = 0; var11 < 128; var11++) {
				double var12 = (double) var11 / 128.0D;
				double var14 = var12;
				double var16 = var12;
				double var18 = var12;
				if (var9 != 0.0D) {
					double var20;
					if (var12 < 0.5D) {
						var20 = var12 * (var9 + 1.0D);
					} else {
						var20 = var12 + var9 - var12 * var9;
					}
					double var22 = var12 * 2.0D - var20;
					double var24 = var7 + 0.3333333333333333D;
					if (var24 > 1.0D) {
						var24--;
					}
					double var28 = var7 - 0.3333333333333333D;
					if (var28 < 0.0D) {
						var28++;
					}
					if (var24 * 6.0D < 1.0D) {
						var14 = var22 + (var20 - var22) * 6.0D * var24;
					} else if (var24 * 2.0D < 1.0D) {
						var14 = var20;
					} else if (var24 * 3.0D < 2.0D) {
						var14 = var22 + (var20 - var22) * (0.6666666666666666D - var24) * 6.0D;
					} else {
						var14 = var22;
					}
					if (var7 * 6.0D < 1.0D) {
						var16 = var22 + (var20 - var22) * 6.0D * var7;
					} else if (var7 * 2.0D < 1.0D) {
						var16 = var20;
					} else if (var7 * 3.0D < 2.0D) {
						var16 = var22 + (var20 - var22) * (0.6666666666666666D - var7) * 6.0D;
					} else {
						var16 = var22;
					}
					if (var28 * 6.0D < 1.0D) {
						var18 = var22 + (var20 - var22) * 6.0D * var28;
					} else if (var28 * 2.0D < 1.0D) {
						var18 = var20;
					} else if (var28 * 3.0D < 2.0D) {
						var18 = var22 + (var20 - var22) * (0.6666666666666666D - var28) * 6.0D;
					} else {
						var18 = var22;
					}
				}
				int var30 = (int) (var14 * 256.0D);
				int var31 = (int) (var16 * 256.0D);
				int var32 = (int) (var18 * 256.0D);
				int var33 = (var30 << 16) + (var31 << 8) + var32;
				int var34 = gammaCorrect(var33, var3);
				colourTable[var5++] = var34;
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
			// the unmodified class's gammaCorrect must agree with the lifted copy
			int bad = 0;
			for (int c = 0; c < 0x1000000; c += 4099) if (jagex2.graphics.Pix3D.gammaCorrect(c, b) != gammaCorrect(c, b)) bad++;
			if (bad != 0) System.out.println("GAMMA MISMATCH " + bad);
		}
	}
}
