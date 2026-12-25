package client

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// TestHandleTabInputJavaRef replays handleTabInput (Client.java:4210-4283
// @01f1608) for a click on every x in 530..769 along the two tab rows. At
// this revision the fourteen hit-box tests form one if / else-if chain, so
// where two boxes overlap (e.g. x 569..573 belongs to tabs 0 and 1) the
// FIRST tab wins; the Go port had kept rev-225's fourteen separate ifs, in
// which the last one wins.
//
// testdata/javaref_tabinput.txt was produced by RUNNING the reference
// Client class's own method under JDK 25.
func TestHandleTabInputJavaRef(t *testing.T) {
	prev := CycleLogic1
	t.Cleanup(func() { CycleLogic1 = prev })

	c := NewClient()
	c.Out = io.NewPacket(make([]byte, 5000))
	c.Out.Random = io.NewIsaac([4]int{1, 2, 3, 4})

	f, err := os.Open("testdata/javaref_tabinput.txt")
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
		fields := strings.Fields(line)
		var pass, y int
		_, _ = fmt.Sscan(fields[0], &pass)
		_, _ = fmt.Sscan(fields[1], &y)
		for i := range c.TabInterfaceID {
			c.TabInterfaceID[i] = 0
		}
		if pass == 1 {
			c.TabInterfaceID[1], c.TabInterfaceID[8] = -1, -1
		}
		rows++
		x := 530
		for _, run := range fields[2:] {
			var want, n int
			if _, err := fmt.Sscanf(run, "%d*%d", &want, &n); err != nil {
				t.Fatalf("bad run %q: %v", run, err)
			}
			for range n {
				c.Out.Pos = 0
				c.SelectedTab = 99
				c.MouseClickButton, c.MouseClickX, c.MouseClickY = 1, x, y
				c.HandleTabInput()
				if c.SelectedTab != want {
					t.Errorf("pass %d click (%d,%d): SelectedTab = %d, Java %d", pass, x, y, c.SelectedTab, want)
				}
				x++
			}
		}
		if x != 770 {
			t.Fatalf("row %q covers x up to %d, want 770", line, x)
		}
	}
	if rows != 30 {
		t.Fatalf("replayed %d rows, want 30", rows)
	}
}
