package world3d

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/typ"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/model"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/vertexnormal"
)

// The tests in this file replay scripts recorded from the Java reference
// (LostCityRS/Client-Java @cc3781d) by tools/javaref/gfx/FuzzWorld.java. Each
// script line is "<case> <operation and arguments> => <what Java computed>";
// the interpreter performs the same operation on the Go World3D and compares,
// so the expected values come from RUNNING the Java.

const (
	refW = 512
	refH = 334
	refN = 20 // tiles per side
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

// refSrc is an Entity, like the client's players and npcs (the harness's Src
// class): the scene asks it for a model when it draws the loc.
type refSrc struct{ m *model.Model }

func (s *refSrc) Draw() *model.Model { return s.m }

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
	wide := ""
	for _, v := range a[:n] {
		if v != int(int32(v)) {
			wide = "!wide"
		}
		x = x*31 + int32(v)
	}
	return strconv.Itoa(int(x)) + wide
}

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

func refNormals(a []vertexnormal.VertexNormal, n int) string {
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

// refModelDump is FuzzModel.dump reduced to its String.hashCode. Java 225
// calls the height above the origin maxY and the depth below it minY; the port
// names them the other way round, so MinY is printed first.
func refModelDump(m *model.Model, bounded bool) string {
	np, nf, nt := m.VertexCount, m.FaceCount, m.TexturedFaceCount
	var s strings.Builder
	fmt.Fprintf(&s, "n=%d,%d,%d", np, nf, nt)
	fmt.Fprintf(&s, " p=%s/%s/%s", refInts(m.VertexX, np), refInts(m.VertexY, np), refInts(m.VertexZ, np))
	fmt.Fprintf(&s, " f=%s/%s/%s", refInts(m.FaceVertexA, nf), refInts(m.FaceVertexB, nf), refInts(m.FaceVertexC, nf))
	fmt.Fprintf(&s, " c=%s/%s/%s/%s", refInts(m.FaceColour, nf), refInts(m.FaceColourA, nf), refInts(m.FaceColourB, nf), refInts(m.FaceColourC, nf))
	fmt.Fprintf(&s, " t=%s/%s/%s/%d", refInts(m.FaceInfo, nf), refInts(m.FacePriority, nf), refInts(m.FaceAlpha, nf), m.Priority)
	fmt.Fprintf(&s, " x=%s/%s/%s", refInts(m.TexturedVertexA, nt), refInts(m.TexturedVertexB, nt), refInts(m.TexturedVertexC, nt))
	fmt.Fprintf(&s, " l=%s/%s/%s/%s", refInts(m.VertexLabel, np), refInts(m.FaceLabel, nf), refJagged(m.LabelVertices), refJagged(m.LabelFaces))
	fmt.Fprintf(&s, " vn=%s/%s", refNormals(m.VertexNormal, np), refNormals(m.VertexNormalOriginal, np))
	fmt.Fprintf(&s, " pk=%t or=%d", m.Pickable, m.ObjRaise)
	if bounded {
		fmt.Fprintf(&s, " b=%d,%d,%d,%d,%d,%d,%d,%d,%d", m.MinY, m.MaxY, m.Radius, m.MinDepth, m.MaxDepth, m.MinX, m.MaxX, m.MinZ, m.MaxZ)
	}
	return refStringHash(s.String())
}

type refInterp struct {
	t       *testing.T
	w       *World3D
	heights [][][]int
	models  [8]*model.Model
	srcs    [8]*refSrc
	buf     []int
	mini    []int
}

func newRefInterp(t *testing.T, seed uint32) *refInterp {
	t.Helper()
	reset := func() {
		model.Reset()
		pix3d.Reset()
		pix2d.Reset()
		model.Palette = pix3d.ColourTable // pix3d.Reset made a fresh table
		LowMemory = true
		ClickTileX, ClickTileZ, TakingInput = -1, -1, false
	}
	reset()
	t.Cleanup(reset)
	in := &refInterp{t: t, buf: make([]int, refW*refH), mini: make([]int, 4*64)}
	pix2d.SetPixels(refW, in.buf, refH)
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
	pix3d.LowMem = false // Java 225: Pix3D.lowDetail
	vh := make([]int, 9)
	for i := range 9 {
		a := i*32 + 128 + 15
		vh[i] = ((a*3 + 600) * pix3d.SinTable[a]) >> 16
	}
	Init(vh, 800, refW, refH, 500)
	return in
}

// mref / eref resolve a script reference: -1 nothing, 0..7 a Model, 100..107
// an Entity. A missing entity must stay an untyped nil interface.
func (in *refInterp) mref(r int) *model.Model {
	if r < 0 || r >= 100 {
		return nil
	}
	return in.models[r]
}

func (in *refInterp) eref(r int) entity.Entity {
	if r >= 100 {
		return in.srcs[r-100]
	}
	return nil
}

func (in *refInterp) hashModel(m *model.Model) int {
	if m == nil {
		return -7
	}
	for i, v := range in.models {
		if v == m {
			return i
		}
	}
	return -9
}

func (in *refInterp) hashEntity(e entity.Entity) int {
	if e == nil {
		return -7
	}
	for i, p := range in.srcs {
		if p != nil && e == entity.Entity(p) {
			return 100 + i
		}
	}
	return -9
}

func (in *refInterp) hashGround(h int32, s *typ.Ground, depth int) int32 {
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
		mix(g.BackgroundRGB)
		mix(g.ForegroundRGB)
	}
	if w := s.Wall; w == nil {
		mix(5)
	} else {
		mix(w.X)
		mix(w.Y)
		mix(w.Z)
		mix(w.TypeA)
		mix(w.TypeB)
		mix(in.hashModel(w.ModelA))
		mix(in.hashModel(w.ModelB))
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
		mix(in.hashModel(d.Model))
		mix(d.BitSet)
		mix(int(d.Info))
	}
	if gd := s.GroundDecor; gd == nil {
		mix(7)
	} else {
		mix(gd.X)
		mix(gd.Y)
		mix(gd.Z)
		mix(in.hashModel(gd.Model))
		mix(gd.BitSet)
		mix(int(gd.Info))
	}
	if o := s.GroundObj; o == nil {
		mix(8)
	} else {
		mix(o.X)
		mix(o.Y)
		mix(o.Z)
		mix(in.hashModel(o.TopObj))
		mix(in.hashModel(o.BottomObj))
		mix(in.hashModel(o.MiddleObj))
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
		mix(in.hashModel(p.Model))
		mix(in.hashEntity(p.Entity))
		mix(p.Yaw)
		mix(p.MinSceneTileX)
		mix(p.MaxSceneTileX)
		mix(p.MinSceneTileZ)
		mix(p.MaxSceneTileZ)
		mix(p.BitSet)
		mix(int(p.Info))
	}
	for i := s.LocCount; i < 5; i++ {
		flag(s.Locs[i] != nil)
	}
	if depth == 0 {
		h = in.hashGround(h, s.Bridge, 1)
	}
	return h
}

func (in *refInterp) wdump() string {
	h := int32(17)
	for l := range 4 {
		for x := range refN {
			for z := range refN {
				h = in.hashGround(h, in.w.LevelTiles[l][x][z], 0)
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

// drawState hashes what a draw leaves on the tiles, the locs and the
// occlusion cache (FuzzWorld.drawState).
func (in *refInterp) drawState() int32 {
	h := int32(17)
	mix := func(v int) { h = h*31 + int32(v) }
	flag := func(b bool) {
		if b {
			mix(1)
		} else {
			mix(0)
		}
	}
	for l := range 4 {
		for x := range refN {
			for z := range refN {
				s := in.w.LevelTiles[l][x][z]
				if s == nil {
					continue
				}
				flag(s.Visible)
				flag(s.Update)
				flag(s.ContainsLocs)
				mix(s.CheckLocSpans)
				mix(s.BlockLocSpans)
				mix(s.InverseBlockLocSpans)
				mix(s.BackWallTypes)
				for i := range s.LocCount {
					mix(s.Locs[i].Distance)
					flag(s.Locs[i].Cycle == Cycle)
				}
			}
		}
	}
	for l := range 4 {
		for x := range refN + 1 {
			for z := range refN + 1 {
				switch in.w.LevelTileOcclusionCycles[l][x][z] {
				case Cycle:
					mix(1)
				case -Cycle:
					mix(2)
				default:
					mix(0)
				}
			}
		}
	}
	return h
}

// list parses FuzzModel.a: "-" null, "." empty, else comma-separated ints.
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

// run performs one script operation and returns what the Java harness prints
// after "=>" for it. The comment on each case gives the script's argument
// order; the Go methods keep the 225 Java parameter order.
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
	case "world": // lowMemory jagged ha hb hm
		LowMemory = b(1)
		pix3d.LowDetail = b(2) // Java 225: Pix3D.jagged
		ha, hb, hmod := n(3), n(4), n(5)
		in.heights = make([][][]int, 4)
		for l := range 4 {
			in.heights[l] = make([][]int, refN+1)
			for x := range refN + 1 {
				in.heights[l][x] = make([]int, refN+1)
				for z := range refN + 1 {
					in.heights[l][x][z] = -(l * 240) - ((x*ha)^(z*hb))%hmod
				}
			}
		}
		in.models = [8]*model.Model{}
		in.srcs = [8]*refSrc{}
		in.w = NewWorld3D(in.heights, refN, 4, refN)
		ClickTileX, ClickTileZ, TakingInput, MouseX, MouseY = -1, -1, false, 0, 0
		for DrawTileQueue.RemoveHead() != nil {
		}
		in.w.SetMinLevel(0)
		return in.wdump()
	case "model": // FuzzModel.genModel's line
		r := n(1)
		in.models[r] = &model.Model{
			VertexCount: n(2), FaceCount: n(3), TexturedFaceCount: n(4),
			VertexX: in.list(f[5]), VertexY: in.list(f[6]), VertexZ: in.list(f[7]),
			FaceVertexA: in.list(f[8]), FaceVertexB: in.list(f[9]), FaceVertexC: in.list(f[10]),
			FaceColour: in.list(f[11]), FaceInfo: in.list(f[12]), FacePriority: in.list(f[13]),
			FaceAlpha: in.list(f[14]), FaceLabel: in.list(f[15]), VertexLabel: in.list(f[16]),
			TexturedVertexA: in.list(f[17]), TexturedVertexB: in.list(f[18]), TexturedVertexC: in.list(f[19]),
			Priority: n(20),
		}
		return refModelDump(in.models[r], false)
	case "light": // slot lit
		m := in.models[n(1)]
		m.CalculateNormals(64, 768, -50, -10, -50, b(2))
		if b(2) {
			m.ObjRaise = m.MinY // Java: objRaise = maxY (LocType.java:401)
		}
		return refModelDump(m, true)
	case "src":
		in.srcs[n(1)] = &refSrc{m: in.models[n(2)]}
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
	case "wall": // level x z typeA typeB modelA modelB bitset info
		l, x, z := n(1), n(2), n(3)
		w.AddWall(n(5), hm[l][x][z], l, n(4), in.mref(n(6)), in.mref(n(7)), x, n(8), z, byte(n(9)))
		return "ok"
	case "decor": // level x z type angle xOffset zOffset model bitset info
		l, x, z := n(1), n(2), n(3)
		w.SetWallDecoration(hm[l][x][z], z, n(7), n(9), n(5), n(4), n(6), x, in.mref(n(8)), byte(n(10)), l)
		return "ok"
	case "gdecor": // level x z model bitset info
		l, x, z := n(1), n(2), n(3)
		w.AddGroundDecoration(in.mref(n(4)), x, n(5), z, l, byte(n(6)), hm[l][x][z])
		return "ok"
	case "loc": // level x z sizeX sizeZ yaw model bitset info
		l, x, z := n(1), n(2), n(3)
		hx, hz := max(0, min(refN, x)), max(0, min(refN, z))
		return strconv.FormatBool(w.AddLoc1(hm[l][hx][hz], l, nil, n(8), z, x, n(4), byte(n(9)), in.mref(n(7)), n(6), n(5)))
	case "obj": // level x z top bottom middle bitset
		l, x, z := n(1), n(2), n(3)
		w.AddObjStack(in.mref(n(4)), in.mref(n(5)), hm[l][x][z], l, n(7), z, x, in.mref(n(6)))
		return "ok"
	case "occlude": // level type a lo hi y0 y1; AddOccluder(maxZ, minX, maxY, type, maxX, level, minY, minZ)
		l, a, lo, hi, y0, y1 := n(1), n(3), n(4), n(5), n(6), n(7)
		switch n(2) {
		case 1:
			AddOccluder(hi*128+128, a*128, y1, 1, a*128, l, y0, lo*128)
		case 2:
			AddOccluder(a*128, lo*128, y1, 2, hi*128+128, l, y0, a*128)
		default:
			AddOccluder(hi*128+128, lo*128, y0, 4, hi*128+128, l, y0, lo*128)
		}
		return "ok"
	case "layer": // level x z drawLevel
		w.SetDrawLevel(n(1), n(2), n(3), n(4))
		return "ok"
	case "wdump":
		return in.wdump()
	case "buildmodels":
		w.BuildModels(n(1), n(2), n(3), n(4), n(5))
		var s strings.Builder
		for i := range 6 {
			s.WriteString(refModelDump(in.models[i], true))
			s.WriteByte(',')
		}
		return s.String()
	case "bridge": // x z
		w.SetBridge(n(2), n(1))
		return "ok"
	case "query": // level x z
		l, x, z := n(1), n(2), n(3)
		wl, d, s, g := w.GetWallBitSet(l, x, z), w.GetWallDecorationBitSet(l, z, x), w.GetLocBitSet(l, x, z), w.GetGroundDecorationBitSet(l, x, z)
		return fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d", wl, d, s, g, w.GetInfo(l, x, z, wl), w.GetInfo(l, x, z, d), w.GetInfo(l, x, z, s), w.GetInfo(l, x, z, g), w.GetInfo(l, x, z, 0))
	case "mini": // level x z
		for k := range in.mini {
			in.mini[k] = 0x123456
		}
		w.DrawMinimapTile(in.mini, 8, 64, n(1), n(2), n(3))
		h := int32(17)
		for _, v := range in.mini {
			h = h*31 + int32(v)
		}
		return strconv.Itoa(int(h))
	case "cleartemp":
		w.ClearTemporaryLocs()
		return in.wdump()
	case "edit": // kind level x z amount modelA modelB
		l, x, z := n(2), n(3), n(4)
		ma, mb := in.mref(n(6)), in.mref(n(7))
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
		case 5:
			w.SetWallDecorationOffset(l, z, x, n(5))
		case 6:
			w.SetLocModel(x, ma, l, z)
		case 7:
			w.SetWallDecorationModel(z, x, ma, l)
		case 8:
			w.SetGroundDecorationModel(ma, z, x, l)
		case 9:
			w.SetWallModel(ma, z, x, l)
		default:
			w.SetWallModels(ma, mb, z, x, l)
		}
		return in.wdump()
	case "srcset":
		in.srcs[n(1)].m = in.models[n(2)]
		return "ok"
	case "temp": // level x z yaw pad ref bitset radius
		l, x, z := n(1), n(2), n(3)
		return strconv.FormatBool(w.AddTemporary1(z, n(8), n(4), x, n(7), b(5), in.mref(n(6)), in.eref(n(6)), hm[l][x>>7][z>>7], l))
	case "temp2": // level x z yaw ref bitset minTileX minTileZ maxTileX maxTileZ
		l, x, z := n(1), n(2), n(3)
		return strconv.FormatBool(w.AddTemporary2(n(9), in.mref(n(5)), z, hm[l][x>>7][z>>7], n(6), n(4), n(8), n(7), in.eref(n(5)), l, n(10), x))
	case "render": // x z yaw y topLevel pitch click checkHover mouseX mouseY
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
		return fmt.Sprintf("h=%d%s picked=%d:%d click=%d,%d taking=%v left=%d occl=%d st=%d", h, wide, model.PickedCount, ph, ClickTileX, ClickTileZ, TakingInput, TilesRemaining, ActiveOccluderCount, in.drawState())
	}
	in.t.Fatalf("unknown script operation %q", f[0])
	return ""
}

// replay runs a script file and calls report for every difference. After a
// difference the rest of the case is skipped: the two scenes have diverged.
// (After an exception the harness itself stops the case.)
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

// TestWorldScriptJavaRef replays testdata/javaref_world.txt: ten generated
// 20x20-tile scenes (seeded ground of every shape, walls, wall decoration,
// ground decoration, locs of up to 3x3 tiles, obj stacks, occluders, bridges,
// draw levels, the shared lighting of buildModels), each drawn for three
// frames on a 512x334 frame with temporary locs re-added every frame through
// both addTemporary forms, model replacements and removals in between, mouse
// picking and ground clicks. Every step is compared with what the Java
// World3D produced: scene-graph hashes, the query results, minimap tiles, the
// frame hash, the picked bitsets, the clicked tile, and the flags a draw
// leaves on every tile, loc and occlusion-cache entry.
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
	if n != 1752 || total["render"] != 30 || len(bad) != 0 {
		t.Fatalf("replayed %d operations (want 1752) with %d renders (want 30), %d kinds differ", n, total["render"], len(bad))
	}
}

// TestWorldScriptExtremeJavaRef replays testdata/javaref_world_extreme.txt:
// the same harness run with its "extreme" argument, which puts the camera
// 1400 to 65535 units above the scene — where a server-driven cutscene camera
// can be: its height is an unsigned short (client.java:9982, 10108 @cc3781d).
// From 32768 units up an eye-relative height times a 16.16 sine no longer fits
// a Java int, and drawTileUnderlay / drawTileOverlay project the ground from
// the wrapped products: tiles are drawn (and clicked) in places where exact
// arithmetic puts nothing. The fixture is 15 scenes out of a 1000-scene run
// (tools/javaref/gfx/world_extreme_cases.txt): the first four and the eleven
// in which a Go World3D without the 32-bit wrapping draws a different frame.
func TestWorldScriptExtremeJavaRef(t *testing.T) {
	in := newRefInterp(t, 204)
	total, bad := in.replay("testdata/javaref_world_extreme.txt", func(line, got string) {
		if len(line) > 400 {
			line = line[:100] + " ... " + line[len(line)-250:]
		}
		t.Errorf("Go differs from Java\n  script: %s\n  Go:     %s", line, got)
	})
	if total["render"] != 45 || len(bad) != 0 {
		t.Fatalf("replayed %d renders (want 45), %d kinds differ", total["render"], len(bad))
	}
}
