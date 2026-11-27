package client

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct/jstring"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixfont"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// The tests in this file pin String fields that are null in the Java client
// and are either concatenated (Java prints "null") or tested for presence.
// Expected values come from RUNNING this revision's unmodified reference
// methods on a reference Client under JDK 25
// (tools/javaref/client245/NullStrings.java).

// noName is nullStringsClient's argument for a local player whose appearance
// has not arrived (Java: localPlayer.name == null).
const noName = "\x00"

func namedPlayer(name string, combat int) *playerentity.ClientPlayer {
	p := playerentity.NewClientPlayer()
	p.Name, p.NameNull = name, false
	p.CombatLevel = combat
	return p
}

func nullStringsClient(localName string) *Client {
	c := NewClient()
	c.LocalPlayer = playerentity.NewClientPlayer()
	if localName != noName {
		c.LocalPlayer = namedPlayer(localName, 0)
	}
	c.LocalPlayer.CombatLevel = 3
	c.FontPlain12 = &pixfont.PixFont{DrawWidth: make([]int, 256)}
	c.Out.Random = io.NewIsaac([4]int{1, 2, 3, 4})
	return c
}

// menuTraceParams is menuTrace with the three menu parameters, in the format
// the Java harness prints.
func menuTraceParams(c *Client) string {
	var sb strings.Builder
	for i := range c.MenuSize {
		fmt.Fprintf(&sb, "[%d %s a=%d b=%d c=%d]", c.MenuAction[i], c.MenuOption[i], c.MenuParamA[i], c.MenuParamB[i], c.MenuParamC[i])
	}
	if sb.Len() == 0 {
		return "(none)"
	}
	return sb.String()
}

// TestPlayerNameIsNullUntilAppearance: ClientPlayer.name is null until
// read decodes its appearance (ClientPlayer.java:17,143 @176a85f). addPlayerOptions
// concatenates it (Client.java:9841) — reachable for a player standing on
// the tile of a picked entity (Client.java:3983-3991), which is offered
// whether or not its appearance has arrived.
func TestPlayerNameIsNullUntilAppearance(t *testing.T) {
	t.Run("menu caption", func(t *testing.T) {
		c := nullStringsClient("Me")
		c.WildernessLevel = 1

		// Java: addPlayerOptions(new ClientPlayer(), 1, 2, 3).
		c.AddPlayerOptions(3, 2, playerentity.NewClientPlayer(), 1)
		if got, want := menuTraceParams(c), "[1544 Follow @whi@null@gr1@ (level-0) a=2 b=1 c=3][1373 Trade with @whi@null@gr1@ (level-0) a=2 b=1 c=3][151 Attack @whi@null@gr1@ (level-0) a=2 b=1 c=3]"; got != want {
			t.Errorf("unnamed player:\n got  %s\n Java %s", got, want)
		}

		c.MenuSize = 0
		c.AddPlayerOptions(3, 2, namedPlayer("Bob", 10), 1)
		if got, want := menuTraceParams(c), "[1544 Follow @whi@Bob@or3@ (level-10) a=2 b=1 c=3][1373 Trade with @whi@Bob@or3@ (level-10) a=2 b=1 c=3][2151 Attack @whi@Bob@or3@ (level-10) a=2 b=1 c=3]"; got != want {
			t.Errorf("named player:\n got  %s\n Java %s", got, want)
		}
	})

	t.Run("isFriend", func(t *testing.T) {
		c := nullStringsClient(noName)
		unnamed := playerentity.NewClientPlayer()
		// Java: isFriend(null)=false isFriend("")=false isFriend("null")=false isFriend("Null")=false
		if c.IsFriendPlayer(unnamed) || c.IsFriend("") || c.IsFriend("null") || c.IsFriend("Null") {
			t.Errorf("with a null local name: IsFriendPlayer(unnamed)=%t IsFriend(\"\")=%t IsFriend(\"null\")=%t IsFriend(\"Null\")=%t; Java all false",
				c.IsFriendPlayer(unnamed), c.IsFriend(""), c.IsFriend("null"), c.IsFriend("Null"))
		}
		// Java, with a friend named "Null": isFriend(null)=false isFriend("null")=true
		c.FriendName[0] = "Null"
		c.FriendCount = 1
		if c.IsFriendPlayer(unnamed) || !c.IsFriend("null") {
			t.Errorf("friend named Null: IsFriendPlayer(unnamed)=%t IsFriend(\"null\")=%t; Java false, true", c.IsFriendPlayer(unnamed), c.IsFriend("null"))
		}
		// Java, local name "" (not null): isFriend("")=true
		c = nullStringsClient("")
		if !c.IsFriend("") {
			t.Error(`local name "": IsFriend("") = false, Java true`)
		}
	})

	t.Run("chat line from an unnamed player", func(t *testing.T) {
		c := nullStringsClient("Me")
		unnamed := playerentity.NewClientPlayer()
		c.addMessageSender(2, "hello", unnamed.Name, unnamed.NameNull) // Java: addMessage(null, 2, "hello")
		c.AddMessage(2, "hi", "Bob")
		// Java: messageSender[1]=null concat="null:"
		if !c.MessageSenderNull[1] || c.MessageSender[1]+":" != "null:" || c.MessageSenderNull[0] {
			t.Errorf("sender slots: null=%v %v text=%q; want false true \"null\"", c.MessageSenderNull[0], c.MessageSenderNull[1], c.MessageSender[1])
		}
		c.HandleChatMouseInput(70) // Java: handleChatMouseInput(0, 70)
		if got, want := menuTrace(c), "[436 Add ignore @whi@Bob][406 Add friend @whi@Bob]"; got != want {
			t.Errorf("options on Bob's row = %s, Java %s", got, want)
		}
		// Java throws a NullPointerException here (sender.equals on the null
		// sender, Client.java:3826); the Go client adds nothing instead.
		c.MenuSize = 0
		c.HandleChatMouseInput(60) // Java: handleChatMouseInput(0, 60)
		if got := menuTrace(c); got != "(none)" {
			t.Errorf("options on the null-sender row = %s, want (none)", got)
		}
		// Java, friends-only public chat: isFriend(null) hides the null row
		// (and Bob, who is no friend, too) — "(none)" at y=60 and y=70.
		c.PublicChatSetting = 1
		c.HandleChatMouseInput(60)
		c.HandleChatMouseInput(70)
		if got := menuTrace(c); got != "(none)" {
			t.Errorf("friends-only: options = %s, Java (none)", got)
		}
	})

	t.Run("own-name check while the local name is null", func(t *testing.T) {
		c := nullStringsClient(noName)
		c.AddMessage(2, "hi", "Bob")
		c.HandleChatMouseInput(70)
		if got, want := menuTrace(c), "[436 Add ignore @whi@Bob][406 Add friend @whi@Bob]"; got != want {
			t.Errorf("options on Bob's row = %s, Java %s", got, want)
		}
		// "null".equals(null) is false in Java: a sender literally called
		// "null" is not the local player.
		c.MenuSize = 0
		c.AddMessage(2, "hi", "null")
		c.HandleChatMouseInput(70)
		if got, want := menuTrace(c), "[436 Add ignore @whi@null][406 Add friend @whi@null]"; got != want {
			t.Errorf("options on a row from \"null\" = %s, Java %s", got, want)
		}
	})

	t.Run("addFriend of a player called Null", func(t *testing.T) {
		// Java: friendCount=1 friendName[0]=Null out.pos=9 — "Null".equals(null)
		// is false, so a null local name does not block the add.
		c := nullStringsClient(noName)
		c.AddFriend(jstring.ToBase37("null"))
		if c.FriendCount != 1 || c.FriendName[0] != "Null" || c.Out.Pos != 9 {
			t.Errorf("null local name: FriendCount=%d FriendName[0]=%q Out.Pos=%d; Java 1, \"Null\", 9", c.FriendCount, c.FriendName[0], c.Out.Pos)
		}
		// Java: friendCount=0 out.pos=0 — a local player called Null cannot add itself.
		c = nullStringsClient("Null")
		c.AddFriend(jstring.ToBase37("null"))
		if c.FriendCount != 0 || c.Out.Pos != 0 {
			t.Errorf("local name Null: FriendCount=%d Out.Pos=%d; Java 0, 0", c.FriendCount, c.Out.Pos)
		}
	})
}
