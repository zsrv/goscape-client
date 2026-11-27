package model

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/metadata"
)

// TestMinYBeforeBounds pins Java's ModelSource.minY field initialiser (1000)
// on a model whose bounds have not been computed. Expected values from running
// tools/javaref/followup/MinYDefault.java against the reference classes
// @32f3062:
//
//	Model(int) 1000
//	Model(int,Model[]) 1000
//	Model(boolean,boolean,Model,boolean) 1000
//	Model(boolean,boolean,Model,boolean) of a model with minY 77: 1000
//	Model(boolean,Model,boolean) of a model with minY 77: 77
//	Model(boolean,Model[],int) 0
func TestMinYBeforeBounds(t *testing.T) {
	prev := Metadata
	t.Cleanup(func() { Metadata = prev })
	Metadata = []*metadata.Metadata{{}} // an empty model: no points, no faces
	if got := NewModel1(0).MinY; got != 1000 {
		t.Errorf("NewModel1: MinY = %d, want 1000", got)
	}
	merged := NewModel2(nil, 0)
	if merged.MinY != 1000 {
		t.Errorf("NewModel2: MinY = %d, want 1000", merged.MinY)
	}
	merged.VertexX, merged.VertexY, merged.VertexZ = []int{}, []int{}, []int{}
	if got := NewModel4(merged, true, true, true).MinY; got != 1000 {
		t.Errorf("NewModel4: MinY = %d, want 1000", got)
	}
	merged.MinY = 77
	if got := NewModel4(merged, true, true, true).MinY; got != 1000 {
		t.Errorf("NewModel4 of a model with MinY 77: MinY = %d, want 1000", got)
	}
	if got := NewModel5(merged, false, false).MinY; got != 77 {
		t.Errorf("NewModel5 of a model with MinY 77: MinY = %d, want 77", got)
	}
	if got := NewModel3(nil, 0).MinY; got != 0 {
		t.Errorf("NewModel3: MinY = %d, want 0", got)
	}
}
