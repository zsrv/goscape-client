package model

import (
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/vertexnormal"
)

// javaLightWrap is the output of tools/javaref/followup/LightWrap.java: the
// unmodified Model.applyLighting and Model.mulColourLightness
// (Model.java:1503-1572 @01f1608) with normals and scalars large enough that
// Java's int arithmetic wraps.
const javaLightWrap = `light 1000 2000 3000 3 64 850 -50 -10 -50 4660 ~ => 4610
light 77208900 -21429501 6243643 1 64 1431655766 -50 -10 -50 4660 ~ => 4634
light -31822038 19562214 -14977023 2 64 1431655766 -50 -10 -50 4660 ~ => 4633
light 8296896 11029821 65294964 1 64 1431655766 -50 -10 -50 23167 ~ => 23103
light 18391395 -50672497 -59784811 5 64 715827883 -50 -10 -50 3669 0 => 3627
light -11119693 1287755 84400409 2 64 715827883 -50 -10 -50 3669 0 => 3626
light 53209756 226967 74704351 3 64 715827883 -50 -10 -50 3669 0 => 3626
light 50000000 0 0 1 64 1 -50 -10 -50 3 2 => 0
light 300 -400 500 65536 64 65536 -50 -10 -50 4660 ~ => EXC:DIV
mul 4660 60 0 => 4632
mul 23104 40000000 0 => 23042
mul 23167 33818641 0 => 23042
mul 23104 -33818641 0 => 23166
mul 23104 1073741884 0 => 23070
mul 4660 1073741884 0 => 4632
mul 4660 2147483647 0 => 4610
mul 7 40000000 2 => 0
mul 7 -5 2 => 127`

// TestLightingWrapsLikeJavaInt pins the 32-bit arithmetic of applyLighting —
// the dot product of the normal with the light, the divisor `w *
// attenuation` (which can wrap to 0: Java throws, and so must Go), their
// quotient plus the ambient — and of mulColourLightness's `(hsl & 0x7F) *
// scalar`. The cache's models stay far below these magnitudes; the expected
// values come from RUNNING the reference methods.
func TestLightingWrapsLikeJavaInt(t *testing.T) {
	for line := range strings.SplitSeq(javaLightWrap, "\n") {
		in, want, _ := strings.Cut(line, " => ")
		f := strings.Fields(in)
		n := func(i int) int {
			v, err := strconv.Atoi(f[i])
			if err != nil {
				t.Fatalf("bad field %q in %q", f[i], line)
			}
			return v
		}
		var got string
		switch f[0] {
		case "mul":
			got = strconv.Itoa(MulColourLightness(n(1), n(2), n(3)))
		case "light":
			m := &Model{
				FaceCount:   1,
				FaceVertexA: []int{0}, FaceVertexB: []int{0}, FaceVertexC: []int{0},
				FaceColour:  []int{n(10)},
				FaceColourA: make([]int, 1), FaceColourB: make([]int, 1), FaceColourC: make([]int, 1),
				VertexNormal: []vertexnormal.VertexNormal{{X: n(1), Y: n(2), Z: n(3), W: n(4)}},
			}
			if f[11] != "~" {
				m.FaceInfo = []int{n(11)}
			}
			func() {
				defer func() {
					if r := recover(); r != nil {
						if e, ok := r.(runtime.Error); ok && strings.Contains(e.Error(), "divide") {
							got = "EXC:DIV"
							return
						}
						panic(r)
					}
				}()
				m.ApplyLighting(n(5), n(6), n(7), n(8), n(9))
				got = strconv.Itoa(m.FaceColourA[0])
			}()
		}
		if got != want {
			t.Errorf("%s: Go %s, Java %s", in, got, want)
		}
	}
}
