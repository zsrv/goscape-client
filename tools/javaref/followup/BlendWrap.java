import jagex2.graphics.Pix2D;
import jagex2.graphics.Pix32;
import jagex2.graphics.PixFont;

// BlendWrap: the two alpha blends whose 32-bit sum is shifted right
// arithmetically — Pix32.transPlot (Pix32.java:367 @01f1608) and
// PixFont.plotLetterTransInner (PixFont.java:392, 405). When the red term of
// the sum reaches bit 31 the stored pixel has its top byte set (a negative
// int). Prints the pixels the unmodified classes store.
//
//   pix32 <src> <dst> <alpha> => <pixel>
//   font <colour> <dst> <alpha> => <pixel>
public class BlendWrap {
	public static void main(String[] a) throws Exception {
		int[][] cases = {
			// source / colour, destination, alpha
			{ 0xFF0000, 0xFFFFFF, 128 }, { 0xFF0000, 0x000000, 256 }, { 0x800000, 0x800000, 128 }, { 0x7F0000, 0x7F00FF, 128 },
			{ 0xFFFFFF, 0xFFFFFF, 255 }, { 0x123456, 0xFEDCBA, 1 }, { 0x00FF00, 0x0000FF, 200 }, { 0xFFFFFF, 0x000000, 0 },
			{ 0xFFFFFF, 0xFF123456, 64 }, { 0xFF800000, 0x80FF00, 77 },
		};
		int[] buf = new int[1];
		Pix2D.bind(1, buf, 1);
		for (int[] c : cases) {
			Pix32 p = new Pix32(1, 1);
			p.pixels[0] = c[0];
			buf[0] = c[1];
			p.transPlotSprite(0, c[2], 0);
			System.out.println("pix32 " + c[0] + " " + c[1] + " " + c[2] + " => " + buf[0]);
		}
		java.lang.reflect.Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		PixFont f = (PixFont) ((sun.misc.Unsafe) uf.get(null)).allocateInstance(PixFont.class);
		byte[] mask = { 1 };
		for (int[] c : cases) {
			buf[0] = c[1];
			// plotLetterTransInner(srcStep, colour, dstOff, dst, srcOff, dstStep, alpha, h, mask, w)
			f.plotLetterTransInner(0, c[0], 0, buf, 0, 0, c[2], 1, mask, 1);
			System.out.println("font " + c[0] + " " + c[1] + " " + c[2] + " => " + buf[0]);
		}
	}
}
