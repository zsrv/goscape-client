package npctype

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// TestUnsetNameConcatenatesAsNull covers NpcType.name (NpcType.java:163
// @2e62978): null unless opcode 2 sets it, and only ever concatenated by the
// client (Client.java:9209-9214), where null becomes the text "null".
// Expected strings were taken by RUNNING the Java class (JDK 25). No npc of
// the 254 cache has a null or an empty name.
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

// TestGetTempModelMouseCheckFlagIsSticky covers the useAABBMouseCheck flag
// of NpcType.getTempModel (NpcType.java:258-274 @2e62978). Java builds every
// npc into the one static Model.empty, sets the flag for size-1 npcs and
// never clears it, so a larger npc is picked by bounding box as soon as any
// size-1 npc has been built. The expected sequence was taken by RUNNING the
// Java method (JDK 25) over the 254 cache: npc 49 (size 2) and npc 50 (size
// 5) report false, npc 0 (size 1) true, then 49 and 50 report true. Nothing
// is drawn in between — the flag is on the temp model as soon as it is set.
//
// The flag itself is carried by the model package (model.ResetFromModel6 /
// SetUseAABBMouseCheck), which the player path shares.
func TestGetTempModelMouseCheckFlagIsSticky(t *testing.T) {
	savedCache := ModelCache
	t.Cleanup(func() {
		ModelCache = savedCache
		model.Reset()
	})
	ModelCache = datastruct.NewLruCache[*model.Model](30)
	model.Reset() // clears the temp model's flag

	// The models come straight from ModelCache, so no model data is needed.
	npc := func(id int64, size int8) *NpcType {
		n := NewNpcType()
		n.Index = id
		n.Size = size
		ModelCache.Put(id, &model.Model{})
		return n
	}
	big, huge, small := npc(49, 2), npc(50, 5), npc(0, 1)

	steps := []struct {
		name string
		npc  *NpcType
		want bool
	}{
		{"size 2 before any size 1", big, false},
		{"size 5 before any size 1", huge, false},
		{"size 1", small, true},
		{"size 2 after a size 1", big, true},
		{"size 5 after a size 1", huge, true},
	}
	// Each npc entity owns its target in the Go port; the flag must not
	// depend on which target is used.
	targets := map[*NpcType]*model.Model{big: {}, huge: {}, small: {}}
	for _, s := range steps {
		got := s.npc.GetTempModel(targets[s.npc], -1, -1, nil)
		if got.UseAABBMouseCheck != s.want {
			t.Errorf("%s: UseAABBMouseCheck = %t, Java %t", s.name, got.UseAABBMouseCheck, s.want)
		}
	}
}
