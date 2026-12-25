package entity

import (
	"math/rand"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/loctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/seqtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
)

// ClientLocAnim is a self-animating scene loc. Java: rev-244 ClientLocAnim
// extends ModelSource. It is stored directly as a scene node's ModelSource
// (Wall.Model{A,B}, Sprite.Model, Decor.Model, GroundDecor.Model); each draw,
// GetTempModel advances the seq frame against Client's global loop cycle and
// returns the current-frame loc model. This replaces the rev-225 LocEntity-list
// + Client.PushLocs per-frame model-swap mechanism.
type ClientLocAnim struct {
	SourceBase // Java: ClientLocAnim extends ModelSource

	Index       int
	Shape       int
	Angle       int
	HeightmapSW int
	HeightmapSE int
	HeightmapNE int
	HeightmapNW int
	Seq         *seqtype.SeqType
	SeqFrame    int
	SeqCycle    int
	// NEW in 289: the loc's own MultiVarbit and MultiLoc (loctype.LocType).
	MultiVarbit int
	MultiLoc    []int
}

// App is the client whose variables decide which loc a multiloc shows.
// Client.Load sets it. Java 289: static ClientLocAnim.app
// (ClientLocAnim.java:32 @6834c72), the Client itself; the interface stands in
// for it because the client package imports this one.
var App interface {
	Varbit(id int) int
}

// NewClientLocAnim is a loc with animation seq, or -1 for none (289: a
// multiloc is a ClientLocAnim whether it moves or not). It mirrors rev-244
// ClientLocAnim(int heightmapNW, int heightmapNE, int heightmapSW, int shape, int angle, boolean randomFrame, int
// heightmapSE, int index, int seq).
//
// Heightmap naming: the four corner heights are, by world position,
// SW=[x][z], SE=[x+1][z], NE=[x+1][z+1], NW=[x][z+1]. The rev-244 source calls
// this ctor with a permuted arg order whose labels (heightNE/heightNW/...) are
// swapped relative to Go's; callers here pass by the matching value, so a loc
// caller writes NewClientLocAnim(heightNW, heightNE, heightSW, ..., heightSE,
// ...). The stored fields then feed GetTempModel in the same positional order
// the static loc.GetModel call uses, keeping the two paths identical.
func NewClientLocAnim(heightmapNW, heightmapNE, heightmapSW, shape, angle int, randomFrame bool, heightmapSE, index, seq int) *ClientLocAnim {
	e := &ClientLocAnim{
		Index:       index,
		Shape:       shape,
		Angle:       angle,
		HeightmapSW: heightmapSW,
		HeightmapSE: heightmapSE,
		HeightmapNE: heightmapNE,
		HeightmapNW: heightmapNW,
	}
	if seq != -1 {
		e.Seq = seqtype.List[seq]
		e.SeqCycle = clientextras.LoopCycle
		// Java: seq.loops (rev-225 name: ReplayOff). Java numFrames = Go NumFrames.
		if randomFrame && e.Seq.ReplayOff != -1 {
			e.SeqFrame = int(rand.Float64() * float64(e.Seq.NumFrames))
			e.SeqCycle -= int(rand.Float64() * float64(e.Seq.GetDelay(e.SeqFrame)))
		}
	}
	loc := loctype.List(index)
	e.MultiVarbit = loc.MultiVarbit
	e.MultiLoc = loc.MultiLoc
	return e
}

// GetTempModel advances the animation against Client.loopCycle and returns
// the current-frame model. Java: ClientLocAnim.getTempModel @2e62978 (was
// getModel in ≤245.2). A multiloc returns the model of the loc its varbit
// names now, or nil when it names none (289).
//
// When an animation has just ended, the 289 deobfuscation goes on to read the
// frame of the animation it has set to null (ClientLocAnim.java:97-98
// @6834c72). 274 and the TypeScript client of 289 draw the loc without a
// frame, and so does this.
func (e *ClientLocAnim) GetTempModel() *model.Model {
	if e.Seq != nil {
		delta := clientextras.LoopCycle - e.SeqCycle
		if delta > 100 && e.Seq.ReplayOff > 0 {
			delta = 100
		}

		for delta > e.Seq.GetDelay(e.SeqFrame) {
			delta -= e.Seq.GetDelay(e.SeqFrame)
			e.SeqFrame++

			if e.SeqFrame < e.Seq.NumFrames {
				continue
			}

			e.SeqFrame -= e.Seq.ReplayOff

			if e.SeqFrame < 0 || e.SeqFrame >= e.Seq.NumFrames {
				e.Seq = nil
				break
			}
		}

		e.SeqCycle = clientextras.LoopCycle - delta
	}

	transformId := -1
	if e.Seq != nil {
		transformId = e.Seq.Frames[e.SeqFrame]
	}

	index := e.Index
	if e.MultiLoc != nil {
		value := App.Varbit(e.MultiVarbit)
		if value < 0 || value >= len(e.MultiLoc) || e.MultiLoc[value] == -1 {
			return nil
		}
		index = e.MultiLoc[value]
	}

	return loctype.List(index).GetModel(e.Shape, e.Angle, e.HeightmapSW, e.HeightmapSE, e.HeightmapNE, e.HeightmapNW, transformId)
}
