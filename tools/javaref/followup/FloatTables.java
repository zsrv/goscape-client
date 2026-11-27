// FloatTables
//
// Reference values for a floating-point expression whose result reaches an int:
//   jitter <brightness bits> <random bits> <result bits>
//       Pix3D.java:255 @cc3781d: arg1 + (Math.random() * 0.03D - 0.015D), for
//       draws where a fused multiply-subtract (which Java never emits, and the
//       Go compiler may) would round the inner term differently.
public class FloatTables {
	public static void main(String[] a) {
		java.util.Random rnd = new java.util.Random(7);
		for (double b : new double[] { 0.6D, 0.7D, 0.8D, 0.9D }) {
			int per = 0;
			while (per < 3) {
				double r = rnd.nextDouble();
				double ref = b + (r * 0.03D - 0.015D);
				double fused = b + Math.fma(r, 0.03D, -0.015D);
				if (ref != fused) {
					per++;
					System.out.println("jitter " + Long.toHexString(Double.doubleToRawLongBits(b)) + " " + Long.toHexString(Double.doubleToRawLongBits(r)) + " " + Long.toHexString(Double.doubleToRawLongBits(ref)));
				}
			}
		}
	}
}
