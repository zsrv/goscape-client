// CamShake (rev 225)
//
// The camera-shake displacement of client.drawScene (deob/client.java:2075
// @cc3781d), expression verbatim with Math.random() as a parameter and the
// array reads as arguments. Searches for inputs on a rounding boundary: ones
// where the reference result differs from the same sum taken in rev-274's
// order, or with one of the products fused into the addition (FMA), and
// prints them as
//   <kind> <r bits, hex> <jitter> <cycle> <wobbleSpeed> <wobbleScale> <reference result> sin=<bits>
// Then the level-experience table of the static initialiser (10629-10635).
public class CamShake {
	static int ref(double r, int cameraModifierJitter, int cameraModifierCycle, int cameraModifierWobbleSpeed, int cameraModifierWobbleScale) {
		return (int) (r * (double) (cameraModifierJitter * 2 + 1) - (double) cameraModifierJitter + Math.sin((double) cameraModifierCycle * ((double) cameraModifierWobbleSpeed / 100.0D)) * (double) cameraModifierWobbleScale);
	}
	// rev-274's order: (random*A + sin*scale) - jitter
	static int order274(double r, int j, int cycle, int speed, int scale) {
		return (int) (r * (double) (j * 2 + 1) + Math.sin((double) cycle * ((double) speed / 100.0D)) * (double) scale - (double) j);
	}
	// fma(random, A, -jitter) + sin*scale
	static int fmaA(double r, int j, int cycle, int speed, int scale) {
		return (int) (Math.fma(r, (double) (j * 2 + 1), -(double) j) + Math.sin((double) cycle * ((double) speed / 100.0D)) * (double) scale);
	}
	// fma(sin, scale, random*A - jitter)
	static int fmaB(double r, int j, int cycle, int speed, int scale) {
		return (int) Math.fma(Math.sin((double) cycle * ((double) speed / 100.0D)), (double) scale, r * (double) (j * 2 + 1) - (double) j);
	}
	// both fused
	static int fmaAB(double r, int j, int cycle, int speed, int scale) {
		return (int) Math.fma(Math.sin((double) cycle * ((double) speed / 100.0D)), (double) scale, Math.fma(r, (double) (j * 2 + 1), -(double) j));
	}
	public static void main(String[] a) {
		int[][] params = { { 3, 7, 25, 12 }, { 10, 31, 40, 5 }, { 1, 5, 100, 3 }, { 25, 113, 7, 40 }, { 6, 2, 250, 9 }, { 2, 19, 60, 2 } };
		int[] found = new int[4];
		for (int[] p : params) {
			int axis = p[0], cycle = p[1], amp = p[2], ran = p[3];
			double A = axis * 2 + 1;
			double s = Math.sin((double) cycle * ((double) amp / 100.0D)) * (double) ran;
			int[] per = new int[4];
			for (int n = -axis - 2; n <= axis + 3; n++) {
				double rc = ((double) n + (double) axis - s) / A;
				double r = rc;
				for (int k = 0; k < 4000; k++) r = Math.nextDown(r);
				for (int k = 0; k < 8000; k++, r = Math.nextUp(r)) {
					if (r < 0.0 || r >= 1.0) continue;
					int want = ref(r, axis, cycle, amp, ran);
					int[] alt = { order274(r, axis, cycle, amp, ran), fmaA(r, axis, cycle, amp, ran), fmaB(r, axis, cycle, amp, ran), fmaAB(r, axis, cycle, amp, ran) };
					String[] names = { "order274", "fmaA", "fmaB", "fmaAB" };
					for (int i = 0; i < 4; i++) {
						if (alt[i] != want && per[i] < 2) {
							per[i]++;
							found[i]++;
							System.out.println(names[i] + " " + Long.toHexString(Double.doubleToRawLongBits(r)) + " " + axis + " " + cycle + " " + amp + " " + ran + " " + want + " sin=" + Long.toHexString(Double.doubleToRawLongBits(Math.sin((double) cycle * ((double) amp / 100.0D)))));
						}
					}
				}
			}
		}
		System.out.println("# found order274=" + found[0] + " fmaA=" + found[1] + " fmaB=" + found[2] + " fmaAB=" + found[3]);

		// deob/client.java:10629-10635 verbatim
		int[] levelExperience = new int[99];
		int var1 = 0;
		for (int var0 = 0; var0 < 99; var0++) {
			int var2 = var0 + 1;
			int var3 = (int) ((double) var2 + Math.pow(2.0D, (double) var2 / 7.0D) * 300.0D);
			var1 += var3;
			levelExperience[var0] = var1 / 4;
		}
		StringBuilder sb = new StringBuilder("levels");
		for (int i = 0; i < 99; i++) sb.append(' ').append(levelExperience[i]);
		System.out.println(sb);
	}
}
