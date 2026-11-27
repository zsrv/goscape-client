package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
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
	c.FontBold12 = &pixfont.PixFont{
		CharMask:       make([][]int8, 256),
		CharMaskWidth:  make([]int, 256),
		CharMaskHeight: make([]int, 256),
		CharOffsetX:    make([]int, 256),
		CharOffsetY:    make([]int, 256),
		CharAdvance:    make([]int, 256),
		DrawWidth:      make([]int, 256),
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

// TestDraw2DEntityElementsLastChatSlot covers a reference bug this port
// deliberately does NOT reproduce. draw2DEntityElements stores an overhead
// chat line and only then applies the wave/scroll adjustments, indexing
// with the already-incremented count (client.java:1315-1322 @cc3781d):
//
//	this.chats[this.chatCount++] = var3.chat;
//	if (this.chatEffects == 0 && var3.chatStyle == 1) {
//		this.chatHeight[this.chatCount] += 10;
//		this.chatY[this.chatCount] += 5;
//	}
//	if (this.chatEffects == 0 && var3.chatStyle == 2) {
//		this.chatWidth[this.chatCount] = 60;
//	}
//
// For slots 0..48 that scribbles on the next, still unused slot (which the
// next line overwrites). For the last slot, MAX_CHATS - 1, the index is
// MAX_CHATS and Java throws ArrayIndexOutOfBoundsException out of draw(),
// which nothing catches: the client's only game thread dies (RUN: the
// fragment, lifted from this revision's Java, throws "Index 50 out of
// bounds for length 50" for both styles under JDK 25). The Go port keeps
// the off-by-one for the earlier slots and skips the write that has no slot
// to land in.
//
// The table is shrunk to one slot so a single chatting player fills it.
func TestDraw2DEntityElementsLastChatSlot(t *testing.T) {
	prevCycle := clientextras.LoopCycle
	t.Cleanup(func() { clientextras.LoopCycle = prevCycle })
	clientextras.LoopCycle = 1000

	pix2d.Reset()
	pix2d.SetPixels(64, make([]int, 64*64), 64)
	t.Cleanup(pix2d.Reset)

	for _, style := range []int{1, 2} {
		c := overlayClient(1)
		// The local player, 500 units straight ahead of a level camera.
		p := playerentity.NewPlayerEntity()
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

// TestDraw2DEntityElementsEmptyChatTakesASlot: Java collects an overhead line
// when `chat != null` (client.java:1305 @cc3781d) and nulls it when the timer
// runs out (client.java:8624-8628). A line whose text is "" — a forced chat
// or a packed message that decodes to nothing — is therefore still collected:
// it takes one of the MAX_CHATS slots with width 0, and the stacking loop
// moves overlapping lines above it (client.java:1352-1360). The Go port
// tested `Chat != ""`.
//
// Expected values were produced by RUNNING this revision's reference
// draw2DEntityElements and updateEntityChats on a client allocated without
// its constructor, under JDK 25:
//
//	empty chat: chatCount=1 chats[0]="" chatWidth[0]=0 projectX=0 projectY=0
//	after two ticks: chat==null true chatTimer=0
//	expired: chatCount=0
func TestDraw2DEntityElementsEmptyChatTakesASlot(t *testing.T) {
	prevCycle := clientextras.LoopCycle
	t.Cleanup(func() { clientextras.LoopCycle = prevCycle })
	clientextras.LoopCycle = 0

	prevW, prevH := pix3d.CenterW3D, pix3d.CenterH3D
	t.Cleanup(func() { pix3d.CenterW3D, pix3d.CenterH3D = prevW, prevH })
	pix3d.CenterW3D, pix3d.CenterH3D = 0, 0

	pix2d.Reset()
	pix2d.SetPixels(64, make([]int, 64*64), 64)
	t.Cleanup(pix2d.Reset)

	c := overlayClient(4)
	p := playerentity.NewPlayerEntity()
	p.Visible = true
	p.X, p.Z = 6464, 6464
	p.Chat, p.ChatSet, p.ChatTimer = "", true, 2
	c.LocalPlayer = p
	c.Players[c.LOCAL_PLAYER_INDEX] = p
	c.CameraX, c.CameraZ = 6464, 6464-500

	c.Draw2DEntityElements()
	if c.ChatCount != 1 || c.Chats[0] != "" || c.ChatWidth[0] != 0 || c.ProjectX != 0 || c.ProjectY != 0 {
		t.Fatalf("empty overhead line: ChatCount=%d Chats[0]=%q width=%d project=(%d,%d); Java collects it (1, \"\", 0, (0,0))",
			c.ChatCount, c.Chats[0], c.ChatWidth[0], c.ProjectX, c.ProjectY)
	}

	// Two ticks later the timer has nulled it.
	c.UpdateEntityChats()
	c.UpdateEntityChats()
	if p.ChatSet || p.ChatTimer != 0 {
		t.Fatalf("after two ticks: ChatSet=%t ChatTimer=%d; Java chat == null, 0", p.ChatSet, p.ChatTimer)
	}
	c.Draw2DEntityElements()
	if c.ChatCount != 0 {
		t.Fatalf("expired line: ChatCount=%d, Java 0", c.ChatCount)
	}
}
