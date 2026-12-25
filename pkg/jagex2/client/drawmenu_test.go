package client

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixfont"
)

// TestDrawMenuHoverJavaRef replays which option row drawMenu paints in the
// hover colour (Client.java:6764-6800 @01f1608). The mouse is translated
// into the menu's own area before the row test, and at this revision the
// areas start at (4,4), (553,205) and (17,357) (6779-6788); the Go port
// still subtracted rev-225's (8,11), (562,231), (22,375), so the highlight
// sat 4..18 pixels away from the pointer.
//
// testdata/javaref_menuhover.txt was produced by RUNNING the reference
// Client class's own drawMenu under JDK 25 with the same one-pixel stub
// font and the same menu as below, reading the hover colour back from the
// pixel buffer.
func TestDrawMenuHoverJavaRef(t *testing.T) {
	const w, h = 300, 200
	data := make([]int, w*h)
	pix2d.Reset()
	t.Cleanup(pix2d.Reset)

	c := NewClient()
	font := &pixfont.PixFont{
		CharMask:       make([][]int8, 94),
		CharMaskWidth:  make([]int, 94),
		CharMaskHeight: make([]int, 94),
		CharOffsetX:    make([]int, 94),
		CharOffsetY:    make([]int, 94),
		CharAdvance:    make([]int, 95),
		DrawWidth:      make([]int, 256),
		Height:         12,
	}
	for i := range 94 {
		font.CharMask[i] = []int8{1}
		font.CharMaskWidth[i], font.CharMaskHeight[i], font.CharAdvance[i] = 1, 1, 2
	}
	font.CharAdvance[94] = 2
	c.FontBold12 = font
	c.MenuX, c.MenuY, c.MenuWidth, c.MenuSize = 100, 50, 120, 3
	c.MenuHeight = 3*15 + 22
	c.MenuOption[0], c.MenuOption[1], c.MenuOption[2] = "A", "B", "C"

	f, err := os.Open("testdata/javaref_menuhover.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	rows, bad := 0, 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#") || line == "" {
			continue
		}
		var area, mx, my, want int
		if _, err := fmt.Sscan(line, &area, &mx, &my, &want); err != nil {
			t.Fatalf("bad row %q: %v", line, err)
		}
		rows++
		clear(data)
		pix2d.SetPixels(w, data, h)
		c.MenuArea, c.MouseX, c.MouseY = area, mx, my
		c.DrawMenu()
		got := -1
		for i := range c.MenuSize {
			optionY := (c.MenuSize-1-i)*15 + c.MenuY + 31
			for y := optionY - 13; y < optionY+3; y++ {
				for x := c.MenuX; x < c.MenuX+c.MenuWidth; x++ {
					if data[y*w+x] == 0xffff00 {
						got = i
					}
				}
			}
		}
		if got != want {
			if bad++; bad <= 10 {
				t.Errorf("area %d mouse (%d,%d): highlighted option %d, Java %d", area, mx, my, got, want)
			}
		}
	}
	if rows != 693 {
		t.Fatalf("replayed %d rows, want 693", rows)
	}
	if bad > 10 {
		t.Errorf("... and %d more rows differ", bad-10)
	}
}
