package playerentity

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// Java: `public String name;` is null on a new ClientPlayer and set by
// setAppearance (ClientPlayer.java:14,137 @2e62978). The Go field holds the
// text Java's concatenation produces for null, plus the NameNull flag.
func TestNameIsNullUntilSetAppearance(t *testing.T) {
	p := NewClientPlayer()
	if !p.NameNull || "x"+p.Name != "xnull" {
		t.Fatalf("new player: NameNull=%t Name=%q; want true, \"null\"", p.NameNull, p.Name)
	}
	// gender, headicons, 12 empty appearance slots, 5 colours, 7 anims,
	// name (base 37 of "bob" = 2*37*37 + 15*37 + 2), combat level.
	buf := io.NewPacket(make([]byte, 64))
	for range 2 + 12 + 5 {
		buf.P1(0)
	}
	for range 7 {
		buf.P2(65535)
	}
	buf.P8(2*37*37 + 15*37 + 2)
	buf.P1(3)
	buf.Pos = 0
	p.SetAppearance(buf)
	if p.NameNull || p.Name != "Bob" || p.CombatLevel != 3 {
		t.Fatalf("after SetAppearance: NameNull=%t Name=%q CombatLevel=%d; want false, \"Bob\", 3", p.NameNull, p.Name, p.CombatLevel)
	}
}
