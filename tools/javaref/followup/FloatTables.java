// FloatTables
//
// Reference values for floating-point expressions whose result reaches an int:
//   level <i> <levelExperience[i]>   Client.java:1285-1291 @2e62978, verbatim
//   jitter <brightness bits> <random bits> <result bits>
//                                    Pix3D.java:252: arg1 + (Math.random() * 0.03D - 0.015D),
//                                    for draws where b + (r*0.03 - 0.015) and
//                                    (b + r*0.03) - 0.015 round differently
//                                    (the second form is rev 274's)
public class FloatTables {
	public static void main(String[] a) {
		int[] levelExperience = new int[99];
		int var2 = 0;
		for (int var3 = 0; var3 < 99; var3++) {
			int var4 = var3 + 1;
			int var5 = (int) ((double) var4 + Math.pow(2.0D, (double) var4 / 7.0D) * 300.0D);
			var2 += var5;
			levelExperience[var3] = var2 / 4;
		}
		for (int i = 0; i < 99; i++) System.out.println("level " + i + " " + levelExperience[i]);
		java.util.Random rnd = new java.util.Random(7);
		int n = 0;
		for (double b : new double[] { 0.6D, 0.7D, 0.8D, 0.9D }) {
			int per = 0;
			while (per < 3) {
				double r = rnd.nextDouble();
				double ref = b + (r * 0.03D - 0.015D);
				double alt = b + r * 0.03D - 0.015D;
				if (ref != alt) {
					per++; n++;
					System.out.println("jitter " + Long.toHexString(Double.doubleToRawLongBits(b)) + " " + Long.toHexString(Double.doubleToRawLongBits(r)) + " " + Long.toHexString(Double.doubleToRawLongBits(ref)));
				}
			}
		}
	}
}
