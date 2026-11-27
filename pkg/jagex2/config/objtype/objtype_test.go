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
