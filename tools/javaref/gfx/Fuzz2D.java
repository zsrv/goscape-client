import jagex2.graphics.*;
import jagex2.io.JagFile;
import java.io.*;

// 2D harness: Pix2D, Pix8, Pix32, PixFont and the Pix3D texture set-up, on a
// frame whose pixels include Java-negative values (top byte 0xFF), as a JPEG
// or a sign-extending blend leaves them. Emits "<case> <op> <args> => <result>".
//
//   Fuzz2D <cases> <out> [seed]        generated sprites, fonts and operations
//   Fuzz2D font <cache dir> <out>      the four fonts of the cache's title archive
//
// Everything but the PixFont part is the rev-274 harness with the rev-254
// argument orders, drawing from the same generator in the same order, so the
// lines of the two revisions' fixtures can be compared. The rev-254 PixFont is
// another implementation (94 glyphs, a 256-entry width table); its operations
// come from a generator of their own (`fz`) and follow the others in each case.
public class Fuzz2D {
	static Fz z;
	static PrintStream out;
	static int cs;
	static boolean dead;
	static int[] buf;
	static int bw, bh;
	static Pix8[] p8 = new Pix8[4];
	static Pix32[] p32 = new Pix32[4];
	static PixFont font;

	interface Op { String run() throws Exception; }

	static void emit(String op, Op f) {
		if (dead) return;
		String r;
		try {
			r = f.run();
		} catch (Throwable t) {
			r = "EXC:" + Fz.exc(t);
			dead = true;
		}
		out.println(cs + " " + op + " => " + r);
	}

	// pixel i of a generated buffer: 24 bits of colour, one in eight with the
	// top byte set (a negative int), one in eight with the colour bits clear
	// (0xFF000000, opaque black to a `== 0` transparency test, or plain 0)
	static int px(int i, int seed) {
		int v = i * 0x9E3779B1 + seed;
		v ^= v >>> 15;
		v *= 0x2C1B3C6D;
		v ^= v >>> 12;
		int p = v >>> 8;
		if ((v & 7) == 0) p |= 0xFF000000;
		if ((v & 0x38) == 0) p &= 0xFF000000;
		return p;
	}

	static void p2(ByteArrayOutputStream o, int v) { o.write(v >> 8); o.write(v); }
	static void p3(ByteArrayOutputStream o, int v) { o.write(v >> 16); o.write(v >> 8); o.write(v); }

	static int nameHash(String s) {
		int h = 0;
		s = s.toUpperCase();
		for (int i = 0; i < s.length(); i++) h = h * 61 + s.charAt(i) - 32;
		return h;
	}

	// an uncompressed archive of raw entries, filled in through JagFile's public fields
	static JagFile jag(String[] names, byte[][] files) {
		JagFile j = new JagFile(new byte[] { 0, 0, 2, 0, 0, 2, 0, 0 });
		int total = 0;
		for (byte[] f : files) total += f.length;
		j.data = new byte[total];
		j.unpacked = true;
		j.fileCount = names.length;
		j.fileHash = new int[names.length];
		j.fileUnpackedSize = new int[names.length];
		j.filePackedSize = new int[names.length];
		j.fileOffset = new int[names.length];
		int off = 0;
		for (int i = 0; i < names.length; i++) {
			j.fileHash[i] = nameHash(names[i]);
			j.fileUnpackedSize[i] = files[i].length;
			j.filePackedSize[i] = files[i].length;
			j.fileOffset[i] = off;
			System.arraycopy(files[i], 0, j.data, off, files[i].length);
			off += files[i].length;
		}
		return j;
	}

	// sprite group "s": nsprites sprites sharing a palette; index entry first in index.dat
	static byte[][] genSprites(int nsprites, int owi, int ohi, boolean full) {
		ByteArrayOutputStream dat = new ByteArrayOutputStream(), idx = new ByteArrayOutputStream();
		p2(dat, 0);
		p2(idx, owi);
		p2(idx, ohi);
		int pal = z.r(2, 12);
		idx.write(pal);
		for (int i = 0; i < pal - 1; i++) p3(idx, z.r(0, 9) == 0 ? 0 : z.next() & 0xFFFFFF);
		for (int s = 0; s < nsprites; s++) {
			int wi = full ? owi : z.r(1, owi), hi = full ? ohi : z.r(1, ohi);
			int xof = z.r(0, owi - wi), yof = z.r(0, ohi - hi), order = z.r(0, 1);
			idx.write(xof);
			idx.write(yof);
			p2(idx, wi);
			p2(idx, hi);
			idx.write(order);
			for (int i = 0; i < wi * hi; i++) dat.write(z.r(0, 3) == 0 ? 0 : z.r(0, pal - 1));
		}
		return new byte[][] { dat.toByteArray(), idx.toByteArray() };
	}

	// The font and the textures are generated from a seed on both sides (the Go
	// interpreter has the same two generators) to keep them out of the script.
	static byte[][] genFont(int seed) {
		Fz g = new Fz(seed);
		ByteArrayOutputStream dat = new ByteArrayOutputStream(), idx = new ByteArrayOutputStream();
		p2(dat, 0);
		p2(idx, 0);
		p2(idx, 0);
		int pal = g.r(0, 3);
		idx.write(pal);
		for (int i = 0; i < pal - 1; i++) p3(idx, 0);
		for (int c = 0; c < 94; c++) {
			int w = g.r(0, 9), h = g.r(0, 12), order = g.r(0, 1);
			if (w == 0) h = 0;
			idx.write(g.r(0, 3));
			idx.write(g.r(0, 6));
			p2(idx, w);
			p2(idx, h);
			idx.write(order);
			for (int i = 0; i < w * h; i++) {
				int k = g.r(0, 59);
				dat.write(k < 20 ? 0 : k < 23 ? 128 + k : 1);
			}
		}
		return new byte[][] { dat.toByteArray(), idx.toByteArray() };
	}

	// textures "0", "1", "2" and their shared index.dat; the first n128 are 128x128
	static byte[][] genTextures(int seed, int n128) {
		Fz g = new Fz(seed);
		byte[][] files = new byte[4][];
		ByteArrayOutputStream idx = new ByteArrayOutputStream();
		for (int t = 0; t < 3; t++) {
			int size = t < n128 ? 128 : 64;
			ByteArrayOutputStream dat = new ByteArrayOutputStream();
			p2(dat, idx.size());
			p2(idx, size);
			p2(idx, size);
			int pal = g.r(2, 9);
			idx.write(pal);
			for (int i = 0; i < pal - 1; i++) {
				int c = g.next() & 0xFFFFFF;
				if (g.r(0, 5) == 0) c &= 7;
				p3(idx, c);
			}
			boolean crop = t == 2 && size == 64;
			int wi = crop ? 60 : size, hi = crop ? 62 : size;
			idx.write(crop ? 2 : 0);
			idx.write(crop ? 1 : 0);
			p2(idx, wi);
			p2(idx, hi);
			idx.write(g.r(0, 1));
			int run = 0, cur = 0;
			for (int i = 0; i < wi * hi; i++) {
				if (run == 0) { run = g.r(1, 40); cur = g.r(0, pal - 1); }
				run--;
				dat.write(cur);
			}
			files[t] = dat.toByteArray();
		}
		files[3] = idx.toByteArray();
		return files;
	}

	static String hex(byte[] b) { return FuzzModel.hex(b); }
	static String hb(byte[] a) { int h = 17; for (byte v : a) h = h * 31 + v; return Integer.toString(h); }
	static String frame() { return Integer.toString(Fz.hash(buf)); }
	static String d8(Pix8 p) { return p.owi + "," + p.ohi + "," + p.xof + "," + p.yof + "," + p.wi + "," + p.hi + "," + Fz.hash(p.bpal) + "," + hb(p.data); }
	static String d32(Pix32 p) { return p.owi + "," + p.ohi + "," + p.xof + "," + p.yof + "," + p.wi + "," + p.hi + "," + Fz.hash(p.data); }
	static String dfont(PixFont f) {
		int h = 17;
		for (int c = 0; c < 94; c++) for (byte v : f.charMask[c]) h = h * 31 + v;
		return f.height2d + "," + h + "," + Fz.hash(f.charMaskWidth) + "," + Fz.hash(f.charMaskHeight) + "," + Fz.hash(f.charOffsetX) + "," + Fz.hash(f.charOffsetY) + "," + Fz.hash(f.charAdvance) + "," + Fz.hash(f.drawWidth);
	}
	static String clip() { return Pix2D.boundLeft + "," + Pix2D.boundTop + "," + Pix2D.boundRight + "," + Pix2D.boundBottom + "," + Pix2D.clipX + "," + Pix2D.centerX + "," + Pix2D.centerY; }

	static final String[] TAGS = { "red", "gre", "blu", "yel", "cya", "mag", "whi", "bla", "lre", "dre", "dbl", "or1", "or2", "or3", "gr1", "gr2", "gr3", "str", "xyz", "RED", "@@@", "st" };

	// A string as the rev-254 client can hold one: any char below 256 (packets
	// are Latin-1), with colour tags, lone and doubled '@', and a tag or half a
	// tag in the last five characters, where the look-ahead runs off the end.
	static String text254(Fz g) {
		StringBuilder s = new StringBuilder();
		int n = g.r(0, 16);
		for (int i = 0; i < n; i++) {
			int k = g.r(0, 13);
			if (k == 0 || k == 1) s.append('@').append(TAGS[g.r(0, TAGS.length - 1)]).append('@');
			else if (k == 2) s.append(' ');
			else if (k == 3) s.append((char) g.r(127, 255));
			else if (k == 4) s.append('@');
			else if (k == 5) s.append((char) g.r(0, 31));
			else if (k == 6) s.append((char) 163);
			else s.append((char) g.r(33, 126));
		}
		if (g.r(0, 5) == 0) s.append('@').append(TAGS[g.r(0, TAGS.length - 1)]);
		if (g.r(0, 9) == 0) s.append('@');
		return s.toString();
	}

	// the rev-254 PixFont operations; x y colour first, then what the routine adds
	static void fontOps(Fz g, int w, int h, int nops) {
		for (int k = 0; k < nops && !dead; k++) {
			int op = g.r(0, 15);
			int x = g.r(-14, w + 8), y = g.r(-6, h + 16), sd = g.next(), ph = g.r(0, 400);
			int kc = g.r(0, 7), col = kc == 0 ? 0 : kc == 1 ? g.next() : g.next() & 0xFFFFFF;
			boolean sh = g.b();
			String t = text254(g);
			switch (op) {
				case 0: case 1: emit("fstr " + x + " " + y + " " + col + " " + shex(t), () -> { font.drawString(col, x, y, t); return font.stringWid(t) + "," + frame(); }); break;
				case 2: case 3: emit("fcentre " + x + " " + y + " " + col + " " + shex(t), () -> { font.centreString(y, t, x, col); return frame(); }); break;
				case 4: case 5: case 6: emit("ftag " + x + " " + y + " " + col + " " + sh + " " + shex(t), () -> { font.drawStringTag(sh, t, y, col, x); return font.strikeout + "," + frame(); }); break;
				case 7: case 8: emit("fcentretag " + x + " " + y + " " + col + " " + sh + " " + shex(t), () -> { font.centreStringTag(col, x, t, y, sh); return font.strikeout + "," + frame(); }); break;
				case 9: case 10: emit("fwave " + x + " " + y + " " + col + " " + ph + " " + shex(t), () -> { font.centreStringWave(ph, col, x, t, y); return frame(); }); break;
				case 11: case 12: case 13: emit("fanti " + x + " " + y + " " + col + " " + sh + " " + sd + " " + shex(t), () -> { font.drawStringAntiMacro(y, t, col, sh, sd, x); return frame(); }); break;
				case 14: emit("fwid " + shex(t), () -> Integer.toString(font.stringWid(t))); break;
				default: {
					int bot = g.r(h / 2, h + 3), rig = g.r(w / 2, w + 3), lef = g.r(-3, w / 3), top = g.r(-3, h / 3);
					if (g.b()) emit("reclip", () -> { Pix2D.resetClipping(); return clip(); });
					else emit("clip " + bot + " " + rig + " " + lef + " " + top, () -> { Pix2D.setClipping(rig, lef, bot, top); return clip(); });
				}
			}
		}
	}

	// every Latin-1 char on its own and all 256 in one string, then generated strings
	static void fontSweep(Fz g, int w, int h) {
		StringBuilder all = new StringBuilder();
		for (int c = 0; c < 256; c++) all.append((char) c);
		String every = all.toString();
		emit("fwid " + shex(every), () -> Integer.toString(font.stringWid(every)));
		for (int c = 0; c < 256; c++) {
			String one = String.valueOf((char) c);
			int x = 1 + c % 16 * (w / 16), y = h / 2 + c % 3;
			emit("fstr " + x + " " + y + " " + (c * 65793 | 1) + " " + shex(one), () -> { font.drawString(c2(one), x, y, one); return font.stringWid(one) + "," + frame(); });
		}
		for (int i = 0; i < 8; i++) {
			String part = every.substring(i * 32, i * 32 + 32);
			emit("ftag 2 " + (12 + i * 14) + " " + (0xFFFFFF - i * 0x1F1F1F) + " true " + shex(part), () -> { font.drawStringTag(true, part, 12 + part.charAt(0) / 32 * 14, 0xFFFFFF - part.charAt(0) / 32 * 0x1F1F1F, 2); return font.strikeout + "," + frame(); });
		}
		fontOps(g, w, h, 120);
	}
	static int c2(String one) { return one.charAt(0) * 65793 | 1; }

	// the title archive: file 1 of cache index 0
	static JagFile title(String cache) throws Exception {
		RandomAccessFile dat = new RandomAccessFile(cache + "/main_file_cache.dat", "r");
		jagex2.io.FileStream fs0 = new jagex2.io.FileStream(new RandomAccessFile(cache + "/main_file_cache.idx0", "r"), 2000000, 1, dat);
		return new JagFile(fs0.read(1));
	}

	static void realFonts(String cache, String path) throws Exception {
		out = new PrintStream(new BufferedOutputStream(new FileOutputStream(path), 1 << 20));
		JagFile title = title(cache);
		String[] names = { "p11", "p12", "b12", "q8" };
		for (cs = 0; cs < names.length; cs++) {
			dead = false;
			String name = names[cs];
			int w = 420, h = 130, seed = 0x254F0000 + cs;
			emit("target " + w + " " + h + " " + seed, () -> {
				bw = w; bh = h;
				buf = new int[w * h];
				for (int i = 0; i < buf.length; i++) buf[i] = px(i, seed);
				Pix2D.setPixels(h, buf, w);
				return frame();
			});
			emit("realfont " + name, () -> { font = new PixFont(name, title); return dfont(font); });
			fontSweep(new Fz(0x254F0101 + cs * 7919), w, h);
		}
		out.close();
	}
	static int colour() { int k = z.r(0, 7); return k == 0 ? 0 : k == 1 ? z.next() : z.next() & 0xFFFFFF; }
	static String text() {
		String[] tags = { "red", "gre", "blu", "yel", "cya", "mag", "whi", "bla", "lre", "dre", "dbl", "or1", "or2", "or3", "gr1", "gr2", "gr3", "str", "xyz" };
		StringBuilder s = new StringBuilder();
		int n = z.r(0, 14);
		for (int i = 0; i < n; i++) {
			int k = z.r(0, 9);
			if (k == 0) s.append('@').append(tags[z.r(0, tags.length - 1)]).append('@');
			else if (k == 1) s.append(' ');
			else if (k == 2) s.append((char) z.r(160, 255));
			else if (k == 3) s.append('@');
			else s.append((char) z.r(33, 126));
		}
		return s.toString();
	}
	static String shex(String s) {
		StringBuilder b = new StringBuilder("x");
		for (int i = 0; i < s.length(); i++) { int c = s.charAt(i); b.append(Character.forDigit(c >> 4, 16)).append(Character.forDigit(c & 15, 16)); }
		return b.toString();
	}

	public static void main(String[] args) throws Exception {
		if (args[0].equals("font")) { realFonts(args[1], args[2]); return; }
		int n = Integer.parseInt(args[0]);
		out = new PrintStream(new BufferedOutputStream(new FileOutputStream(args[1]), 1 << 20));
		z = new Fz(args.length > 2 ? Integer.parseInt(args[2]) : 0x5678912);
		for (cs = 0; cs < n; cs++) {
			dead = false;
			try {
				int w = z.r(20, 60), h = z.r(16, 40), seed = z.next();
				emit("target " + w + " " + h + " " + seed, () -> {
					bw = w; bh = h;
					buf = new int[w * h];
					for (int i = 0; i < buf.length; i++) buf[i] = px(i, seed);
					Pix2D.setPixels(h, buf, w);
					for (int i = 0; i < 4; i++) { p8[i] = null; p32[i] = null; }
					font = null;
					return frame();
				});
				if (z.b()) {
					int bot = z.r(h / 2, h + 3), rig = z.r(w / 2, w + 3), lef = z.r(-3, w / 3), top = z.r(-3, h / 3);
					emit("clip " + bot + " " + rig + " " + lef + " " + top, () -> { Pix2D.setClipping(rig, lef, bot, top); return clip(); });
				}
				int ns = z.r(1, 3);
				byte[][] sp = genSprites(ns, z.r(1, 24), z.r(1, 20), false);
				JagFile sj = jag(new String[] { "s.dat", "index.dat" }, sp);
				emit("sprites " + hex(sp[0]) + " " + hex(sp[1]), () -> "ok");
				for (int i = 0; i < 3; i++) {
					int slot = i, sprite = z.r(0, ns - 1 + (z.r(0, 9) == 0 ? 1 : 0));
					emit("pix8 " + slot + " " + sprite, () -> { p8[slot] = new Pix8(sj, "s", sprite); return d8(p8[slot]); });
					if (dead) break;
					emit("pix32 " + slot + " " + sprite, () -> { p32[slot] = new Pix32(sj, "s", sprite); return d32(p32[slot]); });
					if (dead) break;
				}
				int gw = z.r(1, 20), gh = z.r(1, 20), gseed = z.next();
				emit("pix32gen 3 " + gw + " " + gh + " " + gseed, () -> {
					Pix32 p = new Pix32(gw, gh);
					for (int i = 0; i < p.data.length; i++) p.data[i] = px(i, gseed);
					p32[3] = p;
					return d32(p);
				});
				int fseed = z.next();
				boolean wide = z.b();
				// (`wide` was the rev-274 constructor's flag; it is drawn to keep the generator in step)
				emit("font " + fseed, () -> {
					font = new PixFont("s", jag(new String[] { "s.dat", "index.dat" }, genFont(fseed)));
					return dfont(font);
				});
				int nops = z.r(20, 45);
				for (int k = 0; k < nops; k++) {
					int op = z.r(0, 29);
					int x = z.r(-12, w + 6), y = z.r(-12, h + 6), ww = z.r(-2, w), hh = z.r(-2, h), col = colour(), al = z.r(0, 9) == 0 ? z.r(0, 1) * 256 : z.r(0, 256);
					int s = z.r(0, 2), s4 = z.r(0, 3);
					switch (op) {
						case 0: emit("fillrect " + x + " " + y + " " + ww + " " + hh + " " + col, () -> { Pix2D.fillRect(hh, ww, x, y, col); return frame(); }); break;
						case 1: emit("fillrecttrans " + x + " " + y + " " + ww + " " + hh + " " + col + " " + al, () -> { Pix2D.fillRectTrans(y, al, x, hh, ww, col); return frame(); }); break;
						case 2: emit("drawrect " + x + " " + y + " " + ww + " " + hh + " " + col, () -> { Pix2D.drawRect(col, ww, y, x, hh); return frame(); }); break;
						case 3: emit("drawrecttrans " + x + " " + y + " " + ww + " " + hh + " " + col + " " + al, () -> { Pix2D.drawRectTrans(al, col, ww, x, hh, y); return frame(); }); break;
						case 4: emit("hline " + x + " " + y + " " + ww + " " + col, () -> { Pix2D.hline(x, y, col, ww); return frame(); }); break;
						case 5: emit("hlinetrans " + x + " " + y + " " + ww + " " + col + " " + al, () -> { Pix2D.hlineTrans(col, y, ww, al, x); return frame(); }); break;
						case 6: emit("vline " + x + " " + y + " " + hh + " " + col, () -> { Pix2D.vline(y, hh, col, x, -1); return frame(); }); break;
						case 7: emit("vlinetrans " + x + " " + y + " " + hh + " " + col + " " + al, () -> { Pix2D.vlineTrans(x, al, col, y, hh); return frame(); }); break;
						case 8: emit("cls " + x, () -> { Pix2D.cls(); for (int i = 0; i < buf.length; i += 3) buf[i] = px(i, x); return frame(); }); break;
						case 9: emit("p8trim " + s, () -> { p8[s].trim(); return d8(p8[s]); }); break;
						case 10: emit("p8hflip " + s, () -> { p8[s].hflip(); return d8(p8[s]); }); break;
						case 11: emit("p8vflip " + s, () -> { p8[s].vflip(); return d8(p8[s]); }); break;
						case 12: { int r = z.r(-40, 40), g = z.r(-40, 40), b = z.r(-40, 40); emit("p8rgb " + s + " " + r + " " + g + " " + b, () -> { p8[s].rgbAdjust(g, r, b); return d8(p8[s]); }); break; }
						case 13: case 14: emit("p8plot " + s + " " + x + " " + y, () -> { p8[s].plotSprite(x, y); return frame(); }); break;
						case 15: { int r = z.r(-40, 40), g = z.r(-40, 40), b = z.r(-40, 40); emit("p32rgb " + s4 + " " + r + " " + g + " " + b, () -> { p32[s4].rgbAdjust(g, r, b); return d32(p32[s4]); }); break; }
						case 16: emit("p32trim " + s4, () -> { p32[s4].trim(); return d32(p32[s4]); }); break;
						case 17: emit("p32quick " + s4 + " " + x + " " + y, () -> { p32[s4].quickPlotSprite(y, x); return frame(); }); break;
						case 18: case 19: emit("p32plot " + s4 + " " + x + " " + y, () -> { p32[s4].plotSprite(x, y); return frame(); }); break;
						case 20: case 21: emit("p32trans " + s4 + " " + x + " " + y + " " + al, () -> { p32[s4].transPlotSprite(x, al, y); return frame(); }); break;
						case 22: emit("reclip", () -> { Pix2D.resetClipping(); return clip(); }); break;
						case 23: {
							// the minimap call shape: per-line start and length tables
							int rw = z.r(1, w), rh = z.r(1, h), ax = z.r(0, 24), ay = z.r(0, 24), zoom = z.r(128, 512), ang = z.r(0, 2047), rx = z.r(0, w - rw), ry = z.r(0, h - rh);
							int[] ls = new int[rh], ll = new int[rh];
							StringBuilder sb = new StringBuilder();
							for (int i = 0; i < rh; i++) { ls[i] = z.r(0, rw - 1); ll[i] = z.r(0, rw - ls[i]); sb.append(' ').append(ls[i]).append(' ').append(ll[i]); }
							emit("p32scanrot " + s4 + " " + zoom + " " + ax + " " + ay + " " + rw + " " + rh + " " + rx + " " + ry + " " + ang + sb, () -> { p32[s4].scanlineRotatePlotSprite(rw, ls, zoom, ll, rx, ax, rh, ry, ay, ang); return frame(); });
							break;
						}
						case 24: {
							int rw = z.r(1, w), rh = z.r(1, h), ax = z.r(0, 24), ay = z.r(0, 24), zoom = z.r(128, 512), rx = z.r(0, w - rw), ry = z.r(0, h - rh);
							double th = (z.next() & 0xFFFF) / 65536.0 * 6.283185307179586;
							emit("p32rot " + s4 + " " + zoom + " " + ax + " " + ay + " " + rw + " " + rh + " " + rx + " " + ry + " " + Double.doubleToLongBits(th), () -> { p32[s4].rotatePlotSprite(ry, rh, zoom, ax, rx, rw, th, ay); return frame(); });
							break;
						}
						default: {
							String t = text();
							boolean sh = z.b();
							int sd = z.next(), ph = z.r(0, 200);
							// ops 25-29 were the rev-274 PixFont routines: see fontOps
						}
					}
				}
				// these two throw on most generated sprites (odd sizes, a mask smaller than the frame), so they go last
				for (int k = 0; k < 2; k++) {
					int s = z.r(0, 2), s4 = z.r(0, 3), x = z.r(-4, 6), y = z.r(-4, 6);
					boolean save = dead;
					emit("p32scan " + s4 + " " + s + " " + x + " " + y, () -> { p32[s4].scanlinePlotSprite(p8[s], y, x); return frame(); });
					dead = save;
					emit("p8halve " + s, () -> { p8[s].halveSize(); return d8(p8[s]); });
					dead = save;
				}
				{
					// the rev-254 PixFont, after everything the rev-274 script has
					boolean save = dead;
					dead = font == null || buf == null;
					Fz fz = new Fz(fseed ^ 0x254F254F | 1);
					fontOps(fz, bw, bh, fz.r(14, 26));
					dead = save;
				}
				if (z.r(0, 7) == 0) {
					boolean lm = z.b();
					int n128 = z.r(0, 1), tseed = z.next();
					emit("textures " + lm + " " + n128 + " " + tseed, () -> {
						JagFile tj = jag(new String[] { "0.dat", "1.dat", "2.dat", "index.dat" }, genTextures(tseed, n128));
						Pix3D.lowMem = lm;
						for (int i = 0; i < 50; i++) { Pix3D.textures[i] = null; Pix3D.texturePalette[i] = null; Pix3D.averageTextureRgb[i] = 0; Pix3D.textureTranslucent[i] = false; }
						Pix3D.unpackTextures(tj);
						Pix3D.clearTexels();
						Pix3D.initPool(2);
						StringBuilder r = new StringBuilder();
						r.append(Pix3D.loadedTextures);
						for (int i = 0; i < 3; i++) {
							// initColourTable jitters the gamma with Math.random; the palettes are taken as they are
							Pix3D.texturePalette[i] = Pix3D.textures[i].bpal.clone();
							r.append(' ').append(d8(Pix3D.textures[i]));
						}
						for (int i = 0; i < 4; i++) {
							int t = i % 3;
							int[] tex = Pix3D.getTexels(t);
							r.append(' ').append(tex.length).append(',').append(Fz.hash(tex)).append(',').append(Pix3D.textureTranslucent[t]).append(',').append(Pix3D.getAverageTextureRgb(t)).append(',').append(Pix3D.poolSize);
						}
						Pix3D.pushTexture(0);
						r.append(' ').append(Pix3D.poolSize);
						return r.toString();
					});
				}
			} catch (Throwable t) {
				if (!dead) out.println(cs + " harness => EXC:" + Fz.exc(t));
				dead = true;
			}
		}
		out.close();
	}
}
