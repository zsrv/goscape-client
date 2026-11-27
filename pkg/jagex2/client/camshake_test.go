package client

import (
	"math"
	"testing"
)

// TestCamShakeOffset pins the camera-shake arithmetic to this revision's
// reference on inputs that sit on a rounding boundary. The rows come from
// RUNNING the Java expression (client.java:2075 @cc3781d, lifted verbatim,
// JDK 25), which searched for random draws where the reference's
// (random*A - jitter) + sin*scale truncates differently from
//
//	order274: (random*A + sin*scale) - jitter — the order of rev-274's Java,
//	          which is NOT this revision's;
//	fmaA:     fma(random, A, -jitter) + sin*scale;
//	fmaB:     fma(sin, scale, random*A - jitter);
//	fmaAB:    both — what a compiler that fuses multiply-adds (arm64,
//	          GOAMD64=v3) may make of the expression.
//
// sin is Java's Math.sin of the row's argument, checked against Go's so that
// a row cannot fail for an unrelated reason.
func TestCamShakeOffset(t *testing.T) {
	for _, tc := range []struct {
		kind                       string
		rBits                      uint64
		jitter, cycle, speed, scal int
		want                       int
		sinBits                    uint64
	}{
		{"order274", 0x3fa4301cad592d7f, 10, 31, 40, 5, -10, 0xbfc5328482d0d624},
		{"fmaA fmaAB", 0x3fb648d162dd59cc, 10, 31, 40, 5, -8, 0xbfc5328482d0d624},
		{"order274 fmaA fmaAB", 0x3fdae789ae0cabc7, 10, 31, 40, 5, -1, 0xbfc5328482d0d624},
		{"order274", 0x3f542834b1325191, 25, 113, 7, 40, 14, 0x3feff3265e68a31e},
		{"order274", 0x3f542834b1325192, 25, 113, 7, 40, 14, 0x3feff3265e68a31e},
		{"fmaA fmaB fmaAB", 0x3f542834b1325232, 25, 113, 7, 40, 15, 0x3feff3265e68a31e},
		{"fmaB fmaAB", 0x3f542834b1325233, 25, 113, 7, 40, 15, 0x3feff3265e68a31e},
		{"fmaA", 0x3f9556975f273937, 25, 113, 7, 40, 16, 0x3feff3265e68a31e},
		{"fmaB fmaAB", 0x3fe0521ee54cb8d5, 6, 2, 250, 9, -8, 0xbfeeaf81f5e09933},
		{"fmaB fmaAB", 0x3fe53e6daa39079a, 6, 2, 250, 9, -6, 0xbfeeaf81f5e09933},
		{"fmaA fmaAB", 0x3feef7a7dcccec84, 2, 19, 60, 2, 0, 0xbfed6b23a8004f4a},
	} {
		if got := math.Float64bits(math.Sin(float64(tc.cycle) * (float64(tc.speed) / 100.0))); got != tc.sinBits {
			t.Errorf("%s jitter=%d cycle=%d speed=%d: math.Sin bits %#x, Java Math.sin %#x", tc.kind, tc.jitter, tc.cycle, tc.speed, got, tc.sinBits)
			continue
		}
		r := math.Float64frombits(tc.rBits)
		if got := camShakeOffset(r, tc.jitter, tc.cycle, tc.speed, tc.scal); got != tc.want {
			t.Errorf("%s: camShakeOffset(%#x, %d, %d, %d, %d) = %d, Java %d", tc.kind, tc.rBits, tc.jitter, tc.cycle, tc.speed, tc.scal, got, tc.want)
		}
	}
}

// TestLevelExperienceJavaRef: the experience table built in the client's
// static initialiser (client.java:10629-10635 @cc3781d). Expected values from
// RUNNING that loop, lifted verbatim, under JDK 25.
func TestLevelExperienceJavaRef(t *testing.T) {
	want := [99]int{83, 174, 276, 388, 512, 650, 801, 969, 1154, 1358, 1584, 1833, 2107, 2411, 2746, 3115, 3523, 3973, 4470, 5018, 5624, 6291, 7028, 7842, 8740, 9730, 10824, 12031, 13363, 14833, 16456, 18247, 20224, 22406, 24815, 27473, 30408, 33648, 37224, 41171, 45529, 50339, 55649, 61512, 67983, 75127, 83014, 91721, 101333, 111945, 123660, 136594, 150872, 166636, 184040, 203254, 224466, 247886, 273742, 302288, 333804, 368599, 407015, 449428, 496254, 547953, 605032, 668051, 737627, 814445, 899257, 992895, 1096278, 1210421, 1336443, 1475581, 1629200, 1798808, 1986068, 2192818, 2421087, 2673114, 2951373, 3258594, 3597792, 3972294, 4385776, 4842295, 5346332, 5902831, 6517253, 7195629, 7944614, 8771558, 9684577, 10692629, 11805606, 13034431, 14391160}
	for i, w := range want {
		if LevelExperience[i] != w {
			t.Errorf("LevelExperience[%d] = %d, Java %d", i, LevelExperience[i], w)
		}
	}
}
