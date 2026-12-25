import jagex2.dash3d.Pix3D;
import jagex2.graphics.*;
import jagex2.io.JagFile;
import java.io.*;

// 2D harness: Pix2D, Pix8, Pix32, PixFont and the Pix3D texture set-up, on a
// frame whose pixels include Java-negative values (top byte 0xFF), as a JPEG
// or a sign-extending blend leaves them. Emits "<case> <op> <args> => <result>".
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
		JagFile j = new JagFile(new byte[] { 0, 0, 2, 0, 0, 2, 0, 0 }, 0);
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
		for (int c = 0; c < 256; c++) {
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
		for (int c = 0; c < 256; c++) for (byte v : f.charMask[c]) h = h * 31 + v;
		return f.height + "," + h + "," + Fz.hash(f.charMaskWidth) + "," + Fz.hash(f.charMaskHeight) + "," + Fz.hash(f.charOffsetX) + "," + Fz.hash(f.charOffsetY) + "," + Fz.hash(f.charAdvance);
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
					Pix2D.setPixels(buf, w, h);
					for (int i = 0; i < 4; i++) { p8[i] = null; p32[i] = null; }
					return frame();
				});
				if (z.b()) {
					int bot = z.r(h / 2, h + 3), rig = z.r(w / 2, w + 3), lef = z.r(-3, w / 3), top = z.r(-3, h / 3);
					emit("clip " + bot + " " + rig + " " + lef + " " + top, () -> { Pix2D.setClipping((byte) 8, bot, rig, top, lef); return Pix2D.clipMinX + "," + Pix2D.clipMinY + "," + Pix2D.clipMaxX + "," + Pix2D.clipMaxY + "," + Pix2D.sizeX + "," + Pix2D.maxX + "," + Pix2D.maxY; });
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
				emit("font " + wide + " " + fseed, () -> {
					font = new PixFont(9, "s", wide, jag(new String[] { "s.dat", "index.dat" }, genFont(fseed)));
					return dfont(font);
				});
				int nops = z.r(20, 45);
				for (int k = 0; k < nops; k++) {
					int op = z.r(0, 29);
					int x = z.r(-12, w + 6), y = z.r(-12, h + 6), ww = z.r(-2, w), hh = z.r(-2, h), col = colour(), al = z.r(0, 9) == 0 ? z.r(0, 1) * 256 : z.r(0, 256);
					int s = z.r(0, 2), s4 = z.r(0, 3);
					switch (op) {
						case 0: emit("fillrect " + x + " " + y + " " + ww + " " + hh + " " + col, () -> { Pix2D.fillRect(col, y, hh, x, ww); return frame(); }); break;
						case 1: emit("fillrecttrans " + x + " " + y + " " + ww + " " + hh + " " + col + " " + al, () -> { Pix2D.fillRectTrans(y, hh, al, col, ww, x); return frame(); }); break;
						case 2: emit("drawrect " + x + " " + y + " " + ww + " " + hh + " " + col, () -> { Pix2D.drawRect(x, ww, col, y, hh); return frame(); }); break;
						case 3: emit("drawrecttrans " + x + " " + y + " " + ww + " " + hh + " " + col + " " + al, () -> { Pix2D.drawRectTrans(hh, col, x, ww, al, y); return frame(); }); break;
						case 4: emit("hline " + x + " " + y + " " + ww + " " + col, () -> { Pix2D.hline(ww, x, col, y); return frame(); }); break;
						case 5: emit("hlinetrans " + x + " " + y + " " + ww + " " + col + " " + al, () -> { Pix2D.hlineTrans(x, col, al, y, ww); return frame(); }); break;
						case 6: emit("vline " + x + " " + y + " " + hh + " " + col, () -> { Pix2D.vline(y, x, col, hh); return frame(); }); break;
						case 7: emit("vlinetrans " + x + " " + y + " " + hh + " " + col + " " + al, () -> { Pix2D.vlineTrans(hh, col, y, al, x); return frame(); }); break;
						case 8: emit("cls " + x, () -> { Pix2D.cls(); for (int i = 0; i < buf.length; i += 3) buf[i] = px(i, x); return frame(); }); break;
						case 9: emit("p8trim " + s, () -> { p8[s].trim(); return d8(p8[s]); }); break;
						case 10: emit("p8hflip " + s, () -> { p8[s].hflip(); return d8(p8[s]); }); break;
						case 11: emit("p8vflip " + s, () -> { p8[s].vflip(); return d8(p8[s]); }); break;
						case 12: { int r = z.r(-40, 40), g = z.r(-40, 40), b = z.r(-40, 40); emit("p8rgb " + s + " " + r + " " + g + " " + b, () -> { p8[s].rgbAdjust(r, g, b); return d8(p8[s]); }); break; }
						case 13: case 14: emit("p8plot " + s + " " + x + " " + y, () -> { p8[s].plotSprite(y, (byte) 1, x); return frame(); }); break;
						case 15: { int r = z.r(-40, 40), g = z.r(-40, 40), b = z.r(-40, 40); emit("p32rgb " + s4 + " " + r + " " + g + " " + b, () -> { p32[s4].rgbAdjust(r, g, b); return d32(p32[s4]); }); break; }
						case 16: emit("p32trim " + s4, () -> { p32[s4].trim(); return d32(p32[s4]); }); break;
						case 17: emit("p32quick " + s4 + " " + x + " " + y, () -> { p32[s4].quickPlotSprite(x, y); return frame(); }); break;
						case 18: case 19: emit("p32plot " + s4 + " " + x + " " + y, () -> { p32[s4].plotSprite(y, (byte) 1, x); return frame(); }); break;
						case 20: case 21: emit("p32trans " + s4 + " " + x + " " + y + " 128", () -> { p32[s4].transPlotSprite(0, y, x); return frame(); }); break;
						case 22: emit("reclip", () -> { Pix2D.resetClipping(); return Pix2D.clipMinX + "," + Pix2D.clipMinY + "," + Pix2D.clipMaxX + "," + Pix2D.clipMaxY + "," + Pix2D.sizeX + "," + Pix2D.maxX + "," + Pix2D.maxY; }); break;
						case 23: {
							// the minimap call shape: per-line start and length tables
							int rw = z.r(1, w), rh = z.r(1, h), ax = z.r(0, 24), ay = z.r(0, 24), zoom = z.r(128, 512), ang = z.r(0, 2047), rx = z.r(0, w - rw), ry = z.r(0, h - rh);
							int[] ls = new int[rh], ll = new int[rh];
							StringBuilder sb = new StringBuilder();
							for (int i = 0; i < rh; i++) { ls[i] = z.r(0, rw - 1); ll[i] = z.r(0, rw - ls[i]); sb.append(' ').append(ls[i]).append(' ').append(ll[i]); }
							emit("p32scanrot " + s4 + " " + zoom + " " + ax + " " + ay + " " + rw + " " + rh + " " + rx + " " + ry + " " + ang + sb, () -> { p32[s4].scanlineRotatePlotSprite(ls, ry, ay, zoom, ang, rh, ll, rw, ax, rx); return frame(); });
							break;
						}
						case 24: {
							int rw = z.r(1, w), rh = z.r(1, h), ax = z.r(0, 24), ay = z.r(0, 24), zoom = z.r(128, 512), rx = z.r(0, w - rw), ry = z.r(0, h - rh);
							double th = (z.next() & 0xFFFF) / 65536.0 * 6.283185307179586;
							emit("p32rot " + s4 + " 256 15 15 20 20 " + rx + " " + ry + " " + Double.doubleToLongBits(th), () -> { p32[s4].rotatePlotSprite(th, rx, ry); return frame(); });
							break;
						}
						default: {
							String t = text();
							boolean sh = z.b();
							int sd = z.next(), ph = z.r(0, 200);
							if (op == 25) emit("fstr " + x + " " + y + " " + col + " " + shex(t), () -> { font.drawString(col, t, x, y); return font.stringWid(t) + "," + font.stringWidTag(t) + "," + frame(); });
							else if (op == 26) emit("fcentre " + x + " " + y + " " + col + " " + shex(t), () -> { font.centreStringTag(x, t, col, y); return frame(); });
							else if (op == 27) {
								emit("ftag " + x + " " + y + " " + col + " " + sh + " " + shex(t), () -> { font.drawStringTag(col, y, sh, x, t); return font.strikeout + "," + frame(); });
								emit("fcentretag " + x + " " + y + " " + col + " " + sh + " " + shex(t), () -> { font.centreString(sh, col, x, t, y); return frame(); });
							}
							else if (op == 28) {
								emit("fwave " + x + " " + y + " " + col + " " + ph + " " + shex(t), () -> { font.centreStringWave(x, ph, col, y, t); return frame(); });
								// new in 289
								emit("fwave2 " + x + " " + y + " " + col + " " + ph + " " + shex(t), () -> { font.centreStringWave2(col, t, x, y, ph); return frame(); });
								emit("fwave3 " + x + " " + y + " " + col + " " + ph + " " + ph % 70 + " " + shex(t), () -> { font.centreStringWave3(t, x, ph, y, col, 8, ph % 70); return frame(); });
							}
							else emit("fanti " + x + " 15 " + col + " true " + sd + " " + shex(t), () -> { font.drawStringAntiMacro(t, col, x, sd); return frame(); });
						}
					}
				}
				// these two throw on most generated sprites (odd sizes, a mask smaller than the frame), so they go last
				for (int k = 0; k < 2; k++) {
					int s = z.r(0, 2), s4 = z.r(0, 3), x = z.r(-4, 6), y = z.r(-4, 6);
					boolean save = dead;
					emit("p32scan " + s4 + " " + s + " " + x + " " + y, () -> { p32[s4].scanlinePlotSprite(x, p8[s], y); return frame(); });
					dead = save;
					emit("p8halve " + s, () -> { p8[s].halveSize(); return d8(p8[s]); });
					dead = save;
				}
				if (z.r(0, 7) == 0) {
					boolean lm = z.b();
					int n128 = z.r(0, 1), tseed = z.next();
					emit("textures " + lm + " " + n128 + " " + tseed, () -> {
						JagFile tj = jag(new String[] { "0.dat", "1.dat", "2.dat", "index.dat" }, genTextures(tseed, n128));
						Pix3D.lowMem = lm;
						for (int i = 0; i < 50; i++) { Pix3D.textures[i] = null; Pix3D.texPal[i] = null; Pix3D.texAverage[i] = 0; Pix3D.texTrans[i] = false; }
						Pix3D.unpackTextures(tj, true);
						Pix3D.clearTexels();
						Pix3D.initPool();
						StringBuilder r = new StringBuilder();
						r.append(Pix3D.numTextures);
						for (int i = 0; i < 3; i++) {
							// initColourTable jitters the gamma with Math.random; the palettes are taken as they are
							Pix3D.texPal[i] = Pix3D.textures[i].bpal.clone();
							r.append(' ').append(d8(Pix3D.textures[i]));
						}
						for (int i = 0; i < 4; i++) {
							int t = i % 3;
							int[] tex = Pix3D.getTexels(t);
							r.append(' ').append(tex.length).append(',').append(Fz.hash(tex)).append(',').append(Pix3D.texTrans[t]).append(',').append(Pix3D.getTextureAverage(t)).append(',').append(Pix3D.poolSize);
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
