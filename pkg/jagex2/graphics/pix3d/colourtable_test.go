package pix3d

import (
	"math"
	"testing"
)

// TestColourTableJavaRef compares the whole HSL -> RGB colour table with the
// reference for nine brightness values. Expected hashes (h = h*31 + entry over
// the 65536 entries, as a Java int) come from RUNNING Pix3D.setBrightness's
// loop and setGamma (Pix3D.java:254-316, 333-345 @cc3781d), lifted with the
// Math.random() jitter removed (tools/javaref/followup/ColourTable.java,
// JDK 25).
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

// TestJitterBrightness: Java computes arg1 + (Math.random()*0.03 - 0.015)
// (Pix3D.java:255 @cc3781d), the product rounded before the subtraction. Rows
// from RUNNING that expression (tools/javaref/followup/FloatTables.java) on
// draws for which a fused multiply-subtract — what the Go compiler emits on
// arm64 and GOAMD64=v3 without the conversion — rounds differently.
func TestJitterBrightness(t *testing.T) {
	for _, tc := range [][3]uint64{
		{0x3fe3333333333333, 0x3fe1ef4c1a8a9a5d, 0x3fe3420f1546b7d4},
		{0x3fe3333333333333, 0x3fe299eb27479f85, 0x3fe3472d7460de62},
		{0x3fe3333333333333, 0x3fe1c81e7046cb43, 0x3fe340e23172c38a},
		{0x3fe6666666666666, 0x3fe8d3a258f25b1f, 0x3fe6aa3063f2ca6a},
		{0x3fe6666666666666, 0x3fe762cbf40bd1b9, 0x3fe69f1fb7f61d54},
		{0x3fe6666666666666, 0x3fe5cf8ffda254c1, 0x3fe69306e135828a},
		{0x3fe999999999999a, 0x3feee25b56bf7234, 0x3fea0be923e1e744},
		{0x3fe999999999999a, 0x3fe66680cddf2c87, 0x3fe9cac14ddb2cdc},
		{0x3fe999999999999a, 0x3fd0e930e79018de, 0x3fe95fa869df99fa},
		{0x3feccccccccccccd, 0x3fee5994ac9730fb, 0x3fed3b01e6752cfe},
		{0x3feccccccccccccd, 0x3fea7dee0c85f613, 0x3fed1d60bdd0d1a0},
		{0x3feccccccccccccd, 0x3fea2999a56b16c3, 0x3fed1ad916e1eec4},
	} {
		got := math.Float64bits(jitterBrightness(math.Float64frombits(tc[0]), math.Float64frombits(tc[1])))
		if got != tc[2] {
			t.Errorf("jitterBrightness(%#x, %#x) = %#x, Java %#x", tc[0], tc[1], got, tc[2])
		}
	}
}
