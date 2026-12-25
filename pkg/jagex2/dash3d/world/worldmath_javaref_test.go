package world

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestWorldMathJavaRef replays testdata/javaref_worldmath.txt, recorded by
// RUNNING World.insideTriangle and World.getTable of the Java reference
// (tools/javaref/gfx/FuzzWorldMath.java @32f3062).
//
// insideTriangle decides which tile a click on the ground lands on. Its edge
// products are 32-bit in Java and overflow once the tile triangle is a couple
// of hundred pixels across, so for the tiles nearest the camera Java often
// answers "outside" for a point that is inside (tiers 2-4 of the fixture);
// the port used to answer correctly instead.
//
// The "occ" lines run calcOcclude and occluded as renderAll does, for one
// occluder on a full-size (104-tile) scene, 24 points each: 60 with the camera
// 150-1400 units up, 240 with it 1400-65535 up, 240 with it 55000-65535 up,
// 33-45 units from the occluder's plane and points up to 7000 units away. In
// the last group slope times distance passes 2^31 in Java
// (World.java:2143-2146 @32f3062) and not in Go, but the wrapped band lies
// millions of units from any height in a scene, so both answer "not
// occluded"; a differing answer needs a point some 8400 units (66 tiles) past
// the plane, and nothing tested is more than 25 tiles plus a loc's width from
// the camera. The Go products are therefore left unnarrowed.
func TestWorldMathJavaRef(t *testing.T) {
	f, err := os.Open("testdata/javaref_worldmath.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	w := &World{}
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
		case "tri": // tier, then insideTriangle's eight arguments
			got = strconv.FormatBool(w.PointInsideTriangle(a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8]))
		case "tab": // Java getTable(hsl, light); Go MulLightness(light, hsl)
			got = strconv.Itoa(w.MulLightness(a[1], a[0]))
		case "occ":
			got = refOcclude(w, a)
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
	if n != 900 {
		t.Fatalf("replayed %d fixture lines, want 900", n)
	}
}

// refOcclude replays an "occ" line: one occluder in ClientBuild's shapes on a
// full-size scene with every tile in view, calcOcclude, then occluded for 24
// points. a is tier, type, a, lo, hi, y0, y1, cx, cy, cz and the points; the
// result is the active count, the occluder's mode and six deltas, and one 0/1
// per point.
func refOcclude(w *World, a []int) string {
	typ, at, lo, hi, y0, y1 := a[1], a[2], a[3], a[4], a[5], a[6]
	LevelOccluderCount[0] = 0
	// AddOccluder(maxZ, minX, maxY, type, maxX, level, minY, minZ)
	switch typ {
	case 1:
		AddOccluder(hi*128+128, at*128, y1, 1, at*128, 0, y0, lo*128)
	case 2:
		AddOccluder(at*128, lo*128, y1, 2, hi*128+128, 0, y0, at*128)
	default:
		AddOccluder(hi*128+128, lo*128, y0, 4, hi*128+128, 0, y0, lo*128)
	}
	MaxLevel = 0
	EyeX, EyeY, EyeZ = a[7], a[8], a[9]
	EyeTileX, EyeTileZ = EyeX/128, EyeZ/128
	VisibilityMap = make([][]bool, 51)
	for i := range VisibilityMap {
		VisibilityMap[i] = slices.Repeat([]bool{true}, 51)
	}
	w.UpdateActiveOccluders()
	var res strings.Builder
	for k := 10; k+2 < len(a); k += 3 {
		if w.Occluded(a[k], a[k+1], a[k+2]) {
			res.WriteByte('1')
		} else {
			res.WriteByte('0')
		}
	}
	o := LevelOccluders[0][0]
	return fmt.Sprintf("%d %d %d,%d,%d,%d,%d,%d %s", ActiveOccluderCount, o.Mode, o.MinDeltaX, o.MaxDeltaX, o.MinDeltaZ, o.MaxDeltaZ, o.MinDeltaY, o.MaxDeltaY, res.String())
}
