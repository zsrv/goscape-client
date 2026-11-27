package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/component"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
)

// TestExecuteClientscript1JavaRef pins the interface-script interpreter
// (executeClientScript, Client.java:10345-10421 @176a85f) on scripts whose
// arithmetic leaves the 32-bit range. Java accumulates in an int:
//
//	var6 += this.varps[var5[var7++]];                    // wraps
//	var6 += this.varps[var5[var7++]] * 100 / 46875;      // the product wraps first
//	var6 += (var16 & 0x1 << var17) == 0 ? 0 : 1;         // shift count taken mod 32
//
// and the result feeds getIntString (Client.java:10314: "*" from 999999999
// up, so a wrapped negative total prints as a number) and the comparators
// of executeInterfaceScript (10318-10342).
//
// Every expected value was produced by RUNNING this revision's unmodified
// executeClientScript, getIntString and executeInterfaceScript on a
// reference Client under JDK 25 (tools/javaref/client245/Script.java).
func TestExecuteClientscript1JavaRef(t *testing.T) {
	prevInstances := component.Instances
	t.Cleanup(func() { component.Instances = prevInstances })

	c := NewClient()
	for i := range 21 {
		c.SkillExperience[i] = 200000000
		c.SkillLevel[i] = 99
		c.SkillBaseLevel[i] = 99
	}
	c.Varps[0] = 30000000
	c.Varps[1] = 2000000000
	c.Varps[2] = 2
	c.Varps[3] = -5
	c.Varps[4] = -2147483648
	c.Varps[5] = 21474837
	c.Energy = 2000000000
	c.WeightCarried = 2000000000
	c.LocalPlayer = playerentity.NewClientPlayer()
	c.LocalPlayer.CombatLevel = 126
	inv := component.NewComponent()
	inv.InvSlotObjId = []int{7, 7, 9}
	inv.InvSlotObjCount = []int{2147483647, 1, 5}
	component.Instances = []*component.Component{inv}

	tests := []struct {
		name         string
		script       []int
		want         int
		wantString   string
		wantLessThan bool // executeInterfaceScript with comparator 2, operand 0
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
		{"op10 once", []int{10, 0, 6, 0}, 999999999, "*", false},
		{"op10 twice", []int{10, 0, 6, 10, 0, 8, 0}, 1999999998, "*", false},
		{"op10 three times", []int{10, 0, 6, 10, 0, 8, 10, 0, 6, 0}, -1294967299, "-1294967299", true},
		{"op11 + op12", []int{11, 12, 0}, -294967296, "-294967296", true},
		{"op13 varp 2 bit 1", []int{13, 2, 1, 0}, 1, "1", false},
		{"op13 varp 2 bit 33", []int{13, 2, 33, 0}, 1, "1", false},
		{"op13 varp 2 bit 65", []int{13, 2, 65, 0}, 1, "1", false},
		{"op13 varp 2 bit -31", []int{13, 2, -31, 0}, 1, "1", false},
		{"op13 varp MIN bit 31", []int{13, 4, 31, 0}, 1, "1", false},
		{"op13 varp MIN bit 63", []int{13, 4, 63, 0}, 1, "1", false},
		{"op13 varp -5 bit 40", []int{13, 3, 40, 0}, 1, "1", false},
		{"op9 total level + op8 combat", []int{9, 8, 0}, 2007, "2007", false},
		{"op6 level xp", []int{6, 0, 0}, 14391160, "14391160", false},
		{"runs off the end", []int{5, 1}, -1, "-1", true},
		{"bad varp index", []int{5, 5000, 0}, -1, "-1", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comp := component.NewComponent()
			comp.Scripts = [][]int{tt.script}
			comp.ScriptComparator = []int{2}
			comp.ScriptOperand = []int{0}
			got := c.ExecuteClientscript1(comp, 0)
			if got != tt.want {
				t.Errorf("ExecuteClientscript1 = %d, Java %d", got, tt.want)
			}
			if s := c.GetIntString(got); s != tt.wantString {
				t.Errorf("GetIntString = %q, Java %q", s, tt.wantString)
			}
			if lt := c.ExecuteInterfaceScript(comp); lt != tt.wantLessThan {
				t.Errorf("ExecuteInterfaceScript(value < 0) = %t, Java %t", lt, tt.wantLessThan)
			}
			// Java: out of range script index: -2
			if got := c.ExecuteClientscript1(comp, 1); got != -2 {
				t.Errorf("script index past the table = %d, Java -2", got)
			}
		})
	}
}
