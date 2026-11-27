package pix3d

import (
	"math"
	"testing"
)

// TestColourTableJavaRef compares the whole HSL -> RGB colour table with the
// reference for nine brightness values. Expected hashes (h = h*31 + entry over
// the 65536 entries, as a Java int) come from RUNNING Pix3D.initColourTable's
// loop and gammaCorrect (Pix3D.java:271-331, 352-363 @32f3062), lifted with the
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

// TestJitterBrightness: Java computes (arg1 + Math.random()*0.03) - 0.015
// (Pix3D.java:272 @32f3062). Rows from RUNNING that expression
// (tools/javaref/followup/FloatTables.java) on draws for which adding the two
// jitter terms first — arg1 + (r*0.03 - 0.015) — rounds differently.
func TestJitterBrightness(t *testing.T) {
	for _, tc := range [][3]uint64{
		{0x3fe3333333333333, 0x3fd87d1309fc917a, 0x3fe3165b2a63c9dc},
		{0x3fe3333333333333, 0x3fe8a98c3cf8125d, 0x3fe375b9f796cd59},
		{0x3fe3333333333333, 0x3fe376c65f4ff9ea, 0x3fe34dcda19451bc},
		{0x3fe6666666666666, 0x3fc8f070ed4c7f9c, 0x3fe61b673f3840f4},
		{0x3fe6666666666666, 0x3fe672816ff05f3f, 0x3fe697ea487a6941},
		{0x3fe6666666666666, 0x3fea5d18d6c24c7c, 0x3fe6b5fe2f671be4},
		{0x3fe999999999999a, 0x3fc11f64e2002ba0, 0x3fe93f986fc666ba},
		{0x3fe999999999999a, 0x3fe8f22afb5c790a, 0x3fe9de4e16e69d3b},
		{0x3fe999999999999a, 0x3fd902fe5544ba8a, 0x3fe97ec3d0a39747},
		{0x3feccccccccccccd, 0x3fe09eb836046bf8, 0x3fecd18fc42e3670},
		{0x3feccccccccccccd, 0x3fe6a5b298a6fe7d, 0x3fecffd9d67fe3cb},
		{0x3feccccccccccccd, 0x3fe8660afe8af6b8, 0x3fed0d4d213c7d29},
	} {
		got := math.Float64bits(jitterBrightness(math.Float64frombits(tc[0]), math.Float64frombits(tc[1])))
		if got != tc[2] {
			t.Errorf("jitterBrightness(%#x, %#x) = %#x, Java %#x", tc[0], tc[1], got, tc[2])
		}
	}
}
