package component

import (
	"strconv"
	"strings"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/npctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/objtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct/jstring"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix32"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixfont"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

var (
	Instances  []*Component
	ImageCache *datastruct.LruCache[*pix32.Pix32]
	// Java: Component.modelCache = new LruCache(30) (Component.java:119) — a static
	// field initializer created once at class load and never nulled. unpack() only
	// creates/nulls imageCache (Component.java:204,443); modelCache must survive it.
	ModelCache = datastruct.NewLruCache[*model.Model](30)
)

type Component struct {
	InvSlotObjId    []int
	InvSlotObjCount []int
	SeqFrame        int
	SeqCycle        int
	Id              int
	Layer           int
	Type            int
	ButtonType      int
	ClientCode      int
	Width           int
	Height          int
	// Java: Component.alpha (byte) — rev-244 header field read between height
	// and overlayer. int8 to match Java's signed-byte sign extension.
	Alpha            int8
	X                int
	Y                int
	Scripts          [][]int
	ScriptComparator []int
	ScriptOperand    []int
	OverLayer        int
	Scroll           int
	ScrollPosition   int
	Hide             bool
	ChildID          []int
	ChildX           []int
	ChildY           []int
	Zoom             int
	Xan              int
	Yan              int
	ActionVerb       string
	Action           string
	ActionTarget     int
	Option           string
	Colour           int
	ActiveColour     int
	OverColour       int
	Anim             int
	ActiveAnim       int
	MarginX          int
	MarginY          int
	ModelType        int
	Model            int
	ActiveModelType  int
	ActiveModel      int
	Graphic          *pix32.Pix32
	ActiveGraphic    *pix32.Pix32
	Font             *pixfont.PixFont
	Text             string
	ActiveText       string
	// Java: Component.java:130,160 declares unusedShort1/unusedBoolean1
	// (assigned for Type==1 components but never read). Pure deob
	// residue; fields omitted per the deob-artifact exclusion policy.
	// Decode preserves the wire reads as discards.
	Draggable      bool
	Interactable   bool
	Usable         bool
	Fill           bool
	Center         bool
	Shadowed       bool
	InvSlotOffsetX []int
	InvSlotOffsetY []int
	InvSlotSprite  []*pix32.Pix32
	IOps           []string
}

func NewComponent() *Component {
	return new(Component)
}

// SwapObj swaps the inventory slots src and dst (id + count).
// Java: Component.swapObj (Component.java:447-455, new in 244).
func (c *Component) SwapObj(src, dst int) {
	c.InvSlotObjId[src], c.InvSlotObjId[dst] = c.InvSlotObjId[dst], c.InvSlotObjId[src]
	c.InvSlotObjCount[src], c.InvSlotObjCount[dst] = c.InvSlotObjCount[dst], c.InvSlotObjCount[src]
}

func Unpack(arg0 *io.Jagfile, arg1 []*pixfont.PixFont, arg3 *io.Jagfile) {
	ImageCache = datastruct.NewLruCache[*pix32.Pix32](50000)
	var4 := io.NewPacket(arg3.Read("data", nil))
	var5 := -1
	var6 := var4.G2()
	Instances = make([]*Component, var6)
	for {
		var var8 *Component
		for ok := true; ok; ok = var8.ButtonType != 1 && var8.ButtonType != 4 && var8.ButtonType != 5 && var8.ButtonType != 6 {
			if var4.Pos >= len(var4.Data) {
				// Java: Component.java:443 nulls only imageCache; modelCache stays alive.
				ImageCache = nil
				return
			}
			var7 := var4.G2()
			if var7 == 0xFFFF {
				var5 = var4.G2()
				var7 = var4.G2()
			}
			Instances[var7] = NewComponent()
			var8 = Instances[var7]
			var8.Id = var7
			var8.Layer = var5
			var8.Type = var4.G1()
			var8.ButtonType = var4.G1()
			var8.ClientCode = var4.G2()
			var8.Width = var4.G2()
			var8.Height = var4.G2()
			// Java: com.alpha = (byte) data.g1() — rev-244 inserts this read
			// between height and overlayer; shifts every following field.
			var8.Alpha = int8(var4.G1())
			var8.OverLayer = var4.G1()
			if var8.OverLayer == 0 {
				var8.OverLayer = -1
			} else {
				var8.OverLayer = ((var8.OverLayer - 1) << 8) + var4.G1()
			}
			var9 := var4.G1()
			var10 := 0
			if var9 > 0 {
				var8.ScriptComparator = make([]int, var9)
				var8.ScriptOperand = make([]int, var9)
				for i := range var9 {
					var8.ScriptComparator[i] = var4.G1()
					var8.ScriptOperand[i] = var4.G2()
				}
			}
			var10 = var4.G1()
			var11 := 0
			var12 := 0
			if var10 > 0 {
				var8.Scripts = make([][]int, var10)
				for i := range var10 {
					var12 = var4.G2()
					var8.Scripts[i] = make([]int, var12)
					for j := range var12 {
						var8.Scripts[i][j] = var4.G2()
					}
				}
			}
			if var8.Type == 0 {
				var8.Scroll = var4.G2()
				var8.Hide = var4.G1() == 1
				// Java: int childCount = data.g2() (Component.java:265) —
				// rev-244 widens the Type==0 child count to g2 from 225's
				// g1 (225-clean Component.java:253). Reading one byte here
				// desyncs the whole sequential stream.
				var11 = var4.G2()
				var8.ChildID = make([]int, var11)
				var8.ChildX = make([]int, var11)
				var8.ChildY = make([]int, var11)
				for i := range var11 {
					var8.ChildID[i] = var4.G2()
					var8.ChildX[i] = var4.G2B()
					var8.ChildY[i] = var4.G2B()
				}
			}
			if var8.Type == 1 {
				// Java: Component.java:264-265 — Type==1 reads g2 + g1
				// into unusedShort1 / unusedBoolean1. Reads kept as
				// discards so packet-position alignment matches Java.
				var4.G2()
				var4.G1()
			}
			if var8.Type == 2 {
				var8.InvSlotObjId = make([]int, var8.Width*var8.Height)
				var8.InvSlotObjCount = make([]int, var8.Width*var8.Height)
				var8.Draggable = var4.G1() == 1
				var8.Interactable = var4.G1() == 1
				var8.Usable = var4.G1() == 1
				var8.MarginX = var4.G1()
				var8.MarginY = var4.G1()
				var8.InvSlotOffsetX = make([]int, 20)
				var8.InvSlotOffsetY = make([]int, 20)
				var8.InvSlotSprite = make([]*pix32.Pix32, 20)
				for i := range 20 {
					var12 = var4.G1()
					if var12 == 1 {
						var8.InvSlotOffsetX[i] = var4.G2B()
						var8.InvSlotOffsetY[i] = var4.G2B()
						var17 := var4.GJStr()
						if arg0 != nil && len(var17) > 0 {
							var14 := strings.LastIndex(var17, ",")
							v, err := strconv.Atoi(var17[var14+1:])
							if err != nil {
								panic(err)
							}
							var8.InvSlotSprite[i] = GetImage(arg0, v, var17[0:var14])
						}
					}
				}
				var8.IOps = make([]string, 5)
				// Java assigns iops[i] = null on length()==0; Go uses "" — see
				// LocType.Decode for the convention's full rationale. The
				// `= ""` re-assignment is a no-op (already ""), kept to mirror
				// Java's nulling pass for readability.
				for i := range 5 {
					var8.IOps[i] = var4.GJStr()
					if len(var8.IOps[i]) == 0 {
						var8.IOps[i] = ""
					}
				}
			}
			if var8.Type == 3 {
				var8.Fill = var4.G1() == 1
			}
			if var8.Type == 4 || var8.Type == 1 {
				var8.Center = var4.G1() == 1
				var11 = var4.G1()
				if arg1 != nil {
					var8.Font = arg1[var11]
				}
				var8.Shadowed = var4.G1() == 1
			}
			if var8.Type == 4 {
				var8.Text = var4.GJStr()
				var8.ActiveText = var4.GJStr()
			}
			// Java: the three colours are g4() values (Component.java:338-345
			// @01f1608) — signed ints, as Packet.G4 returns them.
			if var8.Type == 1 || var8.Type == 3 || var8.Type == 4 {
				var8.Colour = var4.G4()
			}
			if var8.Type == 3 || var8.Type == 4 {
				var8.ActiveColour = var4.G4()
				var8.OverColour = var4.G4()
			}
			if var8.Type == 5 {
				var16 := var4.GJStr()
				if arg0 != nil && len(var16) > 0 {
					var12 = strings.LastIndex(var16, ",")
					v, err := strconv.Atoi(var16[var12+1:])
					if err != nil {
						panic(err)
					}
					var8.Graphic = GetImage(arg0, v, var16[0:var12])
				}
				var16 = var4.GJStr()
				if arg0 != nil && len(var16) > 0 {
					var12 = strings.LastIndex(var16, ",")
					v, err := strconv.Atoi(var16[var12+1:])
					if err != nil {
						panic(err)
					}
					var8.ActiveGraphic = GetImage(arg0, v, var16[0:var12])
				}
			}
			if var8.Type == 6 {
				var7 = var4.G1()
				if var7 != 0 {
					var8.ModelType = 1
					var8.Model = ((var7 - 1) << 8) + var4.G1()
				}
				var7 = var4.G1()
				if var7 != 0 {
					var8.ActiveModelType = 1
					var8.ActiveModel = ((var7 - 1) << 8) + var4.G1()
				}
				var7 = var4.G1()
				if var7 == 0 {
					var8.Anim = -1
				} else {
					var8.Anim = ((var7 - 1) << 8) + var4.G1()
				}
				var7 = var4.G1()
				if var7 == 0 {
					var8.ActiveAnim = -1
				} else {
					var8.ActiveAnim = ((var7 - 1) << 8) + var4.G1()
				}
				var8.Zoom = var4.G2()
				var8.Xan = var4.G2()
				var8.Yan = var4.G2()
			}
			if var8.Type == 7 {
				var8.InvSlotObjId = make([]int, var8.Width*var8.Height)
				var8.InvSlotObjCount = make([]int, var8.Width*var8.Height)
				var8.Center = var4.G1() == 1
				var11 = var4.G1()
				if arg1 != nil {
					var8.Font = arg1[var11]
				}
				var8.Shadowed = var4.G1() == 1
				var8.Colour = var4.G4() // Java: g4(), signed (Component.java:403 @01f1608)
				var8.MarginX = var4.G2B()
				var8.MarginY = var4.G2B()
				var8.Interactable = var4.G1() == 1
				var8.IOps = make([]string, 5)
				for i := range 5 {
					var8.IOps[i] = var4.GJStr()
					if len(var8.IOps[i]) == 0 {
						var8.IOps[i] = ""
					}
				}
			}
			if var8.ButtonType == 2 || var8.Type == 2 {
				var8.ActionVerb = var4.GJStr()
				var8.Action = var4.GJStr()
				var8.ActionTarget = var4.G2()
			}
		}
		var8.Option = var4.GJStr()
		if len(var8.Option) == 0 {
			switch var8.ButtonType {
			case 1:
				var8.Option = "Ok"
			case 4, 5:
				var8.Option = "Select"
			case 6:
				var8.Option = "Continue"
			}
		}
	}
}

// Java: Component.getModel (Component.java:458-484).
func (c *Component) GetModel(arg0 int, arg1 int, arg2 bool, localPlayer *playerentity.ClientPlayer) *model.Model {
	var m *model.Model // Java: model — resolved deferred (type,id) pair
	if arg2 {
		m = c.LoadModel(c.ActiveModelType, c.ActiveModel, localPlayer)
	} else {
		m = c.LoadModel(c.ModelType, c.Model, localPlayer)
	}
	if m == nil {
		return nil
	}
	if arg0 == -1 && arg1 == -1 && m.FaceColour == nil {
		return m
	}
	var5 := model.NewModel4(m, true, true, false)
	if arg0 != -1 || arg1 != -1 {
		var5.CreateLabelReferences()
	}
	if arg0 != -1 {
		var5.ApplyTransform(arg0)
	}
	if arg1 != -1 {
		var5.ApplyTransform(arg1)
	}
	var5.CalculateNormals(64, 768, -50, -10, -50, true)
	return var5
}

// Java: Component.loadModel (Component.java:492-515).
func (c *Component) LoadModel(typ int, id int, localPlayer *playerentity.ClientPlayer) *model.Model {
	m := ModelCache.Get((int64(typ) << 16) + int64(id)) // Java: model
	if m != nil {
		return m
	}
	if typ == 1 {
		m = model.TryGet(id)
	} else if typ == 2 {
		m = npctype.Get(id).GetHeadModel()
	} else if typ == 3 {
		m = localPlayer.GetHeadModel()
	} else if typ == 4 {
		m = objtype.Get(id).GetInvModel(50) // Java: Component.loadModel uses ObjType.getInvModel (not getInterfaceModel) — Component.java:505
	} else if typ == 5 {
		m = nil
	}
	if m != nil {
		ModelCache.Put((int64(typ)<<16)+int64(id), m)
	}
	return m
}

// Java: Component.cacheModel (Component.java:518-523).
func CacheModel(m *model.Model, id int, typ int) {
	ModelCache.Clear()
	if m != nil && typ != 4 {
		ModelCache.Put((int64(typ)<<16)+int64(id), m)
	}
}

func GetImage(arg0 *io.Jagfile, arg1 int, arg2 string) (result *pix32.Pix32) {
	var4 := (jstring.HashCode(arg2) << 8) + int64(arg1)
	var6 := ImageCache.Get(var4)
	if var6 != nil {
		return var6
	}
	// Java: Component.java:433-439 — try/catch returning null on any
	// exception during Pix32 construction (missing/corrupt media entry,
	// bad format). The Go pix32 ctor can panic on malformed input; mirror
	// Java's tolerance so a single bad asset doesn't brick boot/Unpack.
	defer func() {
		if recover() != nil {
			result = nil
		}
	}()
	var6 = pix32.NewPix323(arg0, arg2, arg1)
	ImageCache.Put(var4, var6)
	return var6
}
