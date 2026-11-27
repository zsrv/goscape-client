import jagex2.config.ObjType;
import jagex2.io.Packet;

// CertDesc: the description ObjType.toCertificate builds (ObjType.java:355
// @cc3781d) for a note whose linked obj has a name outside ASCII. Run with
// -Dfile.encoding=ISO-8859-1, the charset the port assumes for the client's
// String <-> byte[] conversions. Prints the name's chars and the desc bytes.
public class CertDesc {
	public static void main(String[] a) {
		// obj 0: name "£ coin"; obj 1: a certificate of obj 0 using obj 0 as its template
		byte[] dat = { 2, (byte) 0xA3, ' ', 'c', 'o', 'i', 'n', 10, 0, 97, 0, 0, 98, 0, 0, 0 };
		ObjType.dat = new Packet(dat);
		ObjType.count = 2;
		ObjType.offsets = new int[] { 0, 9 };
		ObjType.cache = new ObjType[10];
		for (int i = 0; i < 10; i++) ObjType.cache[i] = new ObjType();
		ObjType t = ObjType.get(1);
		StringBuilder s = new StringBuilder("name");
		for (char c : t.name.toCharArray()) s.append(' ').append(Integer.toHexString(c));
		s.append(" desc");
		for (byte b : t.desc) s.append(' ').append(Integer.toHexString(b & 0xFF));
		System.out.println(s);
	}
}
