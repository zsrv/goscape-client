package client

import (
	"slices"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix8"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixfont"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixmap"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform/platformtest"
)

const crownSentinel = 0x123456

// atOnlyFont is a font whose only glyph is a single pixel for '@': every
// '@' a draw routine emits leaves one pixel behind.
func atOnlyFont() *pixfont.PixFont {
	f := &pixfont.PixFont{
		CharMask:       make([][]int8, 94),
		CharMaskWidth:  make([]int, 94),
		CharMaskHeight: make([]int, 94),
		CharOffsetX:    make([]int, 94),
		CharOffsetY:    make([]int, 94),
		CharAdvance:    slices.Repeat([]int{1}, 95),
		DrawWidth:      slices.Repeat([]int{1}, 256),
	}
	at := pixfont.GlyphIndex('@')
	f.CharMask[at] = []int8{1}
	f.CharMaskWidth[at] = 1
	f.CharMaskHeight[at] = 1
	return f
}

func crownClient() *Client {
	c := NewClient()
	c.FontPlain12 = atOnlyFont()
	c.FontBold12 = c.FontPlain12
	empty := func() *pix8.Pix8 { return &pix8.Pix8{BPal: make([]int, 1)} }
	c.ImageModIcons = []*pix8.Pix8{empty(), empty()}
	c.ImageChatback = empty()
	c.ImageScrollbar0 = empty()
	c.ImageScrollbar1 = empty()
	c.LocalPlayer = playerentity.NewClientPlayer()
	c.LocalPlayer.Name, c.LocalPlayer.NameNull = "Me", false
	return c
}

func pixelsWritten(buf []int, w, maxX, maxY int) int {
	n := 0
	for y := range maxY {
		for x := range maxX {
			if buf[y*w+x] != crownSentinel {
				n++
			}
		}
	}
	return n
}

// TestChatCrownTagsAreStrippedLikeJava pins which sender text the two chat
// drawing routines emit when the sender carries the @cr1@ / @cr2@ crown
// tags. drawPrivateMessages and drawChat both strip with two independent
// `if`s (Client.java:6580-6587, 11176-11183 @176a85f) and use the stripped
// name in EVERY branch, the "To <name>:" line of a sent private message
// included (6620-6621). The Go port drew the raw sender on that line, and
// chained the two strips with `else if` in DrawChatback.
//
// Expected pixel counts were produced by RUNNING this revision's unmodified
// drawPrivateMessages and drawChat on a reference Client with the same
// one-glyph font under JDK 25 (tools/javaref/client245/CrownStrip.java).
func TestChatCrownTagsAreStrippedLikeJava(t *testing.T) {
	t.Run("drawPrivateMessages", func(t *testing.T) {
		tests := []struct {
			typ    int
			sender string
			want   int
		}{
			{6, "Bob", 0}, {6, "@cr1@Bob", 0}, {6, "@cr2@Bob", 0}, {6, "@cr1@@cr2@Bob", 0}, {6, "@cr2@@cr1@Bob", 4},
			{3, "Bob", 0}, {3, "@cr1@Bob", 0}, {3, "@cr2@Bob", 0}, {3, "@cr1@@cr2@Bob", 0}, {3, "@cr2@@cr1@Bob", 4},
		}
		for _, tt := range tests {
			t.Cleanup(pix2d.Reset)
			c := crownClient()
			c.SplitPrivateChat = 1
			c.AddMessage(tt.typ, "hi", tt.sender)
			buf := slices.Repeat([]int{crownSentinel}, 512*334)
			pix2d.SetPixels(512, buf, 334)
			c.DrawPrivateMessages()
			if got := pixelsWritten(buf, 512, 512, 334); got != tt.want {
				t.Errorf("type %d sender %q: %d pixels written, Java %d", tt.typ, tt.sender, got, tt.want)
			}
		}
	})

	t.Run("drawChat", func(t *testing.T) {
		tests := []struct {
			typ    int
			sender string
			want   int
		}{
			{1, "Bob", 0}, {1, "@cr1@Bob", 0}, {1, "@cr2@Bob", 0}, {1, "@cr1@@cr2@Bob", 0}, {1, "@cr2@@cr1@Bob", 2},
			{3, "@cr1@@cr2@Bob", 0}, {6, "@cr1@Bob", 0}, {4, "@cr1@Bob", 0},
		}
		for _, tt := range tests {
			t.Cleanup(pix2d.Reset)
			restore := platformtest.Install()
			c := crownClient()
			c.AddMessage(tt.typ, "hi", tt.sender)
			c.AreaChatback = pixmap.NewPixMap(479, 96)
			for i := range c.AreaChatback.Data {
				c.AreaChatback.Data[i] = crownSentinel
			}
			// Java's drawChat ends in areaChatback.draw(...) and
			// areaViewport.bind(); the harness stops at the draw (no
			// Graphics), after every pixel counted here has been written.
			c.AreaViewport = pixmap.NewPixMap(512, 334)
			c.RedrawChatback = true
			c.DrawChatback()
			// text rows only: left of the scrollbar, above the hline at y = 77
			if got := pixelsWritten(c.AreaChatback.Data, 479, 463, 77); got != tt.want {
				t.Errorf("type %d sender %q: %d pixels written, Java %d", tt.typ, tt.sender, got, tt.want)
			}
			restore()
		}
	})
}
