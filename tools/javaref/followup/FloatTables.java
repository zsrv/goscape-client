// FloatTables
//
// Reference values for the brightness jitter of Pix3D.initColourTable
// (Pix3D.java:253 @176a85f): arg1 + (Math.random() * 0.03D - 0.015D).
//   jitter <brightness bits> <random bits> <result bits>
// for draws where that order and rev-274's (b + r*0.03) - 0.015 round
// differently, and
//   fused <brightness bits> <random bits> <result bits>
// for draws where a fused multiply-subtract, Math.fma(r, 0.03, -0.015), would
// give a different result than Java's rounded product.
public class FloatTables {
	static String h(double d) { return Long.toHexString(Double.doubleToRawLongBits(d)); }
	public static void main(String[] a) {
		java.util.Random rnd = new java.util.Random(7);
		for (double b : new double[] { 0.6D, 0.7D, 0.8D, 0.9D }) {
			int per = 0, fused = 0;
			while (per < 3 || fused < 2) {
				double r = rnd.nextDouble();
				double ref = b + (r * 0.03D - 0.015D);
				double alt = b + r * 0.03D - 0.015D;
				double fma = b + Math.fma(r, 0.03D, -0.015D);
				if (ref != alt && per < 3) {
					per++;
					System.out.println("jitter " + h(b) + " " + h(r) + " " + h(ref));
				} else if (ref != fma && fused < 2) {
					fused++;
					System.out.println("fused " + h(b) + " " + h(r) + " " + h(ref));
				}
			}
		}
	}
}
