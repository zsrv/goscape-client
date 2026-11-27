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
// (tools/javaref/followup/NullStrings.java against the rev-254 classes,
// JDK 25).

// noName is nullStringsClient's argument for a local player whose appearance
// has not arrived (Java: localPlayer.name == null).
const noName = "\x00"

func namedPlayer(name string, combat int) *playerentity.ClientPlayer {
	p := playerentity.NewClientPlayer()
	p.Name = name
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
	switch SERVERPROT_SIZES[opcode] {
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
// only the text "null" clears the slot (Client.java:6607-6620 @2e62978);
// addPlayerOptions tests `playerOptions[i] != null` (Client.java:9320). An option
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
	// Java: playerOptions[0] = "", playerOptionsPushDown[0] = true, playerOptions[1] = "Trade with".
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
