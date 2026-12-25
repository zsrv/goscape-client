package world

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/flotype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/loctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/seqtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/typ"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/world3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/animbase"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/animframe"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/model"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/vertexnormal"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
	"github.com/zsrv/goscape-client/pkg/jagex2/io/bzip2"
)

// referenceCacheDirEnv names the env var pointing at the packed 225 client
// cache (the directory holding the config, models and textures archives and
// the maps directory) — the same one the icon goldens use. The cache is not
// part of the repository, so the test skips without it.
const referenceCacheDirEnv = "ICONDUMP_TEST_JAGDIR"

func refMapExc(r any) string {
	if e, ok := r.(runtime.Error); ok {
		if strings.Contains(e.Error(), "divide") {
			return "EXC:DIV"
		}
		return "EXC:IDX"
	}
	return fmt.Sprint("EXC:", r)
}

func refMapInts(a []int, n int) string {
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

func refMapJagged(a [][]int) string {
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

func refMapNormals(a []vertexnormal.VertexNormal, n int) string {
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

// refMapModel is the String.hashCode of FuzzModel.dump(m, true): every array
// and bound of the model (Java's maxY is the port's MinY, printed first).
func refMapModel(m *model.Model) int32 {
	np, nf, nt := m.VertexCount, m.FaceCount, m.TexturedFaceCount
	var s strings.Builder
	fmt.Fprintf(&s, "n=%d,%d,%d", np, nf, nt)
	fmt.Fprintf(&s, " p=%s/%s/%s", refMapInts(m.VertexX, np), refMapInts(m.VertexY, np), refMapInts(m.VertexZ, np))
	fmt.Fprintf(&s, " f=%s/%s/%s", refMapInts(m.FaceVertexA, nf), refMapInts(m.FaceVertexB, nf), refMapInts(m.FaceVertexC, nf))
	fmt.Fprintf(&s, " c=%s/%s/%s/%s", refMapInts(m.FaceColour, nf), refMapInts(m.FaceColourA, nf), refMapInts(m.FaceColourB, nf), refMapInts(m.FaceColourC, nf))
	fmt.Fprintf(&s, " t=%s/%s/%s/%d", refMapInts(m.FaceInfo, nf), refMapInts(m.FacePriority, nf), refMapInts(m.FaceAlpha, nf), m.Priority)
	fmt.Fprintf(&s, " x=%s/%s/%s", refMapInts(m.TexturedVertexA, nt), refMapInts(m.TexturedVertexB, nt), refMapInts(m.TexturedVertexC, nt))
	fmt.Fprintf(&s, " l=%s/%s/%s/%s", refMapInts(m.VertexLabel, np), refMapInts(m.FaceLabel, nf), refMapJagged(m.LabelVertices), refMapJagged(m.LabelFaces))
	fmt.Fprintf(&s, " vn=%s/%s", refMapNormals(m.VertexNormal, np), refMapNormals(m.VertexNormalOriginal, np))
	fmt.Fprintf(&s, " pk=%t or=%d", m.Pickable, m.ObjRaise)
	fmt.Fprintf(&s, " b=%d,%d,%d,%d,%d,%d,%d,%d,%d", m.MinY, m.MaxY, m.Radius, m.MinDepth, m.MaxDepth, m.MinX, m.MaxX, m.MinZ, m.MaxZ)
	h := int32(0)
	for _, c := range []byte(s.String()) {
		h = h*31 + int32(c)
	}
	return h
}

// refMap is the state client.buildScene works on.
type refMap struct {
	flags     [][][]int8
	heights   [][][]int
	collision []*dash3d.CollisionMap
	scene     *world3d.World3D
	locList   *datastruct.LinkList[*entity.LocEntity]
	world     *World
	seen      map[*model.Model]int32
	pixels    []int // the 512x334 viewport
	buf       []byte
	dir       string
}

func (r *refMap) modelHash(m *model.Model) int {
	if m == nil {
		return -7
	}
	h, ok := r.seen[m]
	if !ok {
		h = refMapModel(m)
		r.seen[m] = h
	}
	return int(h)
}

// hashGround is FuzzWorld.hashGround with MapRun's model hash; an Entity on a
// loc (there is none after a build) hashes as -9.
func (r *refMap) hashGround(h int32, s *typ.Ground, depth int) int32 {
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
		mix(r.modelHash(w.ModelA))
		mix(r.modelHash(w.ModelB))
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
		mix(r.modelHash(d.Model))
		mix(d.BitSet)
		mix(int(d.Info))
	}
	if gd := s.GroundDecor; gd == nil {
		mix(7)
	} else {
		mix(gd.X)
		mix(gd.Y)
		mix(gd.Z)
		mix(r.modelHash(gd.Model))
		mix(gd.BitSet)
		mix(int(gd.Info))
	}
	if o := s.GroundObj; o == nil {
		mix(8)
	} else {
		mix(o.X)
		mix(o.Y)
		mix(o.Z)
		mix(r.modelHash(o.TopObj))
		mix(r.modelHash(o.BottomObj))
		mix(r.modelHash(o.MiddleObj))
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
		mix(r.modelHash(p.Model))
		if p.Entity == nil {
			mix(-7)
		} else {
			mix(-9)
		}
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
		h = r.hashGround(h, s.Bridge, 1)
	}
	return h
}

func (r *refMap) sceneHash() string {
	h := int32(17)
	for l := range 4 {
		for x := range 104 {
			for z := range 104 {
				h = r.hashGround(h, r.scene.LevelTiles[l][x][z], 0)
			}
		}
	}
	mix := func(v int) { h = h*31 + int32(v) }
	mix(r.scene.Minlevel)
	mix(r.scene.TemporaryLocCount)
	for l := range 4 {
		mix(world3d.LevelOccluderCount[l])
		for i := range world3d.LevelOccluderCount[l] {
			o := world3d.LevelOccluders[l][i]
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
	return strconv.FormatUint(uint64(uint32(h)), 16)
}

func (r *refMap) file(t *testing.T, name string) []byte {
	data, err := os.ReadFile(filepath.Join(r.dir, name))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// build is client.buildScene (client.java:8519-8598 @cc3781d) for the scene
// whose middle is map square (mx, mz), as MapRun.java runs it.
func (r *refMap) build(t *testing.T, mx, mz int, lowmem bool, level, hue, light int) (res string) {
	RandomHueOffset, RandomLightnessOffset = hue, light
	LowMemory, world3d.LowMemory, LevelBuilt = lowmem, lowmem, level
	centerZoneX, centerZoneZ := mx*8+4, mz*8+4
	baseX, baseZ := (centerZoneX-6)*8, (centerZoneZ-6)*8
	clear(r.seen)
	r.world = nil
	defer func() {
		if e := recover(); e != nil {
			res = refMapExc(e)
		}
	}()
	pix3d.ClearTexels()
	r.locList.Clear()
	r.scene.Reset()
	for _, c := range r.collision {
		c.Reset()
	}
	w := NewWorld(104, r.flags, 104, r.heights)
	if lowmem {
		r.scene.SetMinLevel(level)
	} else {
		r.scene.SetMinLevel(0)
	}
	var land, locs [][]byte
	var index []int
	for x := (centerZoneX - 6) / 8; x <= (centerZoneX+6)/8; x++ {
		for z := (centerZoneZ - 6) / 8; z <= (centerZoneZ+6)/8; z++ {
			index = append(index, x<<8+z)
			land = append(land, r.file(t, fmt.Sprintf("maps/m%d_%d", x, z)))
			locs = append(locs, r.file(t, fmt.Sprintf("maps/l%d_%d", x, z)))
		}
	}
	for i, data := range land {
		ox, oz := (index[i]>>8)*64-baseX, (index[i]&0xFF)*64-baseZ
		if data != nil {
			bzip2.Read(r.buf, io.NewPacket(data).G4(), data, len(data)-4, 4)
			w.LoadGround(r.buf, baseX, oz, ox, baseZ)
		} else if centerZoneZ < 800 {
			w.ClearLandscape(ox, oz, 64, 64)
		}
	}
	for i, data := range locs {
		if data == nil {
			continue
		}
		bzip2.Read(r.buf, io.NewPacket(data).G4(), data, len(data)-4, 4)
		ox, oz := (index[i]>>8)*64-baseX, (index[i]&0xFF)*64-baseZ
		w.LoadLocations(r.buf, r.scene, r.collision, r.locList, oz, ox)
	}
	w.Build(r.scene, r.collision)
	r.world = w
	return "ok"
}

// frame draws the built scene as MapRun's "frame" step does and returns the
// frame hash, the picked bitsets, the clicked tile and the draw counters.
func (r *refMap) frame(cx, cz, cy, yaw, pitch, top, mx, my int) (res string) {
	defer func() {
		if e := recover(); e != nil {
			res = refMapExc(e)
			for world3d.DrawTileQueue.RemoveHead() != nil {
			}
		}
	}()
	clear(r.pixels)
	model.CheckHover = true
	model.MouseX, model.MouseZ = mx, my
	model.PickedCount = 0
	r.scene.Click(my, mx)
	r.scene.Draw(yaw, cx, top, pitch, cy, cz)
	h, ph := int32(17), int32(17)
	wide := ""
	for _, v := range r.pixels {
		if v != int(int32(v)) {
			wide = "!wide"
		}
		h = h*31 + int32(v)
	}
	for k := range model.PickedCount {
		ph = ph*31 + int32(model.PickedBitsets[k])
	}
	return fmt.Sprintf("h=%d%s picked=%d:%d click=%d,%d left=%d occl=%d pool=%d", h, wide, model.PickedCount, ph, world3d.ClickTileX, world3d.ClickTileZ, world3d.TilesRemaining, world3d.ActiveOccluderCount, pix3d.PoolSize)
}

// refMapRand is the harness's Fz generator (a 32-bit xorshift).
type refMapRand struct{ s uint32 }

func (z *refMapRand) next() int {
	z.s ^= z.s << 13
	z.s ^= z.s >> 17
	z.s ^= z.s << 5
	return int(int32(z.s))
}

func (z *refMapRand) r(lo, hi int) int {
	return lo + int(int64(uint32(z.next())&0x7fffffff)%int64(hi-lo+1))
}

// dyn is MapRun's "dyn" step: forty calls of the static World.addLoc on the
// built scene, with the arguments its generator draws from the seed.
func (r *refMap) dyn(seed int) string {
	g := &refMapRand{uint32(seed)}
	exc := 0
	for range 40 {
		x, z, angle, lv, id := g.r(1, 102), g.r(1, 102), g.r(0, 3), g.r(0, 3), g.r(0, loctype.Count-1)
		shape := g.r(0, 22)
		if shapes := loctype.Get(id).Shapes; len(shapes) > 0 && g.next()&0x10000 != 0 {
			shape = shapes[g.r(0, len(shapes)-1)]
		}
		hl := lv
		if g.r(0, 7) == 0 && lv < 3 {
			hl = lv + 1
		}
		func() {
			defer func() {
				if recover() != nil {
					exc++
				}
			}()
			AddLoc(x, r.locList, r.collision[lv], z, angle, r.heights, lv, id, shape, r.scene, hl)
		}()
	}
	count := 0
	for n := r.locList.Head(); n != nil; n = r.locList.Next() {
		count++
	}
	return fmt.Sprintf("%d %s %s %d", exc, r.sceneHash(), r.value("collision"), count)
}

func (r *refMap) value(key string) string {
	h := int32(17)
	mix := func(v int) { h = h*31 + int32(v) }
	switch key {
	case "shade":
		for l := range 4 {
			for x := range 105 {
				for z := range 105 {
					mix(int(r.world.LevelShadeMap[l][x][z]))
				}
			}
		}
	case "occlude":
		for l := range 4 {
			for x := range 105 {
				for z := range 105 {
					mix(r.world.LevelOccludeMap[l][x][z])
				}
			}
		}
	case "heights":
		for l := range 4 {
			for x := range 105 {
				for z := range 105 {
					mix(r.heights[l][x][z])
				}
			}
		}
	case "flags":
		for l := range 4 {
			for x := range 104 {
				for z := range 104 {
					mix(int(r.flags[l][x][z]))
				}
			}
		}
	case "collision":
		for l := range 4 {
			for x := range 104 {
				for z := range 104 {
					mix(r.collision[l].Flags[x][z])
				}
			}
		}
	case "scene":
		return r.sceneHash()
	case "locs":
		for n := r.locList.Head(); n != nil; n = r.locList.Next() {
			e := n.Value
			mix(e.Level)
			mix(e.Type)
			mix(e.X)
			mix(e.Z)
			mix(e.Index)
			mix(e.Seq.FrameCount)
			mix(e.Seq.ReplayOff)
			// the start frame is random; -1 when the sequence does not loop
			if e.SeqFrame == -1 {
				mix(1)
			} else {
				mix(0)
			}
		}
	default:
		return "?"
	}
	return strconv.Itoa(int(h))
}

// TestMapBuildJavaRef replays testdata/javaref_maps.txt, recorded by RUNNING
// the unmodified Java World / World3D / LocType / FloType / Model /
// CollisionMap over the packed 225 cache (tools/javaref/gfx/MapRun.java
// @cc3781d): every one of the 414 map squares is built the way
// client.buildScene does it — the 104x104 scene around the square, with the up
// to eight squares next to it, water where one is missing — in high memory,
// and every third one again in low memory on one of the four levels (552
// builds). After each build the fixture has hashes of the height map, the
// tile flags, the shade and occlusion maps, the four collision maps, the
// animated-loc list and the whole scene graph: every field of every tile,
// underlay, overlay, wall, decoration and loc, every occluder, and the
// contents of every model after lighting (vertices, faces, colours, bounds).
// Each built scene is then drawn three times from generated camera positions
// (frame hash, picked bitsets, clicked tile, texel-pool count: 1656 frames,
// 1003 of them with textures through getTexels), and on the high-memory
// scenes the static World.addLoc is called forty times with generated
// arguments and the scene hashed again.
//
// It needs the cache, which is not in the repository: set
// ICONDUMP_TEST_JAGDIR to the packed client directory.
func TestMapBuildJavaRef(t *testing.T) {
	dir := os.Getenv(referenceCacheDirEnv)
	if dir == "" {
		t.Skipf("%s unset; skipping the map build replay (set it to the packed 225 client cache directory)", referenceCacheDirEnv)
	}
	f, err := os.Open("testdata/javaref_maps.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	prevHue, prevLight := RandomHueOffset, RandomLightnessOffset
	t.Cleanup(func() {
		RandomHueOffset, RandomLightnessOffset = prevHue, prevLight
		Reset()
		world3d.LowMemory = true
		model.Reset()
		pix3d.Reset()
		pix2d.Reset()
		model.Palette = pix3d.ColourTable
		world3d.ClickTileX, world3d.ClickTileZ, world3d.TakingInput = -1, -1, false
	})
	r := &refMap{dir: dir, seen: map[*model.Model]int32{}, buf: make([]byte, 100000), locList: datastruct.NewLinkList[*entity.LocEntity]()}
	jag := func(name string) *io.Jagfile {
		data := r.file(t, name)
		if data == nil {
			t.Fatalf("%s: no %s archive", dir, name)
		}
		return io.NewJagfile(data)
	}
	config, models := jag("config"), jag("models")
	pix3d.Reset()
	model.Reset()        // rebinds model.Palette to the fresh colour table
	pix3d.LowMem = false // Java 225: Pix3D.lowDetail
	pix3d.UnpackTextures(jag("textures"))
	for i, tex := range pix3d.Textures {
		if tex != nil {
			pix3d.TexturePalette[i] = slices.Clone(tex.BPal)
		}
	}
	model.Unpack(models)
	animbase.Unpack(models)
	animframe.Unpack(models)
	seqtype.Unpack(config)
	loctype.Unpack(config)
	flotype.Unpack(config)
	// as MapRun: an index-revealing colour table, floor hsl without its jitter
	for i := range pix3d.ColourTable {
		pix3d.ColourTable[i] = int(uint32(i) * 0x9E3779B1 >> 8)
	}
	for _, fl := range flotype.Instances {
		fl.HSL = fl.HSL24To16(fl.Hue, fl.Saturation, fl.Lightness)
	}

	r.flags = make([][][]int8, 4)
	r.heights = make([][][]int, 4)
	for l := range 4 {
		r.flags[l] = make([][]int8, 104)
		for x := range r.flags[l] {
			r.flags[l][x] = make([]int8, 104)
		}
		r.heights[l] = make([][]int, 105)
		for x := range r.heights[l] {
			r.heights[l][x] = make([]int, 105)
		}
		r.collision = append(r.collision, dash3d.NewCollisionMap(104, 104))
	}
	r.scene = world3d.NewWorld3D(r.heights, 104, 4, 104)

	// the viewport, as client.load sets it up (client.java:6209-6218)
	r.pixels = make([]int, 512*334)
	pix2d.SetPixels(512, r.pixels, 334)
	pix3d.Init3D(334, 512)
	dist := make([]int, 9)
	for i := range dist {
		angle := i*32 + 128 + 15
		dist[i] = ((angle*3 + 600) * pix3d.SinTable[angle]) >> 16
	}
	world3d.Init(dist, 800, 512, 334, 500)
	pix3d.LowDetail = false // Java 225: Pix3D.jagged

	builds, bad := 0, 0
	cur := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		key, want, ok := strings.Cut(sc.Text(), " => ")
		if !ok {
			t.Fatalf("bad fixture line %q", sc.Text())
		}
		var got string
		if a := strings.Fields(key); a[0] == "map" {
			n := func(i int) int {
				v, err := strconv.Atoi(a[i])
				if err != nil {
					t.Fatalf("bad fixture line %q", key)
				}
				return v
			}
			cur = key
			builds++
			got = r.build(t, n(1), n(2), a[3] == "true", n(4), n(5), n(6))
			loctype.ModelCacheStatic.Clear() // client.buildScene's tail
			pix3d.InitPool(20)
		} else if a[0] == "frame" {
			var v [8]int
			for i := range v {
				v[i], _ = strconv.Atoi(a[i+1])
			}
			got = r.frame(v[0], v[1], v[2], v[3], v[4], v[5], v[6], v[7])
		} else if a[0] == "dyn" {
			seed, _ := strconv.Atoi(a[1])
			got = r.dyn(seed)
		} else if a[0] == "flo" {
			id, _ := strconv.Atoi(a[1])
			fl := flotype.Instances[id]
			got = fmt.Sprintf("%d %d %t %t %d %d %d %d %d %d [%s]", fl.RGB, fl.Texture, fl.Overlay, fl.Occlude, fl.Hue, fl.Saturation, fl.Lightness, fl.Luminance, fl.Chroma, fl.HSL, fl.Name)
		} else if a[0] == "tile" {
			l, _ := strconv.Atoi(a[1])
			x, _ := strconv.Atoi(a[2])
			z, _ := strconv.Atoi(a[3])
			got = strconv.Itoa(int(r.hashGround(17, r.scene.LevelTiles[l][x][z], 0)))
		} else {
			got = r.value(key)
		}
		if got != want {
			if bad++; bad <= 20 {
				t.Errorf("%s: %s: Go %s, Java %s", cur, key, got, want)
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if builds != refMapBuilds || bad != 0 {
		t.Fatalf("replayed %d builds (want %d), %d values differ", builds, refMapBuilds, bad)
	}
}

const refMapBuilds = 552
