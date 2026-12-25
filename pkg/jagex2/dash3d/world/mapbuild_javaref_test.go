package world_test

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/flotype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/loctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/seqtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/animframe"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/clientbuild"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/typ"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/world"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
	jio "github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// mapCacheEnv names a directory with a rev-254 main_file_cache.dat and
// .idx0-4 (the variable the icon goldens use); mapDumpEnv, if set, names a
// file that receives this side's lines, to diff against the harness's output.
const (
	mapCacheEnv = "ICONDUMP_TEST_CACHE"
	mapDumpEnv  = "MAPRUN_DUMP"
)

type noModels struct{}

func (noModels) RequestModel(int) {}

// mapRand is the harness's Fz generator (a 32-bit xorshift).
type mapRand struct{ s uint32 }

func (z *mapRand) next() int {
	z.s ^= z.s << 13
	z.s ^= z.s >> 17
	z.s ^= z.s << 5
	return int(int32(z.s))
}

func (z *mapRand) r(lo, hi int) int {
	return lo + int(int64(uint32(z.next())&0x7fffffff)%int64(hi-lo+1))
}

func (z *mapRand) b() bool { return z.next()&0x10000 != 0 }

func mapGunzip(raw []byte) []byte {
	if len(raw) < 2 {
		return nil
	}
	gz, err := gzip.NewReader(bytes.NewReader(raw[:len(raw)-2]))
	if err != nil {
		return nil
	}
	blob, err := io.ReadAll(gz)
	if err != nil {
		return nil
	}
	return blob
}

// mapTry runs f; an exception in Java is a panic here.
func mapTry(f func()) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	f()
	return true
}

// mapSettle is the harness's settle(): every animated loc of the scene back
// on frame 0 at cycle 0 (it starts on a random frame).
func mapSettle(scene *world.World) {
	one := func(s entity.ModelSource) {
		if e, ok := s.(*entity.ClientLocAnim); ok && e != nil {
			e.SeqFrame, e.SeqCycle = 0, 0
		}
	}
	for l := range 4 {
		for x := range 104 {
			for z := range 104 {
				var s *typ.Square
				for s = scene.LevelTiles[l][x][z]; s != nil; s = s.Bridge {
					if s.Wall != nil {
						one(s.Wall.ModelA)
						one(s.Wall.ModelB)
					}
					if s.Decor != nil {
						one(s.Decor.Model)
					}
					if s.GroundDecor != nil {
						one(s.GroundDecor.Model)
					}
					for i := range s.LocCount {
						one(s.Locs[i].Model)
					}
				}
			}
		}
	}
}

// TestMapBuildJavaRef replays tools/javaref/gfx/MapRun.java on the Go side:
// every map square of a rev-254 cache built the way Client.mapBuild builds a
// scene (the 104x104 area around it, with its neighbours; every third square
// again in low memory on one level), then the height map, tile flags, shade
// and occlusion maps, collision maps and the whole scene graph — every field
// of every tile, wall, decoration and loc, every occluder, the contents of
// every model — hashed; three frames of each scene drawn from generated
// camera positions with a click and a hover test; and forty generated calls
// of the static AddLoc (a loc packet) on each high-memory scene, hashed again.
// testdata/javaref_maps.txt is the harness's output @2e62978. The cache is
// not in the repository, so the test needs mapCacheEnv.
func TestMapBuildJavaRef(t *testing.T) {
	dir := os.Getenv(mapCacheEnv)
	if dir == "" {
		t.Skipf("%s unset; set it to a directory with a rev-254 main_file_cache.dat and .idx0-4", mapCacheEnv)
	}
	wantFile, err := os.ReadFile("testdata/javaref_maps.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimRight(string(wantFile), "\n"), "\n")
	var got []string
	var dump *bufio.Writer
	if path := os.Getenv(mapDumpEnv); path != "" {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		dump = bufio.NewWriterSize(f, 1<<20)
		defer func() { _ = dump.Flush() }()
	}
	out := func(format string, a ...any) {
		s := fmt.Sprintf(format, a...)
		got = append(got, s)
		if dump != nil {
			_, _ = fmt.Fprintln(dump, s)
		}
	}

	dat, err := os.Open(filepath.Join(dir, "main_file_cache.dat"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dat.Close() }()
	var idx [5]*os.File
	for i := range 5 {
		idx[i], err = os.Open(filepath.Join(dir, "main_file_cache.idx"+strconv.Itoa(i)))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = idx[i].Close() }()
	}
	count := func(i int) int {
		fi, err := idx[i].Stat()
		if err != nil {
			t.Fatal(err)
		}
		return int(fi.Size() / 6)
	}
	cache := jio.NewFileStreamCache(dat, idx)

	pix3d.Reset()
	pix2d.Reset()
	model.Reset() // after pix3d.Reset: model.Palette is the colour table as it is then
	clientbuild.Reset()
	t.Cleanup(func() {
		pix3d.Reset()
		pix2d.Reset()
		model.Reset()
		clientbuild.Reset()
		clientextras.LoopCycle = 0
	})
	config := jio.NewJagFile(cache.Read(0, 2))
	pix3d.LowMem = false
	pix3d.UnpackTextures(jio.NewJagFile(cache.Read(0, 6)))
	for i := range 50 {
		if pix3d.Textures[i] != nil {
			pix3d.TexturePalette[i] = append([]int(nil), pix3d.Textures[i].BPal...)
		}
	}
	numModels := count(1)
	model.Init(numModels, noModels{})
	for id := range numModels {
		if raw := mapGunzip(cache.Read(1, id)); raw != nil {
			mapTry(func() { model.Unpack(id, raw) })
		}
	}
	animframe.Init(65535)
	for id := range count(2) {
		if raw := mapGunzip(cache.Read(2, id)); raw != nil {
			mapTry(func() { animframe.Unpack(raw) })
		}
	}
	seqtype.Unpack(config)
	loctype.Unpack(config)
	flotype.Unpack(config)
	for i := range 65536 {
		pix3d.ColourTable[i] = int(uint32(i) * 0x9E3779B1 >> 8)
	}
	for i := range flotype.Count {
		f := flotype.List[i]
		f.HSL = f.HSL24To16(f.Hue, f.Saturation, f.Lightness)
		out("flo %d => %d %d %t %t %d %d %d %d %d %d [%s]", i, f.RGB, f.Texture, f.Overlay, f.Occlude, f.Hue, f.Saturation, f.Lightness, f.Luminance, f.Chroma, f.HSL, f.Name)
	}

	frame := make([]int, 512*334)
	pix2d.SetPixels(512, frame, 334)
	pix3d.Init()
	dist := make([]int, 9)
	for i := range 9 {
		angle := i*32 + 128 + 15
		dist[i] = ((angle*3 + 600) * pix3d.SinTable[angle]) >> 16
	}
	world.Init(dist, 800, 512, 334, 500)
	pix3d.LowDetail = false

	mi := jio.NewPacket(jio.NewJagFile(cache.Read(0, 5)).Read("map_index", nil))
	files := map[int][2]int{}
	var squares []int
	for range len(mi.Data) / 7 {
		sq, land, loc := mi.G2(), mi.G2(), mi.G2()
		mi.G1()
		if _, dup := files[sq]; !dup {
			squares = append(squares, sq)
		}
		files[sq] = [2]int{land, loc}
	}
	// Java walks a TreeMap: ascending square ids
	for i := 1; i < len(squares); i++ {
		for j := i; j > 0 && squares[j-1] > squares[j]; j-- {
			squares[j-1], squares[j] = squares[j], squares[j-1]
		}
	}

	seen := map[*model.Model]int32{}
	sourceHash := func(s entity.ModelSource) int32 {
		switch e := s.(type) {
		case *model.Model:
			h, ok := seen[e]
			if !ok {
				h = world.ModelHash(e)
				seen[e] = h
			}
			return h
		case *entity.ClientLocAnim:
			v := int32(17)
			for _, x := range []int{e.Index, e.Shape, e.Angle, e.HeightmapSW, e.HeightmapSE, e.HeightmapNE, e.HeightmapNW} {
				v = v*31 + int32(x)
			}
			if e.Seq == nil {
				return (v*31-1)*31 - 1
			}
			return (v*31+int32(e.Seq.NumFrames))*31 + int32(e.Seq.ReplayOff)
		}
		return -9
	}

	flags := make([][][]int8, 4)
	heights := make([][][]int, 4)
	collision := make([]*dash3d.CollisionMap, 4)
	for l := range 4 {
		flags[l] = make([][]int8, 104)
		for x := range 104 {
			flags[l][x] = make([]int8, 104)
		}
		heights[l] = make([][]int, 105)
		for x := range 105 {
			heights[l][x] = make([]int, 105)
		}
		collision[l] = dash3d.NewCollisionMap(104, 104)
	}
	scene := world.NewWorld(heights, 104, 4, 104)
	collisionHash := func() int32 {
		h := int32(17)
		for l := range 4 {
			for x := range 104 {
				for z := range 104 {
					h = h*31 + int32(collision[l].Flags[x][z])
				}
			}
		}
		return h
	}
	for n0, sq := range squares {
		n := n0 + 1
		mx, mz := sq>>8, sq&0xFF
		passes := 1
		if n%3 == 0 {
			passes = 2
		}
		for pass := range passes {
			lowmem := pass == 1
			level := 0
			if lowmem {
				level = n / 3 % 4
			}
			hue, light := 100, 100
			if n&1 == 0 {
				hue = -100
			}
			if n&2 == 0 {
				light = -100
			}
			clientbuild.RandomHueOffset = hue
			clientbuild.RandomLightnessOffset = light
			world.LowMemory = lowmem
			clientbuild.LevelBuilt = level
			clientextras.LoopCycle = 0
			centerZoneX, centerZoneZ := mx*8+4, mz*8+4
			baseX, baseZ := (centerZoneX-6)*8, (centerZoneZ-6)*8
			clear(seen)
			var cb *clientbuild.ClientBuild
			ok := mapTry(func() {
				pix3d.ClearTexels()
				loctype.ModelCacheStatic.Clear()
				loctype.ModelCacheDynamic.Clear()
				scene.Reset()
				for i := range 4 {
					collision[i].Reset()
				}
				cb = clientbuild.NewClientBuild(104, flags, 104, heights)
				var land, locs [9][]byte
				var index [9]int
				cnt := 0
				clientbuild.LowMemory = world.LowMemory
				for x := (centerZoneX - 6) / 8; x <= (centerZoneX+6)/8; x++ {
					for z := (centerZoneZ - 6) / 8; z <= (centerZoneZ+6)/8; z++ {
						index[cnt] = (x << 8) + z
						if f, ok := files[index[cnt]]; ok {
							land[cnt] = mapGunzip(cache.Read(4, f[0]))
							locs[cnt] = mapGunzip(cache.Read(4, f[1]))
						}
						if x == 33 && z >= 71 && z <= 73 {
							clientbuild.LowMemory = false
						}
						cnt++
					}
				}
				if clientbuild.LowMemory {
					scene.SetMinLevel(level)
				} else {
					scene.SetMinLevel(0)
				}
				for i := range cnt {
					ox, oz := (index[i]>>8)*64-baseX, (index[i]&0xFF)*64-baseZ
					if land[i] != nil {
						cb.LoadGround(land[i], (centerZoneX-6)*8, oz, ox, (centerZoneZ-6)*8)
					}
				}
				for i := range cnt {
					ox, oz := (index[i]>>8)*64-baseX, (index[i]&0xFF)*64-baseZ
					if land[i] == nil && centerZoneZ < 800 {
						cb.SpreadHeight(ox, oz, 64, 64)
					}
				}
				for i := range cnt {
					if locs[i] == nil {
						continue
					}
					ox, oz := (index[i]>>8)*64-baseX, (index[i]&0xFF)*64-baseZ
					cb.LoadLocations(locs[i], scene, collision, oz, ox)
				}
				cb.Build(scene, collision)
			})
			res := "ok"
			if !ok {
				res = "EXC:IDX"
			}
			out("map %d %d %t %d %d %d => %s", mx, mz, lowmem, level, hue, light, res)
			mapSettle(scene)
			if cb != nil {
				hs, ho := int32(17), int32(17)
				for l := range 4 {
					for x := range 105 {
						for z := range 105 {
							hs = hs*31 + int32(cb.LevelShadeMap[l][x][z])
							ho = ho*31 + int32(cb.LevelOccludeMap[l][x][z])
						}
					}
				}
				out("shade => %d", hs)
				out("occlude => %d", ho)
			}
			hh, hf := int32(17), int32(17)
			for l := range 4 {
				for x := range 105 {
					for z := range 105 {
						hh = hh*31 + int32(heights[l][x][z])
					}
				}
			}
			for l := range 4 {
				for x := range 104 {
					for z := range 104 {
						hf = hf*31 + int32(flags[l][x][z])
					}
				}
			}
			out("heights => %d", hh)
			out("flags => %d", hf)
			out("collision => %d", collisionHash())
			out("scene => %s", world.SceneHash(scene, sourceHash))
			loctype.ModelCacheStatic.Clear()
			pix3d.InitPool(20)
			if ok {
				g := &mapRand{uint32(sq*31337 + pass + 1)}
				for range 3 {
					cx, cz := g.r(16*128, 80*128-1), g.r(16*128, 80*128-1)
					top := level
					if !clientbuild.LowMemory {
						top = g.r(0, 3)
					}
					cy := heights[top][cx>>7][cz>>7] - g.r(200, 1200)
					yaw, pitch := g.r(0, 2047), g.r(128, 383)
					mouseX, mouseY := g.r(0, 511), g.r(0, 333)
					clientextras.LoopCycle += g.r(0, 40)
					var r string
					drawn := mapTry(func() {
						clear(frame)
						model.CheckHover = true
						model.MouseX = mouseX
						model.MouseZ = mouseY
						model.PickedCount = 0
						scene.Click(mouseY, mouseX)
						scene.Draw(yaw, cx, top, pitch, cy, cz)
						h, ph := int32(17), int32(17)
						for _, v := range frame {
							h = h*31 + int32(v)
						}
						for i := range model.PickedCount {
							ph = ph*31 + int32(model.PickedBitsets[i])
						}
						r = fmt.Sprintf("h=%d picked=%d:%d ground=%d,%d left=%d occl=%d pool=%d", h, model.PickedCount, ph, world.ClickTileX, world.ClickTileZ, world.TilesRemaining, world.ActiveOccluderCount, pix3d.PoolSize)
					})
					if !drawn {
						r = "EXC:IDX"
					}
					out("frame %d %d %d %d %d %d %d %d %d => %s", cx, cz, cy, yaw, pitch, top, mouseX, mouseY, clientextras.LoopCycle, r)
					if !drawn {
						break
					}
				}
			}
			if !lowmem && ok {
				seed := sq*7919 + 12345
				g := &mapRand{uint32(seed)}
				exc := 0
				for range 40 {
					x, z, angle, lv, id := g.r(1, 102), g.r(1, 102), g.r(0, 3), g.r(0, 3), g.r(0, loctype.Count-1)
					shape := g.r(0, 22)
					if shapes := loctype.Get(id).Shapes; len(shapes) > 0 && g.b() {
						shape = shapes[g.r(0, len(shapes)-1)]
					}
					hgt := lv
					if g.r(0, 7) == 0 && lv < 3 {
						hgt = lv + 1
					}
					if !mapTry(func() { clientbuild.AddLoc(x, collision[lv], z, angle, heights, lv, id, shape, scene, hgt) }) {
						exc++
					}
				}
				mapSettle(scene)
				out("dyn %d => %d %s %d", seed, exc, world.SceneHash(scene, sourceHash), collisionHash())
			}
		}
	}

	if len(got) != len(want) {
		t.Errorf("%d lines, Java has %d", len(got), len(want))
	}
	bad := 0
	kinds := map[string]int{}
	for i := range min(len(got), len(want)) {
		if got[i] != want[i] {
			kinds[strings.Fields(got[i])[0]]++
			if bad++; bad <= 12 {
				t.Errorf("line %d differs\n  Java: %s\n  Go:   %s", i+1, want[i], got[i])
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d lines differ: %v", bad, kinds)
	}
}
