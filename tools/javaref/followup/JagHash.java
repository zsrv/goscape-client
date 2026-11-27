import jagex2.io.Jagfile;

// JagHash: the name hash of Jagfile.read (Jagfile.java:67-72 @176a85f). The
// loop is copied verbatim, and each value is checked against the real class:
// an archive whose one entry carries that hash must answer read(name).
public class JagHash {
	static int hash(String name) {
		int hash = 0;
		String upper = name.toUpperCase();
		for (int i = 0; i < upper.length(); i++) {
			hash = hash * 61 + upper.charAt(i) - 32;
		}
		return hash;
	}
	public static void main(String[] a) {
		for (String s : new String[] { "title.dat", "index.dat", "straße.dat", "ß", "été.dat", "ÿ.dat", "µ", "logo" }) {
			StringBuilder esc = new StringBuilder();
			for (char c : s.toCharArray()) esc.append(c < 128 ? String.valueOf(c) : String.format("\\u%04x", (int) c));
			Jagfile j = new Jagfile(new byte[] { 0, 0, 2, 0, 0, 2, 0, 0 });
			j.data = new byte[] { 42 };
			j.unpacked = true;
			j.fileCount = 1;
			j.fileHash = new int[] { hash(s) };
			j.fileUnpackedSize = new int[] { 1 };
			j.filePackedSize = new int[] { 1 };
			j.fileOffset = new int[] { 0 };
			byte[] d = j.read(s, null);
			System.out.println(esc + " " + hash(s) + " found=" + (d != null && d[0] == 42));
		}
	}
}
