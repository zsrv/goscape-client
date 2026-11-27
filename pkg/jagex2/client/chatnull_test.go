package client

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
)

// menuTrace renders the pending menu entries the way the Java harness
// printed them: "[action option]..." or "(none)".
func menuTrace(c *Client) string {
	var sb strings.Builder
	for i := range c.MenuSize {
		fmt.Fprintf(&sb, "[%d %s]", c.MenuAction[i], c.MenuOption[i])
	}
	if sb.Len() == 0 {
		return "(none)"
	}
	return sb.String()
}

// TestChatEmptyMessageIsNotNull pins the difference between an EMPTY chat
// line and an ABSENT one. Java's chat history is String[100] messageText,
// null until addMessage fills a slot, and every consumer tests
// `messageText[i] != null` (Client.java:3734, 3785, 6627, 11835 @01f1608):
// a message whose text is "" — e.g. the server's MESSAGE_GAME with an empty
// string, used for a blank line — still occupies a row. The Go port holds
// the history as []string and used `!= ""`, which dropped such lines and
// moved every older line up a row. The same conflation hid an empty
// modalMessage (Client.java:3078, 5651, 11821, 12112).
//
// Expected values were produced by RUNNING this revision's addMessage,
// handleChatMouseInput and handlePrivateChatInput, lifted verbatim from
// Client.java into a harness, under JDK 25.
func TestChatEmptyMessageIsNotNull(t *testing.T) {
	newClient := func() *Client {
		c := NewClient()
		c.LocalPlayer = playerentity.NewClientPlayer()
		c.LocalPlayer.Name, c.LocalPlayer.NameNull = "Me", false
		return c
	}

	t.Run("empty game message occupies a chat row", func(t *testing.T) {
		c := newClient()
		c.AddMessage(1, "hello", "Bob")
		c.AddMessage(0, "", "") // Java: addMessage("", "", 0)
		// Row 0 (y 61..74) is the empty line, row 1 (y 47..60) is Bob's.
		c.MenuSize = 0
		c.HandleChatMouseInput(50)
		if got, want := menuTrace(c), "[436 Add ignore @whi@Bob][406 Add friend @whi@Bob]"; got != want {
			t.Errorf("options at y=50 = %s, want %s", got, want)
		}
		c.MenuSize = 0
		c.HandleChatMouseInput(70)
		if got, want := menuTrace(c), "(none)"; got != want {
			t.Errorf("options at y=70 = %s, want %s", got, want)
		}
	})

	t.Run("empty line occupies a split-private-chat row", func(t *testing.T) {
		c := newClient()
		c.SplitPrivateChat = 1
		c.AddMessage(3, "pm", "Bob")
		c.AddMessage(5, "", "")
		c.MouseX = 10
		c.MenuSize = 0
		c.HandlePrivateChatInput(329 - 13 + 4) // second row
		if got, want := menuTrace(c), "[2436 Add ignore @whi@Bob][2406 Add friend @whi@Bob]"; got != want {
			t.Errorf("options on row 2 = %s, want %s", got, want)
		}
		c.MenuSize = 0
		c.HandlePrivateChatInput(329 + 4) // first row
		if got, want := menuTrace(c), "(none)"; got != want {
			t.Errorf("options on row 1 = %s, want %s", got, want)
		}
	})

	t.Run("slots are absent until filled", func(t *testing.T) {
		c := newClient()
		c.MenuSize = 0
		c.HandleChatMouseInput(70)
		if got := menuTrace(c); got != "(none)" {
			t.Errorf("options with an empty history = %s, want (none)", got)
		}
		c.AddMessage(0, "", "")
		if !c.MessageTextSet[0] || c.MessageTextSet[1] {
			t.Errorf("MessageTextSet[0..1] = %v %v, want true false", c.MessageTextSet[0], c.MessageTextSet[1])
		}
	})

	t.Run("empty modal message is still a message", func(t *testing.T) {
		c := newClient()
		c.StickyChatInterfaceID = 5
		c.MouseClickButton = 1
		c.AddMessage(0, "", "")
		// Java harness: "modalMessage!=null true mouseClickButton=0".
		if !c.ModalMessageSet || c.MouseClickButton != 0 {
			t.Errorf("ModalMessageSet = %v, MouseClickButton = %d; want true, 0", c.ModalMessageSet, c.MouseClickButton)
		}
	})

	t.Run("report abuse precedes the two options for a moderator; the crown is stripped", func(t *testing.T) {
		c := newClient()
		c.StaffModLevel = 1
		c.AddMessage(2, "hi", "@cr1@Bob")
		c.AddMessage(0, "", "")
		c.HandleChatMouseInput(50)
		if got, want := menuTrace(c), "[34 Report abuse @whi@Bob][436 Add ignore @whi@Bob][406 Add friend @whi@Bob]"; got != want {
			t.Errorf("options at y=50 = %s, want %s", got, want)
		}
	})
}
