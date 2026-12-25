package client

import (
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	jio "github.com/zsrv/goscape-client/pkg/jagex2/io"
	"github.com/zsrv/goscape-client/pkg/sign/signlink"
)

// eekStdout returns what fn prints to standard output.
func eekStdout(t *testing.T, fn func()) string {
	t.Helper()
	prev := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = prev }()
	fn()
	_ = w.Close()
	os.Stdout = prev
	printed, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(printed)
}

// TestPosPacketChecksThrowEek: the six protocol checks of the npc and player
// position packets each report a line through signlink.reporterror and throw
// RuntimeException("eek") — the report text is not the exception's
// (client.java:3599-3608, 3697-3700, 7859-7868, 8355-8358 @cc3781d).
//
// RUN: tools/javaref/client225/EekSites.java makes the unmodified methods
// fail each check, from the states and packets below, and prints
//
//	npc-too-many: printed [Error: tester Too many npcs] and threw java.lang.RuntimeException: eek
//	npc-size: printed [Error: tester size mismatch in getnpcpos - pos:1 psize:3] and threw java.lang.RuntimeException: eek
//	npc-null-entry: printed [Error: tester null entry in npc list - pos:0 size:2] and threw java.lang.RuntimeException: eek
//	player-too-many: printed [Error: tester Too many players] and threw java.lang.RuntimeException: eek
//	player-size: printed [Error: Error packet size mismatch in getplayer pos:2 psize:1] and threw java.lang.RuntimeException: eek
//	player-null-entry: printed [Error: tester null entry in pl list - pos:0 size:2] and threw java.lang.RuntimeException: eek
//
// The two "null entry" checks cannot fail on a packet alone (every id a
// packet keeps is stamped with the current cycle, and only ids with another
// stamp are dropped), so those cases give the client one array for both the
// id list and the removal list, on both sides.
func TestPosPacketChecksThrowEek(t *testing.T) {
	prevReport, prevLoop := signlink.ReportError, clientextras.LoopCycle
	t.Cleanup(func() { signlink.ReportError, clientextras.LoopCycle = prevReport, prevLoop })
	signlink.ReportError = true
	clientextras.LoopCycle = 100

	mk := func() *Client {
		c := NewClient()
		c.Username = "tester"
		return c
	}
	for _, tc := range []struct {
		name   string
		call   func()
		report string
	}{
		{"npc-too-many", func() {
			c := mk()
			c.NPCCount = 2
			c.NPCIDs[0], c.NPCIDs[1] = 5, 6
			c.NPCs[5], c.NPCs[6] = entity.NewNpcEntity(), entity.NewNpcEntity()
			c.GetNpcPos(jio.NewPacket([]byte{0x03}), 1)
		}, "Error: tester Too many npcs"},
		{"npc-size", func() {
			mk().GetNpcPos(jio.NewPacket([]byte{0x00}), 3)
		}, "Error: tester size mismatch in getnpcpos - pos:1 psize:3"},
		{"npc-null-entry", func() {
			c := mk()
			c.EntityRemovalIDs = c.NPCIDs
			c.NPCCount = 3
			for i := range 3 {
				c.NPCIDs[i] = 7 + i
				c.NPCs[7+i] = entity.NewNpcEntity()
			}
			c.GetNpcPos(jio.NewPacket([]byte{0x03, 0x38}), 2)
		}, "Error: tester null entry in npc list - pos:0 size:2"},
		{"player-too-many", func() {
			c := mk()
			c.PlayerCount = 1
			c.PlayerIDs[0] = 5
			c.Players[5] = playerentity.NewPlayerEntity()
			c.GetPlayer(jio.NewPacket([]byte{0x02, 0x80}), 2)
		}, "Error: tester Too many players"},
		{"player-size", func() {
			mk().GetPlayer(jio.NewPacket([]byte{0x00, 0x00}), 1)
		}, "Error: Error packet size mismatch in getplayer pos:2 psize:1"},
		{"player-null-entry", func() {
			c := mk()
			c.EntityRemovalIDs = c.PlayerIDs
			c.PlayerCount = 3
			for i := range 3 {
				c.PlayerIDs[i] = 7 + i
				c.Players[7+i] = playerentity.NewPlayerEntity()
			}
			c.GetPlayer(jio.NewPacket([]byte{0x01, 0x9C}), 2)
		}, "Error: tester null entry in pl list - pos:0 size:2"},
	} {
		left := "returned"
		printed := eekStdout(t, func() {
			defer func() {
				if r := recover(); r != nil {
					left = fmt.Sprintf("threw %v", r)
				}
			}()
			tc.call()
		})
		if printed != tc.report+"\n" || left != "threw eek" {
			t.Errorf("%s: printed [%s] and %s; Java printed [%s] and threw eek", tc.name, printed, left, tc.report)
		}
	}
}
