package model

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/animbase"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/animframe"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/vertexnormal"
)

// The tests in this file replay scripts recorded from the Java reference
// (LostCityRS/Client-Java @cc3781d) by tools/javaref/gfx/FuzzModel.java. Each
// script line is "<case> <operation and arguments> => <what Java computed>";
// the interpreter below performs the same operation on the Go Model and
// compares. The expected values therefore come from RUNNING the Java.

// refRand is the harness's Fz generator (a 32-bit xorshift).
type refRand struct{ s uint32 }

func (z *refRand) next() int {
	z.s ^= z.s << 13
	z.s ^= z.s >> 17
	z.s ^= z.s << 5
	return int(int32(z.s))
}

func refExc(r any) string {
	if e, ok := r.(runtime.Error); ok {
		if strings.Contains(e.Error(), "divide") {
			return "EXC:DIV"
		}
		return "EXC:IDX"
	}
	return fmt.Sprint("EXC:", r)
}

// refH is FuzzModel.h: "-" for null, else a 32-bit h*31+v hash of the first n
// elements. A value that does not fit a Java int is flagged.
func refH(a []int, n int) string {
	if a == nil {
		return "-"
	}
	if len(a) < n {
		return "short"
	}
	x := int32(17)
	wide := ""
	for _, v := range a[:n] {
		if v != int(int32(v)) {
			wide = "!wide"
		}
		x = x*31 + int32(v)
	}
	return strconv.Itoa(int(x)) + wide
}

func refHJ(a [][]int) string {
	if a == nil {
		return "-"
	}
	x := int32(17)
	for _, r := range a {
		if r == nil {
			x = x*31 - 1
			continue
		}
		x = x*31 + int32(len(r))
		for _, v := range r {
			x = x*31 + int32(v)
		}
	}
	return strconv.Itoa(len(a)) + ":" + strconv.Itoa(int(x))
}

func refHN(a []vertexnormal.VertexNormal, n int) string {
	if a == nil {
		return "-"
	}
	if len(a) < n {
		return "short"
	}
	x := int32(17)
	for _, p := range a[:n] {
		x = x*31 + int32(p.X)
		x = x*31 + int32(p.Y)
		x = x*31 + int32(p.Z)
		x = x*31 + int32(p.W)
	}
	return strconv.Itoa(int(x))
}

// refDump is FuzzModel.dump. Java 225 calls the height above the origin maxY
// and the depth below it minY; the port names them the other way round, as the
// later revisions do, so MinY is printed first.
func refDump(m *Model, bounded bool) string {
	if m == nil {
		return "null"
	}
	np, nf, nt := m.VertexCount, m.FaceCount, m.TexturedFaceCount
	var s strings.Builder
	fmt.Fprintf(&s, "n=%d,%d,%d", np, nf, nt)
	fmt.Fprintf(&s, " p=%s/%s/%s", refH(m.VertexX, np), refH(m.VertexY, np), refH(m.VertexZ, np))
	fmt.Fprintf(&s, " f=%s/%s/%s", refH(m.FaceVertexA, nf), refH(m.FaceVertexB, nf), refH(m.FaceVertexC, nf))
	fmt.Fprintf(&s, " c=%s/%s/%s/%s", refH(m.FaceColour, nf), refH(m.FaceColourA, nf), refH(m.FaceColourB, nf), refH(m.FaceColourC, nf))
	fmt.Fprintf(&s, " t=%s/%s/%s/%d", refH(m.FaceInfo, nf), refH(m.FacePriority, nf), refH(m.FaceAlpha, nf), m.Priority)
	fmt.Fprintf(&s, " x=%s/%s/%s", refH(m.TexturedVertexA, nt), refH(m.TexturedVertexB, nt), refH(m.TexturedVertexC, nt))
	fmt.Fprintf(&s, " l=%s/%s/%s/%s", refH(m.VertexLabel, np), refH(m.FaceLabel, nf), refHJ(m.LabelVertices), refHJ(m.LabelFaces))
	fmt.Fprintf(&s, " vn=%s/%s", refHN(m.VertexNormal, np), refHN(m.VertexNormalOriginal, np))
	fmt.Fprintf(&s, " pk=%t or=%d", m.Pickable, m.ObjRaise)
	if bounded {
		fmt.Fprintf(&s, " b=%d,%d,%d,%d,%d,%d,%d,%d,%d", m.MinY, m.MaxY, m.Radius, m.MinDepth, m.MaxDepth, m.MinX, m.MaxX, m.MinZ, m.MaxZ)
	}
	return s.String()
}

type refInterp struct {
	t       *testing.T
	reg     [8]*Model
	bnd     [8]bool
	buf     []int
	compact bool // dumps are reduced to their Java String.hashCode, in hex
	// temp is the reused target of the "copy6" operation. Java allocates a new
	// Model there (Model.java:913 @cc3781d); the port's hot paths reuse one
	// through ResetFromModel6, which must behave like the fresh object.
	temp *Model
}

// refStringHash is java.lang.String.hashCode for an ASCII string.
func refStringHash(s string) string {
	h := int32(0)
	for i := range len(s) {
		h = h*31 + int32(s[i])
	}
	return strconv.FormatUint(uint64(uint32(h)), 16)
}

const refW, refH2 = 96, 64

func newRefInterp(t *testing.T, seed uint32) *refInterp {
	t.Helper()
	Reset()
	pix3d.Reset()
	pix2d.Reset()
	t.Cleanup(func() {
		Reset()
		pix3d.Reset()
		pix2d.Reset()
		animframe.Instances = nil
		BaseX, BaseY, BaseZ = 0, 0, 0
	})
	Palette = pix3d.ColourTable // pix3d.Reset made a fresh table
	in := &refInterp{t: t, buf: make([]int, refW*refH2), temp: &Model{}}
	pix2d.SetPixels(refW, in.buf, refH2)
	pix3d.Init2D()
	z := &refRand{seed}
	for i := range 65536 {
		pix3d.ColourTable[i] = z.next() & 0xFFFFFF
	}
	for tex := range 4 {
		pix3d.ActiveTexels[tex] = make([]int, 65536)
		for i := range 65536 {
			if z.next()&0x7 == 0 {
				pix3d.ActiveTexels[tex][i] = 0
			} else {
				pix3d.ActiveTexels[tex][i] = z.next() & 0xF8F8FF
			}
		}
		pix3d.TextureTranslucent[tex] = tex&1 == 1
	}
	pix3d.LowMem = false
	BaseX, BaseY, BaseZ = 0, 0, 0
	return in
}

func (in *refInterp) clear() {
	for i := range in.buf {
		in.buf[i] = int(uint32(i) * 0x9E3779B1 >> 8)
	}
}

func (in *refInterp) hash() string {
	h := int32(17)
	wide := ""
	for _, v := range in.buf {
		if v != int(int32(v)) {
			wide = "!wide"
		}
		h = h*31 + int32(v)
	}
	return strconv.Itoa(int(h)) + wide
}

func (in *refInterp) d(r int) string {
	s := refDump(in.reg[r], in.bnd[r])
	if in.compact {
		return refStringHash(s)
	}
	return s
}

// refList parses FuzzModel.a: "-" null, "." empty, else comma-separated ints.
func (in *refInterp) list(s string) []int {
	switch s {
	case "-":
		return nil
	case ".":
		return []int{}
	}
	parts := strings.Split(s, ",")
	out := make([]int, len(parts))
	for i, p := range parts {
		v, err := strconv.Atoi(p)
		if err != nil {
			in.t.Fatalf("bad int list %q", s)
		}
		out[i] = v
	}
	return out
}

func (in *refInterp) origin() string {
	return fmt.Sprintf(" o=%d,%d,%d", BaseX, BaseY, BaseZ)
}

// run performs one script operation and returns what the harness prints for it.
func (in *refInterp) run(f []string) (res string) {
	defer func() {
		if r := recover(); r != nil {
			res = refExc(r)
		}
	}()
	n := func(i int) int {
		v, err := strconv.Atoi(f[i])
		if err != nil {
			in.t.Fatalf("bad script field %q in %v", f[i], f[:min(len(f), 6)])
		}
		return v
	}
	b := func(i int) bool { return f[i] == "true" }
	switch f[0] {
	case "jagged":
		pix3d.LowDetail = b(1) // Java 225: Pix3D.jagged
		return "ok"
	case "model":
		r := n(1)
		in.reg[r] = &Model{
			VertexCount: n(2), FaceCount: n(3), TexturedFaceCount: n(4),
			VertexX: in.list(f[5]), VertexY: in.list(f[6]), VertexZ: in.list(f[7]),
			FaceVertexA: in.list(f[8]), FaceVertexB: in.list(f[9]), FaceVertexC: in.list(f[10]),
			FaceColour: in.list(f[11]), FaceInfo: in.list(f[12]), FacePriority: in.list(f[13]),
			FaceAlpha: in.list(f[14]), FaceLabel: in.list(f[15]), VertexLabel: in.list(f[16]),
			TexturedVertexA: in.list(f[17]), TexturedVertexB: in.list(f[18]), TexturedVertexC: in.list(f[19]),
			Priority: n(20),
		}
		in.bnd[r] = false
		return in.d(r)
	case "frames":
		base := &animbase.AnimBase{Length: n(1), Types: in.list(f[2])}
		for l := range strings.SplitSeq(f[3], ";") {
			base.Labels = append(base.Labels, in.list(l))
		}
		animframe.Instances = nil
		for _, fr := range f[4:] {
			p := strings.Split(fr, ":")
			delay, _ := strconv.Atoi(p[0])
			g := in.list(p[1])
			animframe.Instances = append(animframe.Instances, &animframe.AnimFrame{Delay: delay, Base: base, Length: len(g), Groups: g, X: in.list(p[2]), Y: in.list(p[3]), Z: in.list(p[4])})
		}
		return "ok"
	case "alias":
		in.reg[n(1)] = in.reg[n(2)]
		in.bnd[n(1)] = in.bnd[n(2)]
		return in.d(n(1))
	case "merge": // Model(Model[], int)
		in.reg[n(1)] = NewModel2(in.reg[:], n(2))
		in.bnd[n(1)] = false
		return in.d(n(1))
	case "recolourface":
		m := in.reg[n(1)]
		m.Recolor(m.FaceColour[n(2)%m.FaceCount], n(3))
	case "rotatey90":
		in.reg[n(1)].RotateY90()
	case "rotatey180":
		in.reg[n(1)].RotateY180()
	case "translate":
		in.reg[n(1)].Translate(n(2), n(3), n(4))
	case "scale":
		in.reg[n(1)].Scale(n(2), n(3), n(4))
	case "rotatex":
		in.reg[n(1)].RotateX(n(2))
	case "labelrefs":
		in.reg[n(1)].CreateLabelReferences()
	case "normals":
		in.reg[n(1)].CalculateNormals(n(2), n(3), n(4), n(5), n(6), b(7))
		in.bnd[n(1)] = true
	case "copy5": // Model(Model, boolean, boolean)
		in.reg[n(1)] = NewModel5(in.reg[n(2)], b(3), b(4))
		in.bnd[n(1)] = true
	case "boundsy":
		in.reg[n(1)].CalculateBoundsY()
	case "light":
		in.reg[n(1)].ApplyLighting(n(2), n(3), n(4), n(5), n(6))
		return in.d(n(1)) + " | " + in.d(4)
	case "copy6": // Model(Model, boolean)
		in.temp.ResetFromModel6(in.reg[n(2)], b(3))
		in.reg[n(1)] = in.temp
		in.bnd[n(1)] = false
	case "transform":
		in.reg[n(1)].ApplyTransform(n(2))
		return in.d(n(1)) + in.origin()
	case "transforms": // applyTransforms(int, int, int[])
		if in.reg[n(1)].LabelVertices == nil {
			return "skip" // Java throws here, see FuzzModel.java
		}
		in.reg[n(1)].ApplyTransforms(n(2), n(3), in.list(f[4]))
		return in.d(n(1)) + in.origin()
	case "origin":
		BaseX, BaseY, BaseZ = 0, 0, 0
		return "ok"
	case "transform2": // applyTransform(type, labels, x, y, z)
		if in.reg[n(1)].LabelVertices == nil {
			return "skip"
		}
		in.reg[n(1)].ApplyTransform2(n(2), in.list(f[3]), n(4), n(5), n(6))
		return in.d(n(1)) + in.origin()
	case "entitydone":
		m := in.reg[n(1)]
		m.CalculateBoundsCylinder()
		m.LabelFaces = nil
		m.LabelVertices = nil
		if b(2) {
			m.Pickable = true
		}
		in.bnd[n(1)] = true
	case "copy4": // Model(Model, boolean, boolean, boolean)
		in.reg[n(1)] = NewModel4(in.reg[n(2)], b(3), b(4), b(5))
		in.bnd[n(1)] = false
	case "merge3": // Model(Model[], byte, int)
		in.reg[n(1)] = NewModel3([]*Model{in.reg[n(2)], in.reg[n(3)]}, 2)
		in.bnd[n(1)] = true
	case "aabb":
		in.reg[n(1)].CalculateBoundsAABB()
		in.bnd[n(1)] = true
	case "world": // draw(yaw, sinPitch, cosPitch, sinYaw, cosYaw, x, y, z, bitset)
		CheckHover = b(9)
		MouseX, MouseZ = n(10), n(11)
		PickedCount = 0
		in.clear()
		in.reg[n(1)].Draw1(n(2), pix3d.SinTable[n(3)], pix3d.CosTable[n(3)], pix3d.SinTable[n(4)], pix3d.CosTable[n(4)], n(5), n(6), n(7), n(8))
		var pk strings.Builder
		for i := range PickedCount {
			fmt.Fprintf(&pk, "%d;", PickedBitsets[i])
		}
		return fmt.Sprintf("h=%s picked=%d:%s", in.hash(), PickedCount, pk.String())
	case "obj":
		in.clear()
		in.reg[n(1)].DrawSimple(n(2), n(3), n(4), n(5), n(6), n(7), n(8))
		return "h=" + in.hash()
	default:
		in.t.Fatalf("unknown script operation %q", f[0])
	}
	return in.d(n(1))
}

// replay runs a script file. A case stops at its first difference (later lines
// of the case depend on it); the per-operation totals and failures come back.
func (in *refInterp) replay(path string, report func(line, got string)) (total, bad map[string]int) {
	f, err := os.Open(path)
	if err != nil {
		in.t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	total, bad = map[string]int{}, map[string]int{}
	cur, skip := "", false
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		line := sc.Text()
		op, want, ok := strings.Cut(line, " => ")
		if !ok {
			in.t.Fatalf("bad script line %q", line)
		}
		fields := strings.Fields(op)
		if fields[0] != cur {
			cur, skip = fields[0], false
			in.reg = [8]*Model{}
			in.bnd = [8]bool{}
		}
		if skip {
			continue
		}
		if fields[1] == "harness" {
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

func refReplayFile(t *testing.T, path string, wantOps int) {
	t.Helper()
	in := newRefInterp(t, 36984440)
	in.compact = true
	total, bad := in.replay(path, func(line, got string) {
		if len(line) > 300 {
			line = line[:100] + " ... " + line[len(line)-150:]
		}
		t.Errorf("Go differs from Java\n  script: %s\n  Go:     %s", line, got)
	})
	n := 0
	for _, c := range total {
		n += c
	}
	if n != wantOps || len(bad) != 0 {
		t.Fatalf("replayed %d operations (want %d), %d kinds differ", n, wantOps, len(bad))
	}
}

// TestModelScriptJavaRef replays testdata/javaref_model.txt: 48 generated
// cases (three models and an animation, merge, transform, light, copy,
// animate a copy, merge again, and render with draw and drawSimple on a 96x64
// frame with mouse picking), every step compared with what the Java classes
// produced. Model coordinates stay within a few hundred units, the range of
// real content.
//
// Java allocates a new Model for every animated copy at this revision
// (Model.java:913 @cc3781d); the replay builds them all into one reused
// target through ResetFromModel6, as NpcType and PlayerEntity do, so the
// script also pins that nothing — the pickable flag in particular — carries
// over from one use to the next.
func TestModelScriptJavaRef(t *testing.T) {
	refReplayFile(t, "testdata/javaref_model.txt", refModelOps)
}

// TestModelScriptExtremeJavaRef replays testdata/javaref_model_extreme.txt:
// cases with models thousands of units across, transform arguments up to
// ±20000 and cameras inside the model, where Java's 32-bit ints overflow —
// x*x + z*z in the bounds (the square root of a sum that wrapped negative is
// NaN, cast to 0), coordinate*scale before the / 128, and the projection and
// winding products in drawSimple / draw. These cases differed while the port
// did that arithmetic in 64 bits.
func TestModelScriptExtremeJavaRef(t *testing.T) {
	refReplayFile(t, "testdata/javaref_model_extreme.txt", refModelExtremeOps)
}
