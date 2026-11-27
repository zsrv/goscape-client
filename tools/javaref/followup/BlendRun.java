import jagex2.graphics.Pix32;
import jagex2.graphics.PixFont;
import jagex2.wordenc.WordFilter;

// BlendRun
//
// The two alpha blends whose 32-bit sum reaches bit 31 before the `>> 8`
// (Pix32.copyPixelsAlpha, Pix32.java:424-439; PixFont.drawMaskAlpha,
// PixFont.java:363-380 @cc3781d) and WordFilter.firstFragmentId
// (WordFilter.java:1047-1064), run on fixed inputs:
//   alpha <alpha> <src> <dst> <result>      one pixel through copyPixelsAlpha
//   mask <alpha> <colour> <dst> <result>    one pixel through drawMaskAlpha
//   frag <text> <id>
public class BlendRun {
	public static void main(String[] a) throws Exception {
		java.lang.reflect.Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		Pix32 p = new Pix32(1, 1);
		PixFont f = (PixFont) u.allocateInstance(PixFont.class); // drawMaskAlpha reads no instance state
		int[] colours = { 0x000001, 0x7F7F7F, 0x800000, 0xFF0000, 0xFFFFFF, 0x00FF00, 0x123456, 0xFEDCBA, 0xFF00FF, 0x0000FF };
		int[] dsts = { 0x000000, 0xFFFFFF, 0x808080, 0xFF0000, 0x00FFFF, 0xFF123456, 0x80000000 };
		int[] alphas = { 0, 1, 64, 128, 192, 255, 256 };
		for (int al : alphas) for (int c : colours) for (int d : dsts) {
			int[] dst = { d };
			p.copyPixelsAlpha(0, new int[] { c }, al, 1, dst, 0, 1, 0, 0);
			System.out.println("alpha " + al + " " + c + " " + d + " " + dst[0]);
			dst[0] = d;
			f.drawMaskAlpha(1, 0, 1, dst, new byte[] { 1 }, al, 0, 0, 0, c);
			System.out.println("mask " + al + " " + c + " " + d + " " + dst[0]);
		}
		for (String s : new String[] { "", "a", "z", "abc", "zzz", "9'9", "abcd", "zzzz", "abcde", "zzzzz", "abcdef", "zzzzzz", "999999", "''''''", "a\0b", "ab-", "abcdefg" })
			System.out.println("frag " + s.replace('\0', '~') + " " + WordFilter.firstFragmentId(s.toCharArray()));
	}
}
