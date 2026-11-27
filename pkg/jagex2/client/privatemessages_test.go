package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixfont"
)

// TestDrawPrivateMessagesToLineUsesStrippedSender: drawPrivateMessages
// strips a leading @cr1@ / @cr2@ crown tag from the sender into a local and
// draws every line from that local — the "To <sender>: <text>" line (type
// 6) included (Client.java:6632-6642, 6680-6681 @01f1608). The Go port drew
// the "To" line from the raw MessageSender[i], tag and all. (The two strips
// are separate ifs at this revision, so "@cr1@@cr2@Bob" loses both.)
//
// Expected values were produced by RUNNING the reference Client class's own
// drawPrivateMessages (class allocated without its constructor) under JDK 25
// with the one-pixel stub font built below: the number of pixels drawn in
// the text colour 65535 and the rightmost one. tools/javaref/client244/
// FollowUp.java.
func TestDrawPrivateMessagesToLineUsesStrippedSender(t *testing.T) {
	const w, h = 300, 400
	t.Cleanup(pix2d.Reset)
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

	tests := []struct {
		typ          int
		sender, text string
		pixels, maxX int
	}{
		{6, "@cr1@Bob", "hi", 8, 22},
		{6, "@cr2@Bob", "hi", 8, 22},
		{6, "Bob", "hi", 8, 22},
		{6, "@cr1@@cr2@Bob", "hi", 8, 22},
		{5, "", "Bob has logged in.", 15, 38},
		{3, "Al", "yo", 6, 14},
	}
	for _, tt := range tests {
		data := make([]int, w*h)
		pix2d.Reset()
		pix2d.SetPixels(w, data, h)
		c := NewClient()
		c.FontPlain12 = font
		c.SplitPrivateChat = 1
		c.AddMessage(tt.typ, tt.text, tt.sender)
		c.DrawPrivateMessages()
		n, maxX := 0, -1
		for i, px := range data {
			if px == 0xFFFF {
				n++
				maxX = max(maxX, i%w)
			}
		}
		if n != tt.pixels || maxX != tt.maxX {
			t.Errorf("type %d sender %q text %q: %d text pixels, rightmost x %d; Java %d, %d", tt.typ, tt.sender, tt.text, n, maxX, tt.pixels, tt.maxX)
		}
	}
}
