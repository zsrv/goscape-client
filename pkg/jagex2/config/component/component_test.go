package component

import (
	"encoding/hex"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// buildDataArchive returns a Jagfile whose single "data" entry yields payload
// verbatim. Real archives are bzip2-compressed (and the repo has no bzip2
// encoder), so the struct is populated directly with Unpacked=true — that path
// in Jagfile.Read does a plain copy out of Buffer (no decompression).
func buildDataArchive(payload []byte) *io.Jagfile {
	// Java: Jagfile.read hashes the upper-cased entry name; "DATA" must match.
	hash := int32(0)
	for _, ch := range "DATA" {
		hash = hash*61 + ch - 32
	}
	return &io.Jagfile{
		Buffer:           payload,
		FileCount:        1,
		FileHash:         []int{int(hash)},
		FileUnpackedSize: []int{len(payload)},
		FilePackedSize:   []int{len(payload)},
		FileOffset:       []int{0},
		Unpacked:         true,
	}
}

// buildType6Component encodes a single Component header for a type==6,
// buttonType==1 component (buttonType 1 terminates Unpack's inner read loop),
// followed by the trailing option string. modelHi/modelLo are the two g1
// values that produce the deferred model id ((modelHi-1)<<8)+modelLo.
func buildType6Payload(id, modelHi, modelLo int) []byte {
	p := io.NewPacket(make([]byte, 64))
	// Unpack reads a leading g2 as the Instances array size before the loop.
	p.P2(id + 1)
	p.P2(id) // component id
	p.P1(6)  // type
	p.P1(1)  // buttonType (1 → terminates inner loop)
	p.P2(0)  // clientCode
	p.P2(1)  // width
	p.P2(1)  // height
	p.P1(0)  // alpha
	p.P1(0)  // overLayer (0 → -1, no extra read)
	p.P1(0)  // scriptComparator count
	p.P1(0)  // scripts count
	// type == 6 block
	p.P1(modelHi) // model selector
	if modelHi != 0 {
		p.P1(modelLo)
	}
	p.P1(0) // activeModel selector (0 → leaves ActiveModel default)
	p.P1(0) // anim selector (0 → Anim = -1)
	p.P1(0) // activeAnim selector (0 → ActiveAnim = -1)
	p.P2(0) // zoom
	p.P2(0) // xan
	p.P2(0) // yan
	// buttonType == 1 → option string read after inner loop terminates.
	p.PJStr("")
	return p.Data[:p.Pos]
}

func TestUnpackType6DeferredModel(t *testing.T) {
	const id = 3
	const modelHi = 2
	const modelLo = 5
	payload := buildType6Payload(id, modelHi, modelLo)
	archive := buildDataArchive(payload)

	Unpack(nil, nil, archive)

	if id >= len(Instances) || Instances[id] == nil {
		t.Fatalf("component %d not decoded; Instances len=%d", id, len(Instances))
	}
	com := Instances[id]
	if com.Type != 6 {
		t.Fatalf("Type = %d, want 6", com.Type)
	}
	if com.ModelType != 1 {
		t.Errorf("ModelType = %d, want 1", com.ModelType)
	}
	wantModel := ((modelHi - 1) << 8) + modelLo
	if com.Model != wantModel {
		t.Errorf("Model = %d, want %d", com.Model, wantModel)
	}
	// activeModel selector was 0 → defaults untouched.
	if com.ActiveModelType != 0 || com.ActiveModel != 0 {
		t.Errorf("ActiveModel(Type) = (%d,%d), want (0,0)", com.ActiveModelType, com.ActiveModel)
	}
}

func TestLoadModelType5Uncached(t *testing.T) {
	ModelCache = datastruct.NewLruCache[*model.Model](30)
	defer func() { ModelCache = nil }()

	com := &Component{}
	// type 5 returns nil and does not deref localPlayer.
	if got := com.LoadModel(5, 0, nil); got != nil {
		t.Errorf("LoadModel(5, 0, nil) = %v, want nil", got)
	}
}

func TestLoadModelCacheKeyByTypeAndId(t *testing.T) {
	ModelCache = datastruct.NewLruCache[*model.Model](30)
	defer func() { ModelCache = nil }()

	m := &model.Model{}
	const typ = 5
	const modelID = 0

	CacheModel(m, modelID, typ)

	com := &Component{}
	// cache-check-first short-circuits before the type-5 nil case.
	if got := com.LoadModel(typ, modelID, nil); got != m {
		t.Errorf("LoadModel(%d, %d, nil) = %v, want cached %v", typ, modelID, got, m)
	}

	// A different key must miss (type 5 → nil) rather than return the cached model.
	if got := com.LoadModel(typ, modelID+1, nil); got != nil {
		t.Errorf("LoadModel(%d, %d, nil) = %v, want nil (cache miss)", typ, modelID+1, got)
	}
}

// colourPayload is the "data" entry of an interface archive holding four
// components whose colours have the top bit set: id 0 a type-4 text and id 1 a
// type-3 rectangle (colour, activeColour, overColour), id 2 a type-7 inventory
// text and id 3 a type-1 component (colour only). buttonType 0 keeps Unpack's
// inner loop running, so no trailing option string follows.
const colourPayload = "0004" +
	"0000" + "04" + "00" + "0000" + "0001" + "0001" + "00" + "00" + "00" + "00" + "000000" + "610a" + "620a" + "ffffffff" + "80000000" + "ff00ff00" +
	"0001" + "03" + "00" + "0000" + "0001" + "0001" + "00" + "00" + "00" + "00" + "01" + "c0ffee00" + "00ffffff" + "80000001" +
	"0002" + "07" + "00" + "0000" + "0001" + "0001" + "00" + "00" + "00" + "00" + "000000" + "deadbeef" + "0000" + "0000" + "00" + "0a0a0a0a0a" +
	"0003" + "01" + "00" + "0000" + "0001" + "0001" + "00" + "00" + "00" + "00" + "0000" + "00" + "000000" + "fffffffe"

// TestUnpackColoursAreSigned covers the g4() colour reads of Component.unpack
// (Component.java:338-345,403 @01f1608): Java stores them in int fields, so a
// value with the top bit set is negative. Expected values were taken by
// RUNNING jagex2.config.Component.unpack (JDK 25) over the same bytes.
func TestUnpackColoursAreSigned(t *testing.T) {
	payload, err := hex.DecodeString(colourPayload)
	if err != nil {
		t.Fatal(err)
	}
	Unpack(nil, nil, buildDataArchive(payload))
	want := [][3]int{
		{-1, -2147483648, -16711936},
		{-1056969216, 16777215, -2147483647},
		{-559038737, 0, 0},
		{-2, 0, 0},
	}
	for id, w := range want {
		com := Instances[id]
		got := [3]int{com.Colour, com.ActiveColour, com.OverColour}
		if got != w {
			t.Errorf("component %d colours = %v, Java %v", id, got, w)
		}
	}
}
