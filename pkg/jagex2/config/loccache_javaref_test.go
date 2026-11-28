// Package config_test compares the config packages' model caches with the
// Java reference's, over the packed rev-225 client cache.
package config_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/loctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/npctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/objtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/seqtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/spotanimtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/animbase"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/animframe"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/model"
	jio "github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// jagDirEnv names the packed 225 client cache directory (the config and
// models archives), the variable the icon goldens and the map replay use.
const jagDirEnv = "ICONDUMP_TEST_JAGDIR"

// TestCacheCapacitiesJavaRef: the sizes of the config classes' model and
// sprite caches.
//
// RUN: tools/javaref/client225/LocCache.java reads them from the running Java
// classes (@cc3781d):
//
//	capacity loc-static=500 loc-dynamic=30 npc=30 spot=30 obj-model=50 obj-sprite=200 player=200
//
// (The two interface caches, 50000 entries each, only exist inside
// Component.unpack — READ, Component.java:194-195.)
func TestCacheCapacitiesJavaRef(t *testing.T) {
	got := fmt.Sprintf("capacity loc-static=%d loc-dynamic=%d npc=%d spot=%d obj-model=%d obj-sprite=%d player=%d",
		loctype.ModelCacheStatic.Capacity, loctype.ModelCacheDynamic.Capacity, npctype.ModelCache.Capacity,
		spotanimtype.ModelCache.Capacity, objtype.ModelCache.Capacity, objtype.IconCache.Capacity,
		playerentity.ModelCache.Capacity)
	const want = "capacity loc-static=500 loc-dynamic=30 npc=30 spot=30 obj-model=50 obj-sprite=200 player=200"
	if got != want {
		t.Errorf("got  %s\nJava %s", got, want)
	}
}

// TestLocDynamicCacheEvictionJavaRef: the 30-entry dynamic loc model cache at
// work (LocType.modelCacheDynamic, LocType.java:88 @cc3781d).
//
// RUN: tools/javaref/client225/LocCache.java builds one frame of the first
// animated loc that getModel hands out uncopied, then the models of n other
// locs, and asks for the frame again — the object built first, or a new one:
//
//	animated loc 115 frame 2596
//	after 0 other locs (last -1): the cached model
//	after 29 other locs (last 28): the cached model
//	after 30 other locs (last 29): a rebuilt model
//	after 255 other locs (last 308): a rebuilt model
//	after 256 other locs (last 309): a rebuilt model
//
// This revision keeps every model file in memory, so the rebuilt model has
// the contents of the evicted one; only its identity shows the eviction.
func TestLocDynamicCacheEvictionJavaRef(t *testing.T) {
	dir := os.Getenv(jagDirEnv)
	if dir == "" {
		t.Skipf("%s unset; set it to the packed 225 client cache directory", jagDirEnv)
	}
	want := []string{
		"animated loc 115 frame 2596",
		"after 0 other locs (last -1): the cached model",
		"after 29 other locs (last 28): the cached model",
		"after 30 other locs (last 29): a rebuilt model",
		"after 255 other locs (last 308): a rebuilt model",
		"after 256 other locs (last 309): a rebuilt model",
	}
	jag := func(name string) *jio.Jagfile {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return jio.NewJagfile(data)
	}
	config, models := jag("config"), jag("models")
	model.Reset()
	model.Unpack(models)
	animbase.Unpack(models)
	animframe.Unpack(models)
	seqtype.Unpack(config)
	loctype.Unpack(config)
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

	// the first animated loc with a centrepiece (shape 10) model that GetModel hands out uncopied
	loc, frame := -1, -1
	for id := 0; id < loctype.Count && loc == -1; id++ {
		lt := loctype.Get(id)
		anim := lt.Anim
		if anim < 0 || anim >= seqtype.Count || lt.HillSkew || lt.ShareLight {
			continue
		}
		if f := seqtype.Instances[anim].Frames[0]; f != -1 && get(id, 10, f) != nil {
			loc, frame = id, f
		}
	}
	if loc == -1 {
		t.Fatal("no animated loc with a shape-10 model in this cache")
	}
	got := []string{fmt.Sprintf("animated loc %d frame %d", loc, frame)}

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
		again := get(loc, 10, frame)
		what := "a rebuilt model"
		switch again {
		case nil:
			what = "nothing"
		case first:
			what = "the cached model"
		}
		got = append(got, fmt.Sprintf("after %d other locs (last %d): %s", others, last, what))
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
