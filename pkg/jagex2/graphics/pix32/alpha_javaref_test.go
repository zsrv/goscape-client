package pix32

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

// TestTransPlotJavaRef replays testdata/javaref_alpha.txt: single pixels
// blended by the reference Pix32.copyPixelsAlpha (Pix32.java:424-439 @cc3781d,
// RUN by tools/javaref/followup/BlendRun.java). The blend's 32-bit sum reaches
// bit 31 whenever the red term is large, and Java's arithmetic `>> 8` then
// sign-extends: the stored pixel has its top byte set (a negative int).
func TestTransPlotJavaRef(t *testing.T) {
	f, err := os.Open("testdata/javaref_alpha.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	p := &Pix32{}
	n, negative := 0, 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var alpha, src, dst, want int
		if _, err := fmt.Sscanf(sc.Text(), "alpha %d %d %d %d", &alpha, &src, &dst, &want); err != nil {
			t.Fatalf("bad fixture line %q: %v", sc.Text(), err)
		}
		out := []int{dst}
		p.TransPlot(0, []int{src}, alpha, 1, out, 0, 1, 0, 0)
		if out[0] != want {
			t.Errorf("alpha %d src %#x dst %#x: Go %d, Java %d", alpha, src, dst, out[0], want)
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
