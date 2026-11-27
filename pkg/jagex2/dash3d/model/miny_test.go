package model

import "testing"

// TestMinYBeforeBounds pins Java's ModelSource.minY field initialiser (1000)
// on a model whose bounds have not been computed. Expected values from RUNNING
// tools/javaref/followup/MinYDefault.java against the reference classes
// @01f1608:
//
//	Model(int,Model[]) 1000
//	Model(Model,boolean,boolean,boolean) 1000
//	Model(Model,boolean,boolean,boolean) of a model with minY 77: 1000
//	Model(boolean,boolean,Model) of a model with minY 77: 77
//	Model(boolean,int,Model[]) 0
//
// Model(int), the loader, is covered by TestCacheModelsJavaRef (config), which
// needs a cache.
func TestMinYBeforeBounds(t *testing.T) {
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
