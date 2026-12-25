// Package config_test compares, over a real rev-244 cache, every obj icon and
// every model the config packages build with what the Java reference builds.
// It is a package of its own so that the config packages' caches start empty,
// as Java's statics do in a fresh JVM.
package config_test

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

	"github.com/zsrv/goscape-client/pkg/jagex2/config/component"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/idktype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/loctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/npctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/objtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/seqtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/spotanimtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/animframe"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/vertexnormal"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix32"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
	jio "github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// cacheEnv names a directory with a rev-244 main_file_cache.dat and .idx0-4
// (the variable the icon goldens use). cacheDumpEnv, if set, names a file that
// receives the full lines, to be diffed against the Java harness's own output.
const (
	cacheEnv     = "ICONDUMP_TEST_CACHE"
	cacheDumpEnv = "CACHEMODELS_DUMP"
)

type noProvider struct{}

func (noProvider) RequestModel(int) {}

func cmSprite(p *pix32.Pix32) string {
	if p == nil {
		return "~"
	}
	var h int64 = 17
	for _, x := range p.Pixels {
		h = h*31 + int64(x)
	}
	return fmt.Sprintf("P(%d,%d,%d,%d,%d,%d,%d)", p.Wi, p.Hi, p.XOf, p.YOf, p.OWi, p.OHi, h)
}

func cmHash(v []int, n int) int64 {
	if v == nil {
		return -1
	}
	var h int64 = 17
	for i := range n {
		h = h*31 + int64(v[i])
	}
	return h
}

func cmNormals(v []vertexnormal.VertexNormal, n int) int64 {
	if v == nil {
		return -1
	}
	var h int64 = 17
	for i := range n {
		h = h*31 + int64(v[i].X)
		h = h*31 + int64(v[i].Y)
		h = h*31 + int64(v[i].Z)
		h = h*31 + int64(v[i].W)
	}
	return h
}

func cmModel(m *model.Model) string {
	if m == nil {
		return "~"
	}
	return fmt.Sprintf("M(%d,%d,%d,x%d,y%d,z%d,f%d,%d,%d,t%d,%d,%d,c%d,a%d,b%d,c%d,al%d,rt%d,pr%d,%d,vl%d,fl%d,n%d,o%d,minY%d,maxY%d,r%d,d%d,%d,bb%d,%d,%d,%d,raise%d,aabb%t)",
		m.VertexCount, m.FaceCount, m.TexturedFaceCount, cmHash(m.VertexX, m.VertexCount), cmHash(m.VertexY, m.VertexCount), cmHash(m.VertexZ, m.VertexCount),
		cmHash(m.FaceVertexA, m.FaceCount), cmHash(m.FaceVertexB, m.FaceCount), cmHash(m.FaceVertexC, m.FaceCount),
		cmHash(m.TexturedVertexA, m.TexturedFaceCount), cmHash(m.TexturedVertexB, m.TexturedFaceCount), cmHash(m.TexturedVertexC, m.TexturedFaceCount),
		cmHash(m.FaceColour, m.FaceCount), cmHash(m.FaceColourA, m.FaceCount), cmHash(m.FaceColourB, m.FaceCount), cmHash(m.FaceColourC, m.FaceCount),
		cmHash(m.FaceAlpha, m.FaceCount), cmHash(m.FaceInfo, m.FaceCount), cmHash(m.FacePriority, m.FaceCount), m.Priority,
		cmHash(m.VertexLabel, m.VertexCount), cmHash(m.FaceLabel, m.FaceCount),
		cmNormals(m.VertexNormal, m.VertexCount), cmNormals(m.VertexNormalOriginal, m.VertexCount),
		m.MinY, m.MaxY, m.Radius, m.MinDepth, m.MaxDepth, m.MinX, m.MaxX, m.MinZ, m.MaxZ, m.ObjRaise, m.Pickable)
}

// cmTry is the harness's t(): an exception in Java is a panic here.
func cmTry(f func() string) (res string) {
	defer func() {
		if recover() != nil {
			res = "EXC"
		}
	}()
	return f()
}

func cmFrame(seq, k int) int {
	if seq < 0 || seq >= seqtype.Count {
		return -1
	}
	s := seqtype.Instances[seq]
	return s.Frames[k%s.FrameCount]
}

func cmGunzip(raw []byte) ([]byte, bool) {
	if len(raw) < 2 {
		return nil, false
	}
	gz, err := gzip.NewReader(bytes.NewReader(raw[:len(raw)-2]))
	if err != nil {
		return nil, false
	}
	blob, err := io.ReadAll(gz)
	return blob, err == nil
}

// cmOut collects the harness's lines: all of them for cacheDumpEnv, and one
// Java String.hashCode per 64 lines of a kind (`CacheModels ... blocks`).
type cmOut struct {
	full   *bufio.Writer
	blocks []string
	open   map[string]*cmBlock
}

type cmBlock struct {
	first, count int
	hash         int32
}

func (o *cmOut) flush(kind string) {
	if b := o.open[kind]; b != nil && b.count > 0 {
		o.blocks = append(o.blocks, fmt.Sprintf("%s %d +%d %x", kind, b.first, b.count, uint32(b.hash)))
	}
	delete(o.open, kind)
}

func (o *cmOut) line(kind string, id int, rest string) {
	s := kind + " " + strconv.Itoa(id) + rest
	if o.full != nil {
		_, _ = fmt.Fprintln(o.full, s)
	}
	b := o.open[kind]
	if b == nil {
		b = &cmBlock{first: id}
		o.open[kind] = b
	}
	var h int32
	for i := range len(s) {
		h = h*31 + int32(s[i])
	}
	b.hash = b.hash*31 + h
	if b.count++; b.count == 64 {
		o.flush(kind)
	}
}

func (o *cmOut) raw(s string) {
	if o.full != nil {
		_, _ = fmt.Fprintln(o.full, s)
	}
	o.blocks = append(o.blocks, s)
}

// TestCacheModelsJavaRef replays tools/javaref/followup/CacheModels.java on
// the Go side: every obj's icon at each stack count (twice, for the sprite
// cache), with a white and a coloured outline and as a cert-link sub-icon;
// the obj models (lit, unlit, worn, head); npc models (plain, head, animated,
// with a walk merge); idk and spotanim models; every loc in every shape and
// rotation (hill-skewed over uneven corners; animated); interface model
// components, plain and animated, and a component given each npc's head and
// each obj as its model. Each line carries a 64-bit hash of all the
// icon's pixels or of every array of the model. testdata/javaref_cachemodels.txt
// has Java's String.hashCode of each 64 lines (`CacheModels <cache> <out>
// blocks` @01f1608); a block that differs names the kind and first id.
func TestCacheModelsJavaRef(t *testing.T) {
	dir := os.Getenv(cacheEnv)
	if dir == "" {
		t.Skipf("%s unset; set it to a directory with a rev-244 main_file_cache.dat and .idx0-4", cacheEnv)
	}
	want, err := os.ReadFile("testdata/javaref_cachemodels.txt")
	if err != nil {
		t.Fatal(err)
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
	o := &cmOut{open: map[string]*cmBlock{}}
	if path := os.Getenv(cacheDumpEnv); path != "" {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		o.full = bufio.NewWriterSize(f, 1<<20)
		defer func() { _ = o.full.Flush() }()
	}

	cache := jio.NewFileStreamCache(dat, idx)
	config := jio.NewJagfile(cache.Read(0, 2))
	seqtype.Unpack(config)
	loctype.Unpack(config)
	objtype.Unpack(config)
	npctype.Unpack(config)
	idktype.Unpack(config)
	spotanimtype.Unpack(config)
	pix3d.Reset()
	pix3d.LowMem = false
	pix3d.UnpackTextures(jio.NewJagfile(cache.Read(0, 6)))
	pix3d.InitColourTableDeterministic(0.8)
	pix3d.InitPool(20)
	fi, err := idx[1].Stat()
	if err != nil {
		t.Fatal(err)
	}
	numModels := int(fi.Size() / 6)
	model.Reset()
	model.Init(numModels, noProvider{})
	loaded := 0
	for id := range numModels {
		blob, ok := cmGunzip(cache.Read(1, id))
		if ok && cmTry(func() string { model.Unpack(id, blob); return "" }) == "" {
			loaded++
		}
	}
	animframe.Init(65535)
	fi, err = idx[2].Stat()
	if err != nil {
		t.Fatal(err)
	}
	anims := 0
	for id := range int(fi.Size() / 6) {
		blob, ok := cmGunzip(cache.Read(2, id))
		if ok && cmTry(func() string { animframe.Unpack(blob); return "" }) == "" {
			anims++
		}
	}
	component.Unpack(jio.NewJagfile(cache.Read(0, 4)), nil, jio.NewJagfile(cache.Read(0, 3)))
	o.raw(fmt.Sprintf("animfiles %d", anims))
	o.raw(fmt.Sprintf("models %d loaded %d palette %d", numModels, loaded, cmHash(pix3d.ColourTable, 65536)))
	pix2d.SetPixels(1, make([]int, 1), 1)

	for id := range objtype.Count {
		counts := []int{1}
		if objtype.Get(id).CountObj != nil {
			counts = []int{1, 2, 3, 4, 5, 25, 100, 250, 1000, 10000, 100000}
		}
		var b strings.Builder
		for _, c := range counts {
			fmt.Fprintf(&b, " n%d=%s again=%s", c, cmTry(func() string { return cmSprite(objtype.GetIcon(0, c, id)) }), cmTry(func() string { return cmSprite(objtype.GetIcon(0, c, id)) }))
		}
		fmt.Fprintf(&b, " white=%s col=%s link=%s", cmTry(func() string { return cmSprite(objtype.GetIcon(16777215, 1, id)) }), cmTry(func() string { return cmSprite(objtype.GetIcon(0x80ff01, 7, id)) }), cmTry(func() string { return cmSprite(objtype.GetIcon(-1, 10, id)) }))
		o.line("icon", id, b.String())
		o.line("objm", id, fmt.Sprintf(" lit=%s lit50=%s unlit=%s unlit50=%s wear0=%s wear1=%s head0=%s head1=%s cw=%s",
			cmTry(func() string { return cmModel(objtype.Get(id).GetInterfaceModel(1)) }), cmTry(func() string { return cmModel(objtype.Get(id).GetInterfaceModel(50)) }),
			cmTry(func() string { return cmModel(objtype.Get(id).GetInvModel(1)) }), cmTry(func() string { return cmModel(objtype.Get(id).GetInvModel(50)) }),
			cmTry(func() string { return cmModel(objtype.Get(id).GetWornModel(0)) }), cmTry(func() string { return cmModel(objtype.Get(id).GetWornModel(1)) }),
			cmTry(func() string { return cmModel(objtype.Get(id).GetHeadModel(0)) }), cmTry(func() string { return cmModel(objtype.Get(id).GetHeadModel(1)) }),
			cmTry(func() string {
				return fmt.Sprintf("%t,%t,%t,%t", objtype.Get(id).CheckWearModel(0), objtype.Get(id).CheckWearModel(1), objtype.Get(id).CheckHeadModel(0), objtype.Get(id).CheckHeadModel(1))
			})))
	}
	// Java builds every npc into the one static Model.empty.
	temp := new(model.Model)
	for id := range npctype.Count {
		o.line("npcm", id, fmt.Sprintf(" temp=%s head=%s", cmTry(func() string { return cmModel(npctype.Get(id).GetSequencedModel(temp, -1, -1, nil)) }), cmTry(func() string { return cmModel(npctype.Get(id).GetHeadModel()) })))
	}
	for id := range idktype.Count {
		k := idktype.Instances[id]
		o.line("idkm", id, fmt.Sprintf(" m=%s head=%s c=%s", cmTry(func() string { return cmModel(k.GetModel()) }), cmTry(func() string { return cmModel(k.GetHeadModel()) }), cmTry(func() string { return fmt.Sprintf("%t,%t", k.CheckModel(), k.CheckHead()) })))
	}
	for id := range spotanimtype.Count {
		o.line("spotm", id, fmt.Sprintf(" m=%s", cmTry(func() string { return cmModel(spotanimtype.Instances[id].GetModel()) })))
	}
	for id := range loctype.Count {
		var b strings.Builder
		for shape := range 23 {
			step := 3
			if shape == 10 || shape == 0 || shape == 2 {
				step = 1
			}
			for angle := 0; angle < 8; angle += step {
				r := cmTry(func() string { return cmModel(loctype.Get(id).GetModel(shape, angle, 10+id%7, 40, -30, 5*angle, -1)) })
				if r != "~" {
					fmt.Fprintf(&b, " s%da%d=%s", shape, angle, r)
				}
			}
		}
		fmt.Fprintf(&b, " chk=%s", cmTry(func() string {
			return fmt.Sprintf("%t,%t,%t", loctype.Get(id).CheckModel(10), loctype.Get(id).CheckModel(0), loctype.Get(id).CheckModelAll())
		}))
		o.line("locm", id, b.String())
	}
	var merges []*seqtype.SeqType
	for i := 0; i < seqtype.Count && len(merges) < 6; i++ {
		if seqtype.Instances[i].WalkMerge != nil && seqtype.Instances[i].Frames[0] != -1 {
			merges = append(merges, seqtype.Instances[i])
		}
	}
	for id := range loctype.Count {
		anim := loctype.Get(id).Anim
		if anim == -1 {
			continue
		}
		var b strings.Builder
		for k := range 2 {
			f := cmFrame(anim, k*1000003)
			for _, shape := range []int{10, 0, 22, 4, 11} {
				for _, angle := range []int{0, 5} {
					r := cmTry(func() string { return cmModel(loctype.Get(id).GetModel(shape, angle, 3, -8, 20, 0, f)) })
					if r != "~" {
						fmt.Fprintf(&b, " s%da%df%d=%s", shape, angle, f, r)
					}
				}
			}
		}
		o.line("loca", id, b.String())
	}
	for id := range npctype.Count {
		nt := npctype.Get(id)
		r0, w0, wm := cmFrame(nt.ReadyAnim, 0), cmFrame(nt.WalkAnim, 0), cmFrame(nt.WalkAnim, 1000003)
		var b strings.Builder
		fmt.Fprintf(&b, " ready=%s walk=%s", cmTry(func() string { return cmModel(npctype.Get(id).GetSequencedModel(temp, r0, -1, nil)) }), cmTry(func() string { return cmModel(npctype.Get(id).GetSequencedModel(temp, wm, -1, nil)) }))
		for m, sq := range merges {
			r := cmTry(func() string { return cmModel(npctype.Get(id).GetSequencedModel(temp, sq.Frames[0], w0, sq.WalkMerge)) })
			// The documented DEVIATION at model.ApplyTransform2: blending two
			// frames on a model without vertex labels throws in Java
			// (Model.java:1232 @01f1608, reached from applyTransforms) and
			// leaves the model unanimated here. The fixture has Java's "EXC".
			if base := npctype.ModelCache.Get(int64(id)); base != nil && base.LabelVertices == nil && w0 != -1 && animframe.Get(sq.Frames[0]) != nil && animframe.Get(w0) != nil {
				r = "EXC"
			}
			fmt.Fprintf(&b, " merge%d=%s", m, r)
		}
		o.line("npca", id, b.String())
	}
	for id, c := range component.Instances {
		if c == nil || c.Type != 6 {
			continue
		}
		f1, f2 := cmFrame(c.Anim, 0), cmFrame(c.ActiveAnim, 1000003)
		o.line("ifa", id, fmt.Sprintf(" plain=%s plain2=%s a=%s b=%s c=%s", cmTry(func() string { return cmModel(c.GetModel(-1, -1, false, nil)) }), cmTry(func() string { return cmModel(c.GetModel(-1, -1, true, nil)) }),
			cmTry(func() string { return cmModel(c.GetModel(f1, -1, false, nil)) }), cmTry(func() string { return cmModel(c.GetModel(f2, f1, true, nil)) }), cmTry(func() string { return cmModel(c.GetModel(-1, f2, false, nil)) })))
	}
	// The model types a server packet gives a component: 2 an npc's head, 4
	// an obj, 3 the local player's head (there is none here: it must throw).
	scratch := component.NewComponent()
	ifm := func(typ, id int) string {
		scratch.ModelType, scratch.Model = typ, id
		scratch.ActiveModelType, scratch.ActiveModel = typ, id
		f := cmFrame(id%seqtype.Count, 0)
		return fmt.Sprintf(" t%d plain=%s anim=%s active=%s", typ, cmTry(func() string { return cmModel(scratch.GetModel(-1, -1, false, nil)) }),
			cmTry(func() string { return cmModel(scratch.GetModel(f, -1, false, nil)) }), cmTry(func() string { return cmModel(scratch.GetModel(-1, f, true, nil)) }))
	}
	for id := range npctype.Count {
		o.line("ifm", id, ifm(2, id))
	}
	for id := range objtype.Count {
		o.line("ifm", id, ifm(4, id))
	}
	o.line("ifm", 0, ifm(3, 0)+ifm(5, 0)+ifm(1, 0))
	for _, kind := range []string{"icon", "objm", "npcm", "idkm", "spotm", "locm", "loca", "npca", "ifa", "ifm"} {
		o.flush(kind)
	}

	wantLines := strings.Split(strings.TrimRight(string(want), "\n"), "\n")
	if len(wantLines) != len(o.blocks) {
		t.Errorf("%d blocks, Java has %d", len(o.blocks), len(wantLines))
	}
	bad := 0
	for i := range min(len(wantLines), len(o.blocks)) {
		if wantLines[i] != o.blocks[i] {
			if bad++; bad <= 20 {
				t.Errorf("block %d differs\n  Java: %s\n  Go:   %s", i, wantLines[i], o.blocks[i])
			}
		}
	}
	if bad > 20 {
		t.Errorf("%d blocks differ in all", bad)
	}
}
