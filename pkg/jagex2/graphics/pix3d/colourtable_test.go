package pix3d

import (
	"math"
	"testing"
)

// TestColourTableJavaRef compares the whole HSL -> RGB colour table with the
// reference for nine brightness values. Expected hashes (h = h*31 + entry over
// the 65536 entries, as a Java int) come from RUNNING Pix3D.initColourTable's
// loop and gammaCorrect (Pix3D.java:252-314, 330-342 @176a85f), lifted with the
// Math.random() jitter removed (tools/javaref/followup/ColourTable.java,
// JDK 25; the driver also checks its gammaCorrect against the real class).
func TestColourTableJavaRef(t *testing.T) {
	saved := ColourTable
	t.Cleanup(func() { ColourTable = saved })
	ColourTable = make([]int, 65536)

	for _, tc := range []struct {
		brightness uint64
		want       int32
	}{
		{0x3fe3333333333333, -267802627}, // 0.6
		{0x3fe6666666666666, 574107794},  // 0.7
		{0x3fe999999999999a, 1402937682}, // 0.8
		{0x3feccccccccccccd, 1960762503}, // 0.9
		{0x3fe2b851eb851eb9, 778578801},
		{0x3fe3ae147ae147ad, -1492787519},
		{0x3fe9663b90e38c43, 871547773},
		{0x3fed3f94770e2369, -331202915},
		{0x3ff0000000000000, 457466408}, // 1.0: no gamma, the HSL -> RGB arithmetic alone
	} {
		b := math.Float64frombits(tc.brightness)
		InitColourTableDeterministic(b)
		var h int32
		for _, v := range ColourTable {
			h = h*31 + int32(v)
		}
		if h != tc.want {
			t.Errorf("brightness %v: colour table hash %d, Java %d", b, h, tc.want)
		}
	}
}

// TestJitterBrightness: at this revision Java computes
// arg1 + (Math.random()*0.03 - 0.015) (Pix3D.java:253 @176a85f) — the jitter
// terms first, then the brightness; rev-274's Java has no parentheses. Rows
// from RUNNING that expression (tools/javaref/followup/FloatTables.java,
// JDK 25): draws for which the other order rounds differently, and draws for
// which a fused multiply-subtract of r*0.03 - 0.015 would (the Go compiler
// fuses it on arm64 and GOAMD64=v3 unless the product is converted).
func TestJitterBrightness(t *testing.T) {
	for _, tc := range []struct {
		kind       string
		b, r, want uint64
	}{
		{"jitter", 0x3fe3333333333333, 0x3fd87d1309fc917a, 0x3fe3165b2a63c9dd},
		{"jitter", 0x3fe3333333333333, 0x3fe8a98c3cf8125d, 0x3fe375b9f796cd5a},
		{"jitter", 0x3fe3333333333333, 0x3fe376c65f4ff9ea, 0x3fe34dcda19451bd},
		{"fused", 0x3fe3333333333333, 0x3fe1ef4c1a8a9a5d, 0x3fe3420f1546b7d4},
		{"fused", 0x3fe3333333333333, 0x3fe299eb27479f85, 0x3fe3472d7460de62},
		{"jitter", 0x3fe6666666666666, 0x3fb1c58471ee43b0, 0x3fe5fc94a81b7418},
		{"jitter", 0x3fe6666666666666, 0x3fe88b3dd658321b, 0x3fe6a8046a4534b4},
		{"jitter", 0x3fe6666666666666, 0x3fecf9b05a2e6b48, 0x3fe6ca0cf877270f},
		{"fused", 0x3fe6666666666666, 0x3fe8d3a258f25b1f, 0x3fe6aa3063f2ca6a},
		{"fused", 0x3fe6666666666666, 0x3fe762cbf40bd1b9, 0x3fe69f1fb7f61d54},
		{"jitter", 0x3fe999999999999a, 0x3fe1275a0b7da615, 0x3fe9a275e6bea644},
		{"jitter", 0x3fe999999999999a, 0x3fe6614297629dcc, 0x3fe9ca9909a95bc7},
		{"jitter", 0x3fe999999999999a, 0x3fe2ee1d9e036484, 0x3fe9b01a7d0f7638},
		{"fused", 0x3fe999999999999a, 0x3fe5cf8ffda254c1, 0x3fe9c63a1468b5be},
		{"fused", 0x3fe999999999999a, 0x3feee25b56bf7234, 0x3fea0be923e1e744},
		{"jitter", 0x3feccccccccccccd, 0x3fe378733b8aa7a0, 0x3fece77418d38508},
		{"jitter", 0x3feccccccccccccd, 0x3fbaae7fa294aba0, 0x3fec6b88cc731e16},
		{"jitter", 0x3feccccccccccccd, 0x3fed7fa818564fae, 0x3fed34783e2b8ca2},
		{"fused", 0x3feccccccccccccd, 0x3feeef73a26f8988, 0x3fed3f80e8b68bce},
		{"fused", 0x3feccccccccccccd, 0x3fee5994ac9730fb, 0x3fed3b01e6752cfe},
	} {
		got := math.Float64bits(jitterBrightness(math.Float64frombits(tc.b), math.Float64frombits(tc.r)))
		if got != tc.want {
			t.Errorf("%s: jitterBrightness(%#x, %#x) = %#x, Java %#x", tc.kind, tc.b, tc.r, got, tc.want)
		}
	}
}
