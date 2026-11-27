import java.awt.*;
import java.awt.image.BufferedImage;

// ProgressBar <width> <height> <percent>...
//
// The rectangles of GameShell.messageBox (GameShell.java:575-580 @32f3062),
// lifted onto the Graphics of an off-screen image (headless; the text is left
// out — the port draws it in another font). Prints the extent of the bar's red
// pixels and a hash of the frame: java.awt.Graphics.drawRect(x, y, w, h)
// covers w + 1 by h + 1 pixels, unlike Pix2D.drawRect.
public class ProgressBar {
	public static void main(String[] a) {
		// sHei is the canvas width and sWid its height (GameShell.java:107-108)
		int sHei = Integer.parseInt(a[0]), sWid = Integer.parseInt(a[1]);
		for (int k = 2; k < a.length; k++) {
			int arg2 = Integer.parseInt(a[k]);
			BufferedImage img = new BufferedImage(sHei, sWid, BufferedImage.TYPE_INT_RGB);
			Graphics graphics = img.getGraphics();
			// a non-black background, so that the black part of the bar shows
			graphics.setColor(new Color(0x102030));
			graphics.fillRect(0, 0, sHei, sWid);

			Color var7 = new Color(140, 17, 17);
			int var8 = sWid / 2 - 18;
			graphics.setColor(var7);
			graphics.drawRect(sHei / 2 - 152, var8, 304, 34);
			graphics.fillRect(sHei / 2 - 150, var8 + 2, arg2 * 3, 30);
			graphics.setColor(Color.black);
			graphics.fillRect(sHei / 2 - 150 + arg2 * 3, var8 + 2, 300 - arg2 * 3, 30);

			int minX = Integer.MAX_VALUE, maxX = -1, minY = Integer.MAX_VALUE, maxY = -1, red = 0, black = 0, h = 17;
			for (int y = 0; y < sWid; y++) {
				for (int x = 0; x < sHei; x++) {
					int p = img.getRGB(x, y) & 0xFFFFFF;
					h = h * 31 + p;
					if (p == 0) black++;
					if (p != 0x8C1111) continue;
					red++;
					minX = Math.min(minX, x); maxX = Math.max(maxX, x);
					minY = Math.min(minY, y); maxY = Math.max(maxY, y);
				}
			}
			System.out.println("percent " + arg2 + " red x " + minX + ".." + maxX + " y " + minY + ".." + maxY + " count " + red + " black " + black + " hash " + h);
		}
	}
}
