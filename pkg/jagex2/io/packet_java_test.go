package io

import (
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
)

// javaPacketVectors is the output of the reference Packet class
// (jagex2/io/Packet.java @cc3781d), compiled unmodified and RUN under JDK 25
// by a small driver; goPacketVectors repeats the driver's calls on the Go
// port. Line formats:
//
//	w V HEX      p1 p2 ip2 p3 p4 ip4 of the int V, as written
//	r V ...      read back from that buffer: g1@0 g1b@0 g2@1 g2b@1 g3@5 g4@8 g4@12 g8@8
//	p8 V HEX N   p8 of the long V, as written, and g8 of it
//	smart HEX .. gsmart, pos after, gsmarts, pos after (both from pos 0)
//	bits ...     gBit over a fixed buffer with the widths listed in the driver, then the pos after accessBytes
//	             (bits3/bits4: gBit(32) runs over values with the top bit set)
//	pjstr U HEX  pjstr of the string whose UTF-8 bytes are U
//	gjstrraw ..  three gstrbyte calls: bytes and pos after each
//	psize A B    p1 p1 pdata(off 2, len 5) psize1, then gdata(3) into offset 4 of an 8-byte array
const javaPacketVectors = `
w 0 00000000000000000000000000000000
r 0 0 0 0 0 0 0 0 0
w 1 01000101000000010000000101000000
r 1 1 1 1 1 1 1 16777216 4311744512
w 127 7f007f7f0000007f0000007f7f000000
r 127 127 127 127 127 127 127 2130706432 547591553024
w 128 80008080000000800000008080000000
r 128 128 -128 128 128 128 128 -2147483648 551903297536
w 255 ff00ffff000000ff000000ffff000000
r 255 255 -1 255 255 255 255 -16777216 1099494850560
w 256 00010000010001000000010000010000
r 256 0 0 256 256 256 256 65536 1099511693312
w 32767 ff7fffff7f007fff00007fffff7f0000
r 32767 255 -1 32767 32767 32767 32767 -8454144 140737479901184
w 32768 00800000800080000000800000800000
r 32768 0 0 32768 -32768 32768 32768 8388608 140737496743936
w 65535 ffffffffff00ffff0000ffffffff0000
r 65535 255 -1 65535 -1 65535 65535 -65536 281474976645120
w 65536 00000000000100000001000000000100
r 65536 0 0 0 0 65536 65536 256 281474976710912
w 2147483647 ffffffffffffffff7fffffffffffff7f
r 2147483647 255 -1 65535 -1 16777215 2147483647 -129 9223372036854775679
w -2147483648 00000000000000008000000000000080
r -2147483648 0 0 0 0 0 -2147483648 128 -9223372036854775680
w -1 ffffffffffffffffffffffffffffffff
r -1 255 -1 65535 -1 16777215 -1 -1 -1
w -2 fefffefefffffffefffffffefeffffff
r -2 254 -2 65534 -2 16777214 -2 -16777217 -4311744513
w 305419896 78567878563456781234567878563412
r 305419896 120 120 22136 22136 3430008 305419896 2018915346 1311768466886636562
w -559038737 efbeefefbeadbeefdeadbeefefbeadde
r -559038737 239 -17 48879 -16657 11386607 -559038737 -272716322 -2401053088589894178
w 16711935 ff00ffff00ff00ff00ff00ffff00ff00
r 16711935 255 -1 255 255 16711935 16711935 -16711936 71777218556133120
p8 0 0000000000000000 0
p8 1 0000000000000001 1
p8 -1 ffffffffffffffff -1
p8 -9223372036854775808 8000000000000000 -9223372036854775808
p8 9223372036854775807 7fffffffffffffff 9223372036854775807
p8 81985529216486895 0123456789abcdef 81985529216486895
p8 -81985529216486896 fedcba9876543210 -81985529216486896
p8 4294967295 00000000ffffffff 4294967295
p8 -4294967296 ffffffff00000000 -4294967296
p8 2147483648 0000000080000000 2147483648
smart 0000 -64 1 0 1
smart 3f00 -1 1 63 1
smart 4000 0 1 64 1
smart 7f00 63 1 127 1
smart 8000 -16384 2 0 2
smart 8080 -16256 2 128 2
smart bfff -1 2 16383 2
smart c000 0 2 16384 2
smart ffff 16383 2 32767 2
bits 1 1 1 14 12 241 863 14340 0 0 1528 18641 46020 14018295 1140552426 1641631944 2 41 28 6 end=27
bits2 0 2 6 11 31 32 8 23 450 0 2 1 10 5 25 113 53 243 0 3 end=15
bits3 -559038737 -2147483648 -1 2147483647 1 -559038737 0 end=22
bits4 27 -709370384 31 -17 -32 end=17
pjstr  0a
pjstr 68656c6c6f 68656c6c6f0a
pjstr 612062 6120620a
pjstr c2a3313030 a33130300a
pjstr 636166c3a920c3bfc280 636166e920ff800a
pjstr 78c48079e282ac7a 780079ac7a0a
pjstr 61f09f988062 613d00620a
pjstr f0908080 00000a
gjstrraw 6869 3 a3ff80 7  8
psize 63050304050607 0000000003040500
`

func goPacketVectors() string {
	var sb strings.Builder
	unhex := func(s string) []byte {
		b, err := hex.DecodeString(s)
		if err != nil {
			panic(err)
		}
		return b
	}
	p := NewPacket(make([]byte, 200))
	for _, v32 := range []int32{0, 1, 127, 128, 255, 256, 32767, 32768, 65535, 65536, 0x7FFFFFFF, -0x80000000, -1, -2, 0x12345678, -559038737, 0x00FF00FF} {
		v := int(v32)
		p.Pos = 0
		p.P1(v)
		p.P2(v)
		p.IP2(v)
		p.P3(v)
		p.P4(v)
		p.IP4(v)
		fmt.Fprintf(&sb, "w %d %s\n", v, hex.EncodeToString(p.Data[:p.Pos]))
		p.Pos = 0
		g1 := p.G1()
		p.Pos = 0
		g1b := p.G1B()
		p.Pos = 1
		g2 := p.G2()
		p.Pos = 1
		g2b := p.G2B()
		p.Pos = 5
		g3 := p.G3()
		p.Pos = 8
		g4 := p.G4()
		p.Pos = 12
		g4i := p.G4()
		p.Pos = 8
		g8 := p.G8()
		fmt.Fprintf(&sb, "r %d %d %d %d %d %d %d %d %d\n", v, g1, g1b, g2, g2b, g3, g4, g4i, g8)
	}
	for _, v := range []int64{0, 1, -1, -9223372036854775808, 9223372036854775807, 0x0123456789ABCDEF, -81985529216486896, 0x00000000FFFFFFFF, -4294967296, 0x80000000} {
		p.Pos = 0
		p.P8(v)
		p.Pos = 0
		fmt.Fprintf(&sb, "p8 %d %s %d\n", v, hex.EncodeToString(p.Data[:8]), p.G8())
	}
	for _, s := range [][]byte{{0x00}, {0x3f}, {0x40}, {0x7f}, {0x80, 0x00}, {0x80, 0x80}, {0xbf, 0xff}, {0xc0, 0x00}, {0xff, 0xff}} {
		b := make([]byte, 2)
		copy(b, s)
		q := NewPacket(b)
		x := q.GSmart()
		xd := q.Pos
		q.Pos = 0
		y := q.GSmartS()
		yd := q.Pos
		fmt.Fprintf(&sb, "smart %s %d %d %d %d\n", hex.EncodeToString(b), x, xd, y, yd)
	}
	q := NewPacket(unhex("a5c33c5aff00817e123456789abcdef0fedcba9876543210a5c33c5aff00817e"))
	q.AccessBits()
	sb.WriteString("bits")
	for _, w := range []int{1, 2, 3, 5, 7, 8, 11, 14, 1, 1, 13, 16, 17, 24, 31, 32, 3, 9, 6, 5} {
		fmt.Fprintf(&sb, " %d", q.GBit(w))
	}
	q.AccessBytes()
	fmt.Fprintf(&sb, " end=%d\n", q.Pos)
	q.Pos = 3
	q.AccessBits()
	sb.WriteString("bits2")
	for i := range 20 {
		fmt.Fprintf(&sb, " %d", q.GBit(1+i%9))
	}
	q.AccessBytes()
	fmt.Fprintf(&sb, " end=%d\n", q.Pos)
	// 32-bit reads whose top bit is set, byte-aligned and not.
	q = NewPacket(unhex("deadbeef80000000ffffffff7fffffff01deadbeef00"))
	q.AccessBits()
	sb.WriteString("bits3")
	for range 4 {
		fmt.Fprintf(&sb, " %d", q.GBit(32))
	}
	fmt.Fprintf(&sb, " %d %d %d", q.GBit(8), q.GBit(32), q.GBit(3))
	q.AccessBytes()
	fmt.Fprintf(&sb, " end=%d\n", q.Pos)
	q.Pos = 0
	q.AccessBits()
	fmt.Fprintf(&sb, "bits4 %d", q.GBit(5))
	for range 4 {
		fmt.Fprintf(&sb, " %d", q.GBit(32))
	}
	q.AccessBytes()
	fmt.Fprintf(&sb, " end=%d\n", q.Pos)
	for _, s := range []string{"", "hello", "a b", "\u00a3100", "caf\u00e9 \u00ff\u0080", "x\u0100y\u20acz", "a\U0001F600b", "\U00010000"} {
		p.Pos = 0
		p.PJStr(s)
		fmt.Fprintf(&sb, "pjstr %s %s\n", hex.EncodeToString([]byte(s)), hex.EncodeToString(p.Data[:p.Pos]))
	}
	q = NewPacket(unhex("68690aa3ff800a0a41"))
	sb.WriteString("gjstrraw")
	for range 3 {
		raw := q.GStrByte()
		fmt.Fprintf(&sb, " %s %d", hex.EncodeToString(raw), q.Pos)
	}
	sb.WriteString("\n")
	p.Pos = 0
	p.P1(99)
	p.P1(0)
	start := p.Pos
	p.PData(unhex("0102030405060708"), 5, 2)
	p.PSize1(p.Pos - start)
	dst := make([]byte, 8)
	p.Pos = 2
	p.GData(3, 4, dst)
	fmt.Fprintf(&sb, "psize %s %s\n", hex.EncodeToString(p.Data[:p.Pos+2]), hex.EncodeToString(dst))
	return sb.String()
}

// TestPacketMatchesJavaVectors compares every primitive with the reference,
// line by line. The g4 columns are the ones that used to differ: Go's G4
// returned the unsigned value where Java's int is negative.
func TestPacketMatchesJavaVectors(t *testing.T) {
	want := strings.Split(strings.TrimSpace(javaPacketVectors), "\n")
	got := strings.Split(strings.TrimSpace(goPacketVectors()), "\n")
	if len(got) != len(want) {
		t.Fatalf("driver produced %d lines, Java produced %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d:\n  go   %s\n  java %s", i+1, got[i], want[i])
		}
	}
}

// TestAllocOtherTypeIsMax: Packet.alloc gives every type other than 0 and 1
// the 30000-byte buffer (Packet.java:72-78 @cc3781d; READ, not run — the
// client only ever asks for type 1).
func TestAllocOtherTypeIsMax(t *testing.T) {
	for typ, want := range map[int]int{0: 100, 1: 5000, 2: 30000, 3: 30000, -1: 30000} {
		p := Alloc(typ)
		if p == nil || len(p.Data) != want {
			t.Errorf("Alloc(%d): %v, Java allocates %d bytes", typ, p, want)
		}
	}
}
