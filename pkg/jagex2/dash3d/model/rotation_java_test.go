package model

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
)

// javaRotations is the output of the 245.2 Java Model (Model.java @176a85f,
// RUN under JDK 25): rotateX(angle) and applyTransform(2, {0}, a, b, c) on
// five vertices, three of them far enough from the origin that coordinate *
// sine passes 2^31 and Java keeps the wrapped value (Model.java:1202-1219,
// 1281-1282). Line formats:
//
//	rotx ANGLE x,y,z ...
//	anim2 A B C o=<the label origin applyTransform(0, {0}, 5, -7, 11) left> x,y,z ...
const javaRotations = `
rotx 0 100,-50,30 20000,30000,-25000 -32768,32767,32767 40000,5536,4464 1000000,-31616,7328
rotx 1 100,-51,29 20000,30076,-24908 -32768,32666,-32670 40000,5322,4278 1000000,-27046,13484
rotx 300 100,-55,-22 20000,-27476,8737 -32768,-6237,-19619 40000,-26502,-5365 1000000,-20101,28035
rotx 512 100,-30,-50 20000,24999,29999 -32768,-32767,32766 40000,-4463,5536 1000000,-7351,-31647
rotx 777 100,15,-57 20000,-4608,-26759 -32768,19214,-1280 40000,-4531,-26547 1000000,-28530,-26242
rotx 1500 100,35,46 20000,-28154,-27062 -32768,28955,29357 40000,10649,-13618 1000000,-7338,12536
rotx 2047 100,-50,30 20000,29922,-25092 -32768,-32670,32666 40000,5751,4646 1000000,29288,1216
anim2 1 0 0 o=205471,400536,-284429 100,386308,-272030 20000,416963,-296315 -32768,418312,-304034 40000,390196,-269088 1000000,390937,-280737
anim2 0 1 0 o=205471,400536,-284429 203750,-50,-257162 223029,30000,-282673 237231,32767,-289165 179818,-60000,-253729 183500,2000000,-273940
anim2 0 0 1 o=205471,400536,-284429 186941,398327,30 207573,427879,-25000 220425,431940,32767 225358,402952,70000 187034,407153,-1500000
anim2 37 91 200 o=205471,400536,-284429 213808,427706,-257288 181520,397517,-265166 226441,426324,-283722 212487,389426,-257584 204429,427276,-253697
anim2 659 8709 7573 o=205471,400536,-284429 190320,410598,-267724 219093,413938,-307378 197927,406754,-307540 185217,370901,-266885 230390,393503,-308350
anim2 -13313 9501 -12302 o=205471,400536,-284429 225183,419907,-272480 215849,388764,-296486 221254,374994,-313063 222868,378633,-263263 234560,374865,-270061
anim2 255 255 255 o=205471,400536,-284429 206045,395232,-261880 225829,425137,-287173 173217,428025,-296289 181771,403530,-258223 173341,416322,-254737
`

func rotationModel() *Model {
	pts := [][3]int{{100, -50, 30}, {20000, 30000, -25000}, {-32768, 32767, 32767}, {40000, -60000, 70000}, {1000000, 2000000, -1500000}}
	m := &Model{VertexCount: len(pts), LabelVertices: [][]int{{0, 1, 2, 3, 4}}}
	for _, p := range pts {
		m.VertexX = append(m.VertexX, p[0])
		m.VertexY = append(m.VertexY, p[1])
		m.VertexZ = append(m.VertexZ, p[2])
	}
	return m
}

func rotationDump(m *Model) string {
	var s strings.Builder
	for i := range m.VertexCount {
		fmt.Fprintf(&s, " %d,%d,%d", m.VertexX[i], m.VertexY[i], m.VertexZ[i])
	}
	return s.String()
}

// TestRotationsWrapLikeJavaInt: RotateX and ApplyTransform2 type 2 compute
// `a*sin + b*cos >> 16` in Java int. The port did it in 64 bits, so a vertex
// tens of thousands of units out was rotated to a different place.
func TestRotationsWrapLikeJavaInt(t *testing.T) {
	Reset()
	pix3d.Reset()
	t.Cleanup(func() {
		Reset()
		pix3d.Reset()
	})
	Reset() // rebind Sin / Cos to the fresh tables
	var got strings.Builder
	for _, ang := range []int{0, 1, 300, 512, 777, 1500, 2047} {
		m := rotationModel()
		m.RotateX(ang)
		fmt.Fprintf(&got, "rotx %d%s\n", ang, rotationDump(m))
	}
	for _, r := range [][3]int{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}, {37, 91, 200}, {659, 8709, 7573}, {-13313, 9501, -12302}, {255, 255, 255}} {
		m := rotationModel()
		m.ApplyTransform2(0, []int{0}, 5, -7, 11)
		ox, oy, oz := BaseX, BaseY, BaseZ
		m.ApplyTransform2(2, []int{0}, r[0], r[1], r[2])
		fmt.Fprintf(&got, "anim2 %d %d %d o=%d,%d,%d%s\n", r[0], r[1], r[2], ox, oy, oz, rotationDump(m))
	}
	want := strings.Split(strings.TrimSpace(javaRotations), "\n")
	have := strings.Split(strings.TrimSpace(got.String()), "\n")
	if len(have) != len(want) {
		t.Fatalf("%d lines, Java %d", len(have), len(want))
	}
	for i := range want {
		if have[i] != want[i] {
			t.Errorf("line %d:\n  go   %s\n  java %s", i+1, have[i], want[i])
		}
	}
}
