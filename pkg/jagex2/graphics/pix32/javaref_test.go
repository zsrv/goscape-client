package pix32

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix8"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixfont"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// This file replays scripts recorded from the Java reference
// (LostCityRS/Client-Java, revision 254, @2e62978) by
// tools/javaref/gfx/Fuzz2D.java: Pix2D, Pix8, Pix32, PixFont and the Pix3D
// texture set-up. Each line is
// "<case> <operation and arguments> => <what Java computed>". It lives in
// package pix32 because that package can import all the others.
//
// The script keeps the argument order of the rev-274 harness it was taken
// from; the PixFont operations are this revision's own (the rev-254 PixFont is
// a different implementation: 94 glyphs and a 256-entry width table).
//
// The generated frames and sprites contain pixels whose top byte is 0xFF —
// negative Java ints, as a JPEG or a sign-extending `& 0xFF00FF00 ... >> 8`
// blend produces — and every frame is compared on all 32 bits, so a routine
// that treated the top byte differently from Java would show.

// ref2DPixel is Fuzz2D.px. signed selects Java's representation of a pixel
// with the top byte set (a negative int); otherwise the value is left as the
// positive 0xFFrrggbb a Go uint32 conversion gives (see NewPix322).
func ref2DPixel(i, seed int, signed bool) int {
	return ref2DPixelTop(i, seed, signed, false)
}

// ref2DPixelTop with dropTop clears the top byte of every pixel that has
// colour bits: what a blend computed without Java's sign extension leaves
// (0x00rrggbb where Java has 0xFFrrggbb).
func ref2DPixelTop(i, seed int, signed, dropTop bool) int {
	v := uint32(i)*0x9E3779B1 + uint32(seed)
	v ^= v >> 15
	v *= 0x2C1B3C6D
	v ^= v >> 12
	p := v >> 8
	if v&7 == 0 {
		p |= 0xFF000000
	}
	if v&0x38 == 0 {
		p &= 0xFF000000
	}
	if dropTop && p&0xFFFFFF != 0 {
		p &= 0xFFFFFF
	}
	if signed {
		return int(int32(p))
	}
	return int(p)
}

// ref2DRand is the harness's Fz generator (a 32-bit xorshift).
type ref2DRand struct{ s uint32 }

func (z *ref2DRand) next() int {
	z.s ^= z.s << 13
	z.s ^= z.s >> 17
	z.s ^= z.s << 5
	return int(int32(z.s))
}

func (z *ref2DRand) r(lo, hi int) int {
	return lo + int(int64(uint32(z.next())&0x7fffffff)%int64(hi-lo+1))
}

func ref2DP2(b []byte, v int) []byte { return append(b, byte(v>>8), byte(v)) }
func ref2DP3(b []byte, v int) []byte { return append(b, byte(v>>16), byte(v>>8), byte(v)) }

// ref2DFont is Fuzz2D.genFont: the .dat and index.dat of a 94-glyph font.
func ref2DFont(seed int) (dat, idx []byte) {
	g := &ref2DRand{uint32(seed)}
	dat = ref2DP2(dat, 0)
	idx = ref2DP2(ref2DP2(idx, 0), 0)
	pal := g.r(0, 3)
	idx = append(idx, byte(pal))
	for range pal - 1 {
		idx = ref2DP3(idx, 0)
	}
	for range 94 {
		w, h, order := g.r(0, 9), g.r(0, 12), g.r(0, 1)
		if w == 0 {
			h = 0
		}
		idx = append(idx, byte(g.r(0, 3)), byte(g.r(0, 6)))
		idx = ref2DP2(ref2DP2(idx, w), h)
		idx = append(idx, byte(order))
		for range w * h {
			switch k := g.r(0, 59); {
			case k < 20:
				dat = append(dat, 0)
			case k < 23:
				dat = append(dat, byte(128+k))
			default:
				dat = append(dat, 1)
			}
		}
	}
	return dat, idx
}

// ref2DTextures is Fuzz2D.genTextures: "0".."2" .dat and their index.dat.
func ref2DTextures(seed, n128 int) [][]byte {
	g := &ref2DRand{uint32(seed)}
	files := make([][]byte, 4)
	var idx []byte
	for t := range 3 {
		size := 64
		if t < n128 {
			size = 128
		}
		dat := ref2DP2(nil, len(idx))
		idx = ref2DP2(ref2DP2(idx, size), size)
		pal := g.r(2, 9)
		idx = append(idx, byte(pal))
		for range pal - 1 {
			c := g.next() & 0xFFFFFF
			if g.r(0, 5) == 0 {
				c &= 7
			}
			idx = ref2DP3(idx, c)
		}
		wi, hi := size, size
		if t == 2 && size == 64 {
			wi, hi = 60, 62
			idx = append(idx, 2, 1)
		} else {
			idx = append(idx, 0, 0)
		}
		idx = ref2DP2(ref2DP2(idx, wi), hi)
		idx = append(idx, byte(g.r(0, 1)))
		run, cur := 0, 0
		for range wi * hi {
			if run == 0 {
				run = g.r(1, 40)
				cur = g.r(0, pal-1)
			}
			run--
			dat = append(dat, byte(cur))
		}
		files[t] = dat
	}
	files[3] = idx
	return files
}

func ref2DNameHash(name string) int {
	hash := int32(0)
	for _, ch := range strings.ToUpper(name) {
		hash = hash*61 + ch - 32
	}
	return int(hash)
}

// ref2DJag is the harness's jag(): an uncompressed archive of raw entries.
func ref2DJag(names []string, files [][]byte) *io.JagFile {
	j := &io.JagFile{Unpacked: true, FileCount: len(names)}
	for i, f := range files {
		j.FileHash = append(j.FileHash, ref2DNameHash(names[i]))
		j.FileUnpackedSize = append(j.FileUnpackedSize, len(f))
		j.FilePackedSize = append(j.FilePackedSize, len(f))
		j.FileOffset = append(j.FileOffset, len(j.Buffer))
		j.Buffer = append(j.Buffer, f...)
	}
	return j
}

func ref2DHash(a []int) int32 { return ref2DHashMask(a, 0xFFFFFFFF) }

func ref2DHashMask(a []int, mask uint32) int32 {
	h := int32(17)
	for _, v := range a {
		h = h*31 + int32(uint32(v)&mask)
	}
	return h
}

type ref2D struct {
	t       *testing.T
	signed  bool
	dropTop bool   // generate pixels without the top byte (see ref2DPixelTop)
	mask    uint32 // bits of a pixel that count in frame and Pix32 hashes; 0 means all
	buf     []int
	w, h    int // saved pix2d target size and clip, for runBound
	clip    [7]int
	sj      *io.JagFile
	p8      [4]*pix8.Pix8
	p32     [4]*Pix32
	font    *pixfont.PixFont
	title   *io.JagFile // the cache's title archive, for `realfont`
}

func ref2DFontDump(ft *pixfont.PixFont) string {
	h := int32(17)
	for c := range 94 {
		for _, v := range ft.CharMask[c] {
			h = h*31 + int32(v)
		}
	}
	return fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d", ft.Height, h, ref2DHash(ft.CharMaskWidth), ref2DHash(ft.CharMaskHeight), ref2DHash(ft.CharOffsetX), ref2DHash(ft.CharOffsetY), ref2DHash(ft.CharAdvance), ref2DHash(ft.DrawWidth))
}

// frame is the 32-bit hash of the target. With Java's pixel representation a
// value that does not fit an int32 at all is a bug of its own and is flagged.
func (in *ref2D) frame() string {
	if in.mask != 0 {
		return strconv.Itoa(int(ref2DHashMask(in.buf, in.mask)))
	}
	s := strconv.Itoa(int(ref2DHash(in.buf)))
	if in.signed {
		for _, v := range in.buf {
			if v != int(int32(v)) {
				return s + "!wide"
			}
		}
	}
	return s
}

func ref2DPix8(p *pix8.Pix8) string {
	h := int32(17)
	for _, v := range p.Pixels {
		h = h*31 + int32(int8(v))
	}
	return fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d", p.OWi, p.OHi, p.XOf, p.YOf, p.Wi, p.Hi, ref2DHash(p.BPal), h)
}

func (in *ref2D) pix32(p *Pix32) string {
	h := ref2DHash(p.Pixels)
	if in.mask != 0 {
		h = ref2DHashMask(p.Pixels, in.mask)
	}
	return fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d", p.OWi, p.OHi, p.XOf, p.YOf, p.Wi, p.Hi, h)
}

func ref2DClip() string {
	return fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d", pix2d.ClipMinX, pix2d.ClipMinY, pix2d.ClipMaxX, pix2d.ClipMaxY, pix2d.SafeWidth, pix2d.CenterW2D, pix2d.CenterH2D)
}

func (in *ref2D) run(f []string) (res string) {
	defer func() {
		if r := recover(); r != nil {
			res = "EXC:IDX"
		}
	}()
	n := func(i int) int {
		v, err := strconv.Atoi(f[i])
		if err != nil {
			in.t.Fatalf("bad script field %q in %v", f[i], f[:min(len(f), 4)])
		}
		return v
	}
	b := func(i int) bool { return f[i] == "true" }
	raw := func(i int) []byte {
		data, err := hex.DecodeString(f[i])
		if err != nil {
			in.t.Fatal(err)
		}
		return data
	}
	// strings travel as "x" + hex of their Latin-1 bytes
	str := func(i int) string {
		var s strings.Builder
		for _, c := range raw2(in.t, f[i]) {
			s.WriteRune(rune(c))
		}
		return s.String()
	}
	switch f[0] {
	case "target":
		w, h := n(1), n(2)
		in.buf = make([]int, w*h)
		for i := range in.buf {
			in.buf[i] = ref2DPixelTop(i, n(3), in.signed, in.dropTop)
		}
		pix2d.SetPixels(w, in.buf, h)
		in.p8, in.p32 = [4]*pix8.Pix8{}, [4]*Pix32{}
		in.font = nil
		return in.frame()
	case "clip": // script: bottom right left top
		pix2d.SetClipping(n(1), n(4), n(2), n(3))
		return ref2DClip()
	case "reclip":
		pix2d.ResetClipping()
		return ref2DClip()
	case "cls":
		pix2d.Cls()
		for i := 0; i < len(in.buf); i += 3 {
			in.buf[i] = ref2DPixelTop(i, n(1), in.signed, in.dropTop)
		}
		return in.frame()
	case "sprites":
		in.sj = ref2DJag([]string{"s.dat", "index.dat"}, [][]byte{raw(1), raw(2)})
		return "ok"
	case "pix8":
		in.p8[n(1)] = pix8.NewPix8(in.sj, "s", n(2))
		return ref2DPix8(in.p8[n(1)])
	case "pix32":
		in.p32[n(1)] = NewPix323(in.sj, "s", n(2))
		return in.pix32(in.p32[n(1)])
	case "pix32gen":
		p := NewPix321(n(2), n(3))
		for i := range p.Pixels {
			p.Pixels[i] = ref2DPixelTop(i, n(4), in.signed, in.dropTop)
		}
		in.p32[n(1)] = p
		return in.pix32(p)
	case "font":
		dat, idx := ref2DFont(n(1))
		in.font = pixfont.NewPixFont(ref2DJag([]string{"s.dat", "index.dat"}, [][]byte{dat, idx}), "s")
		return ref2DFontDump(in.font)
	case "realfont":
		in.font = pixfont.NewPixFont(in.title, f[1])
		return ref2DFontDump(in.font)
	// Pix2D: script order is x y [w] [h] colour [alpha]
	case "fillrect":
		pix2d.FillRect(n(2), n(1), n(5), n(3), n(4))
	case "fillrecttrans":
		pix2d.FillRectTrans(n(2), n(6), n(4), n(3), n(5), n(1))
	case "drawrect":
		pix2d.DrawRect(n(1), n(5), n(4), n(2), n(3))
	case "drawrecttrans":
		pix2d.DrawRectTrans(n(4), n(5), n(1), n(2), n(3), n(6))
	case "hline":
		pix2d.HLine(n(4), n(2), n(3), n(1))
	case "hlinetrans":
		pix2d.HLineTrans(n(2), n(3), n(4), n(1), n(5))
	case "vline":
		pix2d.VLine(n(4), n(2), n(3), n(1))
	case "vlinetrans":
		pix2d.VLineTrans(n(1), n(2), n(5), n(3), n(4))
	case "p8halve":
		in.p8[n(1)].HalveSize()
		return ref2DPix8(in.p8[n(1)])
	case "p8trim":
		in.p8[n(1)].Trim()
		return ref2DPix8(in.p8[n(1)])
	case "p8hflip":
		in.p8[n(1)].HFlip()
		return ref2DPix8(in.p8[n(1)])
	case "p8vflip":
		in.p8[n(1)].VFlip()
		return ref2DPix8(in.p8[n(1)])
	case "p8rgb": // script r g b
		in.p8[n(1)].RGBAdjust(n(2), n(3), n(4))
		return ref2DPix8(in.p8[n(1)])
	case "p8plot":
		in.p8[n(1)].PlotSprite(n(3), n(2))
	case "p32rgb":
		in.p32[n(1)].RGBAdjust(n(2), n(3), n(4))
		return in.pix32(in.p32[n(1)])
	case "p32trim":
		in.p32[n(1)].Trim()
		return in.pix32(in.p32[n(1)])
	case "p32quick":
		in.p32[n(1)].QuickPlotSprite(n(2), n(3))
	case "p32plot":
		in.p32[n(1)].PlotSprite(n(3), n(2))
	case "p32trans":
		in.p32[n(1)].TransPlotSprite(n(4), n(2), n(3))
	case "p32scan":
		in.p32[n(1)].ScanlinePlotSprite(in.p8[n(2)], n(4), n(3))
	case "p32scanrot": // slot zoom anchorX anchorY w h x y angle, then start/length pairs
		h := n(6)
		lineStart, lineWidth := make([]int, h), make([]int, h)
		for i := range h {
			lineStart[i], lineWidth[i] = n(10+2*i), n(11+2*i)
		}
		in.p32[n(1)].ScanlineRotatePlotSprite(n(9), n(5), lineStart, h, n(4), n(2), n(3), n(7), n(8), lineWidth)
	case "p32rot": // slot zoom anchorX anchorY w h x y theta-bits
		bits, err := strconv.ParseInt(f[9], 10, 64)
		if err != nil {
			in.t.Fatal(err)
		}
		in.p32[n(1)].RotatePlotSprite(n(8), math.Float64frombits(uint64(bits)), n(2), n(3), n(4), n(5), n(6), n(7))
	// PixFont: script order is x y colour [shadow] [seed | phase] text
	case "fwid":
		return strconv.Itoa(in.font.StringWidth(str(1)))
	case "fstr":
		in.font.DrawString(n(1), n(2), n(3), str(4))
		return strconv.Itoa(in.font.StringWidth(str(4))) + "," + in.frame()
	case "fcentre":
		in.font.CentreString(n(2), n(3), str(4), n(1))
	case "ftag":
		in.font.DrawStringTaggable(n(1), n(2), str(5), b(4), n(3))
		return strconv.FormatBool(in.font.Strikeout) + "," + in.frame()
	case "fcentretag":
		in.font.DrawStringTaggableCenter(n(1), n(3), b(4), n(2), str(5))
		return strconv.FormatBool(in.font.Strikeout) + "," + in.frame()
	case "fwave":
		in.font.DrawCenteredWave(n(4), n(1), n(2), n(3), str(5))
	case "fanti":
		in.font.DrawStringTooltip(n(5), b(4), n(2), n(3), str(6), n(1))
	case "textures":
		tj := ref2DJag([]string{"0.dat", "1.dat", "2.dat", "index.dat"}, ref2DTextures(n(3), n(2)))
		pix3d.LowMem = b(1)
		for i := range 50 {
			pix3d.Textures[i] = nil
			pix3d.TexturePalette[i] = nil
			pix3d.AverageTextureRGB[i] = 0
			pix3d.TextureTranslucent[i] = false
		}
		pix3d.UnpackTextures(tj)
		pix3d.ClearTexels()
		pix3d.InitPool(2)
		var r strings.Builder
		fmt.Fprint(&r, pix3d.TextureCount)
		for i := range 3 {
			pix3d.TexturePalette[i] = slices.Clone(pix3d.Textures[i].BPal)
			fmt.Fprintf(&r, " %s", ref2DPix8(pix3d.Textures[i]))
		}
		for i := range 4 {
			tex := i % 3
			texels := pix3d.GetTexels(tex)
			fmt.Fprintf(&r, " %d,%d,%v,%d,%d", len(texels), ref2DHash(texels), pix3d.TextureTranslucent[tex], pix3d.GetAverageTextureRGB(tex), pix3d.PoolSize)
		}
		pix3d.PushTexture(0)
		fmt.Fprintf(&r, " %d", pix3d.PoolSize)
		return r.String()
	default:
		in.t.Fatalf("unknown script operation %q", f[0])
	}
	return in.frame()
}

func raw2(t *testing.T, s string) []byte {
	data, err := hex.DecodeString(strings.TrimPrefix(s, "x"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// replay runs a script; like the Java harness it gives up on a case after a
// difference, except for the two operations the harness itself runs last
// because they usually throw.
func (in *ref2D) replay(path string, report func(line, got string)) (total, bad map[string]int) {
	f, err := os.Open(path)
	if err != nil {
		in.t.Fatal(err)
	}
	defer f.Close()
	total, bad = map[string]int{}, map[string]int{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	cur, skip := "", false
	for sc.Scan() {
		line := sc.Text()
		opPart, want, ok := strings.Cut(line, " => ")
		if !ok {
			in.t.Fatalf("bad script line %q", line)
		}
		fields := strings.Fields(opPart)
		if fields[0] != cur {
			cur, skip = fields[0], false
		}
		if skip || fields[1] == "harness" {
			skip = true
			continue
		}
		got := in.run(fields[1:])
		total[fields[1]]++
		if got != want {
			bad[fields[1]]++
			skip = true
			if report != nil {
				report(line, got)
			}
		}
	}
	if err := sc.Err(); err != nil {
		in.t.Fatal(err)
	}
	return total, bad
}

func new2D(t *testing.T, signed bool) *ref2D {
	t.Helper()
	pix3d.Reset()
	pix2d.Reset()
	t.Cleanup(func() {
		pix3d.Reset()
		pix2d.Reset()
	})
	return &ref2D{t: t, signed: signed}
}

// TestGraphics2DJavaRef replays testdata/javaref_2d.txt: 24 cases, each a
// generated frame, sprite group and font, then some thirty operations drawn
// from every Pix2D primitive, the Pix8 and Pix32 transforms and blits (opaque,
// transparent, alpha, rotated, masked), some twenty PixFont operations (the
// width and the six string routines, over strings of any Latin-1 char with
// colour tags, tags cut off by the end of the string and the strike-out tag)
// and — in one case — Pix3D.unpackTextures / getTexels /
// getAverageTextureRgb. Clipping rectangles, coordinates off every edge, alpha
// 0..256 and colours with a top byte are included, and operations that throw
// in Java must panic in Go.
//
// The script is replayed twice. With Java's representation of a top-byte pixel
// (a negative int) every frame hash must equal Java's on all 32 bits, and no Go
// pixel may fall outside an int32. With the positive 0xFFrrggbb that NewPix322
// stores for a decoded JPEG the hashes must still be equal: none of these
// routines shifts, adds or compares a whole pixel in a way that tells the two
// apart (channels are masked out, and a `== 0` transparency test sees a
// non-zero value either way).
func TestGraphics2DJavaRef(t *testing.T) {
	for _, signed := range []bool{true, false} {
		in := new2D(t, signed)
		total, bad := in.replay("testdata/javaref_2d.txt", func(line, got string) {
			if len(line) > 300 {
				line = line[:150] + " ... " + line[len(line)-100:]
			}
			t.Errorf("signed=%v: Go differs from Java\n  script: %s\n  Go:     %s", signed, line, got)
		})
		n := 0
		for _, c := range total {
			n += c
		}
		if n != ref2DOps || len(total) != 39 || len(bad) != 0 {
			t.Fatalf("signed=%v: replayed %d operations of %d kinds (want %d of 39), %d kinds differ", signed, n, len(total), ref2DOps, len(bad))
		}
	}
}

// ref2DOps is the number of lines of testdata/javaref_2d.txt.
const ref2DOps = 1327

// ref2DCacheEnv names a directory with a rev-254 main_file_cache.dat and
// .idx0-4 (the variable the icon goldens use).
const ref2DCacheEnv = "ICONDUMP_TEST_CACHE"

// TestRealFontsJavaRef replays testdata/javaref_font.txt: the four fonts of
// the title archive (p11, p12, b12, q8) built by the Java constructor from a
// rev-254 cache, then for each the width of all 256 Latin-1 chars together,
// every char drawn on its own, the whole range through drawStringTag with a
// shadow, and 120 generated operations as in TestGraphics2DJavaRef. The fonts
// themselves are not in the repository, so the test needs the cache.
func TestRealFontsJavaRef(t *testing.T) {
	dir := os.Getenv(ref2DCacheEnv)
	if dir == "" {
		t.Skipf("%s unset; set it to a directory with a rev-254 main_file_cache.dat and .idx0-4", ref2DCacheEnv)
	}
	dat, err := os.Open(filepath.Join(dir, "main_file_cache.dat"))
	if err != nil {
		t.Fatal(err)
	}
	defer dat.Close()
	idx, err := os.Open(filepath.Join(dir, "main_file_cache.idx0"))
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	in := new2D(t, true)
	in.title = io.NewJagFile(io.NewFileStream(dat, idx, 1, 2000000).ReadFromFile(1))
	total, bad := in.replay("testdata/javaref_font.txt", func(line, got string) {
		if len(line) > 300 {
			line = line[:150] + " ... " + line[len(line)-100:]
		}
		t.Errorf("Go differs from Java\n  script: %s\n  Go:     %s", line, got)
	})
	n := 0
	for _, c := range total {
		n += c
	}
	if n != 1548 || len(bad) != 0 {
		t.Fatalf("replayed %d operations (want 1548), %d kinds differ", n, len(bad))
	}
}

// TestTopByteOnlyReachesTopByte answers a question about pixels whose top
// byte differs between Java and Go. A blend of the form
// `(... & 0xFF00FF00) + (... & 0xFF0000) >> 8` sign-extends in Java, giving
// 0xFFrrggbb, where the same expression in 64-bit Go gives 0x00rrggbb (the
// title-screen flames in the client package are computed that way). The
// script is replayed with and without the top byte on every coloured pixel
// of the generated frames and sprites: after every operation the two runs
// must agree on the low 24 bits of the frame and of every sprite. So such a
// pixel can only ever differ in its own top byte, which PixMap.Draw discards
// (as Java's alpha-less DirectColorModel does). The one test that looks at a
// whole pixel, `== 0` for transparency, cannot be reached this way: the top
// byte only becomes 0xFF when red is at least 0x80, so the pixel is non-zero
// in both forms.
func TestTopByteOnlyReachesTopByte(t *testing.T) {
	f, err := os.Open("testdata/javaref_2d.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	with := &ref2D{t: t, signed: true, mask: 0xFFFFFF}
	without := &ref2D{t: t, signed: true, dropTop: true, mask: 0xFFFFFF}
	pix3d.Reset()
	pix2d.Reset()
	t.Cleanup(func() {
		pix3d.Reset()
		pix2d.Reset()
	})
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	n := 0
	for sc.Scan() {
		op, _, _ := strings.Cut(sc.Text(), " => ")
		fields := strings.Fields(op)
		// The interpreters share pix2d's target, so each operation is run on
		// one and then the other, re-binding the frame in between.
		a := with.runBound(fields[1:])
		b := without.runBound(fields[1:])
		if a != b {
			t.Fatalf("case %s %s: low 24 bits differ with the top byte dropped: %s vs %s", fields[0], fields[1], a, b)
		}
		n++
	}
	if n != ref2DOps {
		t.Fatalf("ran %d operations, want %d", n, ref2DOps)
	}
}

// runBound runs an operation with this interpreter's frame and clip bound, and
// keeps the clip rectangle for its next turn.
func (in *ref2D) runBound(f []string) string {
	if in.buf != nil {
		pix2d.Data, pix2d.Width2D, pix2d.Height2D = in.buf, in.w, in.h
		pix2d.ClipMinX, pix2d.ClipMinY, pix2d.ClipMaxX, pix2d.ClipMaxY = in.clip[0], in.clip[1], in.clip[2], in.clip[3]
		pix2d.SafeWidth, pix2d.CenterW2D, pix2d.CenterH2D = in.clip[4], in.clip[5], in.clip[6]
	}
	res := in.run(f)
	in.w, in.h = pix2d.Width2D, pix2d.Height2D
	in.clip = [7]int{pix2d.ClipMinX, pix2d.ClipMinY, pix2d.ClipMaxX, pix2d.ClipMaxY, pix2d.SafeWidth, pix2d.CenterW2D, pix2d.CenterH2D}
	return res
}
