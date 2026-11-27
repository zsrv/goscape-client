package world3d

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
)

// The occlusion tests of decor and sprites read `node.model.minY`, the field
// of the node's SOURCE (World3D.java:1365, 1563, 1632 @01f1608), and
// ModelSource.draw stores the resolved model's minY there before drawing
// (ModelSource.java:15-21); Model overrides draw, so a static Model answers
// with its own minY and is never written. READ from the Java.
func TestSourceMinYLivesOnTheSource(t *testing.T) {
	static := &model.Model{MinY: 77}
	if got := sourceMinY(static); got != 77 {
		t.Errorf("static model: sourceMinY = %d, want its own MinY 77", got)
	}
	setSourceMinY(static, &model.Model{MinY: 5})
	if static.MinY != 77 {
		t.Errorf("static model: MinY changed to %d; Model.draw does not store into the source", static.MinY)
	}

	// An entity is re-added to the scene every frame (a new Sprite node), but
	// the value its last draw left stays on the entity.
	obj := entity.NewClientObj()
	if got := sourceMinY(obj); got != 1000 {
		t.Errorf("undrawn entity: sourceMinY = %d, Java's field initialiser is 1000", got)
	}
	setSourceMinY(obj, &model.Model{MinY: 231})
	if got := sourceMinY(obj); got != 231 {
		t.Errorf("drawn entity: sourceMinY = %d, want the resolved model's 231", got)
	}
}
