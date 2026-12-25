package client

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

// TestGetHeightMapYJavaRef replays getHeightmapY (Client.java:6486-6504
// @01f1608) for points inside and outside the 104x104 scene. This
// revision's Java returns 0 for a point whose tile is outside the scene
// (6490-6492); the Go port, carried over from rev-225 where the guard does
// not exist, indexed the height map with it and panicked.
//
// testdata/javaref_heightmap.txt was produced by RUNNING the reference
// Client class's own method (the class allocated without its constructor)
// under JDK 25 over the formula-filled height map built below.
func TestGetHeightMapYJavaRef(t *testing.T) {
	c := NewClient()
	c.LevelHeightMap = make([][][]int, 4)
	c.LevelTileFlags = make([][][]int8, 4)
	for l := range 4 {
		c.LevelHeightMap[l] = make([][]int, 105)
		c.LevelTileFlags[l] = make([][]int8, 104)
		for x := range 105 {
			c.LevelHeightMap[l][x] = make([]int, 105)
			if x < 104 {
				c.LevelTileFlags[l][x] = make([]int8, 104)
			}
			for z := range 105 {
				c.LevelHeightMap[l][x][z] = -((x*37 + z*91 + l*113) % 480) * 8
				if x < 104 && z < 104 && (x+2*z)%7 == 0 {
					c.LevelTileFlags[l][x][z] = 2
				}
			}
		}
	}

	f, err := os.Open("testdata/javaref_heightmap.txt")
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
		var level, x, z, want int
		if _, err := fmt.Sscan(line, &level, &x, &z, &want); err != nil {
			t.Fatalf("bad row %q: %v", line, err)
		}
		rows++
		got, panicked := func() (v int, p any) {
			defer func() { p = recover() }()
			return c.GetHeightMapY(level, x, z), nil
		}()
		if panicked != nil {
			t.Errorf("GetHeightMapY(level %d, x %d, z %d) panicked: %v; Java %d", level, x, z, panicked, want)
		} else if got != want {
			t.Errorf("GetHeightMapY(level %d, x %d, z %d) = %d, Java %d", level, x, z, got, want)
		}
	}
	if rows != 72 {
		t.Fatalf("replayed %d rows, want 72", rows)
	}
}
