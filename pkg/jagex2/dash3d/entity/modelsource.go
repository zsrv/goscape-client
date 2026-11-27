package entity

import "github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"

type ModelSource interface {
	// GetTempModel resolves the source's current drawable model.
	// Java: ModelSource.getTempModel (ModelSource.java:25 @2e62978; was
	// getModel in ≤245.2).
	GetTempModel() *model.Model
}

// MinYSource is a ModelSource that carries Java's ModelSource.minY as a field
// of its own: every source except *model.Model, whose minY is the model's.
type MinYSource interface {
	ModelSource
	SourceMinY() int
	SetSourceMinY(minY int)
}

// SourceBase is the state Java's ModelSource base class gives every entity,
// obj stack, projectile, spotanim and animated loc: `minY = 1000`
// (ModelSource.java:13 @2e62978), overwritten by ModelSource.worldRender with
// the minY of the model it has just resolved (ModelSource.java:16-22). World
// reads it for the occlusion test of the NEXT draw of that source
// (World.java:1321, 1493, 1549), so it has to live on the source: an entity is
// re-added to the scene every frame, but its minY carries over.
//
// The zero value reports 1000, so a source built without a constructor still
// starts like Java's.
type SourceBase struct {
	minY    int
	minYSet bool
}

// SourceMinY is Java's `source.minY`.
func (b *SourceBase) SourceMinY() int {
	if !b.minYSet {
		return 1000
	}
	return b.minY
}

// SetSourceMinY is Java's `minY = model.minY` in ModelSource.worldRender.
func (b *SourceBase) SetSourceMinY(minY int) {
	b.minY, b.minYSet = minY, true
}

// ModelSourceOf wraps a concrete *Model as a ModelSource, returning a genuine
// nil interface (not a typed-nil) when m is nil. This is required wherever a
// possibly-nil static loc model flows into a ModelSource field: Java's
// `ModelSource ref = (Model) null` is null, but Go's interface holding a typed
// nil pointer compares != nil, which would defeat the scene's `!= nil` add/draw
// guards and panic at draw. Java: the `model = loc.getModel(...)` assignments in
// World.addLoc (rev-244) where getModel may return null.
func ModelSourceOf(m *model.Model) ModelSource {
	if m == nil {
		return nil
	}
	return m
}

// ObjSourceOf wraps a possibly-nil *ClientObj as a ModelSource, returning a
// genuine nil interface when o is nil — the same typed-nil trap ModelSourceOf
// guards (a typed-nil would pass the scene's `!= nil` draw guards and panic
// in GetTempModel's nil receiver). Java: showObject passes its second/third
// ClientObj refs, which may be null, straight into World.setObj
// (Client.java:7953-7964 @2e62978).
func ObjSourceOf(o *ClientObj) ModelSource {
	if o == nil {
		return nil
	}
	return o
}
