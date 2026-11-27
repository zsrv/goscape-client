package playerentity

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/npctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// Java: ClientPlayer extends ClientEntity extends ModelSource, so a player
// carries ModelSource.minY (ModelSource.java:13 @32f3062) from frame to frame.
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

// TestPlayerSetsTempModelMouseCheck replays Model.tempModel.useAABBMouseCheck
// across npc and player builds. Java: ClientPlayer.getTempModel sets the flag
// on whatever getTempModel2 returned (ClientPlayer.java:175 @32f3062) — the
// shared Model.tempModel in high memory and for a transmogged player, the
// cached composite in low memory — and Model.set() never clears it, so a
// size-2 npc built into the temp model afterwards is picked by bounding box.
//
// Expected values from RUNNING the Java (JDK 25, 274 cache; npc 49 has size
// 2): npc 49 → false; player.getTempModel() → true; then npc 49 through
// NpcType.getTempModel and through ClientNpc.getTempModel → true, true in
// every mode except low memory without transmog, where both stay false.
func TestPlayerSetsTempModelMouseCheck(t *testing.T) {
	savedNpc, savedPlayer := npctype.ModelCache, ModelCache
	t.Cleanup(func() {
		npctype.ModelCache, ModelCache = savedNpc, savedPlayer
		model.Reset()
	})

	for _, tc := range []struct {
		name     string
		lowMem   bool
		transmog bool
		want     bool // the size-2 npc after the player
	}{
		{"high memory", false, false, true},
		{"low memory", true, false, false},
		{"low memory, transmogged", true, true, true},
		{"high memory, transmogged", false, true, true},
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
			if tc.transmog {
				player.Transmog = big
			}
			// The composite comes straight from the cache: no model data needed.
			ModelCache.Put(player.AppearanceHashCode, &model.Model{})

			npcTarget := &model.Model{}
			if big.GetTempModel(npcTarget, -1, -1, nil).UseAABBMouseCheck {
				t.Fatal("size-2 npc has the flag before anything set it")
			}
			if m := player.GetTempModel(); m == nil || !m.UseAABBMouseCheck {
				t.Fatal("player model does not have useAABBMouseCheck")
			}
			// Nothing is drawn in between: Java's write lands on the temp
			// model at once.
			if got := big.GetTempModel(npcTarget, -1, -1, nil).UseAABBMouseCheck; got != tc.want {
				t.Errorf("NpcType.GetTempModel after the player: flag = %t, Java %t", got, tc.want)
			}
			npc := entity.NewClientNpc()
			npc.Type = big
			if got := npc.GetTempModel().UseAABBMouseCheck; got != tc.want {
				t.Errorf("ClientNpc.GetTempModel after the player: flag = %t, Java %t", got, tc.want)
			}
		})
	}
}

// Java: `public String name;` is null on a new ClientPlayer and set by
// setAppearance (ClientPlayer.java:14,139 @32f3062). The Go field holds the
// text Java's concatenation produces for null, plus the NameNull flag.
func TestNameIsNullUntilSetAppearance(t *testing.T) {
	p := NewClientPlayer()
	if !p.NameNull || "x"+p.Name != "xnull" {
		t.Fatalf("new player: NameNull=%t Name=%q; want true, \"null\"", p.NameNull, p.Name)
	}
	// gender, headicons, 12 empty appearance slots, 5 colours, 7 anims,
	// name (base 37 of "bob" = 2*37*37 + 15*37 + 2), combat level, skill level.
	buf := io.NewPacket(make([]byte, 64))
	for range 2 + 12 + 5 {
		buf.P1(0)
	}
	for range 7 {
		buf.P2(65535)
	}
	buf.P8(2*37*37 + 15*37 + 2)
	buf.P1(3)
	buf.P2(0)
	p.SetAppearance(buf)
	if p.NameNull || p.Name != "Bob" {
		t.Fatalf("after SetAppearance: NameNull=%t Name=%q; want false, \"Bob\"", p.NameNull, p.Name)
	}
}
