// Lifted from deob/client.java:3000-3033 @cc3781d (updateTitle key loop), body verbatim (this. removed).
public class TitleKeys {
	static String CHARSET = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!\"£$%^&*()-_=+[{]};:'@#~,<.>/?\\| ";
	static String username = "";
	static String password = "";
	static int titleLoginField = 0;

	static void key(int var5) {
				boolean var6 = false;
				for (int i = 0; i < CHARSET.length(); i++) {
					if (var5 == CHARSET.charAt(i)) {
						var6 = true;
						break;
					}
				}
				if (titleLoginField == 0) {
					if (var5 == 8 && username.length() > 0) {
						username = username.substring(0, username.length() - 1);
					}
					if (var5 == 9 || var5 == 10 || var5 == 13) {
						titleLoginField = 1;
					}
					if (var6) {
						username = username + (char) var5;
					}
					if (username.length() > 12) {
						username = username.substring(0, 12);
					}
				} else if (titleLoginField == 1) {
					if (var5 == 8 && password.length() > 0) {
						password = password.substring(0, password.length() - 1);
					}
					if (var5 == 9 || var5 == 10 || var5 == 13) {
						titleLoginField = 0;
					}
					if (var6) {
						password = password + (char) var5;
					}
					if (password.length() > 20) {
						password = password.substring(0, 20);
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
		username = "";
		password = "";
		titleLoginField = 0;
		for (int k : keys) key(k);
		System.out.println(name + " user=" + cps(username) + " pass=" + cps(password) + " select=" + titleLoginField);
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
