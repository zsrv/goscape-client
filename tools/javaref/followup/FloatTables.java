// FloatTables
//
// Reference values for floating-point expressions whose result reaches an int:
//   level <i> <levelExperience[i]>   Client.java:1267-1273 @01f1608, verbatim
//   jitter <brightness bits> <random bits> <result bits>
//                                    Pix3D.java:261: arg1 + (Math.random() * 0.03D - 0.015D),
//                                    for draws where b + (r*0.03 - 0.015) and
//                                    (b + r*0.03) - 0.015 round differently
//                                    (the second form is rev 274's)
public class FloatTables {
	public static void main(String[] a) {
		int[] levelExperience = new int[99];
		int acc = 0;
		for (int i = 0; i < 99; i++) {
			int level = i + 1;
			int delta = (int) ((double) level + Math.pow(2.0D, (double) level / 7.0D) * 300.0D);
			acc += delta;
			levelExperience[i] = acc / 4;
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
