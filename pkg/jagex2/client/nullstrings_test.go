package client

import (
	"net"
	"testing"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixfont"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
	"github.com/zsrv/goscape-client/pkg/jagex2/io/clientstream"
)

// The tests in this file pin String fields that are null in the Java client
// and are either concatenated (Java prints "null") or tested for presence.
// Expected values come from RUNNING the reference Client's own methods on a
// Client allocated without its constructor
// (tools/javaref/followup/NullStrings.java, JDK 25).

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
	c.P12 = &pixfont.PixFont{CharAdvance: make([]int, 256)}
	return c
}

// feedPacket delivers one server packet to c.TcpIn over an in-memory
// connection (no ISAAC: the opcode is sent in the clear).
func feedPacket(t *testing.T, c *Client, opcode int, body []byte) {
	t.Helper()
	server, client := net.Pipe()
	t.Cleanup(func() {
		_ = server.Close()
		_ = client.Close()
	})
	frame := []byte{byte(opcode)}
	switch io.SERVERPROT_SIZES[opcode] {
	case -1:
		frame = append(frame, byte(len(body)))
	case -2:
		frame = append(frame, byte(len(body)>>8), byte(len(body)))
	}
	frame = append(frame, body...)
	go func() { _, _ = server.Write(frame) }()

	c.Stream = clientstream.NewClientStream(client)
	c.RandomIn = nil
	c.PacketType = -1
	deadline := time.Now().Add(5 * time.Second)
	for !c.TcpIn() {
		if time.Now().After(deadline) {
			t.Fatalf("packet %d was not consumed", opcode)
		}
		time.Sleep(time.Millisecond)
	}
	if c.LastPacketType0 != opcode || c.PacketType != -1 {
		t.Fatalf("packet %d: last type %d, pending type %d", opcode, c.LastPacketType0, c.PacketType)
	}
}

// TestEmptyPlayerOptionIsAnOption: SET_PLAYER_OP stores the option text and
// only the text "null" clears the slot (Client.java:8547-8557 @32f3062);
// addPlayerOptions tests `playerOp[i] != null` (Client.java:2630). An option
// the server set to the EMPTY string is therefore a menu entry.
func TestEmptyPlayerOptionIsAnOption(t *testing.T) {
	setOp := func(c *Client, slot, priority int, text string) {
		body := io.NewPacket(make([]byte, 64))
		body.P1(slot)
		body.P1(priority)
		body.PJStr(text)
		feedPacket(t, c, SERVERPROT_SET_PLAYER_OP, body.Data[:body.Pos])
	}

	c := nullStringsClient("Me")
	setOp(c, 1, 0, "")
	setOp(c, 2, 1, "Trade with")
	c.AddPlayerOptions(3, 2, namedPlayer("Bob", 10), 1)
	// Java: playerOp[0] = "", playerOpPriority[0] = true, playerOp[1] = "Trade with".
	if got, want := menuTrace(c), "[499 Trade with @whi@Bob@or3@ (level-10)][2639  @whi@Bob@or3@ (level-10)]"; got != want {
		t.Errorf("empty option in slot 0:\n got  %s\n Java %s", got, want)
	}

	// "null" in any case clears the slot again.
	setOp(c, 1, 0, "NuLL")
	c.MenuSize = 0
	c.AddPlayerOptions(3, 2, namedPlayer("Bob", 10), 1)
	if got, want := menuTrace(c), "[499 Trade with @whi@Bob@or3@ (level-10)]"; got != want {
		t.Errorf("after clearing slot 0:\n got  %s\n want %s", got, want)
	}
}

// TestPlayerNameIsNullUntilAppearance: ClientPlayer.name is null until
// setAppearance runs (ClientPlayer.java:14,139 @32f3062). addPlayerOptions
// concatenates it (Client.java:2617-2619) — reachable for a player standing on
// the tile of a picked entity (Client.java:3455-3470), which is offered
// whether or not its appearance has arrived.
func TestPlayerNameIsNullUntilAppearance(t *testing.T) {
	t.Run("menu caption", func(t *testing.T) {
		c := nullStringsClient("Me")
		c.PlayerOptions[0], c.PlayerOptionsSet[0] = "Follow", true
		c.PlayerOptions[2], c.PlayerOptionsSet[2] = "Attack", true

		c.AddPlayerOptions(3, 2, playerentity.NewClientPlayer(), 1)
		if got, want := menuTrace(c), "[27 Attack @whi@null@gr1@ (level-0)][639 Follow @whi@null@gr1@ (level-0)]"; got != want {
			t.Errorf("unnamed player, level caption:\n got  %s\n Java %s", got, want)
		}

		c.MenuSize = 0
		skilled := playerentity.NewClientPlayer()
		skilled.SkillLevel = 77
		c.AddPlayerOptions(3, 2, skilled, 1)
		if got, want := menuTrace(c), "[27 Attack @whi@null (skill-77)][639 Follow @whi@null (skill-77)]"; got != want {
			t.Errorf("unnamed player, skill caption:\n got  %s\n Java %s", got, want)
		}

		c.MenuSize = 0
		c.AddPlayerOptions(3, 2, namedPlayer("Bob", 10), 1)
		if got, want := menuTrace(c), "[2027 Attack @whi@Bob@or3@ (level-10)][639 Follow @whi@Bob@or3@ (level-10)]"; got != want {
			t.Errorf("named player:\n got  %s\n Java %s", got, want)
		}
	})

	t.Run("isFriend", func(t *testing.T) {
		c := nullStringsClient(noName)
		unnamed := playerentity.NewClientPlayer()
		// Java: isFriend(null)=false isFriend("")=false isFriend("null")=false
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
		c.addChatSender(2, "hello", unnamed.Name, unnamed.NameNull) // Java: addChat(2, null, "hello")
		c.AddChat(2, "hi", "Bob")
		// Java: chatUsername[1]=null concat="null:"
		if !c.MessageSenderNull[1] || c.MessageSender[1]+":" != "null:" || c.MessageSenderNull[0] {
			t.Errorf("sender slots: null=%v %v text=%q; want false true \"null\"", c.MessageSenderNull[0], c.MessageSenderNull[1], c.MessageSender[1])
		}
		c.HandleChatMouseInput(70) // Java: addChatOptions(0, 70)
		if got, want := menuTrace(c), "[47 Add ignore @whi@Bob][605 Add friend @whi@Bob]"; got != want {
			t.Errorf("options on Bob's row = %s, Java %s", got, want)
		}
		// Java throws a NullPointerException here (var8.equals on the null
		// username); the Go client adds nothing instead.
		c.MenuSize = 0
		c.HandleChatMouseInput(60) // Java: addChatOptions(0, 60)
		if got := menuTrace(c); got != "(none)" {
			t.Errorf("options on the null-sender row = %s, want (none)", got)
		}
	})

	t.Run("own-name check while the local name is null", func(t *testing.T) {
		c := nullStringsClient(noName)
		c.AddChat(2, "hi", "Bob")
		c.HandleChatMouseInput(70)
		if got, want := menuTrace(c), "[47 Add ignore @whi@Bob][605 Add friend @whi@Bob]"; got != want {
			t.Errorf("options on Bob's row = %s, Java %s", got, want)
		}
		// "null".equals(null) is false in Java: a sender literally called
		// "null" is not the local player.
		c.MenuSize = 0
		c.AddChat(2, "hi", "null")
		c.HandleChatMouseInput(70)
		if got, want := menuTrace(c), "[47 Add ignore @whi@null][605 Add friend @whi@null]"; got != want {
			t.Errorf("options on a row from \"null\" = %s, want %s", got, want)
		}
	})
}
