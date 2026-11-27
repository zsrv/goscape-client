package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/iftype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/objtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/varbittype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
)

// TestGetIfVarJavaRef pins the interface-script interpreter (getIfVar,
// Client.java:9783-9909 @2e62978) on scripts whose arithmetic leaves the
// 32-bit range. Java evaluates in ints:
//
//	var9 += var11.linkObjCount[var13];             // op 4, wraps
//	var9 = this.varps[var4[var6++]] * 100 / 46875; // op 7, the product wraps first
//	var5 += var9; var5 -= var9; var5 /= var9; var5 *= var9;
//
// and the result feeds getIntString (9751-9753: "*" from 999999999 up, so a
// wrapped negative total prints as a number) and the comparators of
// getIfActive (9756-9780), which decide a component's active state, colour
// and text.
//
// Every expected value was produced by RUNNING the unmodified rev-254
// reference Client (getIfVar, getIntString, getIfActive on a Client
// allocated without its constructor; tools/javaref/followup/Script.java,
// JDK 25). wantActive is getIfActive with comparator 2 and operand 0, i.e.
// "value < 0".
func TestGetIfVarJavaRef(t *testing.T) {
	prevList, prevCache, prevCount, prevVarbits, prevMembers := iftype.List, objtype.Cache, objtype.Count, varbittype.List, MembersWorld
	t.Cleanup(func() {
		iftype.List, objtype.Cache, objtype.Count, varbittype.List, MembersWorld = prevList, prevCache, prevCount, prevVarbits, prevMembers
	})

	c := NewClient()
	for i := range 25 {
		c.SkillExperience[i] = 200000000
		c.SkillLevel[i] = 99
		c.SkillBaseLevel[i] = 99
	}
	copy(c.Varps, []int{30000000, 2000000000, 2, -5, -2147483648, 21474837, 7, 65536, 3})
	c.Energy = 2000000000
	c.WeightCarried = 2000000000
	c.LocalPlayer = playerentity.NewClientPlayer()
	c.LocalPlayer.CombatLevel = 126
	c.LocalPlayer.X, c.LocalPlayer.Z = 384, 640
	c.SceneBaseTileX, c.SceneBaseTileZ = 3200, 3400
	iftype.List = []*iftype.IfType{{InvSlotObjId: []int{7, 7, 9}, InvSlotObjCount: []int{2147483647, 1, 5}}}
	// objtype.Get returns a cached definition when its Index matches, so the
	// 10-slot cache stands in for obj.dat: objs 6..9, non-members.
	objtype.Count = 100
	objtype.Cache = make([]*objtype.ObjType, 10)
	for i := range objtype.Cache {
		objtype.Cache[i] = objtype.NewObjType()
		if i < 4 {
			objtype.Cache[i].Index = 6 + i
		}
	}
	MembersWorld = true
	varbittype.List = []*varbittype.VarBitType{{BaseVar: 3, StartBit: 0, EndBit: 31}, {BaseVar: 6, StartBit: 2, EndBit: 5}}

	tests := []struct {
		name       string
		script     []int
		want       int
		wantString string
		wantActive bool
	}{
		{"op7 varp 30000000", []int{7, 0, 0}, -27625, "-27625", true},
		{"op7 varp 21474837", []int{7, 5, 0}, -45812, "-45812", true},
		{"op7 varp -5", []int{7, 3, 0}, 0, "0", false},
		{"op7 varp MIN", []int{7, 4, 0}, 0, "0", false},
		{"op5 varp 2e9 twice", []int{5, 1, 5, 1, 0}, -294967296, "-294967296", true},
		{"op5 varp 2e9 three times", []int{5, 1, 5, 1, 5, 1, 0}, 1705032704, "*", false},
		{"op3 xp of 11 skills", []int{3, 0, 3, 1, 3, 2, 3, 3, 3, 4, 3, 5, 3, 6, 3, 7, 3, 8, 3, 9, 3, 10, 0}, -2094967296, "-2094967296", true},
		{"op3 xp of 10 skills", []int{3, 0, 3, 1, 3, 2, 3, 3, 3, 4, 3, 5, 3, 6, 3, 7, 3, 8, 3, 9, 0}, 2000000000, "*", false},
		{"op4 inv count of obj 6", []int{4, 0, 6, 0}, -2147483648, "-2147483648", true},
		{"op4 inv count of obj 8", []int{4, 0, 8, 0}, 5, "5", false},
		{"op4 obj 6 then halve", []int{4, 0, 6, 16, 20, 2, 0}, -1073741824, "-1073741824", true},
		{"op10 once", []int{10, 0, 6, 0}, 999999999, "*", false},
		{"op10 twice", []int{10, 0, 6, 10, 0, 8, 0}, 1999999998, "*", false},
		{"op10 three times", []int{10, 0, 6, 10, 0, 8, 10, 0, 6, 0}, -1294967299, "-1294967299", true},
		{"op11 + op12", []int{11, 12, 0}, -294967296, "-294967296", true},
		{"sum wraps then divide by 2", []int{5, 1, 5, 1, 16, 20, 2, 0}, -147483648, "-147483648", true},
		{"sum wraps then times 3", []int{5, 1, 5, 1, 17, 20, 3, 0}, -884901888, "-884901888", true},
		{"2e9 times 2e9", []int{5, 1, 17, 5, 1, 0}, -1651507200, "-1651507200", true},
		{"65536 times 65536", []int{5, 7, 17, 5, 7, 0}, 0, "0", false},
		{"minus 2e9 minus 2e9", []int{15, 5, 1, 15, 5, 1, 0}, 294967296, "294967296", false},
		{"MIN divided by -1", []int{5, 4, 16, 20, -1, 0}, -2147483648, "-2147483648", true},
		{"MIN minus 1", []int{5, 4, 15, 20, 1, 0}, 2147483647, "*", false},
		{"divide by zero is skipped", []int{20, 9, 16, 20, 0, 0}, 9, "9", false},
		{"-7 divided by 2", []int{20, -7, 16, 20, 2, 0}, -3, "-3", true},
		{"op13 varp 2 bit 1", []int{13, 2, 1, 0}, 1, "1", false},
		{"op13 varp 2 bit 33", []int{13, 2, 33, 0}, 1, "1", false},
		{"op13 varp 2 bit 65", []int{13, 2, 65, 0}, 1, "1", false},
		{"op13 varp 2 bit -31", []int{13, 2, -31, 0}, 1, "1", false},
		{"op13 varp MIN bit 31", []int{13, 4, 31, 0}, 1, "1", false},
		{"op13 varp MIN bit 63", []int{13, 4, 63, 0}, 1, "1", false},
		{"op13 varp -5 bit 40", []int{13, 3, 40, 0}, 1, "1", false},
		{"op14 full-width varbit of -5", []int{14, 0, 0}, -5, "-5", true},
		{"op14 bits 2..5 of 7", []int{14, 1, 0}, 1, "1", false},
		{"op9 total level + op8 combat", []int{9, 8, 0}, 2007, "2007", false},
		{"op6 level xp", []int{6, 0, 0}, 14391160, "14391160", false},
		{"op18 + op19 world tile", []int{18, 19, 0}, 6608, "6608", false},
		{"runs off the end", []int{5, 1}, -1, "-1", true},
		{"bad varp index", []int{5, 5000, 0}, -1, "-1", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comp := &iftype.IfType{Scripts: [][]int{tt.script}, ScriptComparator: []int{2}, ScriptOperand: []int{0}}
			got := c.GetIfVar(0, comp)
			if got != tt.want {
				t.Errorf("GetIfVar = %d, Java %d", got, tt.want)
			}
			if s := c.GetIntString(got); s != tt.wantString {
				t.Errorf("GetIntString = %q, Java %q", s, tt.wantString)
			}
			if active := c.GetIfActive(comp); active != tt.wantActive {
				t.Errorf("GetIfActive(value < 0) = %t, Java %t", active, tt.wantActive)
			}
			// Java: "out of range script index: -2"
			if got := c.GetIfVar(1, comp); got != -2 {
				t.Errorf("script index past the table = %d, Java -2", got)
			}
		})
	}
}
