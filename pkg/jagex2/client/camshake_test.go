package client

import (
	"math"
	"testing"
)

// TestCamShakeOffset pins the camera-shake arithmetic to this revision's
// reference on inputs that sit on a rounding boundary. The rows come from
// RUNNING the Java expression (Client.java:5901 @01f1608, the line lifted
// verbatim, JDK 25), which searched for random draws where the reference's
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
		if got := math.Float64bits(math.Sin(float64(tc.speed) / 100.0 * float64(tc.cycle))); got != tc.sinBits {
			t.Errorf("%s jitter=%d cycle=%d speed=%d: math.Sin bits %#x, Java Math.sin %#x", tc.kind, tc.jitter, tc.cycle, tc.speed, got, tc.sinBits)
			continue
		}
		r := math.Float64frombits(tc.rBits)
		if got := camShakeOffset(r, tc.jitter, tc.cycle, tc.speed, tc.scal); got != tc.want {
			t.Errorf("%s: camShakeOffset(%#x, %d, %d, %d, %d) = %d, Java %d", tc.kind, tc.rBits, tc.jitter, tc.cycle, tc.speed, tc.scal, got, tc.want)
		}
	}
}
