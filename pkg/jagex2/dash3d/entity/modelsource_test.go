package entity

import "testing"

// TestObjSourceOfNil verifies ObjSourceOf normalizes a nil *ClientObj to a
// genuine nil interface — a typed-nil would pass the scene's `!= nil` draw
// guards and panic inside GetTempModel (nil receiver). Same trap class as
// ModelSourceOf (see its doc comment).
func TestObjSourceOfNil(t *testing.T) {
	if src := ObjSourceOf(nil); src != nil {
		t.Fatalf("ObjSourceOf(nil) = %#v, want nil interface", src)
	}
}

// TestObjSourceOfNonNil verifies a real ClientObj passes through unwrapped,
// preserving the lazy per-frame GetTempModel resolution.
func TestObjSourceOfNonNil(t *testing.T) {
	o := NewClientObj()
	if src := ObjSourceOf(o); src != ModelSource(o) {
		t.Fatalf("ObjSourceOf(o) = %#v, want the ClientObj itself", src)
	}
}

// Every Java class that extends ModelSource without being a Model carries the
// base class's minY (ModelSource.java:13 @2e62978).
var (
	_ MinYSource = (*ClientNpc)(nil)
	_ MinYSource = (*ClientObj)(nil)
	_ MinYSource = (*ClientProj)(nil)
	_ MinYSource = (*MapSpotAnim)(nil)
	_ MinYSource = (*ClientLocAnim)(nil)
)

func TestSourceBaseStartsAt1000(t *testing.T) {
	for name, src := range map[string]MinYSource{
		"ClientNpc":      NewClientNpc(),
		"ClientObj":      NewClientObj(),
		"zero ClientObj": &ClientObj{},
	} {
		if got := src.SourceMinY(); got != 1000 {
			t.Errorf("%s: SourceMinY() = %d, want 1000", name, got)
		}
		src.SetSourceMinY(0)
		if got := src.SourceMinY(); got != 0 {
			t.Errorf("%s: SourceMinY() after SetSourceMinY(0) = %d, want 0", name, got)
		}
	}
}
