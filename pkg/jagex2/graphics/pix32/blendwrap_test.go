package pix32

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
)

// TestDrawAlphaWrapsLikeJavaInt pins the alpha blend of transPlot
// (Pix32.java:367 @01f1608): the sum is a Java int, and the arithmetic >> 8
// sign-extends it, so a blended pixel whose red term reaches bit 31 is stored
// with its top byte set. The expected pixels were taken by RUNNING the
// unmodified Pix32.transPlotSprite (tools/javaref/followup/BlendWrap.java) on
// a one-pixel frame.
func TestDrawAlphaWrapsLikeJavaInt(t *testing.T) {
	pix2d.Reset()
	t.Cleanup(pix2d.Reset)
	buf := make([]int, 1)
	pix2d.SetPixels(1, buf, 1)
	for _, c := range []struct{ src, dst, alpha, want int }{
		{16711680, 16777215, 128, -32897},
		{16711680, 0, 256, -65536},
		{8388608, 8388608, 128, -8388608},
		{8323072, 8323327, 128, 8323199},
		{16777215, 16777215, 255, -1},
		{1193046, 16702650, 1, -140359},
		{65280, 255, 200, 50999},
		{16777215, 0, 0, 0},
		{16777215, -15584170, 64, 5072512},
		{-8388608, 8453888, 77, -8343040},
	} {
		p := NewPix321(1, 1)
		p.Pixels[0] = c.src
		buf[0] = c.dst
		p.DrawAlpha(c.alpha, 0, 0)
		if buf[0] != c.want {
			t.Errorf("src %#x over %#x at alpha %d = %d, Java stores %d", c.src, c.dst, c.alpha, buf[0], c.want)
		}
	}
}
