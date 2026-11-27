package npctype

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// TestUnsetNameConcatenatesAsNull covers NpcType.name (NpcType.java:169
// @01f1608): null unless opcode 2 sets it, and only ever concatenated by the
// client (Client.java:10328-10334), where null becomes the text "null".
// Expected strings were taken by RUNNING the Java class (JDK 25). No npc of
// the 244 cache has a null or an empty name.
func TestUnsetNameConcatenatesAsNull(t *testing.T) {
	npc := NewNpcType()
	npc.Decode(io.NewPacket([]byte{0}))
	if got := "x" + npc.Name; got != "xnull" || !npc.NameNull {
		t.Errorf("no opcode 2: %q NameNull=%t, Java \"xnull\" (null)", got, npc.NameNull)
	}
	npc.Decode(io.NewPacket([]byte{2, '\n', 0}))
	if got := "Talk-to @yel@" + npc.Name; got != "Talk-to @yel@" || npc.NameNull {
		t.Errorf("empty opcode 2: %q NameNull=%t, Java \"Talk-to @yel@\" (non-null)", got, npc.NameNull)
	}
}
