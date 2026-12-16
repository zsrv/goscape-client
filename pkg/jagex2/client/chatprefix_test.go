package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	jio "github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// TestStackedChatPrefixes pins what a chat line with more than one colour or
// effect prefix does: every prefix is taken off in the order the client tests
// them and the last one wins. The Java at this pin stops at the first (its
// `else if` chains); see the REVIEW note in HandleInputKey for why Go differs.
func TestStackedChatPrefixes(t *testing.T) {
	for _, tc := range []struct {
		typed         string
		colour, style int
		text          string
	}{
		{"hello", 0, 0, "Hello"},
		{"red:hello", 1, 0, "Hello"},
		{"yellow:red:hello", 1, 0, "Hello"},        // Java @176a85f: 0, "Red:hello"
		{"red:green:hello", 2, 0, "Hello"},         // Java @176a85f: 1, "Green:hello"
		{"red:yellow:hello", 1, 0, "Yellow:hello"}, // against the test order: one prefix on both sides
		{"wave:scroll:hi", 0, 2, "Hi"},             // Java @176a85f: 1, "Scroll:hi"
		{"glow1:wave:hi", 9, 1, "Hi"},              // one of each kind: the same on both sides
	} {
		c := NewClient()
		c.Out = jio.NewPacket(make([]byte, 5000))
		c.Out.Random = jio.NewIsaac([4]int{1, 2, 3, 4})
		c.LocalPlayer = playerentity.NewClientPlayer()
		c.LocalPlayer.Name, c.LocalPlayer.NameNull = "Me", false
		c.ChatTyped = tc.typed
		c.KeyQueue[0] = 13
		c.KeyQueueReadPos, c.KeyQueueWritePos = 0, 1
		c.HandleInputKey()
		p := c.LocalPlayer
		if p.ChatColor != tc.colour || p.ChatStyle != tc.style || p.Chat != tc.text {
			t.Errorf("%q: colour %d, effect %d, %q; want %d, %d, %q",
				tc.typed, p.ChatColor, p.ChatStyle, p.Chat, tc.colour, tc.style, tc.text)
		}
		// MESSAGE_PUBLIC: opcode, length, colour, effect, packed text
		if got := c.Out.Data[2:4]; int(got[0]) != tc.colour || int(got[1]) != tc.style {
			t.Errorf("%q: the packet carries colour %d, effect %d; want %d, %d", tc.typed, got[0], got[1], tc.colour, tc.style)
		}
	}
}
