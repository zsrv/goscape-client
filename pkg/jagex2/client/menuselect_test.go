package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/component"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/objtype"
)

// TestUseMenuOptionSelectRedrawsSidebar: at this revision selecting an
// inventory obj ("Use", action 188) and selecting a spell (action 930) both
// set redrawSidebar (Client.java:10091, 10167 @01f1608) — the sidebar is no
// longer redrawn every frame, and the white outline of the selected item is
// drawn by it. The Go port, carried over from rev-225 where neither
// assignment exists, left the flag alone, so the selection only showed once
// something else repainted the sidebar.
//
// Expected values were produced by RUNNING the reference Client class's own
// useMenuOption (class allocated without its constructor) under JDK 25.
func TestUseMenuOptionSelectRedrawsSidebar(t *testing.T) {
	prevInst, prevCache := component.Instances, objtype.Cache
	t.Cleanup(func() { component.Instances, objtype.Cache = prevInst, prevCache })

	objtype.Cache = make([]*objtype.ObjType, 10)
	for i := range objtype.Cache {
		objtype.Cache[i] = objtype.NewObjType()
		objtype.Cache[i].Index = -1
	}
	objtype.Cache[0].Index, objtype.Cache[0].Name = 7, "Bucket"

	t.Run("use obj", func(t *testing.T) {
		c := NewClient()
		c.SpellSelected, c.SelectedTab = 1, 5
		c.MenuAction[0], c.MenuParamA[0], c.MenuParamB[0], c.MenuParamC[0] = 188, 7, 3, 149
		c.UseMenuOption(0)
		// Java: objSelected=1 spellSelected=0 redrawSidebar=true redrawSideicons=false
		// selectedTab=5 objSelectedSlot=3 objSelectedInterface=149 objInterface=7 objSelectedName=Bucket
		if c.ObjSelected != 1 || c.SpellSelected != 0 || !c.RedrawSidebar || c.RedrawSideIcons || c.SelectedTab != 5 ||
			c.ObjSelectedSlot != 3 || c.ObjSelectedInterface != 149 || c.ObjInterface != 7 || c.ObjSelectedName != "Bucket" {
			t.Errorf("objSelected=%d spellSelected=%d redrawSidebar=%t redrawSideicons=%t selectedTab=%d slot=%d interface=%d obj=%d name=%q",
				c.ObjSelected, c.SpellSelected, c.RedrawSidebar, c.RedrawSideIcons, c.SelectedTab, c.ObjSelectedSlot, c.ObjSelectedInterface, c.ObjInterface, c.ObjSelectedName)
		}
	})

	for _, tt := range []struct {
		mask          int
		wantSideIcons bool
		wantTab       int
	}{{4, false, 5}, {16, true, 3}} {
		t.Run("select spell", func(t *testing.T) {
			component.Instances = []*component.Component{nil, {ActionVerb: "Cast on", Action: "@gre@Wind Strike", ActionTarget: tt.mask}}
			c := NewClient()
			c.ObjSelected, c.SelectedTab = 1, 5
			c.MenuAction[0], c.MenuParamC[0] = 930, 1
			c.UseMenuOption(0)
			// Java: objSelected=0 spellSelected=1 redrawSidebar=true activeSpellId=1
			// spellCaption=Cast @gre@Wind Strike on; mask 16 also selects tab 3.
			if c.ObjSelected != 0 || c.SpellSelected != 1 || !c.RedrawSidebar || c.RedrawSideIcons != tt.wantSideIcons || c.SelectedTab != tt.wantTab ||
				c.ActiveSpellID != 1 || c.ActiveSpellFlags != tt.mask || c.SpellCaption != "Cast @gre@Wind Strike on" {
				t.Errorf("mask %d: objSelected=%d spellSelected=%d redrawSidebar=%t redrawSideicons=%t selectedTab=%d spell=%d flags=%d caption=%q",
					tt.mask, c.ObjSelected, c.SpellSelected, c.RedrawSidebar, c.RedrawSideIcons, c.SelectedTab, c.ActiveSpellID, c.ActiveSpellFlags, c.SpellCaption)
			}
		})
	}
}
