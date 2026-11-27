package client

import (
	"math"
	"testing"
)

// TestCamShakeOffset pins the camera-shake arithmetic to the reference on
// inputs that sit on a rounding boundary. The rows come from RUNNING the Java
// expression (Client.java:2710 @32f3062; tools/javaref/followup/CamShake.java,
// JDK 25), which searched for random draws where the reference's
// (random*A + sin*ran) - axis truncates differently from
//
//	order: (random*A - axis) + sin*ran — the order this port used to have;
//	fmaA:  fma(random, A, sin*ran) - axis;
//	fmaB:  fma(sin, ran, random*A) - axis — what a compiler that fuses
//	       multiply-adds (arm64, GOAMD64=v3) may make of the expression.
//
// sin is Java's Math.sin of the row's argument, checked against Go's so that
// a row cannot fail for an unrelated reason.
func TestCamShakeOffset(t *testing.T) {
	for _, tc := range []struct {
		kind                  string
		rBits                 uint64
		axis, cycle, amp, ran int
		want                  int
		sinBits               uint64
	}{
		{"fmaA", 0x3fa4301cad592d7e, 10, 31, 40, 5, -10, 0xbfc5328482d0d624},
		{"order", 0x3fa4301cad592d7f, 10, 31, 40, 5, -9, 0xbfc5328482d0d624},
		{"order", 0x3fdae789ae0cabc7, 10, 31, 40, 5, -2, 0xbfc5328482d0d624},
		{"fmaA", 0x3fe2060dfb989f08, 10, 31, 40, 5, 0, 0xbfc5328482d0d624},
		{"fmaA", 0x3feeaf81f5e09933, 1, 5, 100, 3, -1, 0xbfeeaf81f5e09933},
		{"order", 0x3f542834b1325191, 25, 113, 7, 40, 15, 0x3feff3265e68a31e},
		{"order", 0x3f542834b1325192, 25, 113, 7, 40, 15, 0x3feff3265e68a31e},
		{"fmaA", 0x3f9556975f27392d, 25, 113, 7, 40, 16, 0x3feff3265e68a31e},
		{"fmaB", 0x3fe53e6daa39079a, 6, 2, 250, 9, -6, 0xbfeeaf81f5e09933},
		{"fmaA", 0x3fea2abc6f25565f, 6, 2, 250, 9, -4, 0xbfeeaf81f5e09933},
		{"fmaA", 0x3feef7a7dcccec84, 2, 19, 60, 2, 0, 0xbfed6b23a8004f4a},
	} {
		if got := math.Float64bits(math.Sin(float64(tc.cycle) * (float64(tc.amp) / 100.0))); got != tc.sinBits {
			t.Errorf("%s axis=%d cycle=%d amp=%d: math.Sin bits %#x, Java Math.sin %#x", tc.kind, tc.axis, tc.cycle, tc.amp, got, tc.sinBits)
			continue
		}
		r := math.Float64frombits(tc.rBits)
		if got := camShakeOffset(r, tc.axis, tc.cycle, tc.amp, tc.ran); got != tc.want {
			t.Errorf("%s: camShakeOffset(%#x, %d, %d, %d, %d) = %d, Java %d", tc.kind, tc.rBits, tc.axis, tc.cycle, tc.amp, tc.ran, got, tc.want)
		}
	}
}
