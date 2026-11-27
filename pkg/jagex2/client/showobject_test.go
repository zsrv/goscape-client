package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/objtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/world3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct"
)

// TestSortObjStacksValueWrapsInt32 pins the 32-bit arithmetic of the
// "most valuable obj goes on top" pass in sortObjStacks
// (Client.java:8896-8911 @01f1608):
//
//	int cost = type.cost;
//	if (type.stackable) cost = (obj.count + 1) * cost;
//	if (cost > topCost) { topCost = cost; topObj = obj; }
//
// cost is a g4 and a ground stack's count a g2, so a pile of a few
// ten-thousand noted high-value items overflows int: the product wraps
// (usually negative) and Java ranks the pile BELOW a 1gp obj. A 64-bit Go
// int never wraps and put the pile on top, which changes both the model
// drawn for the tile and the order of the Take options. When every obj on
// the tile wraps below the -99999999 floor Java's topObj stays null and
// addHead(null) throws, which buildScene/read catch; the Go port then
// panics in the same place.
//
// Expected values were produced by RUNNING this revision's selection loop,
// lifted verbatim into a harness, under JDK 25.
func TestSortObjStacksValueWrapsInt32(t *testing.T) {
	type obj struct {
		id, cost  int
		stackable bool
		count     int
	}
	tests := []struct {
		name    string
		objs    []obj
		wantTop int // 0: Java throws NullPointerException
	}{
		{"normal", []obj{{1, 10, true, 100}, {2, 500, false, 1}}, 1},
		{"wraps negative, loses to a 1gp obj", []obj{{1, 65000, true, 33040}, {2, 1, false, 1}}, 2},
		{"g2-max count wraps negative", []obj{{1, 40000, true, 65535}, {2, 1, false, 1}}, 2},
		{"wraps to a small positive", []obj{{1, 131073, true, 32767}, {2, 40000, false, 1}}, 2},
		{"just below the wrap still wins", []obj{{1, 65000, true, 33037}, {2, 1, false, 1}}, 1},
		{"only obj wraps below the floor", []obj{{1, 65000, true, 33040}}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prevCache := objtype.Cache
			t.Cleanup(func() { objtype.Cache = prevCache })
			// objtype.Get returns a cached definition when its Index
			// matches, so seeding the 10-slot cache stands in for obj.dat.
			objtype.Cache = make([]*objtype.ObjType, 10)
			for i := range objtype.Cache {
				objtype.Cache[i] = objtype.NewObjType()
			}

			c := NewClient()
			c.LevelTileFlags = make([][][]int8, 4)
			c.LevelHeightMap = make([][][]int, 4)
			for l := range 4 {
				c.LevelTileFlags[l] = make([][]int8, 104)
				c.LevelHeightMap[l] = make([][]int, 105)
				for x := range 105 {
					if x < 104 {
						c.LevelTileFlags[l][x] = make([]int8, 104)
					}
					c.LevelHeightMap[l][x] = make([]int, 105)
				}
			}
			c.Scene = world3d.NewWorld3D(c.LevelHeightMap, 104, 4, 104)

			const x, z = 50, 60
			list := datastruct.NewLinkList[*entity.ClientObj]()
			for i, o := range tt.objs {
				objtype.Cache[i].Index = o.id
				objtype.Cache[i].Cost = o.cost
				objtype.Cache[i].Stackable = o.stackable
				list.AddTail(datastruct.NewLinkable(&entity.ClientObj{Index: o.id, Count: o.count}))
			}
			c.LevelObjStacks[0][x][z] = list

			if tt.wantTop == 0 {
				defer func() {
					if recover() == nil {
						t.Errorf("SortObjStacks returned; Java throws NullPointerException in addHead(null)")
					}
				}()
				c.SortObjStacks(x, z)
				return
			}
			c.SortObjStacks(x, z)
			if got := list.Head().Value.Index; got != tt.wantTop {
				t.Errorf("top obj = %d, want %d", got, tt.wantTop)
			}
		})
	}
}
