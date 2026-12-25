import jagex2.io.Isaac;
import jagex2.io.Packet;

// MouseFlush
//
// The mouse-tracking flush of Client's game loop (Client.java:3230-3291
// @6834c72), body verbatim, fed with generated samples. For each case prints
// the number of samples, the payload length the loop produced, the length
// byte psize1 wrote for it, how many samples were left, a hash of the packet
// bytes after the opcode and a hash of the payload alone, and the delta state
// afterwards. A payload over 255 bytes does not fit the one-byte length.
public class MouseFlush {
	static class MouseTracking { final Object lock = new Object(); int length; final int[] x = new int[500]; final int[] y = new int[500]; }
	static MouseTracking mouseTracking = new MouseTracking();
	static boolean mouseTracked = true;
	static int mouseClickButton, mouseTrackedX, mouseTrackedY, mouseTrackedDelta;
	static Packet out;

	static void flush() {
			if (!mouseTracked) {
				mouseTracking.length = 0;
			} else if (mouseClickButton != 0 || mouseTracking.length >= 40) {
				out.p1enc(229);
				out.p1(0);
				int var4 = out.pos;
				int var5 = 0;
				for (int var6 = 0; var6 < mouseTracking.length && var4 - out.pos < 240; var6++) {
					var5++;
					int var7 = mouseTracking.y[var6];
					if (var7 < 0) {
						var7 = 0;
					} else if (var7 > 502) {
						var7 = 502;
					}
					int var8 = mouseTracking.x[var6];
					if (var8 < 0) {
						var8 = 0;
					} else if (var8 > 764) {
						var8 = 764;
					}
					int var9 = var7 * 765 + var8;
					if (mouseTracking.y[var6] == -1 && mouseTracking.x[var6] == -1) {
						var8 = -1;
						var7 = -1;
						var9 = 524287;
					}
					if (var8 != mouseTrackedX || var7 != mouseTrackedY) {
						int var10 = var8 - mouseTrackedX;
						mouseTrackedX = var8;
						int var11 = var7 - mouseTrackedY;
						mouseTrackedY = var7;
						if (mouseTrackedDelta < 8 && var10 >= -32 && var10 <= 31 && var11 >= -32 && var11 <= 31) {
							var10 += 32;
							var11 += 32;
							out.p2((mouseTrackedDelta << 12) + (var10 << 6) + var11);
							mouseTrackedDelta = 0;
						} else if (mouseTrackedDelta < 8) {
							out.p3((mouseTrackedDelta << 19) + var9 + 8388608);
							mouseTrackedDelta = 0;
						} else {
							out.p4((mouseTrackedDelta << 19) + var9 - 1073741824);
							mouseTrackedDelta = 0;
						}
					} else if (mouseTrackedDelta < 2047) {
						mouseTrackedDelta++;
					}
				}
				out.psize1(out.pos - var4, 0);
				if (var5 >= mouseTracking.length) {
					mouseTracking.length = 0;
				} else {
					mouseTracking.length -= var5;
					for (int var12 = 0; var12 < mouseTracking.length; var12++) {
						mouseTracking.x[var12] = mouseTracking.x[var12 + var5];
						mouseTracking.y[var12] = mouseTracking.y[var12 + var5];
					}
				}
			}
	}

	static void report(String name, int n) {
		flush();
		int payload = out.pos - 2;
		int h = 0, ph = 0;
		for (int i = 1; i < out.pos; i++) h = h * 31 + out.data[i];
		for (int i = 2; i < out.pos; i++) ph = ph * 31 + out.data[i];
		System.out.println(name + " samples=" + n + " payload=" + payload + " lengthByte=" + (out.data[1] & 0xFF) + " left=" + mouseTracking.length + " hash=" + h + " payloadHash=" + ph + " tracked=" + mouseTrackedX + "," + mouseTrackedY + "," + mouseTrackedDelta);
	}

	static void reset(int n) {
		out = new Packet(new byte[5000], 15787);
		out.random = new Isaac(new int[] { 0, 0, 0, 0 }, (byte) -23);
		mouseTrackedX = 0; mouseTrackedY = 0; mouseTrackedDelta = 0; mouseClickButton = 0;
		mouseTracking.length = n;
	}

	static void run(String name, int n, int step) {
		reset(n);
		for (int i = 0; i < n; i++) {
			// step 0: every fourth sample idle, the rest small moves; else a jump of step pixels
			if (step == 0) {
				mouseTracking.x[i] = 100 + (i - i / 4) * 3 % 400;
				mouseTracking.y[i] = 100 + (i - i / 4) * 2 % 300;
			} else {
				mouseTracking.x[i] = (i * step) % 765;
				mouseTracking.y[i] = (i * step * 7) % 503;
			}
		}
		if (n > 3) { mouseTracking.x[3] = -1; mouseTracking.y[3] = -1; }
		report(name, n);
	}

	// A pattern is a list of <kind><count> runs from (0,0): s = a 3-pixel move
	// (2 bytes), j = a 100-pixel move down (3 bytes), i = no move (0 bytes; the
	// move after eight or more of them takes 4 bytes).
	static void pattern(String pat) {
		int n = 0, x = 0, y = 0;
		for (String run : pat.split(" ")) {
			int count = Integer.parseInt(run.substring(1));
			for (int k = 0; k < count; k++) {
				if (run.charAt(0) == 's') x += 3;
				else if (run.charAt(0) == 'j') y = (y + 100) % 500;
				mouseTracking.x[n] = x;
				mouseTracking.y[n] = y;
				n++;
			}
		}
		reset(n);
		report("pattern [" + pat + "]", n);
	}

	public static void main(String[] a) {
		for (int n : new int[] { 40, 100, 127, 128, 200, 500 }) run("small", n, 0);
		for (int n : new int[] { 40, 80, 85, 86, 200, 500 }) run("jump", n, 37);
		// payloads ending exactly at 239, 240, 254 and 255 bytes
		pattern("s118 j1");
		pattern("s120");
		pattern("s127");
		pattern("s126 j1");
		pattern("s124 j1 i8 s1");
		// the first sample that takes the payload past 255, for each encoding
		// (2, 3 and 4 bytes), from 254 and from 255 (253 / 252 where 255 fits)
		pattern("s127 s1 s5");
		pattern("s126 j1 s1 s5");
		pattern("s127 j1 s5");
		pattern("s126 j1 j1 s5");
		pattern("s125 j1 j1 s5");
		pattern("s127 i8 s1 s5");
		pattern("s126 j1 i8 s1 s5");
		pattern("s126 i8 s1 s5");
		pattern("s125 j1 i8 s1 s5");
		// several packets' worth
		pattern("s130 j40 i9 s60 j30 s100");
	}
}
