import jagex2.io.Jagfile;
import java.nio.file.*;

// JagHash [archive]: the name hash of Jagfile.read (Jagfile.java:68-73 @01f1608).
//
// Prints the hash of each name with the loop lifted verbatim from the class.
// Given an archive whose entries carry exactly those hashes (entry i holds the
// single byte i), it also calls the unmodified Jagfile.read for every name and
// prints the byte it found — proof that the class computes the same hash.
public class JagHash {
	static int hash(String name) {
		int hash = 0;
		String upper = name.toUpperCase();
		for (int i = 0; i < upper.length(); i++) {
			hash = hash * 61 + upper.charAt(i) - 32;
		}
		return hash;
	}
	public static void main(String[] a) throws Exception {
		String[] names = { "title.dat", "index.dat", "straße.dat", "ß", "été.dat", "ÿ.dat", "µ", "logo" };
		Jagfile jag = a.length > 0 ? new Jagfile(Files.readAllBytes(Paths.get(a[0]))) : null;
		for (String s : names) {
			StringBuilder esc = new StringBuilder();
			for (char c : s.toCharArray()) esc.append(c < 128 ? String.valueOf(c) : String.format("\\u%04x", (int) c));
			String found = "";
			if (jag != null) {
				byte[] d = jag.read(s, null);
				found = " read=" + (d == null ? "null" : String.valueOf(d[0]));
			}
			System.out.println(esc + " " + hash(s) + found);
		}
	}
}
