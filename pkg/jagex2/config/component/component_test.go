package component

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// buildDataArchive returns a Jagfile whose single "data" entry yields payload
// verbatim. Real archives are bzip2-compressed (and the repo has no bzip2
// encoder), so the struct is populated directly with Unpacked=true — that path
// in Jagfile.Read does a plain copy out of Buffer (no decompression).
func buildDataArchive(payload []byte) *io.Jagfile {
	// Java: Jagfile.read hashes the upper-cased entry name; "DATA" must match.
	hash := int32(0)
	for _, ch := range "DATA" {
		hash = hash*61 + ch - 32
	}
	return &io.Jagfile{
		Buffer:           payload,
		FileCount:        1,
		FileHash:         []int{int(hash)},
		FileUnpackedSize: []int{len(payload)},
		FilePackedSize:   []int{len(payload)},
		FileOffset:       []int{0},
		Unpacked:         true,
	}
}

// colourPayload encodes four components whose colours have the top bit set:
// id 0 is a type-4 text (all three colours), id 1 a type-3 rectangle, id 2 a
// type-7 inventory text and id 3 a type-1 component (colour only). buttonType
// 0 keeps Unpack's inner loop running, so no trailing option string follows.
func colourPayload() []byte {
	p := io.NewPacket(make([]byte, 256))
	header := func(id, typ int) {
		p.P2(id)
		p.P1(typ)
		p.P1(0) // buttonType
		p.P2(0) // clientCode
		p.P2(1) // width
		p.P2(1) // height
		p.P1(0) // overLayer
		p.P1(0) // scriptComparator count
		p.P1(0) // scripts count
	}
	p.P2(4) // component count
	header(0, 4)
	p.P1(0) // center
	p.P1(0) // font
	p.P1(0) // shadowed
	p.PJStr("a")
	p.PJStr("b")
	p.P4(0xFFFFFFFF)
	p.P4(0x80000000)
	p.P4(0xFF00FF00)
	header(1, 3)
	p.P1(1) // fill
	p.P4(0xC0FFEE00)
	p.P4(0x00FFFFFF)
	p.P4(0x80000001)
	header(2, 7)
	p.P1(0) // center
	p.P1(0) // font
	p.P1(0) // shadowed
	p.P4(0xDEADBEEF)
	p.P2(0) // marginX
	p.P2(0) // marginY
	p.P1(0) // interactable
	for range 5 {
		p.PJStr("")
	}
	header(3, 1)
	p.P2(0) // unusedShort1
	p.P1(0) // unusedBoolean1
	p.P1(0) // center
	p.P1(0) // font
	p.P1(0) // shadowed
	p.P4(0x87654321)
	return p.Data[:p.Pos]
}

// TestUnpackColoursAreSigned covers the g4() colour reads of Component.unpack
// (Component.java:314-318,366 @cc3781d): Java stores them in int fields, so a
// value with the top bit set is negative. Expected values were taken by
// RUNNING jagex2.config.Component.unpack (JDK 25) over the same bytes.
func TestUnpackColoursAreSigned(t *testing.T) {
	Unpack(nil, nil, buildDataArchive(colourPayload()))
	want := [][3]int{
		{-1, -2147483648, -16711936},
		{-1056969216, 16777215, -2147483647},
		{-559038737, 0, 0},
		{-2023406815, 0, 0},
	}
	for id, w := range want {
		com := Instances[id]
		got := [3]int{com.Colour, com.ActiveColour, com.OverColour}
		if got != w {
			t.Errorf("component %d colours = %v, Java %v", id, got, w)
		}
	}
}
