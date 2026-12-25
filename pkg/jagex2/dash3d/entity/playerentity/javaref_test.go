package playerentity

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/seqtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/spotanimtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// TestEntityJavaRef replays testdata/javaref_entity.txt, recorded by RUNNING
// the reference entity classes (jagex2/dash3d @01f1608) under JDK 25 with
// tools/javaref/followup/EntityRun.java: 25 rounds of
//   - ClientEntity.move / step / hit / clearRoute on an entity whose primary
//     animation is switched between four SeqTypes with postanim_mode -1..2
//     (1000 calls, full state after each);
//   - ClientPlayer.read on a generated appearance block, with the decoded
//     fields, the formatted name and the model hash;
//   - MapSpotAnim's constructor and update over a SeqType until it completes.
func TestEntityJavaRef(t *testing.T) {
	prevSeq, prevSpot := seqtype.Instances, spotanimtype.Instances
	t.Cleanup(func() { seqtype.Instances, spotanimtype.Instances = prevSeq, prevSpot })
	prevCycle := clientextras.LoopCycle
	t.Cleanup(func() { clientextras.LoopCycle = prevCycle })
	seqtype.Instances = make([]*seqtype.SeqType, 4)
	spotanimtype.Instances = make([]*spotanimtype.SpotAnimType, 4)

	f, err := os.Open("testdata/javaref_entity.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	num := func(s string) int {
		v, err := strconv.Atoi(s)
		if err != nil {
			t.Fatalf("bad integer %q", s)
		}
		return v
	}
	list := func(s string) []int {
		var out []int
		for part := range strings.SplitSeq(strings.TrimSuffix(s, ","), ",") {
			out = append(out, num(part))
		}
		return out
	}
	ints := func(a []int) string {
		var sb strings.Builder
		for _, v := range a {
			sb.WriteString(strconv.Itoa(v) + ",")
		}
		return sb.String()
	}
	bools := func(a []bool) string {
		var sb strings.Builder
		for _, v := range a {
			if v {
				sb.WriteString("1,")
			} else {
				sb.WriteString("0,")
			}
		}
		return sb.String()
	}
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	state := func(e *entity.ClientEntity) string {
		return fmt.Sprintf("%d %d %d %d %d %d %s %s %s %s %s %s", e.X, e.Z, e.PrimarySeqID, e.PathLength, e.PreanimRouteLength, e.SeqTrigger,
			ints(e.PathTileX), ints(e.PathTileZ), bools(e.PathRunning), ints(e.Damage[:]), ints(e.DamageType[:]), ints(e.DamageCycle[:]))
	}

	var e *entity.ClientNpc
	var spot *entity.MapSpotAnim
	line, checked := 0, 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line++
		in, want, _ := strings.Cut(sc.Text(), " => ")
		a := strings.Fields(in)
		var got string
		switch a[0] {
		case "seq":
			// seq <id> <numFrames> <loops> <postanim_mode> <delay,...>
			delay := list(a[5])
			frames := make([]int, len(delay))
			for i := range frames {
				frames[i] = i
			}
			s := &seqtype.SeqType{FrameCount: num(a[2]), Frames: frames, Delay: delay, ReplayOff: num(a[3]), PostanimMode: num(a[4])}
			seqtype.Instances[num(a[1])] = s
			spotanimtype.Instances[num(a[1])] = &spotanimtype.SpotAnimType{Seq: s}
			continue
		case "ent":
			switch a[1] {
			case "new":
				e = entity.NewClientNpc()
				e.Size = num(a[2])
			case "anim":
				e.PrimarySeqID = num(a[2])
			case "tele": // script: x, jump, z; Java 244 move(teleport, x, z)
				e.Teleport(a[3] == "1", num(a[2]), num(a[4]))
			case "move": // script: dir, run; Java 244 step(dir, run)
				e.MoveAlongRoute(a[3] == "1", num(a[2]))
			case "hit": // script: loopCycle, value, type; Java 244 hit(type, value) reads Client.loopCycle
				clientextras.LoopCycle = num(a[2])
				e.Hit(num(a[4]), num(a[3]))
			case "abort":
				e.ClearRoute()
			default:
				t.Fatalf("line %d: unknown entity operation %q", line, a[1])
			}
			got = state(&e.ClientEntity)
		case "app":
			block, err := hex.DecodeString(a[1])
			if err != nil {
				t.Fatalf("line %d: %v", line, err)
			}
			p := NewClientPlayer()
			p.Read(io.NewPacket(block))
			got = fmt.Sprintf("%d %d %s %s %d %d %d %d %d %d %d [%s] %d %d %d", p.Gender, p.HeadIcons, ints(p.Appearances), ints(p.Colors),
				p.SeqStandID, p.SeqTurnID, p.SeqWalkID, p.SeqTurnAroundID, p.SeqTurnLeftID, p.SeqTurnRightId, p.SeqRunID,
				p.Name, p.CombatLevel, p.AppearanceHashCode, bit(p.Visible))
		case "spot":
			switch a[1] {
			case "new":
				// Java 244: new MapSpotAnim(z, x, level, spotanim, y, delay, loopCycle);
				// Go: NewMapSpotAnim(x, spotanim, z, delay, y, level, loopCycle)
				spot = entity.NewMapSpotAnim(6464, num(a[2]), 6464, num(a[3]), -100, 0, num(a[4]))
				got = strconv.Itoa(spot.StartCycle)
			case "update":
				spot.Update(num(a[2]))
				got = fmt.Sprintf("%d %d %d", spot.SeqFrame, spot.SeqCycle, bit(spot.SeqComplete))
			}
		default:
			t.Fatalf("line %d: unknown operation %q", line, a[0])
		}
		checked++
		if got != want {
			t.Fatalf("line %d: %s\n got  %s\n Java %s", line, in, got, want)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if checked != line-4 || checked < 1100 {
		t.Fatalf("checked %d of %d lines", checked, line)
	}
}
