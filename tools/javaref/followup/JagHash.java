import jagex2.io.Jagfile;

// JagHash: the name hash of Jagfile.read (Jagfile.java:65-69 @cc3781d), loop
// verbatim, and then the real Jagfile.read looking the name up in an index
// that holds that hash for its second entry.
public class JagHash {
	static int hash(String arg0) {
		int var4 = 0;
		String var8 = arg0.toUpperCase();
		for (int i = 0; i < var8.length(); i++) {
			var4 = var4 * 61 + var8.charAt(i) - 32;
		}
		return var4;
	}
	public static void main(String[] a) {
		for (String s : new String[] { "title.dat", "index.dat", "straße.dat", "ß", "été.dat", "ÿ.dat", "µ", "logo" }) {
			StringBuilder esc = new StringBuilder();
			for (char c : s.toCharArray()) esc.append(c < 128 ? String.valueOf(c) : String.format("\\u%04x", (int) c));
			int h = hash(s);
			Jagfile j = new Jagfile(new byte[] { 0, 0, 3, 0, 0, 3, 0, 0, 0 });
			j.buffer = "xyz".getBytes(); j.fileCount = 2; j.fileHash = new int[] { h ^ 1, h };
			j.fileUnpackedSize = new int[] { 1, 2 }; j.filePackedSize = new int[] { 1, 2 }; j.fileOffset = new int[] { 0, 1 }; j.unpacked = true;
			byte[] got = j.read(s, null);
			System.out.println(esc + " " + h + " read=" + (got == null ? "null" : new String(got)));
		}
	}
}
