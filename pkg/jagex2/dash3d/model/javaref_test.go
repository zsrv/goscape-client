package model

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/animframe"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/vertexnormal"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
)

// The tests in this file replay scripts recorded from the Java reference
// (LostCityRS/Client-Java @2e62978) by tools/javaref/gfx/FuzzModel.java. Each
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
	fmt.Fprintf(&s, " pn=%s/%s", refHN(m.VertexNormal, np), refHN(m.VertexNormalOriginal, np))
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
		animframe.List = nil
	})
	Reset() // rebind Palette to the fresh pix3d.ColourTable
	in := &refInterp{t: t, buf: make([]int, refW*refH2)}
	pix2d.SetPixels(refW, in.buf, refH2)
	pix3d.Init()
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
	Init(8, nil)
	animframe.Init(64)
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

// run performs one script operation and returns what the Java harness prints
// after "=>" for it.
func (in *refInterp) run(f []string) (res string) {
	defer func() {
		if r := recover(); r != nil {
			res = refExc(r)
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
	ints := func(from int) []int {
		out := make([]int, 0, len(f)-from)
		for i := from; i < len(f); i++ {
			out = append(out, n(i))
		}
		return out
	}
	reg := &in.reg
	switch f[0] {
	case "reset": // start a sampled case from Java's initial static state
		tempUseAABBMouseCheck = false
		BaseX, BaseY, BaseZ = 0, 0, 0
		return "ok"
	case "lowdetail":
		pix3d.LowDetail = b(1)
		return "ok"
	case "model":
		data, err := hex.DecodeString(f[2])
		if err != nil {
			in.t.Fatal(err)
		}
		id := n(1)
		Unpack(id, data)
		reg[id] = Load(id)
		return in.d(id)
	case "anim":
		data, err := hex.DecodeString(f[1])
		if err != nil {
			in.t.Fatal(err)
		}
		animframe.Unpack(data)
		var s strings.Builder
		for i := range 6 {
			fr := animframe.Get(i)
			fmt.Fprintf(&s, "%d,%d,%s,%s,%s,%s,%d,%s,%s;", fr.Delay, fr.Length, refH(fr.Groups, fr.Length), refH(fr.X, fr.Length), refH(fr.Y, fr.Length), refH(fr.Z, fr.Length), fr.Base.Length, refH(fr.Base.Types, fr.Base.Length), refHJ(fr.Base.Labels))
		}
		if in.compact {
			return refStringHash(s.String())
		}
		return s.String()
	case "alias":
		reg[n(1)] = reg[n(2)]
		return in.d(n(1))
	case "merge": // Java: new Model(Model[], int)
		reg[n(1)] = NewModel2(reg[:], n(2))
		return in.d(n(1))
	case "recolourface":
		m := reg[n(1)]
		m.Recolor(m.FaceColour[n(2)%m.FaceCount], n(3))
	case "rotate90":
		reg[n(1)].Rotate90()
	case "mirror":
		reg[n(1)].Rotate180()
	case "translate": // script: x, y, z (the harness calls Java translate(x, z, y)); Go Translate(y, x, z)
		reg[n(1)].Translate(n(3), n(2), n(4))
	case "resize": // Java resize(z, x, y); Go Scale(z, y, x)
		reg[n(1)].Scale(n(2), n(4), n(3))
	case "rotatex":
		reg[n(1)].RotateXAxis(n(2))
	case "prepareanim":
		reg[n(1)].PrepareAnim()
	case "normals":
		reg[n(1)].CalculateNormals(n(2), n(3), n(4), n(5), n(6), b(7))
		in.bnd[n(1)] = true
	case "copy5": // script: copyColours, copyY; Java 254: new Model(copyY, src, copyColours)
		reg[n(1)] = NewModel5(reg[n(2)], b(4), b(3))
		in.bnd[n(1)] = true
	case "recalc":
		reg[n(1)].CalcHeight()
	case "light":
		reg[n(1)].ApplyLighting(n(2), n(3), n(4), n(5), n(6))
		return in.d(n(1)) + " | " + in.d(4)
	case "world":
		m := reg[n(1)]
		yaw, pitch, cam := n(2), n(3), n(4)
		CheckHover = b(9)
		MouseX = n(10)
		MouseZ = n(11)
		PickedCount = 0
		in.clear()
		m.Draw1(yaw, pix3d.SinTable[pitch], pix3d.CosTable[pitch], pix3d.SinTable[cam], pix3d.CosTable[cam], n(5), n(6), n(7), n(8))
		var pk strings.Builder
		for i := range PickedCount {
			fmt.Fprintf(&pk, "%d;", PickedBitsets[i])
		}
		return fmt.Sprintf("h=%s picked=%d:%s", in.hash(), PickedCount, pk.String())
	case "obj":
		in.clear()
		reg[n(1)].DrawSimple(n(2), n(3), n(4), n(5), n(6), n(7), n(8))
		return "h=" + in.hash()
	case "set": // Java: Model.empty.set(shareAlpha, src)
		// Each case stands for a different entity, and in Go every entity
		// owns the model it animates into.
		if reg[n(1)] == nil {
			reg[n(1)] = &Model{}
		}
		reg[n(1)].ResetFromModel6(reg[n(2)], b(3))
		in.bnd[n(1)] = false
		return in.d(n(1)) + " aabb=" + strconv.FormatBool(reg[n(1)].UseAABBMouseCheck)
	case "animate":
		reg[n(1)].Animate(n(2))
	case "maskanimate": // Java maskAnimate(mask, primary, secondary)
		// Java's maskAnimate / animate2 throw a NullPointerException on a model
		// without vertex labels where Go skips the transform; the harness
		// leaves that case out (animate() guards it on both sides).
		if reg[n(1)].LabelVertices == nil {
			return "skip"
		}
		reg[n(1)].MaskAnimate(n(3), n(2), ints(4))
	case "animate2":
		if reg[n(1)].LabelVertices == nil {
			return "skip"
		}
		reg[n(1)].Animate2(n(2), ints(6), n(3), n(4), n(5))
		return in.d(n(1)) + fmt.Sprintf(" o=%d,%d,%d", BaseX, BaseY, BaseZ)
	case "tempdone":
		m := reg[n(1)]
		m.CalcBoundingCylinder()
		m.LabelFaces = nil
		m.LabelVertices = nil
		if b(2) {
			m.UseAABBMouseCheck = true
		}
		in.bnd[n(1)] = true
		return in.d(n(1)) + " aabb=" + strconv.FormatBool(m.UseAABBMouseCheck)
	case "copy4": // script: shareColour, shareAlpha, sharePoints; Java 254: new Model(shareAlpha, sharePoints, shareColour, src)
		reg[n(1)] = NewModel4(reg[n(2)], b(3), b(4), b(5))
		in.bnd[n(1)] = false
	case "merge3": // Java: new Model(2, Model[], true)
		reg[n(1)] = NewModel3([]*Model{reg[n(2)], reg[n(3)]}, 2)
		in.bnd[n(1)] = true
		return in.d(n(1)) + " aabb=" + strconv.FormatBool(reg[n(1)].UseAABBMouseCheck)
	case "cube":
		reg[n(1)].CalcAABB()
		in.bnd[n(1)] = true
	default:
		in.t.Fatalf("unknown script operation %q", f[0])
	}
	return in.d(n(1))
}

// replay runs a script file and returns, per operation name, how many lines
// were compared and how many differed. Only the first difference of a case is
// counted: after it the Go and Java models have diverged.
func (in *refInterp) replay(path string, report func(line, got string)) (total, bad map[string]int) {
	f, err := os.Open(path)
	if err != nil {
		in.t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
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
		// The harness only prints bounds once Java has computed them
		// (ModelSource.minY starts at 1000, Go's at 0).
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

// TestModelScriptJavaRef replays testdata/javaref_model.txt: 48 generated
// cases (decode three models and an animation, merge, transform, light, copy,
// animate into the temp model, merge again, and render with worldRender and
// objRender on a 96x64 frame with mouse picking), every step compared with
// what the Java classes produced. Model coordinates stay within a few hundred
// units, the range of real content.
//
// The cases share one Java Model.empty, so the `set` lines also pin that
// useAABBMouseCheck survives set(): case 12 sets it and every later `set`
// reports aabb=true.
func TestModelScriptJavaRef(t *testing.T) {
	in := newRefInterp(t, 0x2345678)
	in.compact = true
	total, bad := in.replay("testdata/javaref_model.txt", func(line, got string) {
		if len(line) > 300 {
			line = line[:100] + " ... " + line[len(line)-150:]
		}
		t.Errorf("Go differs from Java\n  script: %s\n  Go:     %s", line, got)
	})
	n := 0
	for _, c := range total {
		n += c
	}
	if n != 995 || len(bad) != 0 {
		t.Fatalf("replayed %d operations (want 995), %d kinds differ", n, len(bad))
	}
}

// TestModelScriptExtremeJavaRef replays testdata/javaref_model_extreme.txt:
// 48 cases with models thousands of units across, transform arguments up to
// ±20000 and cameras inside the model, where Java's 32-bit ints overflow —
// x*x + z*z in the bounds (the square root of a sum that wrapped negative is
// NaN, cast to 0), coordinate*scale before the / 128, and the projection and
// winding products in objRender / worldRender. 44 of the cases differed while
// the port did that arithmetic in 64 bits.
func TestModelScriptExtremeJavaRef(t *testing.T) {
	in := newRefInterp(t, 0x2345678)
	in.compact = true
	total, bad := in.replay("testdata/javaref_model_extreme.txt", func(line, got string) {
		if len(line) > 300 {
			line = line[:100] + " ... " + line[len(line)-150:]
		}
		t.Errorf("Go differs from Java\n  script: %s\n  Go:     %s", line, got)
	})
	n := 0
	for _, c := range total {
		n += c
	}
	if n != 1302 || len(bad) != 0 {
		t.Fatalf("replayed %d operations (want 1302), %d kinds differ", n, len(bad))
	}
}

// TestTempModelKeepsAABBMouseCheck spells out what the script pins: Java's
// set() leaves Model.empty.useAABBMouseCheck as the previous user left it
// (Model.java:854-903 @2e62978), so after a player has been built into the temp
// model (ClientPlayer.java:170 sets the flag) an NPC built into it next still
// has the flag, whatever its size.
func TestTempModelKeepsAABBMouseCheck(t *testing.T) {
	Reset()
	t.Cleanup(Reset)
	src := &Model{VertexCount: 1, VertexX: []int{0}, VertexY: []int{0}, VertexZ: []int{0}}

	player, npc := &Model{}, &Model{}
	npc.ResetFromModel6(src, true)
	if npc.UseAABBMouseCheck {
		t.Fatal("flag set before any caller set it")
	}
	player.ResetFromModel6(src, true)
	player.UseAABBMouseCheck = true // ClientPlayer.getTempModel
	player.Draw1(0, 0, 65536, 0, 65536, 0, 0, 1000, 0)

	npc.ResetFromModel6(src, true)
	if !npc.UseAABBMouseCheck {
		t.Fatal("temp model lost useAABBMouseCheck across set(); Java keeps it")
	}
	// A model that is not the temp model is unaffected.
	if (&Model{}).UseAABBMouseCheck || NewModel4(src, true, true, true).UseAABBMouseCheck {
		t.Fatal("flag leaked onto a non-temp model")
	}
}
