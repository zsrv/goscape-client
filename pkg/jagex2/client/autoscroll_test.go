package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/component"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/objtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix32"
)

// TestDrawInterfaceDragAutoscrollsParent: while an inventory item is dragged
// past the top or bottom edge of the clip rectangle, drawInterface scrolls
// the component being drawn — the PARENT layer `com` — and moves objGrabY by
// the same amount (Client.java:10602-10628 @01f1608). That is how dragging
// an item to the edge of the bank scrolls the bank. The Go port had the
// fourteen scrollPosition / scroll / height reads and writes on the inventory
// child instead, whose scroll range is empty, so nothing ever scrolled.
//
// Expected values were produced by RUNNING this revision's fragment, lifted
// verbatim, under JDK 25 (clip top 100, bottom 300, objGrabY 1000, parent
// scroll range 500 over height 200).
func TestDrawInterfaceDragAutoscrollsParent(t *testing.T) {
	prevInst, prevIcons := component.Instances, objtype.IconCache
	t.Cleanup(func() {
		component.Instances, objtype.IconCache = prevInst, prevIcons
		pix2d.Reset()
	})

	tests := []struct {
		slotY, dy, delta, scroll int
		wantScroll, wantGrabY    int
	}{
		{90, -20, 1, 50, 40, 1010},
		{90, -20, 4, 50, 10, 1040},
		{90, -200, 2, 7, 0, 1007},
		{280, 30, 1, 50, 60, 990},
		{280, 300, 3, 290, 300, 990},
		{150, 0, 1, 50, 50, 1000},
		{90, -20, 1, 0, 0, 1000},
	}
	for _, tt := range tests {
		pix2d.Reset()
		pix2d.SetPixels(512, make([]int, 512*2000), 2000)

		const objID = 7
		objtype.IconCache = datastruct.NewLruCache[*pix32.Pix32](10)
		objtype.IconCache.Put(objID, &pix32.Pix32{Pixels: []int{0xffffff}, Wi: 1, Hi: 1, OWi: 1, OHi: 1})

		child := &component.Component{
			Id: 1, Type: 2, Width: 1, Height: 1,
			InvSlotObjId: []int{objID + 1}, InvSlotObjCount: []int{1},
			InvSlotOffsetX: make([]int, 20), InvSlotOffsetY: make([]int, 20),
		}
		parent := &component.Component{
			Id: 0, Type: 0, Width: 200, Height: 200, Scroll: 500, ScrollPosition: tt.scroll,
			ChildID: []int{1}, ChildX: []int{0},
			// slotY = childY + y - scrollY, with y = 100.
			ChildY: []int{tt.slotY - 100 + tt.scroll},
		}
		component.Instances = []*component.Component{parent, child}

		c := NewClient()
		c.SceneDelta = tt.delta
		c.ObjDragArea, c.ObjDragSlot, c.ObjDragInterfaceID, c.ObjDragCycles = 1, 0, child.Id, 5
		c.ObjGrabX, c.ObjGrabY = 500, 1000
		c.MouseX, c.MouseY = 500, 1000+tt.dy

		c.DrawInterface(100, 0, parent, tt.scroll)

		if parent.ScrollPosition != tt.wantScroll || c.ObjGrabY != tt.wantGrabY || child.ScrollPosition != 0 {
			t.Errorf("slotY %d dy %d delta %d scroll %d: parent scroll %d, objGrabY %d, child scroll %d; Java %d, %d, 0",
				tt.slotY, tt.dy, tt.delta, tt.scroll, parent.ScrollPosition, c.ObjGrabY, child.ScrollPosition, tt.wantScroll, tt.wantGrabY)
		}
	}
}
