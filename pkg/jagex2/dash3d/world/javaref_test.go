package world

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/pointnormal"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/typ"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
)

// The tests in this file replay scripts recorded from the Java reference
// (LostCityRS/Client-Java @6834c72) by tools/javaref/gfx/FuzzWorld.java. Each
// script line is "<case> <operation and arguments> => <what Java computed>";
// the interpreter performs the same operation on the Go World and compares, so
// the expected values come from RUNNING the Java.

const (
	refW = 512
	refH = 334
	refS = 104 // tiles per side
	refN = 20  // tiles per side that get something
)

// refRand is the harness's Fz generator (a 32-bit xorshift).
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

func refExc(r any) string {
	if e, ok := r.(runtime.Error); ok {
		if strings.Contains(e.Error(), "divide") {
			return "EXC:DIV"
		}
		return "EXC:IDX"
	}
	return fmt.Sprint("EXC:", r)
}

// refSrc is a ModelSource that is not a *Model, like the client's entities
// (the harness's Src class).
type refSrc struct {
	entity.SourceBase
	m     *model.Model
	fails bool
}

func (in *refInterp) srcMinY(k int) int { return in.srcs[k].SourceMinY() }

func (s *refSrc) GetTempModel() *model.Model {
	if s.fails {
		panic("this source has no model")
	}
	return s.m
}

func refHex(h int32) string { return strconv.FormatUint(uint64(uint32(h)), 16) }

// refStringHash is java.lang.String.hashCode for an ASCII string, in hex.
func refStringHash(s string) string {
	h := int32(0)
	for i := range len(s) {
		h = h*31 + int32(s[i])
	}
	return refHex(h)
}

func refInts(a []int, n int) string {
	if a == nil {
		return "-"
	}
	if len(a) < n {
		return "short"
	}
	x := int32(17)
	for _, v := range a[:n] {
		x = x*31 + int32(v)
	}
	return strconv.Itoa(int(x))
}

func refNormals(a []pointnormal.PointNormal, n int) string {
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

// refJagged is FuzzModel.hj: a label table, "-" when there is none (the world
// harness never builds one; the models of the cache have them once animated).
func refJagged(a [][]int) string {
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

// refModelDump is FuzzModel.dump(m, true) reduced to its String.hashCode.
func refModelDump(m *model.Model) string {
	np, nf, nt := m.VertexCount, m.FaceCount, m.TexturedFaceCount
	var s strings.Builder
	fmt.Fprintf(&s, "n=%d,%d,%d", np, nf, nt)
	fmt.Fprintf(&s, " p=%s/%s/%s", refInts(m.VertexX, np), refInts(m.VertexY, np), refInts(m.VertexZ, np))
	fmt.Fprintf(&s, " f=%s/%s/%s", refInts(m.FaceVertexA, nf), refInts(m.FaceVertexB, nf), refInts(m.FaceVertexC, nf))
	fmt.Fprintf(&s, " c=%s/%s/%s/%s", refInts(m.FaceColour, nf), refInts(m.FaceColourA, nf), refInts(m.FaceColourB, nf), refInts(m.FaceColourC, nf))
	fmt.Fprintf(&s, " t=%s/%s/%s/%d", refInts(m.FaceInfo, nf), refInts(m.FacePriority, nf), refInts(m.FaceAlpha, nf), m.Priority)
	fmt.Fprintf(&s, " x=%s/%s/%s", refInts(m.TexturedVertexA, nt), refInts(m.TexturedVertexB, nt), refInts(m.TexturedVertexC, nt))
	fmt.Fprintf(&s, " l=%s/%s/%s/%s", refInts(m.VertexLabel, np), refInts(m.FaceLabel, nf), refJagged(m.LabelVertices), refJagged(m.LabelFaces))
	fmt.Fprintf(&s, " pn=%s/%s", refNormals(m.PointNormal, np), refNormals(m.VertexNormalOriginal, np))
	fmt.Fprintf(&s, " b=%d,%d,%d,%d,%d,%d,%d,%d,%d", m.MinY, m.MaxY, m.Radius, m.MinDepth, m.MaxDepth, m.MinX, m.MaxX, m.MinZ, m.MaxZ)
	return refStringHash(s.String())
}

type refInterp struct {
	t       *testing.T
	w       *World
	heights [][][]int
	models  [8]*model.Model
	srcs    [8]*refSrc
	buf     []int
	mini    []int
	norm    func(string) string // optional: applied to both sides before comparing
	// set by the map-build test (export_test.go), whose scenes are full size
	// and whose sources come from the cache
	n          int                            // tiles per side; 0 means refN
	sourceHash func(entity.ModelSource) int32 // a hash of the source's contents
}

func newRefInterp(t *testing.T, seed uint32) *refInterp {
	t.Helper()
	model.Reset()
	pix3d.Reset()
	pix2d.Reset()
	t.Cleanup(func() {
		model.Reset()
		pix3d.Reset()
		pix2d.Reset()
	})
	model.Reset() // rebind model.Palette to the fresh pix3d.ColourTable
	in := &refInterp{t: t, buf: make([]int, refW*refH), mini: make([]int, 4*512)}
	pix2d.SetPixels(refW, in.buf, refH)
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
	model.Init(8, nil)
	vh := make([]int, 9)
	for i := range 9 {
		a := i*32 + 128 + 15
		vh[i] = ((a*3 + 600) * pix3d.SinTable[a]) >> 16
	}
	Init(vh, 800, refW, refH, 500)
	return in
}

// ref resolves a script model reference: -1 null, 0..7 a Model, 100..107 a
// non-Model source. A nil must stay an untyped nil interface.
func (in *refInterp) ref(r int) entity.ModelSource {
	switch {
	case r < 0:
		return nil
	case r >= 100:
		return in.srcs[r-100]
	}
	return in.models[r]
}

func (in *refInterp) hashSource(s entity.ModelSource) int32 {
	if s == nil {
		return -7
	}
	if in.sourceHash != nil {
		return in.sourceHash(s)
	}
	for i, m := range in.models {
		if m != nil && s == entity.ModelSource(m) {
			return int32(i)
		}
	}
	for i, p := range in.srcs {
		if p != nil && s == entity.ModelSource(p) {
			return int32(100 + i)
		}
	}
	return -9
}

func (in *refInterp) hashSquare(h int32, s *typ.Square, depth int) int32 {
	mix := func(v int) { h = h*31 + int32(v) }
	flag := func(b bool) {
		if b {
			mix(1)
		} else {
			mix(0)
		}
	}
	all := func(a []int) {
		for _, v := range a {
			mix(v)
		}
	}
	if s == nil {
		mix(0)
		return h
	}
	mix(1)
	mix(s.Level)
	mix(s.X)
	mix(s.Z)
	mix(s.OccludeLevel)
	mix(s.DrawLevel)
	if q := s.Underlay; q == nil {
		mix(2)
	} else {
		mix(q.SouthwestColor)
		mix(q.SoutheastColor)
		mix(q.NortheastColor)
		mix(q.NorthwestColor)
		mix(q.TextureID)
		flag(q.Flat)
		mix(q.RGB)
	}
	if g := s.Overlay; g == nil {
		mix(3)
	} else {
		all(g.VertexX)
		all(g.VertexY)
		all(g.VertexZ)
		all(g.TriangleColorA)
		all(g.TriangleColorB)
		all(g.TriangleColorC)
		all(g.TriangleVertexA)
		all(g.TriangleVertexB)
		all(g.TriangleVertexC)
		if g.TriangleTextureIDs == nil {
			mix(4)
		} else {
			all(g.TriangleTextureIDs)
		}
		flag(g.Flat)
		mix(g.Shape)
		mix(g.Rotation)
		mix(g.BackgroundRGB) // Java minimapOverlay
		mix(g.ForegroundRGB) // Java minimapUnderlay
	}
	if w := s.Wall; w == nil {
		mix(5)
	} else {
		mix(w.X)
		mix(w.Y)
		mix(w.Z)
		mix(w.TypeA)
		mix(w.TypeB)
		mix(int(in.hashSource(w.ModelA)))
		mix(int(in.hashSource(w.ModelB)))
		mix(w.BitSet)
		mix(int(w.Info))
	}
	if d := s.Decor; d == nil {
		mix(6)
	} else {
		mix(d.X)
		mix(d.Y)
		mix(d.Z)
		mix(d.Type)
		mix(d.Angle)
		mix(int(in.hashSource(d.Model)))
		mix(d.BitSet)
		mix(int(d.Info))
	}
	if gd := s.GroundDecor; gd == nil {
		mix(7)
	} else {
		mix(gd.X)
		mix(gd.Y)
		mix(gd.Z)
		mix(int(in.hashSource(gd.Model)))
		mix(gd.BitSet)
		mix(int(gd.Info))
	}
	if o := s.GroundObj; o == nil {
		mix(8)
	} else {
		mix(o.X)
		mix(o.Y)
		mix(o.Z)
		mix(int(in.hashSource(o.TopObj)))
		mix(int(in.hashSource(o.BottomObj)))
		mix(int(in.hashSource(o.MiddleObj)))
		mix(o.BitSet)
		mix(o.Offset)
	}
	mix(s.LocCount)
	mix(s.LocSpans)
	for i := range s.LocCount {
		p := s.Locs[i]
		mix(s.LocSpan[i])
		mix(p.Level)
		mix(p.X)
		mix(p.Y)
		mix(p.Z)
		mix(int(in.hashSource(p.Model)))
		mix(p.Yaw)
		mix(p.MinSceneTileX)
		mix(p.MaxSceneTileX)
		mix(p.MinSceneTileZ)
		mix(p.MaxSceneTileZ)
		mix(p.BitSet)
		mix(int(p.Info))
	}
	if depth == 0 {
		h = in.hashSquare(h, s.Bridge, 1)
	}
	return h
}

func (in *refInterp) wdump() string {
	n := in.n
	if n == 0 {
		n = refN
	}
	h := int32(17)
	for l := range 4 {
		for x := range n {
			for z := range n {
				h = in.hashSquare(h, in.w.LevelTiles[l][x][z], 0)
			}
		}
	}
	mix := func(v int) { h = h*31 + int32(v) }
	mix(in.w.Minlevel)
	mix(in.w.TemporaryLocCount)
	for l := range 4 {
		mix(LevelOccluderCount[l])
		for i := range LevelOccluderCount[l] {
			o := LevelOccluders[l][i]
			mix(o.MinTileX)
			mix(o.MaxTileX)
			mix(o.MinTileZ)
			mix(o.MaxTileZ)
			mix(o.Type)
			mix(o.MinX)
			mix(o.MaxX)
			mix(o.MinZ)
			mix(o.MaxZ)
			mix(o.MinY)
			mix(o.MaxY)
		}
	}
	return refHex(h)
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
	w, hm := in.w, in.heights
	switch f[0] {
	case "world":
		LowMemory = b(1)
		pix3d.LowDetail = b(2)
		ha, hb, hmod := n(3), n(4), n(5)
		in.heights = make([][][]int, 4)
		for l := range 4 {
			in.heights[l] = make([][]int, refS+1)
			for x := range refS + 1 {
				in.heights[l][x] = make([]int, refS+1)
				for z := range refS + 1 {
					in.heights[l][x][z] = -(l * 240) - ((x*ha)^(z*hb))%hmod
				}
			}
		}
		in.models = [8]*model.Model{}
		in.srcs = [8]*refSrc{}
		in.w = NewWorld(in.heights, refS, 4, refS)
		in.w.SetMinLevel(0)
		return in.wdump()
	case "model":
		data, err := hex.DecodeString(f[3])
		if err != nil {
			in.t.Fatal(err)
		}
		id := n(1)
		model.Unpack(id, data)
		m := model.Load(id)
		m.CalculateNormals(64, 768, -50, -10, -50, b(2))
		if b(2) {
			m.ObjRaise = m.MinY
		}
		in.models[id] = m
		return refModelDump(m)
	case "src":
		in.srcs[n(1)] = &refSrc{m: in.models[n(2)]}
		return "ok"
	case "srcthrow":
		in.srcs[n(1)] = &refSrc{fails: true}
		return "ok"
	case "grounds":
		// The harness generates the ground from this seed; the loop below is
		// the same generator (FuzzWorld.java, "grounds").
		g := &refRand{uint32(n(1))}
		for l := range 4 {
			for x := range refN {
				for z := range refN {
					limit := 12
					if l == 0 {
						limit = 92
					}
					if g.r(0, 99) >= limit {
						continue
					}
					kind := g.r(0, 99)
					shape := 0
					if kind >= 75 {
						shape = g.r(2, 12)
					} else if kind >= 60 {
						shape = 1
					}
					rot := g.r(0, 3)
					tex := -1
					if shape != 0 && g.r(0, 2) == 0 {
						tex = g.r(0, 3)
					}
					hideU := g.r(0, 19) == 0
					hideO := g.r(0, 19) == 0
					hu := g.r(0x400, 0xEC00) & 0xFF80
					ho := g.r(0x400, 0xEC00) & 0xFF80
					var c [8]int
					for i := range 8 {
						light := g.r(10, 118)
						switch {
						case i < 4 && hideU, i >= 4 && hideO:
							c[i] = 12345678
						case i < 4:
							c[i] = hu + light
						default:
							c[i] = ho + light
						}
					}
					if tex != -1 {
						for i := 4; i < 8; i++ {
							c[i] = g.r(0, 127)
						}
					}
					ru := g.next() & 0xFFFFFF
					ro := g.next() & 0xFFFFFF
					if g.r(0, 3) == 0 {
						ru = 0
					}
					if g.r(0, 3) == 0 {
						ro = 0
					}
					w.SetTile(l, x, z, shape, rot, tex, hm[l][x][z], hm[l][x+1][z], hm[l][x+1][z+1], hm[l][x][z+1], c[0], c[1], c[2], c[3], c[4], c[5], c[6], c[7], ru, ro)
				}
			}
		}
		return in.wdump()
	case "wall": // Java setWall(angle1, model2, y, x, level, typecode2, angle2, typecode, model1, z)
		l, x, z := n(1), n(2), n(3)
		w.AddWall(n(5), hm[l][x][z], l, n(4), in.ref(n(6)), in.ref(n(7)), x, n(8), z, byte(n(9)))
		return "ok"
	case "decor": // Java setDecor(wshape, model, typecode2, z, y, xOffset, angle, level, x, zOffset, typecode)
		l, x, z := n(1), n(2), n(3)
		w.SetWallDecoration(hm[l][x][z], z, n(7), n(9), n(5), n(4), n(6), x, in.ref(n(8)), byte(n(10)), l)
		return "ok"
	case "gdecor": // Java setGroundDecor(y, model, x, level, typecode, typecode2, z)
		l, x, z := n(1), n(2), n(3)
		w.AddGroundDecoration(in.ref(n(4)), x, n(5), z, l, byte(n(6)), hm[l][x][z])
		return "ok"
	case "scenery": // Java addScenery(x, z, sizeZ, level, y, model, typecode2, sizeX, yaw, typecode)
		l, x, z := n(1), n(2), n(3)
		hx, hz := max(0, min(refN, x)), max(0, min(refN, z))
		return strconv.FormatBool(w.AddLoc1(hm[l][hx][hz], l, n(8), z, x, n(4), byte(n(9)), in.ref(n(7)), n(6), n(5)))
	case "obj": // Java setObj(z, typecode, level, bottom, top, x, y, middle)
		l, x, z := n(1), n(2), n(3)
		w.AddObjStack(in.ref(n(4)), in.ref(n(5)), hm[l][x][z], l, n(7), z, x, in.ref(n(6)))
		return "ok"
	case "occlude": // Java setOcclude(level, minY, maxZ, minX, maxX, minZ, maxY, type)
		l, a, lo, hi, y0, y1 := n(1), n(3), n(4), n(5), n(6), n(7)
		occ := func(minY, maxZ, minX, maxX, minZ, maxY, typ int) {
			AddOccluder(maxZ, minX, maxY, typ, maxX, l, minY, minZ)
		}
		switch n(2) {
		case 1:
			occ(y0, hi*128+128, a*128, a*128, lo*128, y1, 1)
		case 2:
			occ(y0, a*128, lo*128, hi*128+128, a*128, y1, 2)
		default:
			occ(y0, hi*128+128, lo*128, hi*128+128, lo*128, y0, 4)
		}
		return "ok"
	case "layer":
		w.SetDrawLevel(n(1), n(2), n(3), n(4))
		return "ok"
	case "wdump":
		return in.wdump()
	case "sharelight": // Java shareLight(a, b, c, d, e); Go BuildModels(c, b, d, e, a)
		w.BuildModels(n(3), n(2), n(4), n(5), n(1))
		var s strings.Builder
		for i := range 6 {
			s.WriteString(refModelDump(in.models[i]))
			s.WriteByte(',')
		}
		return s.String()
	case "pushdown": // Java pushDown(x, z)
		w.SetBridge(n(2), n(1))
		return "ok"
	case "query":
		l, x, z := n(1), n(2), n(3)
		tc := w.GetLocBitSet(l, x, z)
		wallTc, decorTc, spriteTc, gdTc := -1, -1, -1, -1
		if wl := w.GetWall(x, z, l); wl != nil {
			wallTc = wl.BitSet
		}
		if d := w.GetDecor(x, l, z); d != nil {
			decorTc = d.BitSet
		}
		if s := w.GetSprite(l, z, x); s != nil {
			spriteTc = s.BitSet
		}
		if g := w.GetGroundDecor(x, z, l); g != nil {
			gdTc = g.BitSet
		}
		return fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d", w.GetWallBitSet(l, x, z), w.GetWallDecorationBitSet(l, z, x), tc, w.GetGroundDecorationBitSet(l, x, z), w.GetInfo(l, x, z, tc), wallTc, decorTc, spriteTc, gdTc)
	case "mini":
		for k := range in.mini {
			in.mini[k] = 0x123456
		}
		w.DrawMinimapTile(in.mini, 8, 512, n(1), n(2), n(3))
		h := int32(17)
		for _, v := range in.mini {
			h = h*31 + int32(v)
		}
		return strconv.Itoa(int(h))
	case "removesprites":
		w.ClearTemporaryLocs()
		return strconv.Itoa(w.TemporaryLocCount)
	case "edit":
		l, x, z := n(2), n(3), n(4)
		switch n(1) {
		case 0:
			w.RemoveWall(x, l, z)
		case 1:
			w.RemoveWallDecoration(l, z, x)
		case 2:
			w.RemoveLoc2(x, z, l)
		case 3:
			w.RemoveGroundDecoration(l, x, z)
		case 4:
			w.RemoveObjStack(l, x, z)
		default:
			w.SetWallDecorationOffset(z, l, n(5), x)
		}
		return in.wdump()
	case "srcset":
		in.srcs[n(1)].m = in.models[n(2)]
		return "ok"
	case "dyn": // Java addDynamic(y, model, x, typecode, z, 60, yaw, level, pad)
		l, x, z := n(1), n(2), n(3)
		return strconv.FormatBool(w.AddTemporary1(z, 60, n(4), x, n(7), b(5), in.ref(n(6)), hm[l][x>>7][z>>7], l))
	case "render": // Java renderAll(x, z, yaw, y, maxLevel, pitch)
		for k := range in.buf {
			in.buf[k] = 0
		}
		model.CheckHover = b(8)
		model.MouseX = n(9)
		model.MouseZ = n(10)
		model.PickedCount = 0
		if b(7) {
			w.Click(n(10), n(9))
		}
		w.Draw(n(3), n(1), n(5), n(6), n(4), n(2))
		h, ph := int32(17), int32(17)
		wide := ""
		for _, v := range in.buf {
			if v != int(int32(v)) {
				wide = "!wide"
			}
			h = h*31 + int32(v)
		}
		for k := range model.PickedCount {
			ph = ph*31 + int32(model.PickedBitsets[k])
		}
		var s strings.Builder
		for k := range 6 {
			fmt.Fprintf(&s, "%d,", in.srcMinY(k))
		}
		return fmt.Sprintf("h=%d%s picked=%d:%d ground=%d,%d click=%v left=%d occl=%d miny=%s", h, wide, model.PickedCount, ph, ClickTileX, ClickTileZ, TakingInput, TilesRemaining, ActiveOccluderCount, s.String())
	}
	in.t.Fatalf("unknown script operation %q", f[0])
	return ""
}

// replay runs a script file and calls report for every difference. After a
// difference in anything but a render the Go and Java scenes have diverged and
// the rest of the case is skipped.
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
		}
		if skip || fields[1] == "harness" {
			skip = true
			continue
		}
		got := in.run(fields[1:])
		total[fields[1]]++
		if in.norm != nil {
			got, want = in.norm(got), in.norm(want)
		}
		if got != want {
			bad[fields[1]]++
			// A render leaves the scene itself alone, so the case can go on.
			skip = fields[1] != "render"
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

// TestWorldScriptJavaRef replays testdata/javaref_world.txt: ten generated
// 20x20-tile scenes (seeded ground of every shape, walls, wall decor, ground
// decor, scenery of up to 3x3 tiles, obj stacks, occluders, bridges, draw
// levels, shared lighting), each rendered for three frames on a 512x334 frame
// with entities re-added every frame, mouse picking and ground clicks. Every
// step is compared with what the Java World produced: scene-graph hashes, the
// query results, minimap tiles, the frame hash, the picked typecodes, the
// clicked tile and the minY each entity source is left with.
//
// The frames are where Java's per-source minY shows: an entity that has been
// drawn once is tested against the occluders with its real height the next
// time, and culled when a wall hides it. While goscape kept minY on the
// scene node — rebuilt for every entity every frame, so always 1000 — three
// of these thirty frames drew (and made pickable) an entity Java culls.
func TestWorldScriptJavaRef(t *testing.T) {
	in := newRefInterp(t, 204)
	total, bad := in.replay("testdata/javaref_world.txt", func(line, got string) {
		if len(line) > 400 {
			line = line[:100] + " ... " + line[len(line)-250:]
		}
		t.Errorf("Go differs from Java\n  script: %s\n  Go:     %s", line, got)
	})
	n := 0
	for _, c := range total {
		n += c
	}
	if n != 1682 || total["render"] != 30 || len(bad) != 0 {
		t.Fatalf("replayed %d operations (want 1682) with %d renders (want 30), %d kinds differ", n, total["render"], len(bad))
	}
}

// TestWorldScriptThrowsJavaRef replays testdata/javaref_world_throws.txt, the
// harness's "throws" run: among the entities of every frame are some whose
// model cannot be had. Since 289 (World.java:1676 @6834c72) that costs the tile
// the locs it had left to draw; the rest of the frame is drawn.
func TestWorldScriptThrowsJavaRef(t *testing.T) {
	in := newRefInterp(t, 204)
	total, bad := in.replay("testdata/javaref_world_throws.txt", func(line, got string) {
		if len(line) > 400 {
			line = line[:100] + " ... " + line[len(line)-250:]
		}
		t.Errorf("Go differs from Java\n  script: %s\n  Go:     %s", line, got)
	})
	if total["render"] != 18 || total["srcthrow"] != 12 || len(bad) != 0 {
		t.Fatalf("replayed %d renders (want 18) and %d srcthrows (want 12), %d kinds differ", total["render"], total["srcthrow"], len(bad))
	}
}

// TestSourceMinY pins the two halves of Java's ModelSource.minY that the
// script exercises together: a source starts at 1000 and keeps what its last
// draw stored; a static Model answers with its own minY.
func TestSourceMinY(t *testing.T) {
	src := &refSrc{}
	if got := sourceMinY(src); got != 1000 {
		t.Fatalf("fresh source minY = %d, want 1000 (ModelSource.java:13)", got)
	}
	m := &model.Model{MinY: 240}
	setSourceMinY(src, m)
	if got := sourceMinY(src); got != 240 {
		t.Fatalf("source minY after a draw = %d, want 240", got)
	}
	setSourceMinY(m, &model.Model{MinY: 7})
	if got := sourceMinY(m); got != 240 {
		t.Fatalf("static model minY = %d, want its own 240", got)
	}
	if got := sourceMinY(nil); got != 1000 {
		t.Fatalf("nil source minY = %d, want 1000", got)
	}
}

// TestWorldScriptExtremeJavaRef replays testdata/javaref_world_extreme.txt:
// the same harness run with its "extreme" argument, which puts the camera
// 1400 to 65535 units above the scene, mostly looking steeply down — where a
// server-driven cutscene camera can be: its height is an unsigned short
// (Client.java:8517, 8605 @32f3062). From 32768 units up an eye-relative
// height times a 16.16 sine no longer fits a Java int, and renderQuickGround /
// renderGround project the ground from the wrapped products: tiles are drawn
// (and clicked) in places where exact arithmetic puts nothing. The fixture is
// 17 scenes out of a 1000-scene run (tools/javaref/gfx/world_extreme_cases.txt):
// the first four and the thirteen in which a Go World without the 32-bit
// wrapping draws a different frame.
func TestWorldScriptExtremeJavaRef(t *testing.T) {
	in := newRefInterp(t, 204)
	total, bad := in.replay("testdata/javaref_world_extreme.txt", func(line, got string) {
		if len(line) > 400 {
			line = line[:100] + " ... " + line[len(line)-250:]
		}
		t.Errorf("Go differs from Java\n  script: %s\n  Go:     %s", line, got)
	})
	if total["render"] != 51 || len(bad) != 0 {
		t.Fatalf("replayed %d renders (want 51), %d kinds differ", total["render"], len(bad))
	}
}
