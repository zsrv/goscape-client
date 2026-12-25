package world3d

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestWorldMathJavaRef replays testdata/javaref_worldmath.txt, recorded by
// RUNNING World3D.pointInsideTriangle and World3D.mulLightness of the Java
// reference (tools/javaref/gfx/FuzzWorldMath.java @176a85f).
//
// pointInsideTriangle decides which tile a click on the ground lands on. Its edge
// products are 32-bit in Java and overflow once the tile triangle is a couple
// of hundred pixels across, so for the tiles nearest the camera Java often
// answers "outside" for a point that is inside (tiers 2-4 of the fixture);
// the port used to answer correctly instead.
func TestWorldMathJavaRef(t *testing.T) {
	f, err := os.Open("testdata/javaref_worldmath.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	w := &World3D{}
	n := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		op, want, ok := strings.Cut(line, " => ")
		if !ok {
			t.Fatalf("bad fixture line %q", line)
		}
		fields := strings.Fields(op)
		a := make([]int, len(fields)-1)
		for i, s := range fields[1:] {
			if a[i], err = strconv.Atoi(s); err != nil {
				t.Fatalf("bad fixture line %q: %v", line, err)
			}
		}
		var got string
		switch fields[0] {
		case "tri": // tier, then pointInsideTriangle's eight arguments
			got = strconv.FormatBool(w.PointInsideTriangle(a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8]))
		case "tab": // Java mulLightness(hsl, light); Go MulLightness(light, hsl)
			got = strconv.Itoa(w.MulLightness(a[1], a[0]))
		default:
			t.Fatalf("bad fixture line %q", line)
		}
		if got != want {
			t.Errorf("%s: Go %s, Java %s", op, got, want)
		}
		n++
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if n != 360 {
		t.Fatalf("replayed %d fixture lines, want 360", n)
	}
}
