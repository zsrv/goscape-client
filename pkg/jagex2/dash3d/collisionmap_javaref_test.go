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
// script on m and returns what the harness prints for it. The arguments are in
// the Java methods' order, which the Go methods share at this revision.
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
	case "new": // CollisionMap(sizeX, sizeZ)
		*m = NewCollisionMap(n(1), n(2))
		c = *m
	case "reset":
		c.Reset()
	case "addwall": // addWall(angle, z, x, blockrange, shape)
		c.AddWall(n(1), n(2), n(3), b(4), n(5))
	case "delwall": // delWall(blockrange, angle, x, z, shape)
		c.DelWall(b(1), n(2), n(3), n(4), n(5))
	case "addloc": // addLoc(angle, sizeZ, sizeX, x, z, blockrange)
		c.AddLoc(n(1), n(2), n(3), n(4), n(5), b(6))
	case "delloc": // delLoc(z, x, angle, sizeX, blockrange, sizeZ)
		c.DelLoc(n(1), n(2), n(3), n(4), b(5), n(6))
	case "setblocked": // setBlocked(z, x)
		c.SetBlocked(n(1), n(2))
	case "removeblocked":
		c.RemoveBlocked(n(1), n(2))
	case "addcmap": // addCMap(x, z, flag)
		c.AddCMap(n(1), n(2), n(3))
	case "remcmap": // remCMap(z, x, flag)
		c.RemCMap(n(1), n(2), n(3))
	case "testwall": // testWall(angle, dstZ, shape, srcZ, dstX, srcX)
		return strconv.FormatBool(c.TestWall(n(1), n(2), n(3), n(4), n(5), n(6)))
	case "testwdecor": // testWDecor(angle, shape, srcX, dstX, srcZ, dstZ)
		return strconv.FormatBool(c.TestWDecor(n(1), n(2), n(3), n(4), n(5), n(6)))
	case "testloc": // testLoc(srcZ, sizeZ, srcX, dstX, mask, dstZ, sizeX)
		return strconv.FormatBool(c.TestLoc(n(1), n(2), n(3), n(4), n(5), n(6), n(7)))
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
// RUNNING the Java CollisionMap (@cc3781d): 25 non-square maps with random
// wall, loc and ground edits (every angle and shape, block-range on and off,
// positions on and over the map edge) and testWall / testWDecor / testLoc
// queries. After every edit the whole flag grid must hash the same.
func TestCollisionMapJavaRef(t *testing.T) {
	const want = 1166
	ops, bad := refCollisionReplay(t, "testdata/javaref_collision.txt")
	if ops != want || bad != 0 {
		t.Fatalf("replayed %d operations (want %d), %d differ", ops, want, bad)
	}
}
