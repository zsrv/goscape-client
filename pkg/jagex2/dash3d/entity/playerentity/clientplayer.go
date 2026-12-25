package playerentity

import (
	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/idktype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/npctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/objtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/seqtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/spottype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/animframe"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct/jstring"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

var (
	ModelCache *datastruct.LruCache[*model.Model]
)

func init() {
	ModelCache = datastruct.NewLruCache[*model.Model](260) // Java: new LruCache(260) (244; 225 was 200)
}

type ClientPlayer struct {
	entity.ClientEntity

	// Name is Java's `String name` (ClientPlayer.java:14 @32f3062), which is
	// null until setAppearance has run. NameNull carries that; Name then
	// holds the text "null", which is what Java's string concatenation makes
	// of it ("null (level-0)" in addPlayerOptions, Client.java:2617). Tests
	// against null and equals() calls read NameNull.
	Name        string
	NameNull    bool
	Visible     bool
	Gender      int
	HeadIcons   int
	Appearances []int
	Colors      []int
	CombatLevel int
	// NEW in 274: total skill level from the appearance blob; 0 selects the
	// combat-level menu caption, nonzero the "(skill-N)" caption in
	// addPlayerOptions. Java: skillLevel (ClientPlayer.java:44 @32f3062).
	SkillLevel int
	// Team is the team of the last worn obj that has one, 0 for none. NEW in
	// 289 (ClientPlayer.java:45 @6834c72): the minimap and the Attack options
	// tell friend from foe by it.
	Team               int
	AppearanceHashCode int64
	// Java: ClientPlayer.java:44 `public long modelCacheKey = -1L` — key of
	// the last complete composite, used as a fallback while parts reload.
	ModelCacheKey int64
	Y             int
	LocStartCycle int
	LocStopCycle  int
	LocOffsetX    int
	LocOffsetY    int
	LocOffsetZ    int
	LocModel      *model.Model
	seqModel      *model.Model // reused per-frame transformed model
	MinTileX      int
	MinTileZ      int
	MaxTileX      int
	LowMemory     bool
	MaxTileZ      int
	// Java: transmog (ClientPlayer.java:78 @2e62978) — NEW in 254;
	// player→NPC transformation. Set by setAppearance when appearance[0]
	// reads 65535, cleared on every appearance update; getTempModel2
	// short-circuits to the NPC model while non-nil.
	Transmog *npctype.NpcType
}

func NewClientPlayer() *ClientPlayer {
	return &ClientPlayer{
		ClientEntity: *entity.NewClientEntity(),

		Name:          "null",
		NameNull:      true,
		Appearances:   make([]int, 12),
		Colors:        make([]int, 5),
		ModelCacheKey: -1,
	}
}

// Java: setAppearance (ClientPlayer.java:81-156 @2e62978; was read at 245.2).
func (e *ClientPlayer) SetAppearance(arg1 *io.Packet) {
	arg1.Pos = 0
	e.Gender = arg1.G1()
	e.HeadIcons = arg1.G1()
	e.Transmog = nil // Java: ClientPlayer.java:86 — cleared on every update
	e.Team = 0
	for i := range 12 {
		var4 := arg1.G1()
		if var4 == 0 {
			e.Appearances[i] = 0
		} else {
			var5 := arg1.G1()
			e.Appearances[i] = (var4 << 8) + var5
			// Java: ClientPlayer.java:94-97 — NEW in 254: appearance[0]
			// sentinel 65535 switches to NPC transmog; extra g2 NPC id, then
			// the remaining 11 slots are skipped (break).
			if i == 0 && e.Appearances[0] == 65535 {
				e.Transmog = npctype.List(arg1.G2())
				break
			}
			// Java: ClientPlayer.java:116-121 @6834c72 — NEW in 289.
			if e.Appearances[i] >= 512 && e.Appearances[i]-512 < objtype.Count {
				if team := objtype.List(e.Appearances[i] - 512).Team; team != 0 {
					e.Team = team
				}
			}
		}
	}
	for i := range 5 {
		var5 := arg1.G1()
		if var5 < 0 || var5 >= len(clientextras.Field1307[i]) {
			var5 = 0
		}
		e.Colors[i] = var5
	}
	e.SeqStandID = arg1.G2()
	if e.SeqStandID == 0xFFFF {
		e.SeqStandID = -1
	}
	e.SeqTurnID = arg1.G2()
	if e.SeqTurnID == 0xFFFF {
		e.SeqTurnID = -1
	}
	e.SeqWalkID = arg1.G2()
	if e.SeqWalkID == 0xFFFF {
		e.SeqWalkID = -1
	}
	e.SeqTurnAroundID = arg1.G2()
	if e.SeqTurnAroundID == 0xFFFF {
		e.SeqTurnAroundID = -1
	}
	e.SeqTurnLeftID = arg1.G2()
	if e.SeqTurnLeftID == 0xFFFF {
		e.SeqTurnLeftID = -1
	}
	e.SeqTurnRightId = arg1.G2()
	if e.SeqTurnRightId == 0xFFFF {
		e.SeqTurnRightId = -1
	}
	e.SeqRunID = arg1.G2()
	if e.SeqRunID == 0xFFFF {
		e.SeqRunID = -1
	}
	e.Name = jstring.FormatName(jstring.FromBase37(arg1.G8()))
	e.NameNull = false
	e.CombatLevel = arg1.G1()
	// NEW in 274: the appearance blob grows 2 bytes (ClientPlayer.java:141
	// @32f3062 — combatLevel g1, then skillLevel g2, then ready).
	e.SkillLevel = arg1.G2()
	e.Visible = true
	e.AppearanceHashCode = 0
	for i := range 12 {
		e.AppearanceHashCode <<= 0x4
		if e.Appearances[i] >= 256 {
			e.AppearanceHashCode += int64(e.Appearances[i] - 256)
		}
	}
	if e.Appearances[0] >= 256 {
		e.AppearanceHashCode += int64((e.Appearances[0] - 256) >> 4)
	}
	if e.Appearances[1] >= 256 {
		e.AppearanceHashCode += int64((e.Appearances[1] - 256) >> 8)
	}
	for i := range 5 {
		e.AppearanceHashCode <<= 0x3
		e.AppearanceHashCode += int64(e.Colors[i])
	}
	e.AppearanceHashCode <<= 0x1
	e.AppearanceHashCode += int64(e.Gender)
}

// Java: getTempModel (ClientPlayer.java @2e62978; was getModel in ≤245.2).
func (e *ClientPlayer) GetTempModel() *model.Model {
	if !e.Visible {
		return nil
	}
	var2 := e.GetTempModel2()
	// Java: ClientPlayer.java:179-181 — nil while appearance models fault in.
	if var2 == nil {
		return nil
	}
	e.Height = var2.MinY // Java: super.height = model.minY
	// Java: `var2.useAABBMouseCheck = true` (ClientPlayer.java:175 @32f3062).
	// var2 is the shared Model.tempModel whenever getTempModel2 went through
	// it (always in high memory; in low memory only for a transmogged
	// player), and the flag then stays on the temp model for every later npc
	// and player built into it. In low memory it lands on the cached
	// composite instead and the temp model is untouched.
	var2.SetUseAABBMouseCheck()
	if e.LowMemory {
		return var2
	}
	if e.SpotanimID != -1 && e.SpotanimFrame != -1 {
		var3 := spottype.List[e.SpotanimID]
		// Java: ClientPlayer.java:176-177 @2e62978 — spot model may be
		// lazily absent.
		if spotModel := var3.GetTempModel(); spotModel != nil {
			// Java: shareAlpha(super.spotanimFrame)
			// (ClientPlayer.java:178 @2e62978) — the raw frame INDEX, unlike
			// ClientNpc which passes the resolved frame id; faithful to the
			// Java inconsistency.
			var4 := model.NewModel4(spotModel, true, animframe.ShareAlpha(e.SpotanimFrame), false)
			var4.Translate(0, -e.SpotanimOffset, 0) // Java: translate(0, -super.spotanimHeight, 0) (ClientPlayer.java:184 @32f3062)
			var4.PrepareAnim()
			var4.Animate(var3.Seq.Frames[e.SpotanimFrame])
			var4.LabelFaces = nil
			var4.LabelVertices = nil
			if var3.ResizeH != 128 || var3.ResizeV != 128 {
				var4.Scale(var3.ResizeH, var3.ResizeV, var3.ResizeH)
			}
			var4.CalculateNormals(var3.Ambient+64, var3.Contrast+850, -30, -50, -30, true)
			var5 := []*model.Model{var2, var4}
			var2 = model.NewModel3(var5, 2)
		}
	}
	if e.LocModel != nil {
		if clientextras.LoopCycle >= e.LocStopCycle {
			e.LocModel = nil
		}
		if clientextras.LoopCycle >= e.LocStartCycle && clientextras.LoopCycle < e.LocStopCycle {
			var6 := e.LocModel
			var6.Translate(e.LocOffsetX-e.X, e.LocOffsetY-e.Y, e.LocOffsetZ-e.Z) // Java: ClientPlayer.java:203 @32f3062
			if e.DstYaw == 512 {
				var6.Rotate90()
				var6.Rotate90()
				var6.Rotate90()
			} else if e.DstYaw == 0x400 {
				var6.Rotate90()
				var6.Rotate90()
			} else if e.DstYaw == 1536 {
				var6.Rotate90()
			}
			var8 := []*model.Model{var2, var6}
			var2 = model.NewModel3(var8, 2)
			if e.DstYaw == 512 {
				var6.Rotate90()
			} else if e.DstYaw == 0x400 {
				var6.Rotate90()
				var6.Rotate90()
			} else if e.DstYaw == 1536 {
				var6.Rotate90()
				var6.Rotate90()
				var6.Rotate90()
			}
			var6.Translate(e.X-e.LocOffsetX, e.Y-e.LocOffsetY, e.Z-e.LocOffsetZ) // Java: ClientPlayer.java:226 @32f3062
		}
	}
	var2.SetUseAABBMouseCheck() // Java: ClientPlayer.java:229 @32f3062
	return var2
}

// Java: getTempModel2 (ClientPlayer.java:244-341 @2e62978; was
// getAnimatedModel).
func (e *ClientPlayer) GetTempModel2() *model.Model {
	// Java: ClientPlayer.java:245-253 — NEW in 254: while transmogged,
	// short-circuit to the NPC model (frame resolved from the player's own
	// active seq; no secondary frame, no walkmerge).
	if e.Transmog != nil {
		frame := -1 // Java: var2
		if e.PrimarySeqID >= 0 && e.PrimarySeqDelay == 0 {
			frame = seqtype.List[e.PrimarySeqID].Frames[e.PrimarySeqFrame]
		} else if e.SecondarySeqID >= 0 {
			frame = seqtype.List[e.SecondarySeqID].Frames[e.SecondarySeqFrame]
		}
		if e.seqModel == nil {
			e.seqModel = &model.Model{}
		}
		// Java: return this.transmog.getTempModel(var2, null, -1) — Go
		// GetTempModel takes the caller-owned target model first (Go
		// deviation replacing Java's Model.empty static).
		return e.Transmog.GetTempModel(e.seqModel, frame, -1, nil)
	}
	var2 := e.AppearanceHashCode
	var4 := -1
	var5 := -1
	var6 := -1
	var7 := -1
	if e.PrimarySeqID >= 0 && e.PrimarySeqDelay == 0 {
		var8 := seqtype.List[e.PrimarySeqID]
		var4 = var8.Frames[e.PrimarySeqFrame]
		if e.SecondarySeqID >= 0 && e.SecondarySeqID != e.SeqStandID {
			var5 = seqtype.List[e.SecondarySeqID].Frames[e.SecondarySeqFrame]
		}
		if var8.RightHand >= 0 {
			var6 = var8.RightHand
			// Java: `var2 += var6 - appearances[5] << 8` is 32-bit int arithmetic,
			// sign-extended into the long var2. int32(...) reproduces that wrap; Go's
			// 64-bit int would otherwise diverge for high righthand/lefthand values.
			// 245.2 normalizes 244's `<< 40`/`<< 48` literals to `<< 8`/`<< 16`
			// (ClientPlayer.java:275-283 @176a85f) — a no-op: Java masks int shift
			// counts to 5 bits (40&31=8, 48&31=16), so this port already matched.
			// Naming: Go seqtype.RightHand = Java replaceheldleft (opcode 6) and
			// LeftHand = replaceheldright (opcode 7); the slot/shift pairing is
			// consistent with 245.2 throughout.
			var2 += int64(int32((var6 - e.Appearances[5]) << 8))
		}
		if var8.LeftHand >= 0 {
			var7 = var8.LeftHand
			var2 += int64(int32((var7 - e.Appearances[3]) << 16))
		}
	} else if e.SecondarySeqID >= 0 {
		var4 = seqtype.List[e.SecondarySeqID].Frames[e.SecondarySeqFrame]
	}
	var15 := ModelCache.Find(var2)
	if var15 == nil {
		// Java: ClientPlayer.java:287-317 — 244 lazy-model barrier: request
		// every appearance part; while any is still loading, fall back to the
		// last complete composite (ModelCacheKey) or return nil. This is what
		// keeps an incomplete composite from ever being cached.
		needsModel := false
		for i := range 12 {
			var12 := e.Appearances[i]
			if var7 >= 0 && i == 3 {
				var12 = var7
			}
			if var6 >= 0 && i == 5 {
				var12 = var6
			}
			if var12 >= 256 && var12 < 512 && !idktype.Instances[var12-256].CheckModel() {
				needsModel = true
			}
			if var12 >= 512 && !objtype.List(var12-512).CheckWearModel(e.Gender) {
				needsModel = true
			}
		}
		if needsModel {
			if e.ModelCacheKey != -1 {
				var15 = ModelCache.Find(e.ModelCacheKey)
			}
			if var15 == nil {
				return nil
			}
		}
	}
	if var15 == nil {
		var9 := make([]*model.Model, 12)
		var10 := 0
		for i := range 12 {
			var12 := e.Appearances[i]
			if var7 >= 0 && i == 3 {
				var12 = var7
			}
			if var6 >= 0 && i == 5 {
				var12 = var6
			}
			if var12 >= 256 && var12 < 512 {
				// Java: ClientPlayer.java:333-336 — each part may be lazily
				// absent; skip nil parts like Java does.
				if idkModel := idktype.Instances[var12-256].GetModel(); idkModel != nil {
					var9[var10] = idkModel
					var10++
				}
			}
			if var12 >= 512 {
				var13 := objtype.List(var12 - 512)
				var14 := var13.GetWearModelNoCheck(e.Gender)
				if var14 != nil {
					var9[var10] = var14
					var10++
				}
			}
		}
		var15 = model.NewModel2(var9, var10)
		for i := range 5 {
			if e.Colors[i] != 0 {
				var15.Recolor(clientextras.Field1307[i][0], clientextras.Field1307[i][e.Colors[i]])
				if i == 1 {
					var15.Recolor(clientextras.Field1438[0], clientextras.Field1438[e.Colors[i]])
				}
			}
		}
		var15.PrepareAnim()
		var15.CalculateNormals(64, 850, -30, -50, -30, true)
		ModelCache.Put(var2, var15)
		// Java: ClientPlayer.java:361 — remember the last complete composite
		// as the reload fallback.
		e.ModelCacheKey = var2
	}
	if e.LowMemory {
		return var15
	}
	if e.seqModel == nil {
		e.seqModel = &model.Model{}
	}
	// Java: var22.set(shareAlpha(var6) & shareAlpha(var7), var11)
	// (ClientPlayer.java:330-331 @2e62978) — was the constant true at 245.2
	// (WS3). Go var4/var5 are Java 254's var6/var7 (primary/secondary
	// resolved frame ids); shareAlpha has no side effects, so && ≡ Java &.
	e.seqModel.ResetFromModel6(var15, animframe.ShareAlpha(var4) && animframe.ShareAlpha(var5))
	var16 := e.seqModel
	if var4 != -1 && var5 != -1 {
		var16.MaskAnimate(var5, var4, seqtype.List[e.PrimarySeqID].WalkMerge)
	} else if var4 != -1 {
		var16.Animate(var4)
	}
	var16.CalcBoundingCylinder()
	var16.LabelFaces = nil
	var16.LabelVertices = nil
	return var16
}

func (e *ClientPlayer) GetHeadModel() *model.Model {
	if !e.Visible {
		return nil
	}
	// NEW in 289 (ClientPlayer.java:413 @6834c72): a player shown as an npc has
	// that npc's head.
	if e.Transmog != nil {
		return e.Transmog.GetHead()
	}
	// Java: ClientPlayer.java:387-403 — 244 lazy-model barrier for the chat
	// head: request every head part; return nil while any is still loading.
	needsModel := false
	for i := range 12 {
		var5 := e.Appearances[i]
		if var5 >= 256 && var5 < 512 && !idktype.Instances[var5-256].CheckHead() {
			needsModel = true
		}
		if var5 >= 512 && !objtype.List(var5-512).CheckHeadModel(e.Gender) {
			needsModel = true
		}
	}
	if needsModel {
		return nil
	}
	var2 := make([]*model.Model, 12)
	var3 := 0
	for i := range 12 {
		var5 := e.Appearances[i]
		if var5 >= 256 && var5 < 512 {
			// Java: ClientPlayer.java:411-414 — head part may be lazily absent.
			if idkModel := idktype.Instances[var5-256].GetHeadModel(); idkModel != nil {
				var2[var3] = idkModel
				var3++
			}
		}
		if var5 >= 512 {
			var6 := objtype.List(var5 - 512).GetHeadModelNoCheck(e.Gender)
			if var6 != nil {
				var2[var3] = var6
				var3++
			}
		}
	}
	var7 := model.NewModel2(var2, var3)
	for i := range 5 {
		if e.Colors[i] != 0 {
			var7.Recolor(clientextras.Field1307[i][0], clientextras.Field1307[i][e.Colors[i]])
			if i == 1 {
				var7.Recolor(clientextras.Field1438[0], clientextras.Field1438[e.Colors[i]])
			}
		}
	}
	return var7
}

// Java: isReady (ClientPlayer.java:391 @2e62978; was isVisible in ≤245.2).
func (e *ClientPlayer) IsReady() bool {
	return e.Visible
}
