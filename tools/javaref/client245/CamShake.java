import jagex2.client.Client;

// CamShake (rev 245.2)
//
// The camera-shake displacement of Client.drawScene (Client.java:5867
// @176a85f), expression verbatim with Math.random() as a parameter and the
// four cameraModifier* values as jitter, cycle, speed, scale:
// (random*A - jitter) + sin*scale. Searches for inputs on a rounding boundary:
// ones where the reference result differs from the same sum taken in another
// order (rev-274's (random*A + sin*scale) - jitter), or with one of the
// products fused into the following addition or subtraction (FMA), and prints
// them as
//   <kind> <r bits, hex> <jitter> <cycle> <speed> <scale> <reference result> sin=<bits>
// Then prints the level-experience table the unmodified Client class builds in
// its static initialiser (Client.java:1259-1264).
//
// Run with -Djava.awt.headless=false: Client is an Applet.
public class CamShake {
	static int ref(double r, int axis, int cycle, int amp, int ran) {
		return (int) (r * (double) (axis * 2 + 1) - (double) axis + Math.sin((double) cycle * ((double) amp / 100.0D)) * (double) ran);
	}
	static int reordered(double r, int axis, int cycle, int amp, int ran) {
		return (int) (r * (double) (axis * 2 + 1) + Math.sin((double) cycle * ((double) amp / 100.0D)) * (double) ran - (double) axis);
	}
	static int fmaA(double r, int axis, int cycle, int amp, int ran) {
		return (int) (Math.fma(r, (double) (axis * 2 + 1), -(double) axis) + Math.sin((double) cycle * ((double) amp / 100.0D)) * (double) ran);
	}
	static int fmaB(double r, int axis, int cycle, int amp, int ran) {
		return (int) Math.fma(Math.sin((double) cycle * ((double) amp / 100.0D)), (double) ran, r * (double) (axis * 2 + 1) - (double) axis);
	}
	public static void main(String[] a) {
		int[][] params = { { 3, 7, 25, 12 }, { 10, 31, 40, 5 }, { 1, 5, 100, 3 }, { 25, 113, 7, 40 }, { 6, 2, 250, 9 }, { 2, 19, 60, 2 } };
		int[] found = new int[3];
		for (int[] p : params) {
			int axis = p[0], cycle = p[1], amp = p[2], ran = p[3];
			double A = axis * 2 + 1;
			double s = Math.sin((double) cycle * ((double) amp / 100.0D)) * (double) ran;
			int[] per = new int[3];
			for (int n = -axis; n <= axis + 1; n++) {
				double rc = ((double) n + (double) axis - s) / A;
				double r = rc;
				for (int k = 0; k < 4000; k++) r = Math.nextDown(r);
				for (int k = 0; k < 8000; k++, r = Math.nextUp(r)) {
					if (r < 0.0 || r >= 1.0) continue;
					int want = ref(r, axis, cycle, amp, ran);
					int[] alt = { reordered(r, axis, cycle, amp, ran), fmaA(r, axis, cycle, amp, ran), fmaB(r, axis, cycle, amp, ran) };
					String[] names = { "order", "fmaA", "fmaB" };
					for (int i = 0; i < 3; i++) {
						if (alt[i] != want && per[i] < 2) {
							per[i]++;
							found[i]++;
							System.out.println(names[i] + " " + Long.toHexString(Double.doubleToRawLongBits(r)) + " " + axis + " " + cycle + " " + amp + " " + ran + " " + want + " sin=" + Long.toHexString(Double.doubleToRawLongBits(Math.sin((double) cycle * ((double) amp / 100.0D)))));
						}
					}
				}
			}
		}
		System.out.println("# found order=" + found[0] + " fmaA=" + found[1] + " fmaB=" + found[2]);
		StringBuilder sb = new StringBuilder("levelExperience");
		for (int i = 0; i < 99; i++) {
			sb.append(' ').append(Client.levelExperience[i]);
		}
		System.out.println(sb);
	}
}
