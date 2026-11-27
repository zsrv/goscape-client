package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// noName asks nullStringsClient for a local player whose name is still
// Java's null.
const noName = "\x00null"

// nullStringsClient mirrors the Java harness's client(): a client with a
// local player of combat level 3.
func nullStringsClient(localName string) *Client {
	c := NewClient()
	c.LocalPlayer = playerentity.NewClientPlayer()
	if localName != noName {
		c.LocalPlayer.Name, c.LocalPlayer.NameNull = localName, false
	}
	c.LocalPlayer.CombatLevel = 3
	return c
}

func namedPlayer(name string, combat int) *playerentity.ClientPlayer {
	p := playerentity.NewClientPlayer()
	p.Name, p.NameNull = name, false
	p.CombatLevel = combat
	return p
}

// TestPlayerNameIsNullUntilAppearance: ClientPlayer.name is null until read()
// runs (ClientPlayer.java:17,142 @01f1608). addPlayerOptions concatenates it
// (Client.java:10419) — reachable for a player standing on the tile of a
// picked entity, which is offered whether or not its appearance has
// arrived.
//
// Every expected value was produced by RUNNING this revision's reference
// Client class (addPlayerOptions, isFriend, addMessage, handleChatMouseInput,
// addFriend) on a Client allocated without its constructor, under JDK 25.
func TestPlayerNameIsNullUntilAppearance(t *testing.T) {
	t.Run("menu caption", func(t *testing.T) {
		c := nullStringsClient("Me")
		c.WildernessLevel = 1

		c.AddPlayerOptions(3, 2, playerentity.NewClientPlayer(), 1)
		if got, want := menuTrace(c), "[1544 Follow @whi@null@gr1@ (level-0)][1373 Trade with @whi@null@gr1@ (level-0)][151 Attack @whi@null@gr1@ (level-0)]"; got != want {
			t.Errorf("unnamed player:\n got  %s\n Java %s", got, want)
		}

		c.MenuSize = 0
		c.AddPlayerOptions(3, 2, namedPlayer("Bob", 10), 1)
		if got, want := menuTrace(c), "[1544 Follow @whi@Bob@or3@ (level-10)][1373 Trade with @whi@Bob@or3@ (level-10)][2151 Attack @whi@Bob@or3@ (level-10)]"; got != want {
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
		c.addMessageSender(2, "hello", unnamed.Name, unnamed.NameNull) // Java: addMessage(2, "hello", null)
		c.AddMessage(2, "hi", "Bob")
		// Java: messageSender[1]=null concat="null:"
		if !c.MessageSenderNull[1] || c.MessageSender[1]+":" != "null:" || c.MessageSenderNull[0] {
			t.Errorf("sender slots: null=%v %v text=%q; want false true \"null\"", c.MessageSenderNull[0], c.MessageSenderNull[1], c.MessageSender[1])
		}
		c.HandleChatMouseInput(70)
		if got, want := menuTrace(c), "[436 Add ignore @whi@Bob][406 Add friend @whi@Bob]"; got != want {
			t.Errorf("options on Bob's row = %s, Java %s", got, want)
		}
		// Java throws a NullPointerException here (sender.equals on the null
		// sender, Client.java:3807); the Go client adds nothing instead.
		c.MenuSize = 0
		c.HandleChatMouseInput(60)
		if got := menuTrace(c); got != "(none)" {
			t.Errorf("options on the null-sender row = %s, want (none)", got)
		}
		// Java, friends-only public chat: isFriend(null) hides the null row
		// and Bob is no friend, so neither y has options.
		c.PublicChatSetting = 1
		c.HandleChatMouseInput(60)
		c.HandleChatMouseInput(70)
		if got := menuTrace(c); got != "(none)" {
			t.Errorf("friends-only options = %s, Java (none)", got)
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

	t.Run("a crowned sender is never null", func(t *testing.T) {
		// Java: addMessage(chat, "@cr1@" + player.name, 2) concatenates, so
		// the sender is the text "@cr1@null" (Client.java:4800 @01f1608).
		c := nullStringsClient("Me")
		unnamed := playerentity.NewClientPlayer()
		c.AddMessage(2, "hi", "@cr1@"+unnamed.Name)
		c.HandleChatMouseInput(70)
		if got, want := menuTrace(c), "[436 Add ignore @whi@null][406 Add friend @whi@null]"; got != want {
			t.Errorf("options on the crowned row = %s, Java %s", got, want)
		}
	})

	t.Run("addFriend while the local name is null", func(t *testing.T) {
		const null37 = 14*37*37*37 + 21*37*37 + 12*37 + 12 // JString.toBase37("null")
		c := nullStringsClient(noName)
		c.Out = io.NewPacket(make([]byte, 100))
		c.Out.Random = io.NewIsaac([4]int{1, 2, 3, 4})
		c.AddFriend(null37)
		// Java: friendCount=1 friendName[0]=Null
		if c.FriendCount != 1 || c.FriendName[0] != "Null" {
			t.Errorf("AddFriend(\"null\") with a null local name: FriendCount=%d FriendName[0]=%q; Java 1, \"Null\"", c.FriendCount, c.FriendName[0])
		}
		// Java, local name "Null": friendCount=0
		c = nullStringsClient("Null")
		c.Out = io.NewPacket(make([]byte, 100))
		c.Out.Random = io.NewIsaac([4]int{1, 2, 3, 4})
		c.AddFriend(null37)
		if c.FriendCount != 0 {
			t.Errorf("AddFriend(\"null\") with local name Null: FriendCount=%d; Java 0", c.FriendCount)
		}
	})
}
