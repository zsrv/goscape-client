//go:build !js

package main

import (
	"image/color"
	"testing"
)

func TestPlainStripsColourTags(t *testing.T) {
	for in, want := range map[string]string{
		"Walk here":                        "Walk here",
		"Talk-to @yel@Shop keeper":         "Talk-to Shop keeper",
		"Attack @yel@Rat@gr2@ (level-1)":   "Attack Rat (level-1)",
		"Use @lre@Axe@whi@ with @cya@Tree": "Use Axe with Tree",
		"mail me @ home":                   "mail me @ home",
		"@":                                "@",
	} {
		if got := plain(in); got != want {
			t.Errorf("plain(%q) = %q, want %q", in, got, want)
		}
	}
}

// The frame is what the GLFW backend would show: each quad at its place, cut
// at the edges of the window, and the last one drawn on top.
func TestBackendComposesFrame(t *testing.T) {
	b := newBackend(4, 3)
	solid := func(w, h int, v byte) *texture {
		tx := b.NewTexture(w, h).(*texture)
		pix := make([]byte, w*h*4)
		for i := range pix {
			pix[i] = v
		}
		b.UploadTexture(tx, pix)
		return tx
	}
	b.BeginFrame()
	b.Blit(solid(3, 3, 10), -1, -1)
	b.Blit(solid(2, 2, 20), 1, 1)
	b.Blit(solid(9, 1, 30), 3, 2)
	b.Blit(solid(1, 1, 40), 4, 0)
	b.EndFrame()
	want := [3][4]byte{{10, 10, 0, 0}, {10, 20, 20, 0}, {0, 20, 20, 30}}
	for y := range 3 {
		for x := range 4 {
			v := want[y][x]
			c := color.RGBA{v, v, v, v}
			if v == 0 {
				c = color.RGBA{A: 255} // cleared
			}
			if got := b.frame.RGBAAt(x, y); got != c {
				t.Errorf("pixel %d,%d = %v, want %v", x, y, got, c)
			}
		}
	}
}
