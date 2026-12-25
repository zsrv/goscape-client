package client

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// tryMoveMap builds the collision map the Java harness builds from mapSeed:
// one draw of the 32-bit LCG s = s*1103515245 + 12345 per cell, x-major.
func tryMoveMap(seed int32) [][]int {
	s := seed
	flags := make([][]int, 104)
	for x := range flags {
		flags[x] = make([]int, 104)
		for z := range flags[x] {
			s = s*1103515245 + 12345
			v := int(uint32(s)>>16) & 0xFF
			switch {
			case v < 150:
				flags[x][z] = 0
			case v < 190:
				flags[x][z] = 1 << (v & 7)
			case v < 200:
				flags[x][z] = 0x100
			case v < 210:
				flags[x][z] = 0x200000
			case v < 215:
				flags[x][z] = 0x20000
			default:
				flags[x][z] = v * 0x101
			}
		}
	}
	return flags
}

// TestTryMoveJavaRef replays the path finder and its outgoing packets
// (tryMove, client.java:7640-7832 @cc3781d: MOVE_GAMECLICK 181, MOVE_OPCLICK
// 93 and MOVE_MINIMAPCLICK 165 with their length byte, run flag, start
// coordinates and step deltas) against the reference.
//
// testdata/javaref_trymove.txt was produced by RUNNING the reference client
// class itself (tools/javaref/client225/TryMove.java: deob.client allocated
// without its constructor, 400 pseudo-random requests over 50 collision
// maps, JDK 25). Every line carries the request and what the Java returned,
// where it put the destination flag, tryMoveNearest, and the bytes it wrote.
func TestTryMoveJavaRef(t *testing.T) {
	f, err := os.Open("testdata/javaref_trymove.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	c := NewClient()
	c.LevelCollisionMap[0] = dash3d.NewCollisionMap(104, 104)
	c.SceneBaseTileX, c.SceneBaseTileZ = 3200, 3136
	c.Out = io.NewPacket(make([]byte, 5000))

	n := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#") {
			continue
		}
		in, want, _ := strings.Cut(line, " | ")
		var mapSeed int32
		var srcX, srcZ, dstX, dstZ, nearest, typ, a1, a7, a9, a10, a11, shift int
		if _, err := fmt.Sscan(in, &mapSeed, &srcX, &srcZ, &dstX, &dstZ, &nearest, &typ, &a1, &a7, &a9, &a10, &a11, &shift); err != nil {
			t.Fatalf("bad fixture line %q: %v", line, err)
		}
		c.LevelCollisionMap[0].Flags = tryMoveMap(mapSeed)
		c.LevelCollisionMap[0].Flags[srcX][srcZ] = 0
		c.ActionKey[5] = 0
		if n%5 == 0 {
			c.ActionKey[5] = 1
		}
		c.Out.Pos = 0
		c.Out.Random = io.NewIsaac([4]int{1, 2, 3, 4})
		c.FlagSceneTileX, c.FlagSceneTileZ, c.TryMoveNearest = -1, -1, 0

		ret := 0
		if c.TryMove(srcX, a1, nearest == 1, dstX, srcZ, typ, a7, dstZ, a9, a10, a11) {
			ret = 1
		}
		out := "-"
		if c.Out.Pos > 0 {
			out = hex.EncodeToString(c.Out.Data[:c.Out.Pos])
		}
		if got := fmt.Sprintf("%d %d %d %d %s", ret, c.FlagSceneTileX, c.FlagSceneTileZ, c.TryMoveNearest, out); got != want {
			t.Errorf("case %d (%s):\n got  %s\n Java %s", n, in, got, want)
		}
		n++
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if n != 400 {
		t.Fatalf("replayed %d cases, want 400", n)
	}
}
