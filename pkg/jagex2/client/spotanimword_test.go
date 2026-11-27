package client

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// javaSpotanimWords is the output of tools/javaref/followup/SpotanimWord.java:
// Client.getPlayerExtendedInfo (Client.java:8234-8247 @2e62978) and
// getNpcPosExtended (8458-8471) on the unmodified client, loopCycle 1000.
const javaSpotanimWords = `word 00640005 id 5: player id 5 height 100 lastCycle 1005 frame -1 cycle 0 | npc id 5 height 100 lastCycle 1005 frame -1 cycle 0
word 00000000 id 65535: player id -1 height 0 lastCycle 1000 frame 0 cycle 0 | npc id -1 height 0 lastCycle 1000 frame 0 cycle 0
word 0000FFFF id 5: player id 5 height 0 lastCycle 66535 frame -1 cycle 0 | npc id 5 height 0 lastCycle 66535 frame -1 cycle 0
word 00010000 id 5: player id 5 height 1 lastCycle 1000 frame 0 cycle 0 | npc id 5 height 1 lastCycle 1000 frame 0 cycle 0
word 7FFFFFFF id 5: player id 5 height 32767 lastCycle 66535 frame -1 cycle 0 | npc id 5 height 32767 lastCycle 66535 frame -1 cycle 0
word 80000000 id 5: player id 5 height -32768 lastCycle 1000 frame 0 cycle 0 | npc id 5 height -32768 lastCycle 1000 frame 0 cycle 0
word 80000001 id 5: player id 5 height -32768 lastCycle 1001 frame -1 cycle 0 | npc id 5 height -32768 lastCycle 1001 frame -1 cycle 0
word FF9C0003 id 5: player id 5 height -100 lastCycle 1003 frame -1 cycle 0 | npc id 5 height -100 lastCycle 1003 frame -1 cycle 0
word FFFF0000 id 5: player id 5 height -1 lastCycle 1000 frame 0 cycle 0 | npc id 5 height -1 lastCycle 1000 frame 0 cycle 0
word FFFFFFFF id 5: player id 5 height -1 lastCycle 66535 frame -1 cycle 0 | npc id 5 height -1 lastCycle 66535 frame -1 cycle 0`

// TestSpotanimWordIsSigned reads the spotanim word of the player and npc
// extended info as Java does: g4() is a signed int, so the height
// (`word >> 16`) is negative when the top bit is set and the delay is the low
// 16 bits. Packet.G4 returns the signed value, and the two readers use it as
// it comes; this pins them against the reference output.
func TestSpotanimWordIsSigned(t *testing.T) {
	prev := clientextras.LoopCycle
	t.Cleanup(func() { clientextras.LoopCycle = prev })
	clientextras.LoopCycle = 1000

	c := NewClient()
	words := []uint32{0x00640005, 0x00000000, 0x0000FFFF, 0x00010000, 0x7FFFFFFF, 0x80000000, 0x80000001, 0xFF9C0003, 0xFFFF0000, 0xFFFFFFFF}
	want := strings.Split(javaSpotanimWords, "\n")
	for k, w := range words {
		id := 5
		if k == 1 {
			id = 65535
		}
		word := []byte{byte(id >> 8), byte(id), byte(w >> 24), byte(w >> 16), byte(w >> 8), byte(w)}

		player := playerentity.NewClientPlayer()
		c.GetPlayerExtended2(0, 0x100, io.NewPacket(word), player)

		npc := entity.NewClientNpc()
		c.EntityUpdateCount = 1
		c.EntityUpdateIDs = []int{0}
		c.NPCs = []*entity.ClientNpc{npc}
		c.GetNpcPosExtended(io.NewPacket(append([]byte{0x40}, word...)))

		got := fmt.Sprintf("word %08X id %d: player id %d height %d lastCycle %d frame %d cycle %d | npc id %d height %d lastCycle %d frame %d cycle %d", w, id,
			player.SpotanimID, player.SpotanimOffset, player.SpotanimLastCycle, player.SpotanimFrame, player.SpotanimCycle,
			npc.SpotanimID, npc.SpotanimOffset, npc.SpotanimLastCycle, npc.SpotanimFrame, npc.SpotanimCycle)
		if got != want[k] {
			t.Errorf("\n got %s\nJava %s", got, want[k])
		}
	}
}
