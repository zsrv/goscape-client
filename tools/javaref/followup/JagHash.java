// JagHash: the name hash of JagFile.read (JagFile.java:65-69 @2e62978), loop verbatim.
public class JagHash {
	static int hash(String arg0) {
		int var3 = 0;
		String var4 = arg0.toUpperCase();
		for (int var5 = 0; var5 < var4.length(); var5++) {
			var3 = var3 * 61 + var4.charAt(var5) - 32;
		}
		return var3;
	}
	public static void main(String[] a) {
		for (String s : new String[] { "title.dat", "index.dat", "straße.dat", "ß", "été.dat", "ÿ.dat", "µ", "logo" }) {
			StringBuilder esc = new StringBuilder();
			for (char c : s.toCharArray()) esc.append(c < 128 ? String.valueOf(c) : String.format("\\u%04x", (int) c));
			System.out.println(esc + " " + hash(s));
		}
	}
}
