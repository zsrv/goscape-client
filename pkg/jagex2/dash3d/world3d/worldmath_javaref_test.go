package world3d

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
)

// TestWorldMathJavaRef replays testdata/javaref_worldmath.txt, recorded by
// RUNNING World3D.pointInsideTriangle and World3D.mulLightness of the Java
// reference (tools/javaref/gfx/FuzzWorldMath.java @cc3781d).
//
// pointInsideTriangle decides which tile a click on the ground lands on. Its edge
// products are 32-bit in Java and overflow once the tile triangle is a couple
// of hundred pixels across, so for the tiles nearest the camera Java often
// answers "outside" for a point that is inside (tiers 2-4 of the fixture);
// the port used to answer correctly instead.
//
// The "occ" lines run updateActiveOccluders and occluded as draw() does, for
// one occluder on a full-size (104-tile) scene: 60 with the camera 150-1400
// units up, 240 with it 1400-65535 units up, 24 points each. The slopes are
// largest there (a height difference of tens of thousands over a distance of
// a few dozen units), but slope times distance stays inside an int for every
// point within the 25 tiles that are drawn.
//
// The "vis" line is World3D.init with the client's own arguments: a hash of
// each of the eight pitch steps' 32 visibility maps.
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
		case "tab": // hsl, light; mulLightness(light, hsl)
			got = strconv.Itoa(w.MulLightness(a[1], a[0]))
		case "occ":
			got = refOcclude(w, a)
		case "vis": // far, width, height, near; the client's call (client.java:6211-6218)
			dist := make([]int, 9)
			for i := range dist {
				angle := i*32 + 128 + 15
				dist[i] = ((angle*3 + 600) * pix3d.SinTable[angle]) >> 16
			}
			Init(dist, a[0], a[1], a[2], a[3])
			var hs []string
			for p := range 8 {
				h := int32(17)
				for y := range 32 {
					for x := range 51 {
						for z := range 51 {
							h *= 31
							if VisibilityMatrix[p][y][x][z] {
								h++
							}
						}
					}
				}
				hs = append(hs, strconv.Itoa(int(h)))
			}
			got = strings.Join(hs, ",")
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
	if n != 661 {
		t.Fatalf("replayed %d fixture lines, want 661", n)
	}
}

// refOcclude replays an "occ" line: one occluder in World.build's shapes on a
// full-size scene with every tile in view, updateActiveOccluders, then
// occluded for 24 points. a is tier, type, a, lo, hi, y0, y1, eyeX, eyeY, eyeZ
// and the points; the result is the active count, the occluder's mode and six
// deltas, and one 0/1 per point.
func refOcclude(w *World3D, a []int) string {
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
	TopLevel = 0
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
