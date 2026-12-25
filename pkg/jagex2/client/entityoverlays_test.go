package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixfont"
)

// overlayClient is a Client with just enough scene state for
// Draw2DEntityElements to project an entity; slots sizes the overhead-chat
// table.
func overlayClient(slots int) *Client {
	c := NewClient()
	c.MAX_CHATS = slots
	c.ChatX, c.ChatY = make([]int, slots), make([]int, slots)
	c.ChatWidth, c.ChatHeight = make([]int, slots), make([]int, slots)
	c.ChatColors, c.ChatStyles, c.ChatTimers = make([]int, slots), make([]int, slots), make([]int, slots)
	c.Chats = make([]string, slots)
	c.B12 = &pixfont.PixFont{
		CharMask:       make([][]int8, 256),
		CharMaskWidth:  make([]int, 256),
		CharMaskHeight: make([]int, 256),
		CharOffsetX:    make([]int, 256),
		CharOffsetY:    make([]int, 256),
		CharAdvance:    make([]int, 256),
	}
	c.LevelTileFlags = make([][][]int8, 4)
	c.LevelHeightMap = make([][][]int, 4)
	for l := range 4 {
		c.LevelTileFlags[l] = make([][]int8, 104)
		c.LevelHeightMap[l] = make([][]int, 105)
		for x := range 105 {
			if x < 104 {
				c.LevelTileFlags[l][x] = make([]int8, 104)
			}
			c.LevelHeightMap[l][x] = make([]int, 105)
		}
	}
	return c
}

// TestEntityOverlaysLastChatSlot covers a reference bug this port
// deliberately does NOT reproduce. entityOverlays stores an overhead chat
// line and only then applies the wave/scroll adjustments, indexing with
// the already-incremented count (Client.java:8927-8934 @32f3062):
//
//	chats[chatCount++] = var3.chatMessage;
//	if (chatEffects == 0 && var3.chatEffect == 1) {
//		chatHeight[chatCount] += 10;
//		chatY[chatCount] += 5;
//	}
//	if (chatEffects == 0 && var3.chatEffect == 2) {
//		chatWidth[chatCount] = 60;
//	}
//
// For slots 0..48 that scribbles on the next, still unused slot (which the
// next line overwrites). For the last slot, MAX_CHATS - 1, the index is
// MAX_CHATS and Java throws ArrayIndexOutOfBoundsException out of
// maindraw, which nothing catches: the client's only game thread dies. The
// Go port keeps the off-by-one for the earlier slots and skips the write
// that has no slot to land in.
//
// The table is shrunk to one slot so a single chatting player fills it.
func TestEntityOverlaysLastChatSlot(t *testing.T) {
	prevCycle := clientextras.LoopCycle
	t.Cleanup(func() { clientextras.LoopCycle = prevCycle })
	clientextras.LoopCycle = 1000

	pix2d.Reset()
	pix2d.SetPixels(64, make([]int, 64*64), 64)
	t.Cleanup(pix2d.Reset)

	for _, style := range []int{1, 2} {
		c := overlayClient(1)
		// The local player, 500 units straight ahead of a level camera.
		p := playerentity.NewClientPlayer()
		p.Visible = true
		p.X, p.Z = 6464, 6464
		p.Chat, p.ChatSet, p.ChatStyle, p.ChatTimer = " ", true, style, 100
		c.LocalPlayer = p
		c.CameraX, c.CameraZ = 6464, 6464-500

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("chat effect %d in the last overlay slot: Draw2DEntityElements panicked: %v", style, r)
				}
			}()
			c.Draw2DEntityElements()
		}()
		if c.ChatCount != 1 {
			t.Errorf("chat effect %d: ChatCount = %d, want 1", style, c.ChatCount)
		}
	}
}

// TestEntityOverlaysEmptyChatTakesASlot: Java collects an overhead line when
// `chatMessage != null` (Client.java:8917 @32f3062) and nulls it when the
// timer runs out (Client.java:9160-9165). A line whose text is "" — a forced
// chat or a packed message that decodes to nothing — is therefore still
// collected: it takes one of the MAX_CHATS slots with width 0, and the
// stacking loop moves overlapping lines above it (Client.java:8978-8985).
// Checked by READING; the Go port tested `Chat != ""`.
func TestEntityOverlaysEmptyChatTakesASlot(t *testing.T) {
	prevCycle := clientextras.LoopCycle
	t.Cleanup(func() { clientextras.LoopCycle = prevCycle })
	clientextras.LoopCycle = 1000

	pix2d.Reset()
	pix2d.SetPixels(64, make([]int, 64*64), 64)
	t.Cleanup(pix2d.Reset)

	c := overlayClient(4)
	p := playerentity.NewClientPlayer()
	p.Visible = true
	p.X, p.Z = 6464, 6464
	p.Chat, p.ChatSet, p.ChatTimer = "", true, 2
	c.LocalPlayer = p
	c.Players[c.LOCAL_PLAYER_INDEX] = p
	c.CameraX, c.CameraZ = 6464, 6464-500

	c.Draw2DEntityElements()
	if c.ChatCount != 1 || c.Chats[0] != "" || c.ChatWidth[0] != 0 {
		t.Fatalf("empty overhead line: ChatCount=%d Chats[0]=%q width=%d; Java collects it (1, \"\", 0)", c.ChatCount, c.Chats[0], c.ChatWidth[0])
	}

	// Two ticks later the timer has nulled it.
	c.UpdateEntityChats()
	c.UpdateEntityChats()
	if p.ChatSet {
		t.Fatal("ChatSet still true after the chat timer ran out")
	}
	c.Draw2DEntityElements()
	if c.ChatCount != 0 {
		t.Fatalf("expired line: ChatCount=%d, want 0", c.ChatCount)
	}

	// A new entity has no line at all.
	fresh := playerentity.NewClientPlayer()
	if fresh.ChatSet {
		t.Fatal("new player has ChatSet; Java's chatMessage starts null")
	}
}

// TestEntityOverlaysSlideChat: chat effect 5, NEW in 289, lets a line slide in
// from above for its first 25 cycles and out below for its last 25, and shows
// only what of it is between projectY-height-1 and projectY+5
// (Client.java:5591-5603 @6834c72). Checked by reading.
func TestEntityOverlaysSlideChat(t *testing.T) {
	prevCycle := clientextras.LoopCycle
	t.Cleanup(func() { clientextras.LoopCycle = prevCycle })
	clientextras.LoopCycle = 1000
	const size, height = 64, 12
	t.Cleanup(pix2d.Reset)

	for _, tc := range []struct {
		timer  int
		offset int // of the baseline from where a line without effect has it
	}{
		{150, -25}, {149, -24}, {140, -15}, {126, -1}, {125, 0}, {75, 0}, {25, 0}, {24, 1}, {15, 10}, {1, 24},
	} {
		pixels := make([]int, size*size)
		pix2d.Reset()
		pix2d.SetPixels(size, pixels, size)

		c := overlayClient(1)
		c.B12.Height = height
		// "a" is a solid block from the top of the line to the baseline.
		c.B12.CharMask['a'] = make([]int8, 4*height)
		for i := range c.B12.CharMask['a'] {
			c.B12.CharMask['a'][i] = 1
		}
		c.B12.CharMaskWidth['a'], c.B12.CharMaskHeight['a'], c.B12.CharAdvance['a'] = 4, height, 4
		p := playerentity.NewClientPlayer()
		p.Visible = true
		p.X, p.Z = 6464, 6464
		p.Chat, p.ChatSet, p.ChatStyle, p.ChatTimer = "a", true, 5, tc.timer
		c.LocalPlayer = p
		c.CameraX, c.CameraZ = 6464, 6464-500
		c.Draw2DEntityElements()

		// The line in its colour covers the rows [baseline-height, baseline).
		wantTop := max(c.ProjectY+tc.offset-height, c.ProjectY-height-1, 0)
		wantBottom := min(c.ProjectY+tc.offset, c.ProjectY+5, size)
		top, bottom := -1, -1
		for y := range size {
			for x := range size {
				if pixels[y*size+x] == 0xFFFF00 {
					if top == -1 {
						top = y
					}
					bottom = y + 1
				}
			}
		}
		if wantTop >= wantBottom {
			wantTop, wantBottom = -1, -1
		}
		if top != wantTop || bottom != wantBottom {
			t.Errorf("timer %d, line projected to %d: rows [%d, %d), want [%d, %d)", tc.timer, c.ProjectY, top, bottom, wantTop, wantBottom)
		}
	}
}
