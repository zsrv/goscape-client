package playerentity

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/npctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct"
)

// Java: ClientPlayer extends ClientEntity extends ModelSource, so a player
// carries ModelSource.minY (ModelSource.java:13 @176a85f) from frame to frame.
func TestClientPlayerCarriesSourceMinY(t *testing.T) {
	var src entity.MinYSource = NewClientPlayer()
	if got := src.SourceMinY(); got != 1000 {
		t.Fatalf("new player SourceMinY() = %d, want 1000", got)
	}
	src.SetSourceMinY(231)
	if got := src.SourceMinY(); got != 231 {
		t.Fatalf("SourceMinY() = %d, want 231", got)
	}
}

// TestPlayerSetsTempModelPicking replays Model.empty.picking across npc and
// player builds. Java: ClientPlayer.getModel sets the flag on whatever
// getAnimatedModel returned (ClientPlayer.java:186 @176a85f) — the shared
// Model.empty in high memory, the cached composite in low memory — and
// Model.set() never clears it, so a size-2 npc built into the temp model
// afterwards is picked by bounding box.
//
// Expected values from RUNNING the Java (JDK 25, packed 245.2 cache,
// tools/javaref/followup/TempModelFlag.java; npc 49 has size 2): npc 49 →
// false; player.getModel() → true; then npc 49 through NpcType.getModel and
// through ClientNpc.getModel → true, true in high memory and false, false in
// low memory.
func TestPlayerSetsTempModelPicking(t *testing.T) {
	savedNpc, savedPlayer := npctype.ModelCache, ModelCache
	t.Cleanup(func() {
		npctype.ModelCache, ModelCache = savedNpc, savedPlayer
		model.Reset()
	})

	for _, tc := range []struct {
		name   string
		lowMem bool
		want   bool // the size-2 npc after the player
	}{
		{"high memory", false, true},
		{"low memory", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model.Reset() // clears the temp model's flag
			npctype.ModelCache = datastruct.NewLruCache[*model.Model](30)
			ModelCache = datastruct.NewLruCache[*model.Model](260)

			big := npctype.NewNpcType()
			big.Index = 49
			big.Size = 2
			npctype.ModelCache.Put(49, &model.Model{})

			player := NewClientPlayer()
			player.Visible = true
			player.LowMemory = tc.lowMem
			// The composite comes straight from the cache: no model data needed.
			ModelCache.Put(player.AppearanceHashCode, &model.Model{})

			npcTarget := &model.Model{}
			if big.GetSequencedModel(npcTarget, -1, -1, nil).Pickable {
				t.Fatal("size-2 npc has the flag before anything set it")
			}
			if m := player.GetModel(); m == nil || !m.Pickable {
				t.Fatal("player model does not have the picking flag")
			}
			// Nothing is drawn in between: Java's write lands on the temp
			// model at once.
			if got := big.GetSequencedModel(npcTarget, -1, -1, nil).Pickable; got != tc.want {
				t.Errorf("NpcType.GetSequencedModel after the player: flag = %t, Java %t", got, tc.want)
			}
			npc := entity.NewClientNpc()
			npc.Type = big
			if got := npc.GetModel().Pickable; got != tc.want {
				t.Errorf("ClientNpc.GetModel after the player: flag = %t, Java %t", got, tc.want)
			}
		})
	}
}
