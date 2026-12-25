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
// the reference entity classes (jagex2/dash3d/entity @cc3781d) under JDK 25
// with tools/javaref/followup/EntityRun.java: 25 rounds of
//   - PathingEntity.teleport / moveAlongRoute on an entity of size 1-3 whose
//     primary animation is switched between four SeqTypes of priority 0..3
//     (796 calls; position, route arrays and length, the cancelled animation
//     and the sequence trigger after each);
//   - PlayerEntity.read on a generated appearance block, with every decoded
//     field, the formatted name and the 64-bit appearance hash;
//   - SpotAnimEntity's constructor and update over a SeqType until it
//     completes;
//   - the LocEntity constructor on the branch that does not draw from
//     Math.random, and the LocMergeEntity constructor;
//
// and, first, the two design-colour tables PlayerEntity reads from the client
// class (client.field1307 / field1438).
func TestEntityJavaRef(t *testing.T) {
	prevSeq, prevSpot := seqtype.Instances, spotanimtype.Instances
	t.Cleanup(func() { seqtype.Instances, spotanimtype.Instances = prevSeq, prevSpot })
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
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	bools := func(a []bool) string {
		var sb strings.Builder
		for _, v := range a {
			sb.WriteString(strconv.Itoa(bit(v)) + ",")
		}
		return sb.String()
	}
	state := func(e *entity.PathingEntity) string {
		return fmt.Sprintf("%d %d %d %d %d %s %s %s", e.X, e.Z, e.PrimarySeqID, e.PathLength, e.SeqTrigger, ints(e.PathTileX), ints(e.PathTileZ), bools(e.PathRunning))
	}

	var e *entity.NpcEntity
	var spot *entity.SpotAnimEntity
	line, checked := 0, 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line++
		in, want, _ := strings.Cut(sc.Text(), " => ")
		a := strings.Fields(in)
		var got string
		switch a[0] {
		case "tab":
			// tab <name> <row>|<row>|...
			var sb strings.Builder
			switch a[1] {
			case "field1307":
				for _, row := range clientextras.Field1307 {
					sb.WriteString(ints(row) + "|")
				}
			case "field1438":
				sb.WriteString(ints(clientextras.Field1438) + "|")
			default:
				t.Fatalf("line %d: unknown table %q", line, a[1])
			}
			got, want = sb.String(), a[2]
		case "seq":
			// seq <id> <frameCount> <replayoff> <priority> <delay,...>
			delay := list(a[5])
			frames := make([]int, len(delay))
			for i := range frames {
				frames[i] = i
			}
			s := &seqtype.SeqType{FrameCount: num(a[2]), Frames: frames, Delay: delay, ReplayOff: num(a[3]), Priority: num(a[4])}
			seqtype.Instances[num(a[1])] = s
			spotanimtype.Instances[num(a[1])] = &spotanimtype.SpotAnimType{Seq: s}
			continue
		case "ent":
			switch a[1] {
			case "new":
				e = entity.NewNpcEntity()
				e.Size = num(a[2])
			case "anim":
				e.PrimarySeqID = num(a[2])
			case "trig":
				e.SeqTrigger = num(a[2])
			case "tele": // jump x z
				e.Teleport(a[2] == "1", num(a[3]), num(a[4]))
			case "move": // run dir
				e.MoveAlongRoute(a[2] == "1", num(a[3]))
			default:
				t.Fatalf("line %d: unknown entity operation %q", line, a[1])
			}
			got = state(&e.PathingEntity)
		case "app":
			block, err := hex.DecodeString(a[1])
			if err != nil {
				t.Fatalf("line %d: %v", line, err)
			}
			p := NewPlayerEntity()
			p.Read(io.NewPacket(block))
			got = fmt.Sprintf("%d %d %s %s %d %d %d %d %d %d %d [%s] %d %d %d", p.Gender, p.HeadIcons, ints(p.Appearances), ints(p.Colors),
				p.SeqStandID, p.SeqTurnID, p.SeqWalkID, p.SeqTurnAroundID, p.SeqTurnLeftID, p.SeqTurnRightId, p.SeqRunID,
				p.Name, p.CombatLevel, p.AppearanceHashCode, bit(p.Visible))
			if p.NameNull {
				got += " name-null"
			}
		case "spot":
			switch a[1] {
			case "new": // id delay cycle x y z level; Java: new SpotAnimEntity(x, id, z, delay, y, level, cycle)
				spot = entity.NewSpotAnimEntity(num(a[5]), num(a[2]), num(a[7]), num(a[3]), num(a[6]), num(a[8]), num(a[4]))
				got = fmt.Sprintf("%d %d %d %d %d %d %d %d", spot.StartCycle, spot.Level, spot.X, spot.Y, spot.Z, spot.SeqFrame, spot.SeqCycle, bit(spot.SeqComplete))
			case "update":
				spot.Update(num(a[2]))
				got = fmt.Sprintf("%d %d %d", spot.SeqFrame, spot.SeqCycle, bit(spot.SeqComplete))
			}
		case "loc": // animated seq index level type z x
			l := entity.NewLocEntity(a[1] == "1", num(a[3]), num(a[4]), num(a[5]), seqtype.Instances[num(a[2])], num(a[6]), num(a[7]))
			got = fmt.Sprintf("%d %d %d %d %d %d %d", l.Level, l.Type, l.X, l.Z, l.Index, l.SeqFrame, l.SeqCycle)
		case "merge":
			m := entity.NewLocMergeEntity(num(a[1]), num(a[2]), num(a[3]), num(a[4]), num(a[5]), num(a[6]), num(a[7]), num(a[8]))
			got = fmt.Sprintf("%d %d %d %d %d %d %d %d", m.Plane, m.Layer, m.X, m.Z, m.LocIndex, m.Angle, m.Shape, m.LastCycle)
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
	if checked != line-4 || checked != 1245 {
		t.Fatalf("checked %d of %d lines, want 1245", checked, line)
	}
}

// TestLocEntityRandomStart covers the LocEntity branch the script cannot: an
// animated loc whose sequence loops starts on a random frame, part-way
// through it (LocEntity.java:38-40 @cc3781d: `(int) (Math.random() *
// frameCount)`, then `(int) (Math.random() * delay[frame])`).
func TestLocEntityRandomStart(t *testing.T) {
	s := &seqtype.SeqType{FrameCount: 4, Frames: []int{0, 1, 2, 3}, Delay: []int{3, 1, 7, 2}, ReplayOff: 0}
	seen := map[int]bool{}
	for range 400 {
		l := entity.NewLocEntity(true, 1, 0, 0, s, 5, 6)
		if l.SeqFrame < 0 || l.SeqFrame >= 4 || l.SeqCycle < 0 || l.SeqCycle >= s.Delay[l.SeqFrame] {
			t.Fatalf("frame %d cycle %d out of range", l.SeqFrame, l.SeqCycle)
		}
		seen[l.SeqFrame] = true
	}
	if len(seen) != 4 {
		t.Fatalf("400 animated locs started on %d of 4 frames", len(seen))
	}
}
