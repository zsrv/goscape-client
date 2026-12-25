package pixfont

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

// TestDrawMaskAlphaJavaRef replays testdata/javaref_mask.txt: single pixels
// blended by the reference PixFont.drawMaskAlpha (PixFont.java:363-380
// @cc3781d, RUN by tools/javaref/followup/BlendRun.java). Both blend sums are
// 32-bit ints in Java: they reach bit 31 for a strong red, and the arithmetic
// `>> 8` then sign-extends into the top byte of the stored pixel.
func TestDrawMaskAlphaJavaRef(t *testing.T) {
	f, err := os.Open("testdata/javaref_mask.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	p := &PixFont{}
	n, negative := 0, 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var alpha, colour, dst, want int
		if _, err := fmt.Sscanf(sc.Text(), "mask %d %d %d %d", &alpha, &colour, &dst, &want); err != nil {
			t.Fatalf("bad fixture line %q: %v", sc.Text(), err)
		}
		out := []int{dst}
		p.DrawMaskAlpha(1, 0, 1, out, []int8{1}, alpha, 0, 0, 0, colour)
		if out[0] != want {
			t.Errorf("alpha %d colour %#x dst %#x: Go %d, Java %d", alpha, colour, dst, out[0], want)
		}
		if want < 0 {
			negative++
		}
		n++
	}
	if n != 490 || negative == 0 {
		t.Fatalf("replayed %d rows (want 490), %d with the top byte set (want some)", n, negative)
	}
}
