import jagex2.io.OnDemand;
import jagex2.io.Packet;
import java.util.zip.CRC32;

// OdValidate: the CRC table word as OnDemand.unpack reads it (Packet.g4,
// OnDemand.java:159 @176a85f) against the unmodified OnDemand.validate
// (OnDemand.java:758-775) for payloads {1,2,3,4,k} followed by the version 7.
//   file <k> crc=<unsigned> word=<g4 of its four bytes> validate=<result>
public class OdValidate {
	public static void main(String[] a) {
		OnDemand od = new OnDemand();
		for (int k = 5; k <= 7; k++) {
			byte[] src = { 1, 2, 3, 4, (byte) k, 0, 7 };
			CRC32 c = new CRC32();
			c.update(src, 0, 5);
			long crc = c.getValue();
			Packet p = new Packet(new byte[4]);
			p.p4((int) crc);
			p.pos = 0;
			int word = p.g4();
			System.out.println("file " + k + " crc=" + crc + " word=" + word + " validate=" + od.validate(src, word, 7) + " unsigned-compare=" + (crc == word));
		}
	}
}
