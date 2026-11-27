package playerentity

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
)

// Java: ClientPlayer extends ClientEntity extends ModelSource, so a player
// carries ModelSource.minY (ModelSource.java:13 @2e62978) from frame to frame.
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
