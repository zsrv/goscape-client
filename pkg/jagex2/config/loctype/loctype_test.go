package loctype_test

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/loctype"
	jio "github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// TestUnsetNameConcatenatesAsNull covers LocType.name (LocType.java:181,247
// @cc3781d): null unless opcode 2 sets it, and only ever concatenated by the
// client, where null becomes the text "null". Expected strings were taken by
// RUNNING the Java class (JDK 25); loc 1588 of the 225 cache is such a loc
// and its menu entry is "Examine @cya@null".
func TestUnsetNameConcatenatesAsNull(t *testing.T) {
	loc := loctype.NewLocType()
	loc.Reset()
	loc.Decode(jio.NewPacket([]byte{0}))
	if got := "Examine @cya@" + loc.Name; got != "Examine @cya@null" || !loc.NameNull {
		t.Errorf("no opcode 2: %q NameNull=%t, Java \"Examine @cya@null\" (null)", got, loc.NameNull)
	}
	loc.Decode(jio.NewPacket([]byte{2, '\n', 0}))
	if got := "x" + loc.Name; got != "x" || loc.NameNull {
		t.Errorf("empty opcode 2: %q NameNull=%t, Java \"x\" (non-null)", got, loc.NameNull)
	}
	loc.Reset()
	if got := "x" + loc.Name; got != "xnull" || !loc.NameNull {
		t.Errorf("after Reset: %q NameNull=%t, Java \"xnull\" (null)", got, loc.NameNull)
	}
}
