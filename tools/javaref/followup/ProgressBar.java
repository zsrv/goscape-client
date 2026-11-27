import java.awt.*;
import java.awt.image.BufferedImage;

// ProgressBar <width> <height> <percent>...
//
// The rectangles of GameShell.drawProgress (GameShell.java:638-646 @01f1608),
// lifted onto the Graphics of an off-screen image (headless; the text is left
// out — the port draws it in another font). Prints the extent of the bar's red
// pixels and a hash of the frame: java.awt.Graphics.drawRect(x, y, w, h)
// covers w + 1 by h + 1 pixels, unlike Pix2D.drawRect.
public class ProgressBar {
	public static void main(String[] a) {
		int screenWidth = Integer.parseInt(a[0]), screenHeight = Integer.parseInt(a[1]);
		for (int k = 2; k < a.length; k++) {
			int percent = Integer.parseInt(a[k]);
			BufferedImage img = new BufferedImage(screenWidth, screenHeight, BufferedImage.TYPE_INT_RGB);
			Graphics graphics = img.getGraphics();
			// a non-black background, so that the black part of the bar shows
			graphics.setColor(new Color(0x102030));
			graphics.fillRect(0, 0, screenWidth, screenHeight);

			Color background = new Color(140, 17, 17);

			int y = screenHeight / 2 - 18;
			graphics.setColor(background);
			graphics.drawRect(screenWidth / 2 - 152, y, 304, 34);
			graphics.fillRect(screenWidth / 2 - 150, y + 2, percent * 3, 30);

			graphics.setColor(Color.black);
			graphics.fillRect(percent * 3 + (screenWidth / 2 - 150), y + 2, 300 - percent * 3, 30);

			int minX = Integer.MAX_VALUE, maxX = -1, minY = Integer.MAX_VALUE, maxY = -1, red = 0, black = 0, h = 17;
			for (int py = 0; py < screenHeight; py++) {
				for (int px = 0; px < screenWidth; px++) {
					int p = img.getRGB(px, py) & 0xFFFFFF;
					h = h * 31 + p;
					if (p == 0) black++;
					if (p != 0x8C1111) continue;
					red++;
					minX = Math.min(minX, px); maxX = Math.max(maxX, px);
					minY = Math.min(minY, py); maxY = Math.max(maxY, py);
				}
			}
			System.out.println("percent " + percent + " red x " + minX + ".." + maxX + " y " + minY + ".." + maxY + " count " + red + " black " + black + " hash " + h);
		}
	}
}
