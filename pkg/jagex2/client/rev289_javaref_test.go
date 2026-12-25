package client

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/iftype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/loctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/npctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/objtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/varbittype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/world"
	jio "github.com/zsrv/goscape-client/pkg/jagex2/io"
	"github.com/zsrv/goscape-client/pkg/jagex2/wordfilter/wordpack"
)

// rev289Say has a staff level, or whether it is the own player, and a text.
var rev289Say = regexp.MustCompile(`^(\w+) \[(.*)\]$`)

// TestRev289JavaRef replays testdata/javaref_rev289.txt: what 289 changed in
// the client, recorded by RUNNING the reference Client
// (tools/javaref/followup/Rev289.java @6834c72, which describes the lines).
// The text a player reads of what they typed, the prefixes for colour and
// movement in any case and at most one of each, the reach of a SOUND_AREA, the
// attack option between two players with a team, the ignore list before the
// friend server has answered, the packets with another format or meaning, and
// what of a player's speech reaches the chat box.
func TestRev289JavaRef(t *testing.T) {
	f, err := os.Open("testdata/javaref_rev289.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	prevLowMem, prevLogic := LowMemory, CycleLogic4
	t.Cleanup(func() { LowMemory, CycleLogic4 = prevLowMem, prevLogic })
	LowMemory = false
	prevLists, prevObjs, prevObjCount := iftype.List, objtype.Cache, objtype.Count
	prevLocs, prevVarbits := loctype.Cache, varbittype.List
	t.Cleanup(func() {
		iftype.List, objtype.Cache, objtype.Count = prevLists, prevObjs, prevObjCount
		loctype.Cache, varbittype.List = prevLocs, prevVarbits
		model.PickedCount = 0
	})
	objtype.Cache = slices.Repeat([]*objtype.ObjType{{Index: 5, Xan2D: 100, Yan2D: 200, Zoom2D: 2000}}, 10)

	player := func(level, team int) *playerentity.ClientPlayer {
		p := namedPlayer("Bob", level)
		p.Team = team
		return p
	}
	client := func() *Client {
		c := nullStringsClient("Bob")
		c.MainLayerID, c.ReportAbuseInterfaceID, c.ChatComId = -1, -1, -1
		return c
	}
	interfaces := func() (com, inv *iftype.IfType) {
		inv = &iftype.IfType{InvSlotObjId: make([]int, 200), InvSlotObjCount: make([]int, 200)}
		for _, i := range []int{0, 1, 199} {
			inv.InvSlotObjId[i], inv.InvSlotObjCount[i] = 7, 9
		}
		iftype.List = []*iftype.IfType{nil, {}, inv}
		return iftype.List[1], inv
	}
	multilocs := func() {
		loctype.Cache = make([]*loctype.LocType, 20)
		for i := range loctype.Cache {
			loctype.Cache[i] = &loctype.LocType{Index: i, Name: fmt.Sprint("Loc ", i)}
		}
		loctype.Cache[1].MultiLoc = []int{2, 3, -1, 4}
		loctype.Cache[2].Op = []string{"Open", "", "", "", ""}
		loctype.Cache[4].Op = []string{"", "Close", "", "", "Pick-lock"}
		varbittype.List = []*varbittype.VarbitType{{BaseVar: 1, StartBit: 2, EndBit: 4}}
	}
	null := func(s string, isNull bool) string {
		if isNull {
			return "null"
		}
		return s
	}
	counts := map[string]int{}
	for sc := bufio.NewScanner(f); sc.Scan(); {
		in, want, ok := strings.Cut(sc.Text(), " =>")
		kind, args, _ := strings.Cut(in, " ")
		if !ok {
			t.Fatalf("bad fixture line %q", sc.Text())
		}
		want = strings.TrimPrefix(want, " ")
		counts[kind]++
		var n []int
		if kind != "say" && kind != "speak" && kind != "sanitize" {
			for s := range strings.FieldsSeq(args) {
				v, _ := strconv.Atoi(s) // the bytes of a packet are hex and read below
				n = append(n, v)
			}
		}
		c := client()
		var got string
		switch kind {
		case "sanitize":
			got = "[" + wordpack.Sanitize(args[1:len(args)-1]) + "]"
		case "say":
			m := rev289Say.FindStringSubmatch(args)
			c.StaffModLevel, _ = strconv.Atoi(m[1])
			c.ChatInput = m[2]
			c.KeyQueue[0] = 10
			c.KeyQueueReadPos, c.KeyQueueWritePos = 0, 1
			c.Out = jio.NewPacket(make([]byte, 5000))
			c.Out.Random = jio.NewIsaac([4]int{})
			CycleLogic4 = 0
			c.HandleInputKey()
			p := c.LocalPlayer
			got = fmt.Sprintf("%s [%s] %d %d [%s]", hex.EncodeToString(c.Out.Data[:c.Out.Pos]), p.Chat, p.ChatColor, p.ChatStyle, c.MessageSender[0])
		case "sound":
			body, err := hex.DecodeString(strings.Fields(args)[2])
			if err != nil {
				t.Fatal(err)
			}
			c.WaveEnabled = true
			c.BaseX, c.BaseZ = 40, 48
			c.LocalPlayer.PathTileX[0], c.LocalPlayer.PathTileZ[0] = n[0], n[1]
			c.ZonePacket(jio.NewPacket(body), SERVERPROT_SOUND_AREA)
			got = fmt.Sprintf("%d %d,%d,%d", c.WaveCount, c.WaveIDs[0], c.WaveLoops[0], c.WaveDelay[0])
		case "attack":
			c.LocalPlayer = player(n[0], n[1])
			c.PlayerOptions[1], c.PlayerOptions[2] = "Attack", "Follow"
			c.PlayerOptionsSet[1], c.PlayerOptionsSet[2] = true, true
			c.AddPlayerOptions(1, 2, player(n[2], n[3]), 3)
			var options []string
			for i := range c.MenuSize {
				options = append(options, fmt.Sprintf("[%s] %t", c.MenuOption[i], c.MenuAction[i] >= 2000))
			}
			got = strings.Join(options, " ")
		case "ignore":
			c.IgnoreName37[0], c.IgnoreName37[1] = 38, 2
			c.FriendListStatus, c.IgnoreCount = n[1], n[2]
			com := &iftype.IfType{ClientCode: 401 + n[0], Text: "?", ButtonType: 9}
			c.UpdateInterfaceContent(com)
			got = fmt.Sprintf("[%s] %d", com.Text, com.ButtonType)
		case "packet":
			body, err := hex.DecodeString(strings.Fields(args)[1])
			if err != nil {
				t.Fatal(err)
			}
			c.IgnoreName37[0], c.IgnoreCount = 38, 1
			com, inv := interfaces()
			feedPacket(t, c, n[0], body)
			h := int32(17)
			for i, id := range inv.InvSlotObjId {
				h = (h*31+int32(id))*31 + int32(inv.InvSlotObjCount[i])
			}
			// The fixture prints a chat line that is not there as null.
			none := c.MessageText[0] == "" && c.MessageType[0] == 0
			got = fmt.Sprintf("%d [%s] [%s] %d,%d,%d,%d,%d %d", c.MessageType[0], null(c.MessageSender[0], none), null(c.MessageText[0], none), com.ModelType, com.Model, com.Xan, com.Yan, com.Zoom, h)
			for _, i := range []int{0, 1, 127, 128, 199} {
				got += fmt.Sprintf(" %dx%d", inv.InvSlotObjId[i], inv.InvSlotObjCount[i])
			}
		case "head":
			com, _ := interfaces()
			c.LocalPlayer.Transmog = &npctype.NpcType{Index: int64(n[0])}
			feedPacket(t, c, SERVERPROT_IF_SETPLAYERHEAD, []byte{0, 1})
			got = fmt.Sprint(com.ModelType, " ", com.Model)
		case "speak":
			m := rev289Say.FindStringSubmatch(args)
			p := player(3, 0)
			if m[1] == "true" {
				p = c.LocalPlayer
			}
			c.MessageType[0], c.MessageText[0] = 0, "null"
			body := jio.NewPacket(make([]byte, 100))
			body.PJStr(m[2])
			body.Pos = 0
			c.GetPlayerExtended2(1, 8, body, p)
			got = fmt.Sprintf("[%s] %d %d %d %d [%s]", p.Chat, p.ChatColor, p.ChatStyle, p.ChatTimer, c.MessageType[0], c.MessageText[0])
		case "team":
			for i := range objtype.Cache {
				objtype.Cache[i] = &objtype.ObjType{Index: i, Team: i % 4}
			}
			objtype.Count = 10
			body := jio.NewPacket(make([]byte, 100))
			body.P2(0) // gender, head icons
			for _, id := range []int{-1, n[0], -1, n[1], -1, -1, n[2], -1, -1, -1, -1, -1} {
				if id == -1 {
					body.P1(0)
				} else {
					body.P2(512 + id)
				}
			}
			body.Pos += 5 // colours
			for range 7 {
				body.P2(65535)
			}
			body.P8(38)
			body.P1(3)
			body.P2(0)
			p := player(3, 9)
			p.SetAppearance(body)
			got = strconv.Itoa(p.Team)
		case "multiloc":
			multilocs()
			const typecode = 0x40000000 + 1<<14 + 21<<7 + 20
			heights := make([][][]int, 4)
			for l := range heights {
				heights[l] = slices.Repeat([][]int{make([]int, 105)}, 105)
			}
			c.Scene = world.NewWorld(heights, 104, 4, 104)
			c.Scene.AddGroundDecoration(&model.Model{}, 20, typecode, 21, 0, 10, 0)
			c.Varps = []int{0, n[0]}
			model.PickedCount, model.PickedBitsets[0] = 1, typecode
			c.AddWorldOptions()
			var options []string
			for i := range c.MenuSize {
				options = append(options, fmt.Sprintf("[%d %d %d %d %s]", c.MenuAction[i], c.MenuParamA[i], c.MenuParamB[i], c.MenuParamC[i], c.MenuOption[i]))
			}
			got = strings.Join(options, " ")
		default:
			t.Fatalf("unknown line %q", sc.Text())
		}
		if got != want {
			t.Errorf("%s\n  Go:   %s\n  Java: %s", in, got, want)
		}
	}
	if fmt.Sprint(counts) != "map[attack:8 head:2 ignore:12 multiloc:8 packet:14 sanitize:11 say:18 sound:10 speak:5 team:5]" {
		t.Errorf("replayed %v", counts)
	}
}
