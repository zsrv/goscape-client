package dash3d

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

// refCollisionRun performs one line of a tools/javaref/gfx/FuzzCollision.java
// script on m (the arguments are in the Java methods' order) and returns what
// the harness prints for it.
func refCollisionRun(t *testing.T, m **CollisionMap, f []string) (res string) {
	defer func() {
		if r := recover(); r != nil {
			res = "EXC:IDX"
		}
	}()
	n := func(i int) int {
		v, err := strconv.Atoi(f[i])
		if err != nil {
			t.Fatalf("bad script field %q in %v", f[i], f)
		}
		return v
	}
	b := func(i int) bool { return f[i] == "true" }
	c := *m
	switch f[0] {
	case "new": // Java CollisionMap(sizeZ, sizeX); Go NewCollisionMap(x, z)
		*m = NewCollisionMap(n(2), n(1))
		c = *m
	case "reset":
		c.Reset()
	case "addwall": // script angle, shape, blockrange, z, x
		c.AddWall(n(1), n(4), n(5), b(3), n(2))
	case "delwall": // script shape, blockrange, angle, z, x
		c.DelWall(b(2), n(3), n(5), n(4), n(1))
	case "addloc": // script sizeX, x, sizeZ, z, angle, blockrange; 245.2 adds a dummy flag
		c.AddLoc(n(4), n(5), n(1), n(3), b(6), n(2), false)
	case "delloc": // script sizeX, x, z, angle, blockrange, sizeZ
		c.DelLoc(n(3), n(2), n(4), n(1), b(5), n(6))
	case "blockground": // Java setBlocked(x, z)
		c.SetBlocked(n(2), n(1))
	case "unblockground":
		c.RemoveBlocked(n(2), n(1))
	case "addcmap":
		c.AddCMap(n(1), n(2), n(3))
	case "remcmap": // script z, flag, x
		c.RemCMap(n(1), n(3), n(2))
	case "testwall": // script srcX, angle, dstX, dstZ, shape, srcZ
		return strconv.FormatBool(c.TestWall(n(2), n(4), n(5), n(6), n(3), n(1)))
	case "testwdecor": // script dstX, dstZ, srcX, shape, angle, srcZ
		return strconv.FormatBool(c.TestWDecor(n(5), n(4), n(3), n(1), n(6), n(2)))
	case "testloc": // script dstX, sizeX, mask, dstZ, srcZ, srcX, sizeZ
		return strconv.FormatBool(c.TestLoc(n(5), n(7), n(6), n(1), n(3), n(4), n(2)))
	default:
		t.Fatalf("unknown script operation %q", f[0])
	}
	h := int32(17)
	for _, col := range c.Flags {
		h = h*31 + int32(len(col))
		for _, v := range col {
			h = h*31 + int32(v)
		}
	}
	return fmt.Sprintf("%d,%d,%d", c.SizeX, c.SizeZ, h)
}

func refCollisionReplay(t *testing.T, path string) (ops, bad int) {
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var m *CollisionMap
	cur, skip := "", false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		op, want, ok := strings.Cut(line, " => ")
		if !ok {
			t.Fatalf("bad script line %q", line)
		}
		fields := strings.Fields(op)
		if fields[0] != cur {
			cur, skip = fields[0], false
		}
		if skip {
			continue
		}
		ops++
		if got := refCollisionRun(t, &m, fields[1:]); got != want {
			bad++
			skip = true
			if bad <= 10 {
				t.Errorf("%s: Go %s, Java %s", op, got, want)
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return ops, bad
}

// TestCollisionMapJavaRef replays testdata/javaref_collision.txt, recorded by
// RUNNING the Java CollisionMap (@176a85f): 25 non-square maps with random
// wall, loc and ground edits (every angle and shape, block-range on and off,
// positions on and over the map edge) and testWall / testWDecor / testLoc
// queries. After every edit the whole flag grid must hash the same.
func TestCollisionMapJavaRef(t *testing.T) {
	ops, bad := refCollisionReplay(t, "testdata/javaref_collision.txt")
	if ops != 993 || bad != 0 {
		t.Fatalf("replayed %d operations (want %d), %d differ", ops, 993, bad)
	}
}
