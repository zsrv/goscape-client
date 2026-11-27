package client

import (
	"fmt"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix8"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixfont"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixmap"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform/platformtest"
)

// dotFont is a font whose every glyph is one pixel, one pixel wide: a string
// drawn at (x, y) leaves one pixel per non-space char on row y - 1.
func dotFont() *pixfont.PixFont {
	f := &pixfont.PixFont{
		CharMask:       make([][]int8, 94),
		CharMaskWidth:  make([]int, 94),
		CharMaskHeight: make([]int, 94),
		CharOffsetX:    make([]int, 94),
		CharOffsetY:    make([]int, 94),
		CharAdvance:    make([]int, 95),
		DrawWidth:      make([]int, 256),
		Height:         1,
	}
	for i := range 94 {
		f.CharMask[i] = []int8{1}
		f.CharMaskWidth[i], f.CharMaskHeight[i], f.CharAdvance[i] = 1, 1, 1
	}
	f.CharAdvance[94] = 1
	for i := range 256 {
		f.DrawWidth[i] = f.CharAdvance[pixfont.CHAR_LOOKUP[i]]
	}
	return f
}

// TestCrownTagStrip pins the crown-tag strip of a chat line's sender at the
// four places that read it. Java has the same two independent statements at
// each (Client.java:3490-3497 handlePrivateChatInput, 3546-3553
// handleChatMouseInput, 6005-6012 drawPrivateMessages, 10692-10699 drawChat
// @2e62978): strip "@cr1@", then strip "@cr2@", so "@cr1@@cr2@Bob" loses both
// and "@cr2@@cr1@Bob" only the first — an `else if` would differ on the
// former. Every use of the sender after it, the private "To" line included
// (Client.java:6045, 10744), takes the stripped name.
//
// The name and icon expected for each sender come from RUNNING
// tools/javaref/followup/CrownStrip.java (the two statements, lifted):
//
//	"@cr1@Bob" -> "Bob" icon 1
//	"@cr2@Bob" -> "Bob" icon 2
//	"@cr1@@cr2@Bob" -> "Bob" icon 2
//	"@cr2@@cr1@Bob" -> "@cr1@Bob" icon 2
//	"@cr1@@cr1@Bob" -> "@cr1@Bob" icon 1
//
// Where each site puts the name and the icon was read from the Java.
func TestCrownTagStrip(t *testing.T) {
	t.Cleanup(pix2d.Reset)
	defer platformtest.Install()()

	const (
		background = 0x777777
		icon1      = 0x111111
		icon2      = 0x222222
	)
	newClient := func() *Client {
		c := NewClient()
		c.LocalPlayer = playerentity.NewClientPlayer()
		c.LocalPlayer.Name, c.LocalPlayer.NameNull = "Me", false
		c.FontPlain12 = dotFont()
		c.ImageModIcons = make([]*pix8.Pix8, 2)
		for i, colour := range []int{icon1, icon2} {
			c.ImageModIcons[i] = &pix8.Pix8{OWi: 1, OHi: 1, Wi: 1, Hi: 1, BPal: []int{0, colour}, Pixels: []byte{1}}
		}
		return c
	}
	// count is the number of pixels of a colour on a row of the bound target.
	count := func(row, colour int) int {
		n := 0
		for x := range pix2d.Width2D {
			if pix2d.Data[row*pix2d.Width2D+x] == colour {
				n++
			}
		}
		return n
	}
	at := func(x, y int) int { return pix2d.Data[y*pix2d.Width2D+x] }

	for _, tc := range []struct {
		sender, name string
		icon         int
	}{
		{"Bob", "Bob", 0},
		{"@cr1@Bob", "Bob", 1},
		{"@cr2@Bob", "Bob", 2},
		{"@cr1@@cr2@Bob", "Bob", 2},
		{"@cr2@@cr1@Bob", "@cr1@Bob", 2},
		{"@cr1@@cr1@Bob", "@cr1@Bob", 1},
	} {
		iconColour := []int{background, icon1, icon2}[tc.icon]
		shift := 0 // Java: the name moves 14 px right of an icon
		if tc.icon != 0 {
			shift = 14
		}

		t.Run(fmt.Sprintf("handleChatMouseInput %q", tc.sender), func(t *testing.T) {
			c := newClient()
			c.AddChat(1, "hi", tc.sender)
			c.HandleChatMouseInput(70)
			want := fmt.Sprintf("[47 Add ignore @whi@%s][605 Add friend @whi@%s]", tc.name, tc.name)
			if got := menuTrace(c); got != want {
				t.Errorf("options = %s, want %s", got, want)
			}
		})

		t.Run(fmt.Sprintf("handlePrivateChatInput %q", tc.sender), func(t *testing.T) {
			c := newClient()
			c.SplitPrivateChat = 1
			c.AddChat(3, "pm", tc.sender)
			c.MouseX = 10
			c.HandlePrivateChatInput(329 + 4)
			want := fmt.Sprintf("[2047 Add ignore @whi@%s][2605 Add friend @whi@%s]", tc.name, tc.name)
			if got := menuTrace(c); got != want {
				t.Errorf("options = %s, want %s", got, want)
			}
		})

		// drawPrivateMessages: "From" at x 4, the icon at (9, y - 12), then
		// name + ": " + text; the "To" line is "To " + name + ": " + text.
		// Each is drawn in black on row 328 and in cyan on row 327.
		t.Run(fmt.Sprintf("drawPrivateMessages %q", tc.sender), func(t *testing.T) {
			for _, typ := range []int{3, 6} {
				c := newClient()
				c.SplitPrivateChat = 1
				c.AddChat(typ, "pm", tc.sender)
				buf := make([]int, 512*334)
				for i := range buf {
					buf[i] = background
				}
				pix2d.SetPixels(512, buf, 334)
				c.DrawPrivateMessages()
				want := len("From") + len(tc.name) + len(":") + len("pm")
				if typ == 6 {
					want = len("To") + len(tc.name) + len(":") + len("pm")
				}
				if got := count(327, 0xFFFF); got != want {
					t.Errorf("type %d: %d cyan pixels, want %d (name %q)", typ, got, want, tc.name)
				}
				if typ == 3 {
					if got := at(9, 329-12); got != iconColour {
						t.Errorf("type 3: icon pixel %#x, want %#x", got, iconColour)
					}
					if got := at(9+shift, 327); got != 0xFFFF {
						t.Errorf("type 3: name does not start at x %d", 9+shift)
					}
				}
			}
		})

		// drawChat: a public line is [icon at (4, y - 12)] name + ":" in black,
		// then the text in blue; a "To" line is "To " + name + ":" in black,
		// then the text in dark red. Row 0 is drawn at y 70, on row 69.
		t.Run(fmt.Sprintf("drawChat %q", tc.sender), func(t *testing.T) {
			for _, typ := range []int{1, 6} {
				c := newClient()
				c.AddChat(typ, "hi", tc.sender)
				c.AreaChatback = pixmap.NewPixMap(479, 96)
				c.AreaViewport = pixmap.NewPixMap(512, 334)
				for i := range c.AreaChatback.Data {
					c.AreaChatback.Data[i] = background
				}
				c.ImageChatback, c.ImageScrollbar0, c.ImageScrollbar1 = &pix8.Pix8{}, &pix8.Pix8{}, &pix8.Pix8{}
				c.RedrawChatback = true
				c.DrawChatback()
				c.AreaChatback.SetPixels()
				want := len(tc.name) + len(":")
				if typ == 6 {
					want += len("To")
				}
				if got := count(69, 0); got != want {
					t.Errorf("type %d: %d black pixels, want %d (name %q)", typ, got, want, tc.name)
				}
				if typ == 1 {
					if got := at(4, 70-12); got != iconColour {
						t.Errorf("type 1: icon pixel %#x, want %#x", got, iconColour)
					}
					if got := at(4+shift, 69); got != 0 {
						t.Errorf("type 1: name does not start at x %d", 4+shift)
					}
				}
			}
		})
	}
}
