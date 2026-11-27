package objtype_test

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/objtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// TestDecodeCostIsSigned covers opcode 12 (ObjType.java:270 @cc3781d):
// cost is a g4() value, a signed int in Java. Expected values were taken by
// RUNNING jagex2.config.ObjType.decode (JDK 25) over the same bytes.
func TestDecodeCostIsSigned(t *testing.T) {
	cases := []struct {
		operand [4]byte
		want    int
	}{
		{[4]byte{0x00, 0x00, 0x00, 0x01}, 1},
		{[4]byte{0x7F, 0xFF, 0xFF, 0xFF}, 2147483647},
		{[4]byte{0x80, 0x00, 0x00, 0x00}, -2147483648},
		{[4]byte{0xFF, 0xFF, 0xFF, 0xFF}, -1},
		{[4]byte{0xC4, 0x65, 0x36, 0x00}, -1000000000},
	}
	for _, c := range cases {
		obj := objtype.NewObjType()
		obj.Reset()
		obj.Decode(io.NewPacket([]byte{12, c.operand[0], c.operand[1], c.operand[2], c.operand[3], 0}))
		if obj.Cost != c.want {
			t.Errorf("cost for % X = %d, Java %d", c.operand, obj.Cost, c.want)
		}
	}
}

// TestUnsetNameConcatenatesAsNull covers ObjType.name (ObjType.java:198,244
// @cc3781d): Java leaves it null unless opcode 2 sets it, and the client
// builds its menu and examine text by concatenation, where null becomes the
// text "null". Expected strings were taken by RUNNING the Java class (JDK
// 25): "x" + name is "xnull" for a definition without opcode 2 and after
// reset(), and "x" when opcode 2 carries an empty string.
func TestUnsetNameConcatenatesAsNull(t *testing.T) {
	obj := objtype.NewObjType()
	if got := "x" + obj.Name; got != "xnull" || !obj.NameNull {
		t.Errorf("new: %q NameNull=%t, Java \"xnull\" (null)", got, obj.NameNull)
	}
	obj.Reset()
	obj.Decode(io.NewPacket([]byte{0}))
	if got := "Take @lre@" + obj.Name; got != "Take @lre@null" || !obj.NameNull {
		t.Errorf("no opcode 2: %q NameNull=%t, Java \"Take @lre@null\" (null)", got, obj.NameNull)
	}
	obj.Decode(io.NewPacket([]byte{2, '\n', 0}))
	if got := "x" + obj.Name; got != "x" || obj.NameNull {
		t.Errorf("empty opcode 2: %q NameNull=%t, Java \"x\" (non-null)", got, obj.NameNull)
	}
	obj.Reset()
	if got := "x" + obj.Name; got != "xnull" || !obj.NameNull {
		t.Errorf("after Reset: %q NameNull=%t, Java \"xnull\" (null)", got, obj.NameNull)
	}
}
