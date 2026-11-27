// Lifted from Client.java:2537-2577 @176a85f (titleScreenLoop key loop), body verbatim
// (this./super. qualifiers kept working through static fields of the same names).
public class TitleKeys {
	static final String CHARSET = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!\"£$%^&*()-_=+[{]};:'@#~,<.>/?\\| ";
	String username = "";
	String password = "";
	int titleLoginField = 0;

	void key(int key) {
				boolean valid = false;
				for (int i = 0; i < CHARSET.length(); i++) {
					if (key == CHARSET.charAt(i)) {
						valid = true;
						break;
					}
				}

				if (this.titleLoginField == 0) {
					if (key == 8 && this.username.length() > 0) {
						this.username = this.username.substring(0, this.username.length() - 1);
					}

					if (key == 9 || key == 10 || key == 13) {
						this.titleLoginField = 1;
					}

					if (valid) {
						this.username = this.username + (char) key;
					}

					if (this.username.length() > 12) {
						this.username = this.username.substring(0, 12);
					}
				} else if (this.titleLoginField == 1) {
					if (key == 8 && this.password.length() > 0) {
						this.password = this.password.substring(0, this.password.length() - 1);
					}

					if (key == 9 || key == 10 || key == 13) {
						this.titleLoginField = 0;
					}

					if (valid) {
						this.password = this.password + (char) key;
					}

					if (this.password.length() > 20) {
						this.password = this.password.substring(0, 20);
					}
				}
	}

	static String cps(String s) {
		StringBuilder sb = new StringBuilder("[");
		for (int i = 0; i < s.length(); i++) {
			if (i > 0) sb.append(' ');
			sb.append((int) s.charAt(i));
		}
		return sb.append("]").toString();
	}

	static void run(String name, int[] keys) {
		TitleKeys t = new TitleKeys();
		for (int k : keys) t.key(k);
		System.out.println(name + " user=" + cps(t.username) + " pass=" + cps(t.password) + " select=" + t.titleLoginField);
	}

	static int[] rep(int k, int n, int... tail) {
		int[] out = new int[n + tail.length];
		for (int i = 0; i < n; i++) out[i] = k;
		System.arraycopy(tail, 0, out, n, tail.length);
		return out;
	}

	public static void main(String[] a) {
		run("pound-then-backspace", new int[] { 163, 8 });
		run("a-pound-b-backspace", new int[] { 'a', 163, 'b', 8 });
		run("a-pound-backspace", new int[] { 'a', 163, 8 });
		run("user-cap-12-pounds", rep(163, 12, 'x'));
		run("user-cap-11a-pound-z", rep('a', 11, 163, 'z'));
		run("pass-cap-19p-pound-q", rep('p', 19, 163, 'q'), 0);
		run("pass-pound-backspace", new int[] { 9, 'p', 163, 163, 8 });
		run("undefined-char-65535", new int[] { 'a', 65535, 'b' });
	}

	static void run(String name, int[] keys, int dummy) {
		int[] k2 = new int[keys.length + 1];
		k2[0] = 9; // tab to the password field first
		System.arraycopy(keys, 0, k2, 1, keys.length);
		run(name, k2);
	}
}
