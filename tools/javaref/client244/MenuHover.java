import jagex2.client.Client;
import jagex2.graphics.Pix2D;
import jagex2.graphics.PixFont;
import java.lang.reflect.Field;

// MenuHover (rev 244): runs the reference Client.drawMenu (Client.java:6764-6800 @01f1608) on a
// Client allocated without its constructor, with a stub font whose every glyph is one pixel, and
// reports which option row is drawn in the hover colour (0xffff00) for a grid of mouse positions
// in each menu area. Output: "<menuArea> <mouseX> <mouseY> <highlighted option index or -1>".
public class MenuHover {
	static void set(Class<?> k, Object o, String f, Object v) throws Exception {
		Field fld = k.getDeclaredField(f); fld.setAccessible(true); fld.set(o, v);
	}
	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		Client c = (Client) u.allocateInstance(Client.class);
		PixFont f = (PixFont) u.allocateInstance(PixFont.class);
		byte[][] mask = new byte[94][];
		int[] one = new int[94], zero = new int[94], adv = new int[95];
		for (int i = 0; i < 94; i++) { mask[i] = new byte[] { 1 }; one[i] = 1; adv[i] = 2; }
		adv[94] = 2;
		f.charMask = mask; f.charMaskWidth = one; f.charMaskHeight = one; f.charOffsetX = zero; f.charOffsetY = zero; f.charAdvance = adv;
		f.drawWidth = new int[256]; f.height = 12;
		set(Client.class, c, "fontBold12", f);
		set(Client.class, c, "menuOption", new String[500]);
		int W = 300, H = 200;
		int[] data = new int[W * H];
		c.menuX = 100; c.menuY = 50; c.menuWidth = 120; c.menuSize = 3; c.menuHeight = 3 * 15 + 22;
		c.menuOption[0] = "A"; c.menuOption[1] = "B"; c.menuOption[2] = "C";
		int[][] off = { { 4, 4 }, { 553, 205 }, { 17, 357 } };
		for (int area = 0; area < 3; area++) {
			c.menuArea = area;
			for (int ly = 60; ly <= 120; ly += 3) {
				for (int lx : new int[] { 99, 100, 101, 104, 108, 110, 150, 219, 220, 221, 225 }) {
					for (int k = 0; k < data.length; k++) data[k] = 0;
					Pix2D.bind(W, data, H);
					c.mouseX = lx + off[area][0];
					c.mouseY = ly + off[area][1];
					c.drawMenu();
					int hi = -1;
					for (int i = 0; i < c.menuSize; i++) {
						int optionY = (c.menuSize - 1 - i) * 15 + c.menuY + 31;
						for (int y = optionY - 13; y < optionY + 3; y++) for (int x = c.menuX; x < c.menuX + c.menuWidth; x++) if (data[y * W + x] == 0xffff00) hi = i;
					}
					System.out.println(area + " " + c.mouseX + " " + c.mouseY + " " + hi);
				}
			}
		}
	}
}
