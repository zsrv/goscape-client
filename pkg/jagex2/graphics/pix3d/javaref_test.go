package pix3d

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
)

// Helpers shared by the tests whose expected values were produced by RUNNING
// the Java reference (LostCityRS/Client-Java @cc3781d) through the harnesses in
// tools/javaref/gfx. refRand is that harness's Fz generator (a 32-bit xorshift)
// so both sides can build identical inputs.

type refRand struct{ s uint32 }

func (z *refRand) next() int {
	z.s ^= z.s << 13
	z.s ^= z.s >> 17
	z.s ^= z.s << 5
	return int(int32(z.s))
}

func (z *refRand) r(lo, hi int) int {
	return lo + int(int64(uint32(z.next())&0x7fffffff)%int64(hi-lo+1))
}

func (z *refRand) b() bool { return z.next()&0x10000 != 0 }

// refHash is Fz.hash: h = h*31 + v over the buffer in 32-bit arithmetic. wide
// reports a pixel that does not fit a Java int at all.
func refHash(a []int) (h int32, wide bool) {
	h = 17
	for _, v := range a {
		if v != int(int32(v)) {
			wide = true
		}
		h = h*31 + int32(v)
	}
	return h, wide
}

// refExc maps a recovered panic onto the harness's exception classes: "IDX"
// (ArrayIndexOutOfBounds / NullPointer), "DIV" (ArithmeticException), "" none.
func refExc(r any) string {
	if r == nil {
		return ""
	}
	if e, ok := r.(runtime.Error); ok {
		if strings.Contains(e.Error(), "divide") {
			return "DIV"
		}
		return "IDX"
	}
	return fmt.Sprint(r)
}

func refInts(t *testing.T, s string) []int {
	t.Helper()
	parts := strings.Split(s, ",")
	out := make([]int, len(parts))
	for i, p := range parts {
		v, err := strconv.Atoi(p)
		if err != nil {
			t.Fatalf("bad int list %q: %v", s, err)
		}
		out[i] = v
	}
	return out
}

// TestTrianglesJavaRef replays triangles recorded from the Java rasteriser
// (tools/javaref/gfx/FuzzPix3D.java, RUN against Pix3D.java @cc3781d) and
// compares the resulting 96x64 frame hash and the exception class.
//
// Tiers 0-2 keep every horizontal extent below 32768 px; tiers 3-5 do not, so
// `(xB - xA) << 16` overflows a Java int and the edge slopes and accumulators
// wrap (Pix3D.java:349-365, 960-971, 1440-1456 @cc3781d). The port's 64-bit
// ints did not wrap there and drew a different triangle.
func TestTrianglesJavaRef(t *testing.T) {
	f, err := os.Open("testdata/javaref_triangles.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	Reset()
	pix2d.Reset()
	t.Cleanup(func() {
		Reset()
		pix2d.Reset()
	})
	const w, h = 96, 64
	buf := make([]int, w*h)
	pix2d.SetPixels(w, buf, h)
	Init2D()
	z := &refRand{0x1234567}
	for i := range 65536 {
		ColourTable[i] = z.next() & 0xFFFFFF
	}
	for tex := range 4 {
		ActiveTexels[tex] = make([]int, 65536)
		for i := range 65536 {
			if z.next()&0x7 == 0 {
				ActiveTexels[tex][i] = 0
			} else {
				ActiveTexels[tex][i] = z.next() & 0xF8F8FF
			}
		}
		TextureTranslucent[tex] = tex&1 == 1
	}

	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		line := sc.Text()
		fields := strings.Fields(line)
		if len(fields) != 12 {
			t.Fatalf("bad fixture line %q", line)
		}
		kv := func(i int, key string) string {
			v, ok := strings.CutPrefix(fields[i], key+"=")
			if !ok {
				t.Fatalf("fixture line %q: field %d is not %s=", line, i, key)
			}
			return v
		}
		LowDetail = kv(3, "ld") == "true"
		LowMem = kv(4, "lm") == "true"
		Trans = refInts(t, kv(5, "tr"))[0]
		HClip = kv(6, "hc") == "true"
		y := refInts(t, kv(7, "y"))
		x := refInts(t, kv(8, "x"))
		a := refInts(t, kv(9, "a"))
		wantHash := kv(10, "h")
		wantExc := kv(11, "e")

		for i := range buf {
			buf[i] = int(uint32(i) * 0x9E3779B1 >> 8)
		}
		exc := ""
		func() {
			defer func() { exc = refExc(recover()) }()
			switch fields[2] {
			case "fn0":
				GouraudTriangle(y[0], y[1], y[2], x[0], x[1], x[2], a[0], a[1], a[2])
			case "fn1":
				FlatTriangle(y[0], y[1], y[2], x[0], x[1], x[2], a[0])
			case "fn2":
				TextureTriangle(y[0], y[1], y[2], x[0], x[1], x[2], a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8], a[9], a[10], a[11], a[12])
			default:
				t.Fatalf("fixture line %q: unknown routine", line)
			}
		}()
		got, wide := refHash(buf)
		if strconv.Itoa(int(got)) != wantHash || exc != wantExc || wide {
			t.Errorf("tier %s case %s %s: hash=%d exc=%q wide=%v, Java hash=%s exc=%q\n  %s", fields[0], fields[1], fields[2], got, exc, wide, wantHash, wantExc, line)
		}
		n++
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if n != 432 {
		t.Fatalf("replayed %d fixture lines, want 432", n)
	}
}
