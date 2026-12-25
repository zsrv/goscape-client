package config_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/component"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/loctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/npctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/objtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/seqtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/spotanimtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/animframe"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
	jio "github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// TestCacheCapacitiesJavaRef: the sizes of the config classes' model and
// sprite caches.
//
// RUN: tools/javaref/followup/LocCache.java reads them from the running Java
// classes (@176a85f):
//
//	capacity loc-static=500 loc-dynamic=30 npc=30 spot=30 obj-model=50 obj-sprite=100 if-model=30 player=260
func TestCacheCapacitiesJavaRef(t *testing.T) {
	got := fmt.Sprintf("capacity loc-static=%d loc-dynamic=%d npc=%d spot=%d obj-model=%d obj-sprite=%d if-model=%d player=%d",
		loctype.ModelCacheStatic.Capacity, loctype.ModelCacheDynamic.Capacity, npctype.ModelCache.Capacity,
		spotanimtype.ModelCache.Capacity, objtype.ModelCache.Capacity, objtype.IconCache.Capacity,
		component.ModelCache.Capacity, playerentity.ModelCache.Capacity)
	const want = "capacity loc-static=500 loc-dynamic=30 npc=30 spot=30 obj-model=50 obj-sprite=100 if-model=30 player=260"
	if got != want {
		t.Errorf("got  %s\nJava %s", got, want)
	}
}

type countingProvider struct{ requests *int }

func (p countingProvider) RequestModel(int) { *p.requests++ }

// TestLocDynamicCacheLowMemoryJavaRef: what the 30-entry dynamic loc model
// cache (LocType.modelCacheDynamic, LocType.java:83 @176a85f) means for a low-memory client
// with a disk cache. After a scene build that client clears the static cache
// and unloads the model files it does not keep (Client.java:3392-3404), so a
// loc model that has left the dynamic cache cannot be rebuilt: Model.tryGet
// asks for the file and returns null, and the loc draws nothing until the
// file is back. With a larger cache the frame would still be drawn.
//
// RUN: tools/javaref/followup/LocCache.java builds one frame of the first
// animated loc, then the models of n other locs, clears the static cache and
// unloads the animated loc's files, and asks for the frame again:
//
//	animated loc 115 frame 2596 models 3
//	after 0 other locs (last -1): the cached model, requests=0
//	after 29 other locs (last 28): the cached model, requests=0
//	after 30 other locs (last 29): nothing, requests=1
//	after 255 other locs (last 308): nothing, requests=1
//	after 256 other locs (last 309): nothing, requests=1
func TestLocDynamicCacheLowMemoryJavaRef(t *testing.T) {
	dir := os.Getenv(cacheEnv)
	if dir == "" {
		t.Skipf("%s unset; set it to a directory with a rev-245.2 main_file_cache.dat and .idx0-4", cacheEnv)
	}
	want := []string{
		"animated loc 115 frame 2596 models 3",
		"after 0 other locs (last -1): the cached model, requests=0",
		"after 29 other locs (last 28): the cached model, requests=0",
		"after 30 other locs (last 29): nothing, requests=1",
		"after 255 other locs (last 308): nothing, requests=1",
		"after 256 other locs (last 309): nothing, requests=1",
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
	cache := jio.NewFileStreamCache(dat, idx)
	config := jio.NewJagfile(cache.Read(0, 2))
	seqtype.Unpack(config)
	loctype.Unpack(config)
	fi, err := idx[1].Stat()
	if err != nil {
		t.Fatal(err)
	}
	numModels := int(fi.Size() / 6)
	requests := 0
	model.Reset()
	model.Init(numModels, countingProvider{&requests})
	files := make([][]byte, numModels)
	for id := range numModels {
		blob, ok := cmGunzip(cache.Read(1, id))
		if ok && cmTry(func() string { model.Unpack(id, blob); return "" }) == "" {
			files[id] = blob
		}
	}
	animframe.Init(65535)
	fi, err = idx[2].Stat()
	if err != nil {
		t.Fatal(err)
	}
	for id := range int(fi.Size() / 6) {
		if blob, ok := cmGunzip(cache.Read(2, id)); ok {
			cmTry(func() string { animframe.Unpack(blob); return "" })
		}
	}
	t.Cleanup(func() {
		loctype.ModelCacheStatic.Clear()
		loctype.ModelCacheDynamic.Clear()
	})
	get := func(id, shape, frame int) (m *model.Model) {
		defer func() {
			if recover() != nil {
				m = nil
			}
		}()
		return loctype.Get(id).GetModel(shape, 0, 0, 0, 0, 0, frame)
	}

	// the first animated loc with a centrepiece (shape 10) model
	loc, frame := -1, -1
	for id := 0; id < loctype.Count && loc == -1; id++ {
		anim := loctype.Get(id).Anim
		if anim < 0 || anim >= seqtype.Count {
			continue
		}
		if f := seqtype.Instances[anim].Frames[0]; f != -1 && get(id, 10, f) != nil {
			loc, frame = id, f
		}
	}
	if loc == -1 {
		t.Fatal("no animated loc with a shape-10 model in this cache")
	}
	locModels := slices.Clone(loctype.Get(loc).Models)
	got := []string{fmt.Sprintf("animated loc %d frame %d models %d", loc, frame, len(locModels))}

	for _, n := range []int{0, 29, 30, 255, 256} {
		loctype.ModelCacheStatic.Clear()
		loctype.ModelCacheDynamic.Clear()
		first := get(loc, 10, frame)
		others, last := 0, -1
		for id := 0; id < loctype.Count && others < n; id++ {
			if id == loc {
				continue
			}
			if get(id, 10, -1) != nil || get(id, 0, -1) != nil {
				others++
				last = id
			}
		}
		// the scene-build tail of a low-memory client with a disk cache
		loctype.ModelCacheStatic.Clear()
		for _, m := range locModels {
			model.UnloadOne(m & 0xFFFF)
		}
		requests = 0
		again := get(loc, 10, frame)
		what := "a rebuilt model"
		switch again {
		case nil:
			what = "nothing"
		case first:
			what = "the cached model"
		}
		got = append(got, fmt.Sprintf("after %d other locs (last %d): %s, requests=%d", others, last, what, requests))
		for _, m := range locModels {
			model.Unpack(m&0xFFFF, files[m&0xFFFF])
		}
	}
	if !slices.Equal(got, want) {
		for i := range max(len(got), len(want)) {
			g, w := "", ""
			if i < len(got) {
				g = got[i]
			}
			if i < len(want) {
				w = want[i]
			}
			if g != w {
				t.Errorf("line %d:\n got  %s\n Java %s", i+1, g, w)
			}
		}
	}
}
