package client

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/component"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
)

// TestExecuteClientscriptJavaRef replays executeClientScript
// (Client.java:10966-11036 @01f1608), the evaluator behind interface
// conditions and the %1..%5 text substitutions. Its register is a Java int:
// the running sum wraps at 32 bits (three "has obj" terms of 999999999, or a
// dozen 200M skill experiences, go negative), and op 7's `varp * 100 /
// 46875` multiplies in 32 bits before dividing. The Go port summed in a
// 64-bit int and never wrapped.
//
// testdata/javaref_clientscript.txt was produced by RUNNING the reference
// Client class's own method (class allocated without its constructor) under
// JDK 25 over 33 hand-written and 367 generated scripts, with the state
// rebuilt below.
func TestExecuteClientscriptJavaRef(t *testing.T) {
	prevInst := component.Instances
	t.Cleanup(func() { component.Instances = prevInst })

	c := NewClient()
	for i := range 50 {
		c.SkillLevel[i] = i*7 + 1
		c.SkillBaseLevel[i] = (i*5)%99 + 1
		c.SkillExperience[i] = 200000000 - i
	}
	copy(c.Varps, []int{2147483647, -2147483648, 50000000, 46875, -1, 21474837, 1073741824, 0})
	c.Energy, c.WeightCarried = 10000, -32768
	c.LocalPlayer = playerentity.NewClientPlayer()
	c.LocalPlayer.CombatLevel = 126
	component.Instances = []*component.Component{nil, {
		InvSlotObjId:    []int{5, 6, 5, 0},
		InvSlotObjCount: []int{2147483647, 10, 2147483647, 3},
	}}
	com := &component.Component{}

	f, err := os.Open("testdata/javaref_clientscript.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	rows := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#") || line == "" {
			continue
		}
		lhs, rhs, _ := strings.Cut(line, " => ")
		want, err := strconv.Atoi(rhs)
		if err != nil {
			t.Fatalf("bad row %q: %v", line, err)
		}
		var script []int
		for _, s := range strings.Fields(lhs) {
			v, _ := strconv.Atoi(s)
			script = append(script, v)
		}
		rows++
		com.Scripts = [][]int{script}
		if got := c.ExecuteClientscript1(com, 0); got != want {
			t.Errorf("script %v = %d, Java %d", script, got, want)
		}
	}
	if rows != 400 {
		t.Fatalf("replayed %d rows, want 400", rows)
	}

	// Java: "scriptId 1 of 1 => -2", "scripts null => -2".
	com.Scripts = [][]int{{8, 0}}
	if got := c.ExecuteClientscript1(com, 1); got != -2 {
		t.Errorf("script id past the table = %d, Java -2", got)
	}
	com.Scripts = nil
	if got := c.ExecuteClientscript1(com, 0); got != -2 {
		t.Errorf("no scripts = %d, Java -2", got)
	}
}
