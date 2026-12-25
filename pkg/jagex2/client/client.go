package client

import (
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	io2 "io"
	"log"
	"math"
	"math/big"
	"math/rand"
	"net"
	"net/http"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientbuild"
	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/flotype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/idktype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/iftype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/loctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/npctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/objtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/seqtype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/spottype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/varbittype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/varptype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/animframe"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity/playerentity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/world"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct"
	"github.com/zsrv/goscape-client/pkg/jagex2/datastruct/jstring"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/errorfont"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix32"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix8"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixfont"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixmap"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
	"github.com/zsrv/goscape-client/pkg/jagex2/io/clientstream"
	"github.com/zsrv/goscape-client/pkg/jagex2/io/ondemand"
	"github.com/zsrv/goscape-client/pkg/jagex2/sound/audio"
	"github.com/zsrv/goscape-client/pkg/jagex2/sound/jagfx"
	"github.com/zsrv/goscape-client/pkg/jagex2/wordfilter/wordfilter"
	"github.com/zsrv/goscape-client/pkg/jagex2/wordfilter/wordpack"
	"github.com/zsrv/goscape-client/pkg/sign/signlink"
)

func RecoverPanic() {
	if err := recover(); err != nil {
		log.Printf("client: recovered from panic: %v", err)
	}
}

var (
	CycleLogic2 int
	OpLogic3    int
	CHARSET     string = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!\"£$%^&*()-_=+[{]};:'@#~,<.>/?\\| "
	// Java: static int[] BITMASK (Client.java:577 @2e62978) — NEW in 254;
	// first (and only) reader is GetIfVar opcode 14's varbit extraction.
	Bitmask         []int = make([]int, 32)
	LevelExperience []int = make([]int, 99)
	NodeID          int   = 10
	MembersWorld    bool  = true
	RSA_EXPONENT    *big.Int
	RSA_MODULUS     *big.Int
	// Java: static mouseTracked (Client.java:1225 @2e62978) — NEW in 254; set
	// by login reply 2, gates the EVENT_MOUSE_MOVE telemetry send (WS5).
	MouseTracked bool
	OpLogic5     int
	OpLogic1     int
	OpLogic4     int
	OpLogic6     int
	OpLogic2     int
	OpLogic9     int
	// CycleLogicN ports Java 254's obfuscated anticheat counters
	// (@2e62978), numbered after the ANTICHEAT_CYCLELOGICN opcode each one
	// fires: 1=field1294 (addProjectiles), 2=field1285 (interactWithLoc),
	// 3=field1354 (createMinimap), 4=field1339 (handleInputKey),
	// 5=field1511 (otherOverlays), 6=field1587 (addPlayers),
	// 7=field1596 (gameLoop).
	CycleLogic1    int
	OpLogic8       int
	CycleLogic6    int
	OpLogic7       int
	CycleLogic3    int
	CycleLogic4    int
	CycleLogic5    int
	CycleLogic7    int
	LowMemory      bool
	AlreadyStarted bool
)

func init() {
	modulus, ok := new(big.Int).SetString("7162900525229798032761816791230527296329313291232324290237849263501208207972894053929065636522363163621000728841182238772712427862772219676577293600221789", 10)
	if !ok {
		panic("bad rsa modulus")
	}
	RSA_MODULUS = modulus

	exponent, ok := new(big.Int).SetString("58778699976184461502525193738213253649000149147835990136706041084440742975821", 10)
	if !ok {
		panic("bad rsa exponent")
	}
	RSA_EXPONENT = exponent

	// Java: static block (Client.java:1279-1284 @2e62978) — BITMASK[i] = 2^(i+1)-1.
	// At i=31 Java's 32-bit `var0 += var0` overflows to 0, so BITMASK[31] = -1
	// (all 32 bits); Go's 64-bit int would yield 4294967295 instead, which
	// diverges when masking negative varps — wrap through int32 to match.
	bm := 2 // Java: var0
	for i := range 32 {
		Bitmask[i] = int(int32(bm - 1))
		bm += bm
	}

	var0 := 0
	for i := range 99 {
		var2 := i + 1
		// Java: (int) ((double) var4 + Math.pow(2.0D, (double) var4 / 7.0D) * 300.0D)
		// (Client.java:1297 @32f3062). The float64 conversion rounds the
		// product before the addition, as Java does; without it the
		// compiler may fuse the two (FMA on arm64, GOAMD64=v3).
		var3 := int(float64(var2) + float64(math.Pow(2.0, float64(var2)/7.0)*300.0))
		var0 += var3
		LevelExperience[i] = var0 / 4
	}
}

type Client struct {
	//*GameShell
	// BEGIN GameShell
	State   int
	DelTime int
	MinDel  int
	OTim    []int64
	// Java: GameShell.fps (GameShell.java:27 @32f3062), computed every
	// frame (209-211) and read only by the run loop's debug dump (219).
	Fps int
	// Java: GameShell.debug (GameShell.java:30 @32f3062) — set by
	// Client.lag(); the run loop prints its timing state after the next
	// draw and clears it (213-223).
	Debug        bool
	ScreenWidth  int
	ScreenHeight int
	//Graphics
	// Java: GameShell.java:50 declares `PixMap drawArea` (the AWT
	// backbuffer) which Java code allocates and nils but never reads.
	// The Go port blits via platform.Active (uploaded via OverlayPixMap /
	// PixMap.Draw), so drawArea is pure deob residue here; field omitted
	// per the deob-artifact exclusion policy. Three nil-assignment sites
	// in client.go and one allocation in the old gameshell.go boot path
	// were dropped alongside.
	// Java: GameShell.java:53 declares `Pix32[] temp = new Pix32[6]`, a
	// dead deob array never read. Intentionally not ported per the
	// deob-artifact exclusion policy.
	OverlayPixMap    *pixmap.PixMap
	Frame            *ViewBox
	Refresh          bool
	IdleCycles       int
	MouseButton      int
	MouseX           int
	MouseY           int
	MouseClickButton int
	MouseClickX      int
	MouseClickY      int
	// Java: mouseClickTime (GameShell.java:102 @2e62978) — ms timestamp of
	// the latched click; read by gameLoop's EVENT_MOUSE_CLICK telemetry.
	// Java latches nextMouseClickTime → mouseClickTime once per loop tick;
	// this port maps the double-buffer away (events are polled on the loop
	// goroutine) and stamps at press, like the other mouseClick* fields.
	MouseClickTime int64
	// Java: focus = true (GameShell.java:54 @32f3062; 274 rename of 254
	// hasFocus) — window focus state, maintained by focusGained/focusLost;
	// read by gameLoop's EVENT_APPLET_FOCUS telemetry and forced true at
	// login reply 2.
	HasFocus         bool
	KeyHeld          []int // Java: keyHeld (GameShell.java:78 @32f3062; 274 rename of 254 actionKey)
	KeyQueue         []int
	KeyQueueReadPos  int
	KeyQueueWritePos int

	// flameMu guards concurrent access to TitleLeft/TitleRight pixel buffers between
	// the RenderFlames goroutine (writer) and the render loop (reader, via
	// TitleScreenDraw, DrawGame, MessageBox). Replaces the former global
	// pixmap.OpsMu for this narrow writer↔reader hand-off.
	flameMu sync.Mutex
	// END GameShell

	HintTileZ             int
	HintHeight            int
	HintOffsetX           int
	HintOffsetZ           int
	MinimapOffsetCycle    int
	RedrawFrame           bool // Java: redrawBackground (deob/client.java:74)
	RandomIn              *io.Isaac
	CameraModifierEnabled []bool
	PrivateChatSetting    int
	SideTab               int
	BFSCost               [][]int
	SocialAction          int
	SceneBaseTileX        int
	SceneBaseTileZ        int
	MapLastBaseX          int
	MapLastBaseZ          int
	SocialInput           string
	IgnoreName37          []int64
	WeightCarried         int
	SceneMapLandData      [][]byte
	Out                   *io.Packet
	ChatEffects           int
	// Java: bankArrangeMode (client.Nh, Client.java:426) — new in 244; set by
	// SET_VARC clientCode 9 and read at the obj-drag INV_BUTTOND send site.
	BankArrangeMode int
	// Java: warnMembersInNonMembers (client.rf, Client.java:881) — new in 244;
	// 5th field of LAST_LOGIN_INFO, drives the members-on-free-world welcome
	// warning (clientCodes 652-655).
	WarnMembersInNonMembers int
	HintNPC                 int
	SkillLevel              []int
	ChatInterface           *iftype.IfType
	WaveLoops               []int
	MouseButtonsOption      int
	LocalPID                int
	DesignColors            []int
	Login                   *io.Packet
	FriendWorld             []int
	MinimapLevel            int
	MinimapState            int // Java: minimapState (Client.java:802 @32f3062) — NEW in 274; 0=normal, 2=blackout, !=0 disables click-to-walk
	SocialMessage           string
	ImageHitmarks           []*pix32.Pix32
	ChatbackInput           string
	LastWaveID              int
	UpdateDesignModel       bool
	DesignIdentikits        []int
	ActiveMapFunctions      []*pix32.Pix32
	ChatScrollHeight        int
	In                      *io.Packet
	JagChecksum             []int
	// JAGGRAB fallback transport state (NEW in 274). Java: jaggrabEnabled
	// (Client.java:373 @32f3062) flips on every failed getJagFile /
	// getJagChecksums retry cycle, alternating archive fetches between HTTP
	// and the raw JAGGRAB socket protocol (port 43595). Java's jaggrabSocket
	// field (Client.java:1228) is intentionally not ported: it only exists
	// so the NEXT openUrl call can close the previous socket; the Go OpenURL
	// slurps the whole response and closes the socket eagerly.
	JaggrabEnabled         bool
	ImageSideIcons         []*pix8.Pix8
	ImageModIcons          []*pix8.Pix8
	OrbitCameraPitch       int
	MAX_PLAYER_COUNT       int
	LOCAL_PLAYER_INDEX     int
	Players                []*playerentity.ClientPlayer
	PlayerIDs              []int
	EntityUpdateIDs        []int
	PlayerAppearanceBuffer []*io.Packet
	Projectiles            *datastruct.LinkList[*entity.ClientProj]
	MenuOption             []string
	MidiActive             bool
	DesignGenderMale       bool
	FlameLineOffset        []int
	CompassMaskLineOffsets []int
	WaveDelay              []int
	TabInterfaceID         []int
	ErrorLoading           bool
	// Java: lastProgressPercent (Client.java:725) / lastProgressMessage
	// (Client.java:1205) — written first thing in drawProgress; Java reads
	// them in load()'s loaderror reporterror (Client.java:1960, catch path
	// not ported).
	LastProgressPercent           int
	LastProgressMessage           string
	ShowSocialInput               bool
	PressedContinueOption         bool
	MenuVisible                   bool
	ReportAbuseMuteOption         bool
	LocChanges                    *datastruct.LinkList[*entity.LocChange] // Java: locChanges (merge of rev-225 SpawnedLocations + MergedLocations)
	MessageType                   []int
	MessageSender                 []string
	MessageSenderNull             []bool // Java: chatUsername[i] == null — addChat(2, player.name, ...) for a player without an appearance yet (Client.java:7324, 10388 @32f3062); MessageSender then holds "null"
	MessageText                   []string
	MessageTextSet                []bool      // Java: chatText[i] != null — an empty line is not an absent one (Client.java:4978 @32f3062)
	FlameActive                   atomic.Bool // Java: flameActive; written by the loop, read by the flame thread
	ReportAbuseInterfaceID        int
	ActiveMapFunctionX            []int
	ActiveMapFunctionZ            []int
	TileLastOccupiedCycle         [][]int
	RedrawPrivacySettings         bool
	ErrorHost                     bool
	SkillBaseLevel                []int
	NPCs                          []*entity.ClientNpc
	NPCIDs                        []int
	MinimapZoomModifier           int
	Varps                         []int
	EntityRemovalIDs              []int
	FriendName37                  []int64
	MinimapMaskLineLengths        []int
	LevelCollisionMap             []*dash3d.CollisionMap
	ImageHeadIcons                []*pix32.Pix32
	CameraModifierJitter          []int
	ObjGrabThreshold              bool
	RedrawSidebar                 bool
	RedrawChatback                bool
	CameraModifierWobbleScale     []int
	Cutscene                      bool
	ReportAbuseInput              string
	MainLayerID                   int
	InGame                        bool
	FlamesThread                  bool
	SCROLLBAR_GRIP_LOWLIGHT       int
	SCROLLBAR_GRIP_HIGHLIGHT      int
	BFSStepX                      []int
	BFSStepZ                      []int
	ChatComId                     int
	ProjectX                      int
	ProjectY                      int
	TutLayerID                    int
	StaffModLevel                 int // Java: staffmodlevel
	CameraModifierCycle           []int
	ImageMapscene                 []*pix8.Pix8
	CHAT_COLORS                   []int
	SCROLLBAR_TRACK               int
	ChatbackInputOpen             bool
	Spotanims                     *datastruct.LinkList[*entity.MapSpotAnim]
	LastWaveLoops                 int
	Username                      string
	Password                      string
	TextureBuffer                 []byte
	ErrorStarted                  bool
	VarCache                      []int
	SkillExperience               []int
	RedrawSideIcons               bool
	LoginMessage0                 string
	LoginMessage1                 string
	MinimapAngleModifier          int
	MAX_CHATS                     int
	ChatX                         []int
	ChatY                         []int
	ChatHeight                    []int
	ChatWidth                     []int
	ChatColors                    []int
	ChatStyles                    []int
	ChatTimers                    []int
	Chats                         []string
	LOC_SHAPE_TO_LAYER            []int
	CompassMaskLineLengths        []int
	BFSDirection                  [][]int
	ImageCrosses                  []*pix32.Pix32
	FlameThread                   atomic.Bool // Java: flameThread; the flame thread is running (see startFlames)
	MidiSong                      int         // Java: midiSong — on-demand archive-2 file id of the currently requested track
	MidiFading                    bool        // Java: midiFading — whether the MIDI request was issued with fade-in
	WaveIDs                       []int
	CameraOffsetXModifier         int
	FriendName                    []string
	FlashingTab                   int
	SideLayerID                   int
	CameraOffsetZModifier         int
	MinimapMaskLineOffsets        []int
	CameraOffsetYawModifier       int
	ChatInput                     string
	ImageMapFunction              []*pix32.Pix32
	MenuParamB                    []int
	MenuParamC                    []int
	MenuAction                    []int
	MenuParamA                    []int
	ScrollGrabbed                 bool
	WaveEnabled                   bool
	LevelObjStacks                [][][]*datastruct.LinkList[*entity.ClientObj]
	SCROLLBAR_GRIP_FOREGROUND     int
	CameraModifierWobbleSpeed     []int
	CutsceneSrcLocalTileX         int
	CutsceneSrcLocalTileZ         int
	CutsceneSrcHeight             int
	CutsceneMoveSpeed             int
	CutsceneMoveAcceleration      int
	CrossX                        int
	CrossY                        int
	CrossCycle                    int
	CrossMode                     int
	NextMusicDelay                int
	HintTileX                     int
	PacketSize                    int
	PacketType                    int
	PacketCycle                   int
	HeartbeatTimer                int
	PendingLogout                 int
	CameraOffsetCycle             int
	IgnoreCount                   int
	LastWaveLength                int
	OrbitCameraYaw                int
	OrbitCameraYawVelocity        int
	OrbitCameraPitchVelocity      int
	PlayerCount                   int
	EntityUpdateCount             int
	LastPacketType0               int
	LastPacketType1               int
	LastPacketType2               int
	SplitPrivateChat              int
	SceneCycle                    int
	SceneCenterZoneX              int
	SceneCenterZoneZ              int
	ObjDragInterfaceID            int
	ObjDragSlot                   int
	ObjDragArea                   int
	ObjGrabX                      int
	ObjGrabY                      int
	PrivateMessageCount           int
	MessageIds                    []int
	ChatHoveredInterfaceIndex     int
	BaseX                         int
	BaseZ                         int
	LastHoveredInterfaceID        int
	DaysSinceLastLogin            int
	FlameGradientCycle0           int
	FlameGradientCycle1           int
	CurrentLevel                  int
	TradeChatSetting              int
	DaysSinceRecoveriesChanged    int
	HintType                      int
	OrbitCameraX                  int
	OrbitCameraZ                  int
	ActiveMapFunctionCount        int
	ObjDragCycles                 int
	NPCCount                      int
	MinimapZoom                   int
	CameraPitchClamp              int
	ChatDisabled                  int
	DragCycles                    int
	EntityRemovalCount            int
	SidebarHoveredInterfaceIndex  int
	SelectedCycle                 int
	SelectedInterface             int
	SelectedItem                  int
	SelectedArea                  int
	CutsceneDstLocalTileX         int
	CutsceneDstLocalTileZ         int
	CutsceneDstHeight             int
	CutsceneRotateSpeed           int
	CutsceneRotateAcceleration    int
	SystemUpdateTimer             int
	SceneDelta                    int
	TitleLoginField               int
	PublicChatSetting             int
	ChatScrollOffset              int
	InMultizone                   int
	TryMoveNearest                int
	UseMode                       int
	ObjSelectedSlot               int
	ObjSelectedComId              int
	ObjComId                      int
	WaveCount                     int
	SpellSelected                 int
	ActiveSpellID                 int
	ActiveSpellFlags              int
	FlagSceneTileX                int
	FlagSceneTileZ                int
	UnreadMessages                int
	LastAddress                   int
	ViewportHoveredInterfaceIndex int
	Energy                        int
	MenuSize                      int
	HintPlayer                    int
	SceneState                    int
	MinimapAnticheatAngle         int
	HoveredSlot                   int
	HoveredSlotParentID           int
	FriendCount                   int
	// Java: friendListStatus (Client.java:988 @2e62978) — NEW in 254;
	// friend-server connection state (0 none / 1 connecting / 2 loaded),
	// written by FRIENDLIST_LOADED and reset at login.
	FriendListStatus int
	// Java: playerOptions / playerOptionsPushDown (Client.java:508/511
	// @2e62978) — NEW in 254; server-driven player right-click options set by
	// SET_PLAYER_OP. PlayerOptionsSet is Java's `playerOp[i] != null`
	// (Client.java:2630 @32f3062): a slot the server set to the EMPTY string
	// is a menu entry, only the text "null" clears it. PushDown forces the
	// option below "Walk here" (menu priority), like the combat-level rule
	// for Attack.
	PlayerOptions          [5]string
	PlayerOptionsSet       [5]bool
	PlayerOptionsPushDown  [5]bool
	ChatCount              int
	TitleScreenState       int
	CameraX                int
	CameraY                int
	CameraZ                int
	CameraPitch            int
	CameraYaw              int
	CameraAnticheatOffsetX int
	CameraAnticheatOffsetZ int
	CameraAnticheatAngle   int
	MenuArea               int
	MenuX                  int
	MenuY                  int
	MenuWidth              int
	MenuHeight             int
	ScrollInputPadding     int
	FlameCycle0            int
	LastWaveStartTime      int64
	SocialName37           int64
	ServerSeed             int64
	Scene                  *world.World
	LocalPlayer            *playerentity.ClientPlayer
	GenderButtonImage0     *pix32.Pix32
	GenderButtonImage1     *pix32.Pix32
	FlameLeft              *pix32.Pix32
	FlameRight             *pix32.Pix32
	ImageMapedge           *pix32.Pix32
	ImageMapmarker0        *pix32.Pix32
	ImageMapmarker1        *pix32.Pix32
	ImageMinimap           *pix32.Pix32
	ImageMapdot0           *pix32.Pix32
	ImageMapdot1           *pix32.Pix32
	ImageMapdot2           *pix32.Pix32
	ImageMapdot3           *pix32.Pix32
	ImageCompass           *pix32.Pix32
	ImageRedstone1         *pix8.Pix8
	ImageRedstone2         *pix8.Pix8
	ImageRedstone3         *pix8.Pix8
	ImageRedstone1h        *pix8.Pix8
	ImageRedstone2h        *pix8.Pix8
	ImageBackbase1         *pix8.Pix8
	ImageBackbase2         *pix8.Pix8
	ImageBackhmid1         *pix8.Pix8
	ImageInvback           *pix8.Pix8
	ImageMapback           *pix8.Pix8
	ImageChatback          *pix8.Pix8
	ImageRedstone1v        *pix8.Pix8
	ImageRedstone2v        *pix8.Pix8
	ImageRedstone3v        *pix8.Pix8
	ImageRedstone1hv       *pix8.Pix8
	ImageRedstone2hv       *pix8.Pix8
	ImageScrollbar0        *pix8.Pix8
	ImageScrollbar1        *pix8.Pix8
	Titlebox               *pix8.Pix8
	Titlebutton            *pix8.Pix8
	P11                    *pixfont.PixFont
	P12                    *pixfont.PixFont
	B12                    *pixfont.PixFont
	Q8                     *pixfont.PixFont
	AreaBackbase1          *pixmap.PixMap
	AreaBackbase2          *pixmap.PixMap
	AreaBackhmid1          *pixmap.PixMap
	AreaBackleft1          *pixmap.PixMap
	AreaBackleft2          *pixmap.PixMap
	AreaBackright1         *pixmap.PixMap
	AreaBackright2         *pixmap.PixMap
	AreaBacktop1           *pixmap.PixMap
	AreaBackvmid1          *pixmap.PixMap
	AreaBackvmid2          *pixmap.PixMap
	AreaBackvmid3          *pixmap.PixMap
	AreaBackhmid2          *pixmap.PixMap
	ImageTitle2            *pixmap.PixMap
	ImageTitle3            *pixmap.PixMap
	ImageTitle4            *pixmap.PixMap
	TitleLeft              *pixmap.PixMap
	TitleRight             *pixmap.PixMap
	ImageTitle5            *pixmap.PixMap
	ImageTitle6            *pixmap.PixMap
	ImageTitle7            *pixmap.PixMap
	ImageTitle8            *pixmap.PixMap
	AreaSidebar            *pixmap.PixMap
	AreaMapback            *pixmap.PixMap
	AreaViewport           *pixmap.PixMap
	AreaChatback           *pixmap.PixMap
	Title                  *io.JagFile
	// Cache is the shared native main_file_cache.dat/.idx store (Java
	// fileStreams[], one per index sharing signlink.cache_dat). Index 0 holds
	// the startup archives (GetJagFile); indices 1-4 back OnDemand's
	// models/anims/midi/maps. nil when the store can't be opened, or always on
	// the browser (where archives persist via the IndexedDB seam instead). Java:
	// maininit creates fileStreams[0..4] before getJagChecksums/getJagFile.
	Cache ondemand.Cache
	// OnDemand is the rev-244 model/anim/map on-demand loader, created from the
	// versionlist archive at boot. Java: client.onDemand (OnDemand).
	OnDemand *ondemand.OnDemand
	// Java: public MouseTracking mouseTracking (Client.java:1204 @2e62978) —
	// NEW in 254; sampler started at the load() tail, drained by the
	// gameLoop telemetry serializer below.
	MouseTracking *MouseTracking
	// sharedMouse is MouseX / MouseY for the sampler; see shareMouse.
	sharedMouse atomic.Int64
	// Java: flameCycle (Client.java:724 @32f3062) — passes of the flame
	// thread's loop, printed by lag(). Atomic because that goroutine writes
	// it and the game loop reads it; 32 bits as Java's int.
	FlameCycle atomic.Int32
	// Java: static drawCycle (Client.java:625 @32f3062) — maindraw() calls
	// that got past the error screens, printed by lag().
	DrawCycle int32
	// gameLoop telemetry state — all NEW in 254 (Client.java @2e62978):
	// sendCamera/sendCameraDelay gate EVENT_CAMERA_POSITION to one send per
	// 20 cycles (:295,:751); focused mirrors hasFocus into EVENT_APPLET_FOCUS
	// edges (:517); mouseTrackedX/Y/Delta hold the packed-delta serializer
	// state (:829,:832,:958); prevMousePressTime is the previous click's ms
	// timestamp for EVENT_MOUSE_CLICK's time delta (:1015).
	SendCamera           bool
	Focused              bool
	SendCameraDelay      int
	MouseTrackedX        int
	MouseTrackedY        int
	MouseTrackedDelta    int
	PrevMousePressTime   int64
	Stream               *clientstream.ClientStream
	ModalMessage         string
	ModalMessageSet      bool // Java: tutComMessage != null (Client.java:4968 @32f3062)
	ObjSelectedName      string
	SpellCaption         string
	AreaChatbackOffsets  []int
	AreaSidebarOffsets   []int
	AreaViewportOffsets  []int
	FlameBuffer0         []int
	FlameBuffer1         []int
	FlameGradient        []int
	FlameGradient0       []int
	FlameGradient1       []int
	FlameGradient2       []int
	SceneMapIndex        []int
	FlameBuffer3         []int
	FlameBuffer2         []int
	Runes                []*pix8.Pix8
	SceneMapLocData      [][]byte
	SceneMapLandFile     []int      // Java: sceneMapLandFile[]; allocated/filled by WS2 opcode 165 (REBUILD_NORMAL, Client.java:7744) — nil until then
	SceneMapLocFile      []int      // Java: sceneMapLocFile[];  allocated/filled by WS2 opcode 165 (Client.java:7745) — nil until then
	AwaitingSync         bool       // Java: awaitingSync
	WithinTutorialIsland bool       // Java: withinTutorialIsland
	SceneLoadStartTime   int64      // Java: sceneLoadStartTime
	LevelTileFlags       [][][]int8 // Java: byte[][][] (signed) — int8 so int() sign-extends
	LevelHeightMap       [][][]int
	NextMidiSong         int // Java: nextMidiSong (Client.java)
	MembersAccount       int // Java: membersAccount (Client.java)
	MainOverlayLayerID   int // Java: viewportOverlayInterfaceId (Client.java) — WS2-followup: render viewportOverlay in DrawScene (Java Client.java:6555-6557)
}

func NewClient() *Client {
	c := &Client{
		//GameShell:                 NewGameShell(),
		// BEGIN GameShell
		DelTime:  20,
		MinDel:   1,
		OTim:     make([]int64, 10),
		Refresh:  true,
		HasFocus: true, // Java: GameShell.java:54 @2e62978 (NEW in 254)
		KeyHeld:  make([]int, 128),
		KeyQueue: make([]int, 128),
		// END GameShell

		Focused: true, // Java: Client.java:517 @2e62978 (NEW in 254)

		CameraModifierEnabled: make([]bool, 5),
		IgnoreName37:          make([]int64, 100),
		MessageIds:            make([]int, 100),
		Out:                   io.Alloc(1),
		SkillLevel:            make([]int, SkillCount), // Java: new int[Stats.COUNT] (Client.java:349 @2e62978; 245.2 was 50)
		ChatInterface:         iftype.NewIfType(),
		WaveLoops:             make([]int, 50),
		LocalPID:              -1,
		NextMidiSong:          -1,
		MainOverlayLayerID:    -1,
		DesignColors:          make([]int, 5),
		Login:                 io.Alloc(1),
		FriendWorld:           make([]int, 200), // Java: new int[200] (244; 225 was 100)
		MinimapLevel:          -1,
		ImageHitmarks:         make([]*pix32.Pix32, 20),
		LastWaveID:            -1,
		DesignIdentikits:      make([]int, 7),
		ActiveMapFunctions:    make([]*pix32.Pix32, 1000),
		ChatScrollHeight:      78,
		In:                    io.Alloc(1),
		JagChecksum:           make([]int, 9),
		ImageSideIcons:        make([]*pix8.Pix8, 13),
		ImageModIcons:         make([]*pix8.Pix8, 2),
		OrbitCameraPitch:      128,
		// Java: deob/client.java:92 — `public int selectedTab = 3;`
		// Latent in current flows (Login resets to 3 before InGame goes
		// true) but the field-init keeps the Go state aligned with Java
		// for any future caller that reads SideTab pre-login.
		SideTab:                   3,
		MAX_PLAYER_COUNT:          2048,
		LOCAL_PLAYER_INDEX:        2047,
		Projectiles:               datastruct.NewLinkList[*entity.ClientProj](),
		MenuOption:                make([]string, 500),
		MidiActive:                true,
		MidiFading:                true, // Java: midiFading = true (Client.java:547 @32f3062) — NEW in 274, was false ≤254
		DesignGenderMale:          true,
		FlameLineOffset:           make([]int, 256),
		CompassMaskLineOffsets:    make([]int, 33),
		WaveDelay:                 make([]int, 50),
		TabInterfaceID:            []int{-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
		LocChanges:                datastruct.NewLinkList[*entity.LocChange](),
		MessageType:               make([]int, 100),
		MessageSender:             make([]string, 100),
		MessageSenderNull:         make([]bool, 100),
		MessageText:               make([]string, 100),
		MessageTextSet:            make([]bool, 100),
		ReportAbuseInterfaceID:    -1,
		ActiveMapFunctionX:        make([]int, 1000),
		ActiveMapFunctionZ:        make([]int, 1000),
		SkillBaseLevel:            make([]int, SkillCount),          // Java: new int[Stats.COUNT] (Client.java:397 @2e62978; 245.2 was 50)
		NPCs:                      make([]*entity.ClientNpc, 16384), // Java: new ClientNpc[16384] (Client.java:55 @2e62978; 254 doubled from 8192)
		NPCIDs:                    make([]int, 16384),               // Java: new int[16384] (Client.java:61 @2e62978; 254 doubled from 8192)
		MinimapZoomModifier:       1,
		Varps:                     make([]int, 2000),
		EntityRemovalIDs:          make([]int, 1000),
		FriendName37:              make([]int64, 200), // Java: new long[200] (244; 225 was 100)
		MinimapMaskLineLengths:    make([]int, 151),
		LevelCollisionMap:         make([]*dash3d.CollisionMap, 4),
		ImageHeadIcons:            make([]*pix32.Pix32, 20),
		CameraModifierJitter:      make([]int, 5),
		CameraModifierWobbleScale: make([]int, 5),
		MainLayerID:               -1,
		SCROLLBAR_GRIP_LOWLIGHT:   3353893,
		SCROLLBAR_GRIP_HIGHLIGHT:  7759444,
		BFSStepX:                  make([]int, 4000),
		BFSStepZ:                  make([]int, 4000),
		ChatComId:                 -1,
		ProjectX:                  -1,
		ProjectY:                  -1,
		TutLayerID:                -1,
		CameraModifierCycle:       make([]int, 5),
		ImageMapscene:             make([]*pix8.Pix8, 100), // Java: Client.java:349 @32f3062 — 274 grows 50→100
		CHAT_COLORS:               []int{0xFFFF00, 0xFF0000, 0xFF00, 0xFFFF, 0xFF00FF, 0xFFFFFF},
		SCROLLBAR_TRACK:           2301979,
		Spotanims:                 datastruct.NewLinkList[*entity.MapSpotAnim](),
		LastWaveLoops:             -1,
		TextureBuffer:             make([]byte, 16384),
		VarCache:                  make([]int, 2000),
		SkillExperience:           make([]int, SkillCount), // Java: new int[Stats.COUNT] (Client.java:478 @2e62978; 245.2 was 50)
		MinimapAngleModifier:      2,
		MAX_CHATS:                 50,
		LOC_SHAPE_TO_LAYER:        []int{0, 0, 0, 0, 1, 1, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 3},
		CompassMaskLineLengths:    make([]int, 33),
		ImageCrosses:              make([]*pix32.Pix32, 8),
		WaveIDs:                   make([]int, 50),
		CameraOffsetXModifier:     2,
		FriendName:                make([]string, 200), // Java: new String[200] (244; 225 was 100)
		FlashingTab:               -1,
		SideLayerID:               -1,
		CameraOffsetZModifier:     2,
		MinimapMaskLineOffsets:    make([]int, 151),
		CameraOffsetYawModifier:   1,
		ImageMapFunction:          make([]*pix32.Pix32, 100), // Java: Client.java:259 @32f3062 — 274 grows 50→100
		MenuParamB:                make([]int, 500),
		MenuParamC:                make([]int, 500),
		MenuAction:                make([]int, 500),
		MenuParamA:                make([]int, 500),
		WaveEnabled:               true,
		SCROLLBAR_GRIP_FOREGROUND: 5063219,
		CameraModifierWobbleSpeed: make([]int, 5),
	}
	c.BFSCost = make([][]int, 104)
	for i := range c.BFSCost {
		c.BFSCost[i] = make([]int, 104)
	}
	c.Players = make([]*playerentity.ClientPlayer, c.MAX_PLAYER_COUNT)
	c.PlayerIDs = make([]int, c.MAX_PLAYER_COUNT)
	c.EntityUpdateIDs = make([]int, c.MAX_PLAYER_COUNT)
	c.PlayerAppearanceBuffer = make([]*io.Packet, c.MAX_PLAYER_COUNT)

	c.TileLastOccupiedCycle = make([][]int, 104)
	for i := range c.TileLastOccupiedCycle {
		c.TileLastOccupiedCycle[i] = make([]int, 104)
	}

	c.ChatX = make([]int, c.MAX_CHATS)
	c.ChatY = make([]int, c.MAX_CHATS)
	c.ChatHeight = make([]int, c.MAX_CHATS)
	c.ChatWidth = make([]int, c.MAX_CHATS)
	c.ChatColors = make([]int, c.MAX_CHATS)
	c.ChatStyles = make([]int, c.MAX_CHATS)
	c.ChatTimers = make([]int, c.MAX_CHATS)
	c.Chats = make([]string, c.MAX_CHATS)

	c.BFSDirection = make([][]int, 104)
	for i := range c.BFSDirection {
		c.BFSDirection[i] = make([]int, 104)
	}

	c.LevelObjStacks = make([][][]*datastruct.LinkList[*entity.ClientObj], 4)
	for i := range c.LevelObjStacks {
		c.LevelObjStacks[i] = make([][]*datastruct.LinkList[*entity.ClientObj], 104)
		for j := range c.LevelObjStacks[i] {
			c.LevelObjStacks[i][j] = make([]*datastruct.LinkList[*entity.ClientObj], 104)
		}
	}

	return c
}

// Java 244 has no setMidi(crc, name, length) / runMidi() worker: ALL MIDI
// playback is requested by numeric id over OnDemand archive 2 and delivered
// through saveMidi (Client.java:1601-1603, 2444-2445). The rev-225 named-MIDI
// mechanism (scape_main HTTP fetch + midiSync handoff) was removed with the
// 244 audit fix pass.

func (c *Client) Draw2DEntityElements() {
	c.ChatCount = 0
	var4 := 0
	for i := -1; i < c.PlayerCount+c.NPCCount; i++ {
		var var3 entity.PathableEntity
		if i == -1 {
			var3 = c.LocalPlayer
		} else if i < c.PlayerCount {
			var3 = c.Players[c.PlayerIDs[i]]
		} else {
			var3 = c.NPCs[c.NPCIDs[i-c.PlayerCount]]
		}
		if var3 != nil && var3.IsReady() {
			pe := var3.Pathing()
			if i < c.PlayerCount {
				var5 := var3.(*playerentity.ClientPlayer)
				var4 = 30
				if var5.HeadIcons != 0 {
					c.ProjectFromGround1(pe.Height+15, pe)
					if c.ProjectX > -1 {
						for j := range 8 {
							if var5.HeadIcons&(0x1<<j) != 0 {
								c.ImageHeadIcons[j].PlotSprite(c.ProjectY-var4, c.ProjectX-12)
								var4 -= 25
							}
						}
					}
				}
				if i >= 0 && c.HintType == 10 && c.HintPlayer == c.PlayerIDs[i] {
					c.ProjectFromGround1(pe.Height+15, pe)
					if c.ProjectX > -1 {
						c.ImageHeadIcons[7].PlotSprite(c.ProjectY-var4, c.ProjectX-12)
					}
				}
			} else {
				// Java: Client.java:6240-6248 (new in 244) — NPC head icon,
				// independent of the hint marker below.
				var16 := var3.(*entity.ClientNpc).Type
				if var16.HeadIcon >= 0 && var16.HeadIcon < len(c.ImageHeadIcons) {
					c.ProjectFromGround1(pe.Height+15, pe)
					if c.ProjectX > -1 {
						c.ImageHeadIcons[var16.HeadIcon].PlotSprite(c.ProjectY-30, c.ProjectX-12)
					}
				}
				if c.HintType == 1 && c.HintNPC == c.NPCIDs[i-c.PlayerCount] && clientextras.LoopCycle%20 < 10 {
					c.ProjectFromGround1(pe.Height+15, pe)
					if c.ProjectX > -1 {
						c.ImageHeadIcons[2].PlotSprite(c.ProjectY-28, c.ProjectX-12)
					}
				}
			}
			if pe.ChatSet && (i >= c.PlayerCount || c.PublicChatSetting == 0 || c.PublicChatSetting == 3 || c.PublicChatSetting == 1 && c.IsFriendPlayer(var3.(*playerentity.ClientPlayer))) {
				c.ProjectFromGround1(pe.Height, pe)
				if c.ProjectX > -1 && c.ChatCount < c.MAX_CHATS {
					c.ChatWidth[c.ChatCount] = c.B12.StringWidth(pe.Chat) / 2
					c.ChatHeight[c.ChatCount] = c.B12.Height
					c.ChatX[c.ChatCount] = c.ProjectX
					c.ChatY[c.ChatCount] = c.ProjectY
					c.ChatColors[c.ChatCount] = pe.ChatColor
					c.ChatStyles[c.ChatCount] = pe.ChatStyle
					c.ChatTimers[c.ChatCount] = pe.ChatTimer
					c.Chats[c.ChatCount] = pe.Chat
					c.ChatCount++
					// Java: Client.java:8928-8934 @32f3062 indexes with the
					// already-incremented chatCount (a reference bug, kept: the
					// adjustment lands on the next, unused slot). DEVIATION:
					// for the last slot that index is MAX_CHATS and Java throws
					// ArrayIndexOutOfBounds out of maindraw, killing the game
					// thread; the write with no slot to land in is skipped.
					if c.ChatCount < c.MAX_CHATS {
						if c.ChatEffects == 0 && pe.ChatStyle >= 1 && pe.ChatStyle <= 3 {
							c.ChatHeight[c.ChatCount] += 10
							c.ChatY[c.ChatCount] += 5
						}
						if c.ChatEffects == 0 && pe.ChatStyle == 4 {
							c.ChatWidth[c.ChatCount] = 60
						}
						if c.ChatEffects == 0 && pe.ChatStyle == 5 {
							c.ChatHeight[c.ChatCount] += 5
						}
					}
				}
			}
			// Java: Client.java:6308-6342 — 244 triggers the health bar on
			// combatCycle > loopCycle (not the 225 +100/+330 windows) and draws
			// up to four hitmarks from the per-slot damage queue, each offset
			// by its slot position.
			if pe.CombatCycle > clientextras.LoopCycle {
				c.ProjectFromGround1(pe.Height+15, pe)
				if c.ProjectX > -1 {
					var4 = pe.Health * 30 / pe.TotalHealth
					var4 = min(var4, 30)
					pix2d.FillRect(c.ProjectY-3, c.ProjectX-15, 0xFF00, var4, 5)
					pix2d.FillRect(c.ProjectY-3, c.ProjectX-15+var4, 0xFF0000, 30-var4, 5)
				}
			}
			for var16 := range 4 {
				if pe.DamageCycle[var16] > clientextras.LoopCycle {
					c.ProjectFromGround1(pe.Height/2, pe)
					if c.ProjectX <= -1 {
						continue
					}
					if var16 == 1 {
						c.ProjectY -= 20
					} else if var16 == 2 {
						c.ProjectX -= 15
						c.ProjectY -= 10
					} else if var16 == 3 {
						c.ProjectX += 15
						c.ProjectY -= 10
					}
					c.ImageHitmarks[pe.DamageType[var16]].PlotSprite(c.ProjectY-12, c.ProjectX-12)
					c.P11.CentreString(c.ProjectY+4, 0, strconv.Itoa(pe.Damage[var16]), c.ProjectX)
					c.P11.CentreString(c.ProjectY+3, 0xFFFFFF, strconv.Itoa(pe.Damage[var16]), c.ProjectX-1)
				}
			}
		}
	}
	for i := range c.ChatCount {
		var4 = c.ChatX[i]
		var14 := c.ChatY[i]
		var6 := c.ChatWidth[i]
		var7 := c.ChatHeight[i]
		var8 := true
		for var8 {
			var8 = false
			for j := range i {
				if var14+2 > c.ChatY[j]-c.ChatHeight[j] && var14-var7 < c.ChatY[j]+2 && var4-var6 < c.ChatX[j]+c.ChatWidth[j] && var4+var6 > c.ChatX[j]-c.ChatWidth[j] && c.ChatY[j]-c.ChatHeight[j] < var14 {
					var14 = c.ChatY[j] - c.ChatHeight[j]
					var8 = true
				}
			}
		}
		c.ProjectX = c.ChatX[i]
		c.ChatY[i] = var14
		c.ProjectY = c.ChatY[i]
		var15 := c.Chats[i]
		if c.ChatEffects == 0 {
			var10 := 0xFFFF00
			if c.ChatColors[i] < 6 {
				var10 = c.CHAT_COLORS[c.ChatColors[i]]
			}
			if c.ChatColors[i] == 6 {
				if c.SceneCycle%20 < 10 {
					var10 = 0xFF0000
				} else {
					var10 = 0xFFFF00
				}
			}
			if c.ChatColors[i] == 7 {
				if c.SceneCycle%20 < 10 {
					var10 = 0xFF
				} else {
					var10 = 0xFFFF
				}
			}
			if c.ChatColors[i] == 8 {
				if c.SceneCycle%20 < 10 {
					var10 = 45056
				} else {
					var10 = 8454016
				}
			}
			var11 := 0
			if c.ChatColors[i] == 9 {
				var11 = 150 - c.ChatTimers[i]
				if var11 < 50 {
					var10 = var11*1280 + 0xFF0000
				} else if var11 < 100 {
					var10 = 0xFFFF00 - (var11-50)*327680
				} else if var11 < 150 {
					var10 = (var11-100)*5 + 0xFF00
				}
			}
			if c.ChatColors[i] == 10 {
				var11 = 150 - c.ChatTimers[i]
				if var11 < 50 {
					var10 = var11*5 + 0xFF0000
				} else if var11 < 100 {
					var10 = 0xFF00FF - (var11-50)*327680
				} else if var11 < 150 {
					var10 = (var11-100)*327680 + 0xFF - (var11-100)*5
				}
			}
			if c.ChatColors[i] == 11 {
				var11 = 150 - c.ChatTimers[i]
				if var11 < 50 {
					var10 = 0xFFFFFF - var11*327685
				} else if var11 < 100 {
					var10 = (var11-50)*327685 + 0xFF00
				} else if var11 < 150 {
					var10 = 0xFFFFFF - (var11-100)*327680
				}
			}
			if c.ChatStyles[i] == 0 {
				c.B12.CentreString(c.ProjectY+1, 0, var15, c.ProjectX)
				c.B12.CentreString(c.ProjectY, var10, var15, c.ProjectX)
			}
			if c.ChatStyles[i] == 1 {
				c.B12.DrawCenteredWave(c.SceneCycle, c.ProjectX, c.ProjectY+1, 0, var15)
				c.B12.DrawCenteredWave(c.SceneCycle, c.ProjectX, c.ProjectY, var10, var15)
			}
			// Effects 2, 3 and 5 are NEW in 289 (Client.java:5575-5603
			// @6834c72); scroll was 2 and is 4 now.
			if c.ChatStyles[i] == 2 {
				c.B12.DrawCenteredWave2(c.SceneCycle, c.ProjectX, c.ProjectY+1, 0, var15)
				c.B12.DrawCenteredWave2(c.SceneCycle, c.ProjectX, c.ProjectY, var10, var15)
			}
			if c.ChatStyles[i] == 3 {
				c.B12.DrawCenteredWave3(c.SceneCycle, 150-c.ChatTimers[i], c.ProjectX, c.ProjectY+1, 0, var15)
				c.B12.DrawCenteredWave3(c.SceneCycle, 150-c.ChatTimers[i], c.ProjectX, c.ProjectY, var10, var15)
			}
			if c.ChatStyles[i] == 4 {
				var11 = c.B12.StringWidth(var15)
				var12 := (150 - c.ChatTimers[i]) * (var11 + 100) / 150
				pix2d.SetClipping(334, 0, c.ProjectX+50, c.ProjectX-50)
				c.B12.DrawString(c.ProjectX+50-var12, c.ProjectY+1, 0, var15)
				c.B12.DrawString(c.ProjectX+50-var12, c.ProjectY, var10, var15)
				pix2d.ResetClipping()
			}
			if c.ChatStyles[i] == 5 {
				// In from above during the first 25 cycles, out below during
				// the last 25.
				elapsed := 150 - c.ChatTimers[i]
				offset := 0
				if elapsed < 25 {
					offset = elapsed - 25
				} else if elapsed > 125 {
					offset = elapsed - 125
				}
				pix2d.SetClipping(c.ProjectY+5, c.ProjectY-c.B12.Height-1, 512, 0)
				c.B12.CentreString(c.ProjectY+offset+1, 0, var15, c.ProjectX)
				c.B12.CentreString(c.ProjectY+offset, var10, var15, c.ProjectX)
				pix2d.ResetClipping()
			}
		} else {
			c.B12.CentreString(c.ProjectY+1, 0, var15, c.ProjectX)
			c.B12.CentreString(c.ProjectY, 0xFFFF00, var15, c.ProjectX)
		}
	}
}

func (c *Client) CloseModal() {
	c.Out.P1Isaac(CLIENTPROT_CLOSE_MODAL) // Java: pIsaac(245) Client.java:4350
	if c.SideLayerID != -1 {
		c.SideLayerID = -1
		c.RedrawSidebar = true
		c.PressedContinueOption = false
		c.RedrawSideIcons = true
	}
	if c.ChatComId != -1 {
		c.ChatComId = -1
		c.RedrawChatback = true
		c.PressedContinueOption = false
	}
	c.MainLayerID = -1
}

func (c *Client) StopMidi() {
	signlink.SetMidiFade(0)
	signlink.SetMidiCommand("stop")
}

// GetSpecialArea derives ChatDisabled from the local player's world
// position: 1 inside two special regions, else 0. Java: getSpecialArea
// (Client.java:7641-7654 @32f3062; body unchanged since 254 @2e62978, which
// was 245.2's updateWorldLocation) — 254 gutted the wilderness-level
// computation, the bank/arena region scan, and overrideChat; the surviving
// tests are 245.2's overrideChat regions retargeted at the field 274 renames
// worldLocationState→chatDisabled (Go ChatDisabled), whose readers
// (trade/duel-request and chat gates) took over overrideChat's role.
func (c *Client) GetSpecialArea() {
	c.ChatDisabled = 0
	var2 := (c.LocalPlayer.X >> 7) + c.SceneBaseTileX
	var3 := (c.LocalPlayer.Z >> 7) + c.SceneBaseTileZ
	if var2 >= 3053 && var2 <= 3156 && var3 >= 3056 && var3 <= 3136 {
		c.ChatDisabled = 1
	}
	if var2 >= 3072 && var2 <= 3118 && var3 >= 9492 && var3 <= 9535 {
		c.ChatDisabled = 1
	}
	if c.ChatDisabled == 1 && var2 >= 3139 && var2 <= 3199 && var3 >= 3008 && var3 <= 3062 {
		c.ChatDisabled = 0
	}
}

func (c *Client) DrawPrivateMessages() {
	if c.SplitPrivateChat == 0 {
		return
	}
	var2 := c.P12
	var3 := 0
	if c.SystemUpdateTimer != 0 {
		var3 = 1
	}
	for i := range 100 {
		if c.MessageTextSet[i] { // Java: chatText[i] != null (Client.java:4978, 6197, 6458, 6762 @32f3062)
			var5 := c.MessageType[i]
			var6 := 0
			// Java: Client.java:6003-6012 @2e62978 — strip the @cr1@/@cr2@ crown
			// tag from the sender and plot the mod/admin icon after "From".
			var10 := c.MessageSender[i]
			var11 := 0 // Java: byte modlevel
			if strings.HasPrefix(var10, "@cr1@") {
				var10 = var10[5:]
				var11 = 1
			}
			if strings.HasPrefix(var10, "@cr2@") {
				var10 = var10[5:]
				var11 = 2
			}
			if (var5 == 3 || var5 == 7) && (var5 == 7 || c.PrivateChatSetting == 0 || c.PrivateChatSetting == 1 && c.IsFriend(var10)) {
				var6 = 329 - var3*13
				var12 := 4
				var2.DrawString(var12, var6, 0, "From")
				var2.DrawString(var12, var6-1, 0xFFFF, "From")
				var12 += var2.StringWidthTag("From ")
				if var11 == 1 {
					c.ImageModIcons[0].PlotSprite(var6-12, var12)
					var12 += 14
				} else if var11 == 2 {
					c.ImageModIcons[1].PlotSprite(var6-12, var12)
					var12 += 14
				}
				var2.DrawString(var12, var6, 0, var10+": "+c.MessageText[i])
				var2.DrawString(var12, var6-1, 0xFFFF, var10+": "+c.MessageText[i])
				var3++
				if var3 >= 5 {
					return
				}
			}
			if var5 == 5 && c.PrivateChatSetting < 2 {
				var6 = 329 - var3*13
				var2.DrawString(4, var6, 0, c.MessageText[i])
				var2.DrawString(4, var6-1, 0xFFFF, c.MessageText[i])
				var3++
				if var3 >= 5 {
					return
				}
			}
			if var5 == 6 && c.PrivateChatSetting < 2 {
				var6 = 329 - var3*13
				// Java: Client.java:6045-6046 @2e62978 — uses the crown-stripped
				// sender local, like the type-3/7 branch (audit client-07-01).
				var2.DrawString(4, var6, 0, "To "+var10+": "+c.MessageText[i])
				var2.DrawString(4, var6-1, 0xFFFF, "To "+var10+": "+c.MessageText[i])
				var3++
				if var3 >= 5 {
					return
				}
			}
		}
	}
}

func (c *Client) GetNpcPosExtended(arg0 *io.Packet) {
	for i := range c.EntityUpdateCount {
		var5 := c.EntityUpdateIDs[i]
		var6 := c.NPCs[var5]
		var7 := arg0.G1()
		var8 := 0
		if var7&0x1 == 1 {
			// Java: DAMAGE_STACK (Client.java:9456-9467, new in 244) — the
			// second simultaneous hitmark slot.
			var10 := arg0.G1()
			var11 := arg0.G1()
			var6.AddHitmark(clientextras.LoopCycle, var10, var11) // Java: addHitmark(loopCycle, value, type) @32f3062
			var6.CombatCycle = clientextras.LoopCycle + 300
			var6.Health = arg0.G1()
			var6.TotalHealth = arg0.G1()
		}
		if var7&0x2 == 2 {
			var8 = arg0.G2()
			if var8 == 0xFFFF {
				var8 = -1
			}
			if var8 == var6.PrimarySeqID {
				var6.PrimarySeqLoop = 0
			}
			var9 := arg0.G1()
			// Java: 244 ANIM form (Client.java:9479-9498) — duplicatebehavior
			// restart branch, >= priority test, preanimRouteLength capture.
			if var8 == var6.PrimarySeqID && var8 != -1 {
				var18 := seqtype.List[var8].DuplicateBehavior
				if var18 == 1 {
					var6.PrimarySeqFrame = 0
					var6.PrimarySeqCycle = 0
					var6.PrimarySeqDelay = var9
					var6.PrimarySeqLoop = 0
				} else if var18 == 2 {
					var6.PrimarySeqLoop = 0
				}
			} else if var8 == -1 || var6.PrimarySeqID == -1 || seqtype.List[var8].Priority >= seqtype.List[var6.PrimarySeqID].Priority {
				var6.PrimarySeqID = var8
				var6.PrimarySeqFrame = 0
				var6.PrimarySeqCycle = 0
				var6.PrimarySeqDelay = var9
				var6.PrimarySeqLoop = 0
				var6.PreanimRouteLength = var6.PathLength
			}
		}
		if var7&0x4 == 4 {
			var6.TargetID = arg0.G2()
			if var6.TargetID == 0xFFFF {
				var6.TargetID = -1
			}
		}
		if var7&0x8 == 8 {
			var6.Chat = arg0.GStr()
			var6.ChatSet = true // Java: var6.chatMessage = arg2.gjstr() (Client.java:7195 @32f3062)
			var6.ChatTimer = 100
		}
		if var7&0x10 == 16 {
			// Java: DAMAGE (Client.java:9520-9528) — 244 routes through the
			// 4-slot hit queue and uses combatCycle = loopCycle + 300.
			var10 := arg0.G1()
			var11 := arg0.G1()
			var6.AddHitmark(clientextras.LoopCycle, var10, var11) // Java: addHitmark(loopCycle, value, type) @32f3062
			var6.CombatCycle = clientextras.LoopCycle + 300
			var6.Health = arg0.G1()
			var6.TotalHealth = arg0.G1()
		}
		if var7&0x20 == 32 {
			var6.Type = npctype.List(arg0.G2())
			// Java: Client.java:8450-8451 @2e62978 — NEW in 254: the transform
			// branch now also re-copies size and turnspeed from the new type.
			var6.Size = int(var6.Type.Size)
			var6.TurnSpeed = var6.Type.TurnSpeed
			// Java: 245.2 assigns walkanim_l/_r directly (Client.java:9006-9010
			// @176a85f); 244 cross-swapped. Compensates the NpcType opcode-17
			// read-order swap — net behaviour identical.
			var6.SeqWalkID = var6.Type.WalkAnim
			var6.SeqTurnAroundID = var6.Type.WalkAnimB
			var6.SeqTurnLeftID = var6.Type.WalkAnimL
			var6.SeqTurnRightId = var6.Type.WalkAnimR
			var6.SeqStandID = var6.Type.RunAnim
		}
		if var7&0x40 == 64 {
			var6.SpotanimID = arg0.G2()
			var8 = arg0.G4()
			// Java: g4() is signed int32 — >>16 sign-extends (audit client-09-02)
			var6.SpotanimOffset = var8 >> 16
			var6.SpotanimLastCycle = clientextras.LoopCycle + (var8 & 0xFFFF)
			var6.SpotanimFrame = 0
			var6.SpotanimCycle = 0
			if var6.SpotanimLastCycle > clientextras.LoopCycle {
				var6.SpotanimFrame = -1
			}
			if var6.SpotanimID == 0xFFFF {
				var6.SpotanimID = -1
			}
		}
		if var7&0x80 == 128 {
			var6.TargetTileX = arg0.G2()
			var6.TargetTileZ = arg0.G2()
		}
	}
}

func (c *Client) AddIgnore(arg0 int64) {
	if arg0 == 0 {
		return
	}
	if c.IgnoreCount >= 100 {
		c.AddChat(0, "Your ignore list is full. Max of 100 hit", "")
		return
	}
	var4 := jstring.FormatName(jstring.FromBase37(arg0))
	for i := range c.IgnoreCount {
		if c.IgnoreName37[i] == arg0 {
			c.AddChat(0, var4+" is already on your ignore list", "")
			return
		}
	}
	for i := range c.FriendCount {
		if c.FriendName37[i] == arg0 {
			c.AddChat(0, "Please remove "+var4+" from your friend list first", "")
			return
		}
	}
	c.IgnoreName37[c.IgnoreCount] = arg0
	c.IgnoreCount++
	c.RedrawSidebar = true
	c.Out.P1Isaac(CLIENTPROT_IGNORELIST_ADD) // Java: pIsaac(20) Client.java:11517
	c.Out.P8(arg0)
}

func (c *Client) ZonePacket(arg1 *io.Packet, arg2 int) {
	var4 := 0
	var5 := 0
	var6 := 0
	var7 := 0
	var8 := 0
	var9 := 0
	var10 := 0
	var11 := 0
	var14 := 0
	var15 := 0
	var16 := 0
	if arg2 == SERVERPROT_LOC_ADD_CHANGE || arg2 == SERVERPROT_LOC_DEL {
		var4 = arg1.G1()
		var5 = c.BaseX + ((var4 >> 4) & 0x7)
		var6 = c.BaseZ + (var4 & 0x7)
		var7 = arg1.G1()
		var8 = var7 >> 2
		var9 = var7 & 0x3
		var10 = c.LOC_SHAPE_TO_LAYER[var8]
		if arg2 == SERVERPROT_LOC_DEL {
			var11 = -1
		} else {
			var11 = arg1.G2()
		}
		if var5 >= 0 && var6 >= 0 && var5 < 104 && var6 < 104 {
			c.AppendLoc(var5, var8, -1, var11, var9, var10, var6, c.CurrentLevel, 0)
		}
	} else if arg2 == SERVERPROT_LOC_ANIM {
		// LOC_ANIM. Java: rev-244 readZonePacket LOC_ANIM — instead of the
		// rev-225 LocList + PushLocs per-frame swap, fetch the scene node and
		// point its ModelSource field at a fresh self-animating ClientLocAnim.
		var4 = arg1.G1()
		var5 = c.BaseX + ((var4 >> 4) & 0x7)
		var6 = c.BaseZ + (var4 & 0x7)
		var7 = arg1.G1()
		var8 = var7 >> 2
		angle := var7 & 0x3
		var9 = c.LOC_SHAPE_TO_LAYER[var8]
		var10 = arg1.G2()
		if var5 >= 0 && var6 >= 0 && var5 < 103 && var6 < 103 {
			heightSW := c.LevelHeightMap[c.CurrentLevel][var5][var6]
			heightSE := c.LevelHeightMap[c.CurrentLevel][var5+1][var6]
			heightNE := c.LevelHeightMap[c.CurrentLevel][var5+1][var6+1]
			heightNW := c.LevelHeightMap[c.CurrentLevel][var5][var6+1]
			if var9 == 0 {
				wall := c.Scene.GetWall(var5, var6, c.CurrentLevel)
				if wall != nil {
					locId := (wall.BitSet >> 14) & 0x7FFF
					if var8 == 2 {
						wall.ModelA = entity.NewClientLocAnim(heightNW, heightNE, heightSW, 2, angle+4, false, heightSE, locId, var10)
						wall.ModelB = entity.NewClientLocAnim(heightNW, heightNE, heightSW, 2, (angle+1)&0x3, false, heightSE, locId, var10)
					} else {
						wall.ModelA = entity.NewClientLocAnim(heightNW, heightNE, heightSW, var8, angle, false, heightSE, locId, var10)
					}
				}
			} else if var9 == 1 {
				decor := c.Scene.GetDecor(var5, c.CurrentLevel, var6)
				if decor != nil {
					decor.Model = entity.NewClientLocAnim(heightNW, heightNE, heightSW, 4, 0, false, heightSE, (decor.BitSet>>14)&0x7FFF, var10)
				}
			} else if var9 == 2 {
				sprite := c.Scene.GetSprite(c.CurrentLevel, var6, var5)
				if var8 == 11 {
					var8 = 10
				}
				if sprite != nil {
					sprite.Model = entity.NewClientLocAnim(heightNW, heightNE, heightSW, var8, angle, false, heightSE, (sprite.BitSet>>14)&0x7FFF, var10)
				}
			} else if var9 == 3 {
				decor := c.Scene.GetGroundDecor(var5, var6, c.CurrentLevel)
				if decor != nil {
					decor.Model = entity.NewClientLocAnim(heightNW, heightNE, heightSW, 22, angle, false, heightSE, (decor.BitSet>>14)&0x7FFF, var10)
				}
			}
		}
	} else {
		if arg2 == SERVERPROT_OBJ_ADD {
			var4 = arg1.G1()
			var5 = c.BaseX + ((var4 >> 4) & 0x7)
			var6 = c.BaseZ + (var4 & 0x7)
			var7 = arg1.G2()
			var8 = arg1.G2()
			if var5 >= 0 && var6 >= 0 && var5 < 104 && var6 < 104 {
				var32 := entity.NewClientObj()
				var32.Index = var7
				var32.Count = var8
				if c.LevelObjStacks[c.CurrentLevel][var5][var6] == nil {
					c.LevelObjStacks[c.CurrentLevel][var5][var6] = datastruct.NewLinkList[*entity.ClientObj]()
				}
				c.LevelObjStacks[c.CurrentLevel][var5][var6].Push(datastruct.NewLinkable(var32))
				c.SortObjStacks(var5, var6)
			}
		} else if arg2 == SERVERPROT_OBJ_DEL {
			var4 = arg1.G1()
			var5 = c.BaseX + ((var4 >> 4) & 0x7)
			var6 = c.BaseZ + (var4 & 0x7)
			var7 = arg1.G2()
			if var5 >= 0 && var6 >= 0 && var5 < 104 && var6 < 104 {
				var30 := c.LevelObjStacks[c.CurrentLevel][var5][var6]
				if var30 != nil {
					for var32 := var30.Head(); var32 != nil; var32 = var30.Next() {
						v := var32.Value
						if v.Index == var7&0x7FFF {
							var32.Unlink()
							break
						}
					}
					if var30.Head() == nil {
						c.LevelObjStacks[c.CurrentLevel][var5][var6] = nil
					}
					c.SortObjStacks(var5, var6)
				}
			}
		} else {
			var36 := 0
			var37 := 0
			if arg2 == SERVERPROT_MAP_PROJANIM {
				var4 = arg1.G1()
				var5 = c.BaseX + ((var4 >> 4) & 0x7)
				var6 = c.BaseZ + (var4 & 0x7)
				var7 = var5 + int(arg1.G1B())
				var8 = var6 + int(arg1.G1B())
				var9 = arg1.G2B()
				var10 = arg1.G2()
				var11 = arg1.G1() * 4
				var36 = arg1.G1() * 4
				var37 = arg1.G2()
				var14 = arg1.G2()
				var15 = arg1.G1()
				var16 = arg1.G1()
				if var5 >= 0 && var6 >= 0 && var5 < 104 && var6 < 104 && var7 >= 0 && var8 >= 0 && var7 < 104 && var8 < 104 {
					var5 = var5*128 + 64
					var6 = var6*128 + 64
					var7 = var7*128 + 64
					var8 = var8*128 + 64
					var43 := entity.NewClientProj(var36, var15, var6, var14+clientextras.LoopCycle, c.CurrentLevel, var9, var37+clientextras.LoopCycle, var16, c.GetHeightMapY(c.CurrentLevel, var5, var6)-var11, var10, var5)
					var43.UpdateVelocity(c.GetHeightMapY(c.CurrentLevel, var7, var8)-var36, var8, var7, var37+clientextras.LoopCycle)
					c.Projectiles.Push(datastruct.NewLinkable(var43))
				}
			} else if arg2 == SERVERPROT_MAP_ANIM {
				var4 = arg1.G1()
				var5 = c.BaseX + ((var4 >> 4) & 0x7)
				var6 = c.BaseZ + (var4 & 0x7)
				var7 = arg1.G2()
				var8 = arg1.G1()
				var9 = arg1.G2()
				if var5 >= 0 && var6 >= 0 && var5 < 104 && var6 < 104 {
					var5 = var5*128 + 64
					var6 = var6*128 + 64
					var34 := entity.NewMapSpotAnim(var5, var7, var6, var9, c.GetHeightMapY(c.CurrentLevel, var5, var6)-var8, c.CurrentLevel, clientextras.LoopCycle)
					c.Spotanims.Push(datastruct.NewLinkable(var34))
				}
			} else if arg2 == SERVERPROT_OBJ_REVEAL {
				var4 = arg1.G1()
				var5 = c.BaseX + ((var4 >> 4) & 0x7)
				var6 = c.BaseZ + (var4 & 0x7)
				var7 = arg1.G2()
				var8 = arg1.G2()
				var9 = arg1.G2()
				if var5 >= 0 && var6 >= 0 && var5 < 104 && var6 < 104 && var9 != c.LocalPID {
					var33 := entity.NewClientObj()
					var33.Index = var7
					var33.Count = var8
					if c.LevelObjStacks[c.CurrentLevel][var5][var6] == nil {
						c.LevelObjStacks[c.CurrentLevel][var5][var6] = datastruct.NewLinkList[*entity.ClientObj]()
					}
					c.LevelObjStacks[c.CurrentLevel][var5][var6].Push(datastruct.NewLinkable(var33))
					c.SortObjStacks(var5, var6)
				}
			} else {
				if arg2 == SERVERPROT_LOC_MERGE {
					var4 = arg1.G1()
					var5 = c.BaseX + ((var4 >> 4) & 0x7)
					var6 = c.BaseZ + (var4 & 0x7)
					var7 = arg1.G1()
					var8 = var7 >> 2
					var9 = var7 & 0x3
					var10 = c.LOC_SHAPE_TO_LAYER[var8]
					var11 = arg1.G2()
					var36 = arg1.G2()
					var37 = arg1.G2()
					var14 = arg1.G2()
					var39 := arg1.G1B()
					var40 := arg1.G1B()
					var41 := arg1.G1B()
					var42 := arg1.G1B()
					var var19 *playerentity.ClientPlayer
					if var14 == c.LocalPID {
						var19 = c.LocalPlayer
					} else {
						var19 = c.Players[var14]
					}
					if var19 != nil {
						var26 := loctype.List(var11)
						var22 := c.LevelHeightMap[c.CurrentLevel][var5][var6]
						var23 := c.LevelHeightMap[c.CurrentLevel][var5+1][var6]
						var24 := c.LevelHeightMap[c.CurrentLevel][var5+1][var6+1]
						var25 := c.LevelHeightMap[c.CurrentLevel][var5][var6+1]
						var20 := var26.GetModel(var8, var9, var22, var23, var24, var25, -1)
						if var20 != nil {
							c.AppendLoc(var5, 0, var37+1, -1, 0, var10, var6, c.CurrentLevel, var36+1)

							var19.LocStartCycle = clientextras.LoopCycle + var36
							var19.LocStopCycle = clientextras.LoopCycle + var37
							var19.LocModel = var20
							var27 := var26.Width
							var28 := var26.Length
							if var9 == 1 || var9 == 3 {
								var27 = var26.Length
								var28 = var26.Width
							}
							var19.LocOffsetX = var5*128 + var27*64
							var19.LocOffsetZ = var6*128 + var28*64
							var19.LocOffsetY = c.GetHeightMapY(c.CurrentLevel, var19.LocOffsetX, var19.LocOffsetZ)
							var29 := int8(0)
							if var39 > var41 {
								var29 = var39
								var39 = var41
								var41 = var29
							}
							if var40 > var42 {
								var29 = var40
								var40 = var42
								var42 = var29
							}
							var19.MinTileX = var5 + int(var39)
							var19.MaxTileX = var5 + int(var41)
							var19.MinTileZ = var6 + int(var40)
							var19.MaxTileZ = var6 + int(var42)
						}
					}
				}
				if arg2 == SERVERPROT_OBJ_COUNT {
					var4 = arg1.G1()
					var5 = c.BaseX + ((var4 >> 4) & 0x7)
					var6 = c.BaseZ + (var4 & 0x7)
					var7 = arg1.G2()
					var8 = arg1.G2()
					var9 = arg1.G2()
					if var5 >= 0 && var6 >= 0 && var5 < 104 && var6 < 104 {
						var31 := c.LevelObjStacks[c.CurrentLevel][var5][var6]
						if var31 != nil {
							for var35 := var31.Head(); var35 != nil; var35 = var31.Next() {
								v := var35.Value
								if v.Index == var7&0x7FFF && v.Count == var8 {
									v.Count = var9
									break
								}
							}
							c.SortObjStacks(var5, var6)
						}
					}
				}
				if arg2 == SERVERPROT_SOUND_AREA {
					// NEW in 289 (Client.java:7694-7708 @6834c72): a sound at a
					// tile, for a player at most radius tiles away from it.
					var4 = arg1.G1()
					var5 = c.BaseX + ((var4 >> 4) & 0x7)
					var6 = c.BaseZ + (var4 & 0x7)
					id := arg1.G2()
					info := arg1.G1()
					radius := info >> 4 & 0xF
					loops := info & 0x7
					x, z := c.LocalPlayer.PathTileX[0], c.LocalPlayer.PathTileZ[0]
					if x >= var5-radius && x <= var5+radius && z >= var6-radius && z <= var6+radius && c.WaveEnabled && !LowMemory && c.WaveCount < 50 {
						c.WaveIDs[c.WaveCount] = id
						c.WaveLoops[c.WaveCount] = loops
						c.WaveDelay[c.WaveCount] = jagfx.Delay[id]
						c.WaveCount++
					}
				}
			}
		}
	}
}

func (c *Client) GetTopLevel() int {
	var2 := 3
	if c.CameraPitch < 310 {
		var3 := c.CameraX >> 7
		var4 := c.CameraZ >> 7
		var5 := c.LocalPlayer.X >> 7
		var6 := c.LocalPlayer.Z >> 7
		if c.LevelTileFlags[c.CurrentLevel][var3][var4]&0x4 != 0 {
			var2 = c.CurrentLevel
		}
		var7 := 0
		if var5 > var3 {
			var7 = var5 - var3
		} else {
			var7 = var3 - var5
		}
		var8 := 0
		if var6 > var4 {
			var8 = var6 - var4
		} else {
			var8 = var4 - var6
		}
		var9 := 0
		var10 := 0
		if var7 > var8 {
			var9 = var8 * 65536 / var7
			var10 = 32768
			for var3 != var5 {
				if var3 < var5 {
					var3++
				} else if var3 > var5 {
					var3--
				}
				if c.LevelTileFlags[c.CurrentLevel][var3][var4]&0x4 != 0 {
					var2 = c.CurrentLevel
				}
				var10 += var9
				if var10 >= 65536 {
					var10 -= 65536
					if var4 < var6 {
						var4++
					} else if var4 > var6 {
						var4--
					}
					if c.LevelTileFlags[c.CurrentLevel][var3][var4]&0x4 != 0 {
						var2 = c.CurrentLevel
					}
				}
			}
		} else {
			var9 = var7 * 65536 / var8
			var10 = 32768
			for var4 != var6 {
				if var4 < var6 {
					var4++
				} else if var4 > var6 {
					var4--
				}
				if c.LevelTileFlags[c.CurrentLevel][var3][var4]&0x4 != 0 {
					var2 = c.CurrentLevel
				}
				var10 += var9
				if var10 >= 65536 {
					var10 -= 65536
					if var3 < var5 {
						var3++
					} else if var3 > var5 {
						var3--
					}
					if c.LevelTileFlags[c.CurrentLevel][var3][var4]&0x4 != 0 {
						var2 = c.CurrentLevel
					}
				}
			}
		}
	}
	if c.LevelTileFlags[c.CurrentLevel][c.LocalPlayer.X>>7][c.LocalPlayer.Z>>7]&0x4 != 0 {
		var2 = c.CurrentLevel
	}
	return var2
}

// Java: getTopLevelCutscene() — no parameter in 245.2; the deob dead-param
// slot and its PacketSize accumulator are dropped (audit client-06-05).
func (c *Client) GetTopLevelCutscene() int {
	var2 := c.GetHeightMapY(c.CurrentLevel, c.CameraX, c.CameraZ)
	// Java: deob/client.java:2014 — `var2 - this.cameraY >= 800` (height
	// of ground above the camera position). The prior Go port substituted
	// CameraYaw (rotation 0..2047), making the threshold meaningless.
	if var2-c.CameraY >= 800 || c.LevelTileFlags[c.CurrentLevel][c.CameraX>>7][c.CameraZ>>7]&0x4 == 0 {
		return 3
	}
	return c.CurrentLevel
}

// camShakeOffset is one axis's camera-shake displacement for this frame; r is
// the Math.random() draw. Java (Client.java:2710 @32f3062):
//
//	(int) (Math.random() * (double) (camShakeAxis[i] * 2 + 1)
//	     + Math.sin((double) camShakeCycle[i] * ((double) camShakeAmp[i] / 100.0D)) * (double) camShakeRan[i]
//	     - (double) camShakeAxis[i])
//
// i.e. (random*A + sin*ran) - axis, each product rounded to a double before
// the additions. Floating-point addition is not associative and the result is
// truncated to an int, so the order is Java's, and each product is wrapped in
// an explicit float64 conversion: without it the Go compiler may fuse a
// product into the following addition (FMA on arm64, GOAMD64=v3, ...), which
// skips the product's rounding (Go spec, "Floating-point operators").
func camShakeOffset(r float64, axis, cycle, amp, ran int) int {
	return int(float64(r*float64(axis*2+1)) + float64(math.Sin(float64(cycle)*(float64(amp)/100.0))*float64(ran)) - float64(axis))
}

func (c *Client) DrawScene() {
	c.SceneCycle++
	// Java: 254 gameDrawMain submission order (Client.java:5325-5330 @2e62978)
	// — addPlayers is split local(true)/others(false) and the local player now
	// goes in FIRST, before the always-on-top NPC pass; 244's order was
	// pushNpcs(true), pushPlayers, pushNpcs(false). This changes the z-order
	// of always-on-top entities relative to players.
	c.AddPlayers(true)
	c.AddNpcs(true)
	c.AddPlayers(false)
	c.AddNpcs(false)
	c.AddProjectiles()
	c.AddMapAnim()
	var2 := 0
	var3 := 0
	var4 := 0
	if !c.Cutscene {
		var2 = c.OrbitCameraPitch
		var2 = max(var2, c.CameraPitchClamp/256)
		if c.CameraModifierEnabled[4] && c.CameraModifierWobbleScale[4]+128 > var2 {
			var2 = c.CameraModifierWobbleScale[4] + 128
		}
		var3 = (c.OrbitCameraYaw + c.CameraAnticheatAngle) & 0x7FF
		c.OrbitCamera(c.GetHeightMapY(c.CurrentLevel, c.LocalPlayer.X, c.LocalPlayer.Z)-50, c.OrbitCameraX, var3, var2, c.OrbitCameraZ, var2*3+600)
		// 245.2's CYCLELOGIC2 block here was removed in 254 (the anticheat
		// layer was rewritten wholesale; 254 CYCLELOGIC2 lives in
		// interactWithLoc — Client.java:6266-6288 @2e62978).
	}
	if c.Cutscene {
		var2 = c.GetTopLevelCutscene()
	} else {
		var2 = c.GetTopLevel()
	}
	var3 = c.CameraX
	var4 = c.CameraY
	var5 := c.CameraZ
	var6 := c.CameraPitch
	var7 := c.CameraYaw
	var9 := 0
	for i := range 5 {
		if c.CameraModifierEnabled[i] {
			var9 = camShakeOffset(rand.Float64(), c.CameraModifierJitter[i], c.CameraModifierCycle[i], c.CameraModifierWobbleSpeed[i], c.CameraModifierWobbleScale[i])
			if i == 0 {
				c.CameraX += var9
			}
			if i == 1 {
				c.CameraY += var9
			}
			if i == 2 {
				c.CameraZ += var9
			}
			if i == 3 {
				c.CameraYaw = (c.CameraYaw + var9) & 0x7FF
			}
			if i == 4 {
				c.CameraPitch += var9
				if c.CameraPitch < 128 {
					c.CameraPitch = 128
				}
				if c.CameraPitch > 383 {
					c.CameraPitch = 383
				}
			}
		}
	}
	var9 = pix3d.Cycle
	model.CheckHover = true
	model.PickedCount = 0
	model.MouseX = c.MouseX - 4 // Java: Client.java:5928 (244 viewport at 4,4)
	model.MouseZ = c.MouseY - 4 // Java: Client.java:5929
	pix2d.Cls()
	c.Scene.Draw(c.CameraYaw, c.CameraX, var2, c.CameraPitch, c.CameraY, c.CameraZ)
	c.Scene.ClearTemporaryLocs()
	c.Draw2DEntityElements()
	c.DrawTileHint()
	c.UpdateTextures(var9)
	c.OtherOverlays()
	c.AreaViewport.Draw(4, 4)
	c.CameraX = var3
	c.CameraY = var4
	c.CameraZ = var5
	c.CameraPitch = var6
	c.CameraYaw = var7
}

// SetLowMem is Java: setLowMemory (deob/client.java:2184).
func SetLowMem() {
	world.LowMemory = true
	pix3d.LowMem = true
	LowMemory = true
	clientbuild.LowMemory = true
}

func (c *Client) DrawFlames() {
	// DrawFlames runs from the RenderFlames goroutine, independent of
	// c.Draw. It updates the TitleLeft / TitleRight pixel buffers
	// with the next animation step. The GPU upload of those buffers
	// happens in TitleScreenDraw / DrawGame / MessageBox each frame.
	//
	// Hold flameMu while writing the pixel buffers so the render loop
	// readers (TitleScreenDraw, DrawGame, MessageBox) don't race with
	// these writes. The lock is tight-scoped to just this function;
	// each reader wraps only the consecutive TitleLeft/TitleRight .Draw calls.
	c.flameMu.Lock()
	defer c.flameMu.Unlock()

	var2 := 256
	if c.FlameGradientCycle0 > 0 {
		for i := range 256 {
			if c.FlameGradientCycle0 > 768 {
				c.FlameGradient[i] = c.Mix(c.FlameGradient0[i], 0x400-c.FlameGradientCycle0, c.FlameGradient1[i])
			} else if c.FlameGradientCycle0 > 256 {
				c.FlameGradient[i] = c.FlameGradient1[i]
			} else {
				c.FlameGradient[i] = c.Mix(c.FlameGradient1[i], 256-c.FlameGradientCycle0, c.FlameGradient0[i])
			}
		}
	} else if c.FlameGradientCycle1 > 0 {
		for i := range 256 {
			if c.FlameGradientCycle1 > 768 {
				c.FlameGradient[i] = c.Mix(c.FlameGradient0[i], 0x400-c.FlameGradientCycle1, c.FlameGradient2[i])
			} else if c.FlameGradientCycle1 > 256 {
				c.FlameGradient[i] = c.FlameGradient2[i]
			} else {
				c.FlameGradient[i] = c.Mix(c.FlameGradient2[i], 256-c.FlameGradientCycle1, c.FlameGradient0[i])
			}
		}
	} else {
		for i := range 256 {
			c.FlameGradient[i] = c.FlameGradient0[i]
		}
	}
	for i := range 33920 {
		c.TitleLeft.Data[i] = c.FlameLeft.Pixels[i]
	}
	var4 := 0
	var5 := 1152
	var7 := 0
	var8 := 0
	var10 := 0
	var11 := 0
	var12 := 0
	var13 := 0
	for i := 1; i < var2-1; i++ {
		var7 = c.FlameLineOffset[i] * (var2 - i) / var2
		var8 = var7 + 22
		var8 = max(var8, 0)
		var4 += var8
		for j := var8; j < 128; j++ {
			var10 = c.FlameBuffer3[var4]
			var4++
			if var10 == 0 {
				var5++
			} else {
				var11 = var10
				var12 = 256 - var10
				var10 = c.FlameGradient[var10]
				var13 = c.TitleLeft.Data[var5]
				c.TitleLeft.Data[var5] = (((((var10 & 0xFF00FF) * var11) + ((var13 & 0xFF00FF) * var12)) & 0xFF00FF00) + ((((var10 & 0xFF00) * var11) + ((var13 & 0xFF00) * var12)) & 0xFF0000)) >> 8
				var5++
			}
		}
		var5 += var8
	}
	// Right-side flame buffer update (left-side TitleLeft.Data was
	// updated above). GPU upload of both happens in TitleScreenDraw /
	// DrawGame each frame, not here.
	for i := range 33920 {
		c.TitleRight.Data[i] = c.FlameRight.Pixels[i]
	}
	var4 = 0
	var5 = 1176
	for i := 1; i < var2-1; i++ {
		var9 := c.FlameLineOffset[i] * (var2 - i) / var2
		var10 = 103 - var9
		var5 += var9
		for range var10 {
			var12 = c.FlameBuffer3[var4]
			var4++
			if var12 == 0 {
				var5++
			} else {
				var13 = var12
				var14 := 256 - var12
				var12 = c.FlameGradient[var12]
				var15 := c.TitleRight.Data[var5]
				c.TitleRight.Data[var5] = (((((var12 & 0xFF00FF) * var13) + ((var15 & 0xFF00FF) * var14)) & 0xFF00FF00) + ((((var12 & 0xFF00) * var13) + ((var15 & 0xFF00) * var14)) & 0xFF0000)) >> 8
				var5++
			}
		}
		var4 += 128 - var10
		var5 += 128 - var10 - var9
	}
}

func (c *Client) HandleComponentInput(arg0, arg1, arg2 int, arg3 *iftype.IfType, arg5 int, arg6 int) {
	if arg3.Type != 0 || arg3.ChildID == nil || arg3.Hide || (arg1 < arg5 || arg0 < arg2 || arg1 > arg5+arg3.Width || arg0 > arg2+arg3.Height) {
		return
	}
	var8 := len(arg3.ChildID)
	for i := range var8 {
		var10 := arg3.ChildX[i] + arg5
		var11 := arg3.ChildY[i] + arg2 - arg6
		var12 := iftype.List[arg3.ChildID[i]]
		var20 := var10 + var12.X
		var21 := var11 + var12.Y
		if (var12.OverLayer >= 0 || var12.OverColour != 0) && arg1 >= var20 && arg0 >= var21 && arg1 < var20+var12.Width && arg0 < var21+var12.Height {
			if var12.OverLayer >= 0 {
				c.LastHoveredInterfaceID = var12.OverLayer
			} else {
				c.LastHoveredInterfaceID = var12.Id
			}
		}
		if var12.Type == 0 {
			c.HandleComponentInput(arg0, arg1, var21, var12, var20, var12.ScrollPosition)
			if var12.Scroll > var12.Height {
				c.HandleScrollInput(arg1, arg0, var12.Scroll, var12.Height, true, var20+var12.Width, var21, var12)
			}
		} else {
			if var12.ButtonType == 1 && arg1 >= var20 && arg0 >= var21 && arg1 < var20+var12.Width && arg0 < var21+var12.Height {
				var13 := false
				if var12.ClientCode != 0 {
					var13 = c.HandleSocialMenuOption(var12)
				}
				if !var13 {
					c.MenuOption[c.MenuSize] = var12.Option
					c.MenuAction[c.MenuSize] = 231
					c.MenuParamC[c.MenuSize] = var12.Id
					c.MenuSize++
				}
			}
			if var12.ButtonType == 2 && c.SpellSelected == 0 && arg1 >= var20 && arg0 >= var21 && arg1 < var20+var12.Width && arg0 < var21+var12.Height {
				var22 := var12.ActionVerb
				if strings.Contains(var22, " ") {
					var22 = var22[0:strings.Index(var22, " ")]
				}
				c.MenuOption[c.MenuSize] = var22 + " @gre@" + var12.Action
				c.MenuAction[c.MenuSize] = 274
				c.MenuParamC[c.MenuSize] = var12.Id
				c.MenuSize++
			}
			if var12.ButtonType == 3 && arg1 >= var20 && arg0 >= var21 && arg1 < var20+var12.Width && arg0 < var21+var12.Height {
				c.MenuOption[c.MenuSize] = "Close"
				c.MenuAction[c.MenuSize] = 737
				c.MenuParamC[c.MenuSize] = var12.Id
				c.MenuSize++
			}
			if var12.ButtonType == 4 && arg1 >= var20 && arg0 >= var21 && arg1 < var20+var12.Width && arg0 < var21+var12.Height {
				c.MenuOption[c.MenuSize] = var12.Option
				c.MenuAction[c.MenuSize] = 435
				c.MenuParamC[c.MenuSize] = var12.Id
				c.MenuSize++
			}
			if var12.ButtonType == 5 && arg1 >= var20 && arg0 >= var21 && arg1 < var20+var12.Width && arg0 < var21+var12.Height {
				c.MenuOption[c.MenuSize] = var12.Option
				c.MenuAction[c.MenuSize] = 225
				c.MenuParamC[c.MenuSize] = var12.Id
				c.MenuSize++
			}
			if var12.ButtonType == 6 && !c.PressedContinueOption && arg1 >= var20 && arg0 >= var21 && arg1 < var20+var12.Width && arg0 < var21+var12.Height {
				c.MenuOption[c.MenuSize] = var12.Option
				c.MenuAction[c.MenuSize] = 997
				c.MenuParamC[c.MenuSize] = var12.Id
				c.MenuSize++
			}
			if var12.Type == 2 {
				var23 := 0
				for j := range var12.Height {
					for k := range var12.Width {
						var16 := var20 + k*(var12.MarginX+32)
						var17 := var21 + j*(var12.MarginY+32)
						if var23 < 20 {
							var16 += var12.InvSlotOffsetX[var23]
							var17 += var12.InvSlotOffsetY[var23]
						}
						if arg1 >= var16 && arg0 >= var17 && arg1 < var16+32 && arg0 < var17+32 {
							c.HoveredSlot = var23
							c.HoveredSlotParentID = var12.Id
							if var12.InvSlotObjId[var23] > 0 {
								var18 := objtype.List(var12.InvSlotObjId[var23] - 1)
								if c.UseMode == 1 && var12.Interactable {
									if var12.Id != c.ObjSelectedComId || var23 != c.ObjSelectedSlot {
										c.MenuOption[c.MenuSize] = "Use " + c.ObjSelectedName + " with @lre@" + var18.Name
										c.MenuAction[c.MenuSize] = 398
										c.MenuParamA[c.MenuSize] = var18.Index
										c.MenuParamB[c.MenuSize] = var23
										c.MenuParamC[c.MenuSize] = var12.Id
										c.MenuSize++
									}
								} else if c.SpellSelected != 1 || !var12.Interactable {
									if var12.Interactable {
										for l := 4; l >= 3; l-- {
											if var18.IOp != nil && var18.IOp[l] != "" {
												c.MenuOption[c.MenuSize] = var18.IOp[l] + " @lre@" + var18.Name
												if l == 3 {
													c.MenuAction[c.MenuSize] = 681
												}
												if l == 4 {
													c.MenuAction[c.MenuSize] = 100
												}
												c.MenuParamA[c.MenuSize] = var18.Index
												c.MenuParamB[c.MenuSize] = var23
												c.MenuParamC[c.MenuSize] = var12.Id
												c.MenuSize++
											} else if l == 4 {
												c.MenuOption[c.MenuSize] = "Drop @lre@" + var18.Name
												c.MenuAction[c.MenuSize] = 100
												c.MenuParamA[c.MenuSize] = var18.Index
												c.MenuParamB[c.MenuSize] = var23
												c.MenuParamC[c.MenuSize] = var12.Id
												c.MenuSize++
											}
										}
									}
									if var12.Usable {
										c.MenuOption[c.MenuSize] = "Use @lre@" + var18.Name
										c.MenuAction[c.MenuSize] = 102
										c.MenuParamA[c.MenuSize] = var18.Index
										c.MenuParamB[c.MenuSize] = var23
										c.MenuParamC[c.MenuSize] = var12.Id
										c.MenuSize++
									}
									if var12.Interactable && var18.IOp != nil {
										for l := 2; l >= 0; l-- {
											if var18.IOp[l] != "" {
												c.MenuOption[c.MenuSize] = var18.IOp[l] + " @lre@" + var18.Name
												if l == 0 {
													c.MenuAction[c.MenuSize] = 694
												}
												if l == 1 {
													c.MenuAction[c.MenuSize] = 962
												}
												if l == 2 {
													c.MenuAction[c.MenuSize] = 795
												}
												c.MenuParamA[c.MenuSize] = var18.Index
												c.MenuParamB[c.MenuSize] = var23
												c.MenuParamC[c.MenuSize] = var12.Id
												c.MenuSize++
											}
										}
									}
									if var12.IOps != nil {
										for l := 4; l >= 0; l-- {
											if var12.IOps[l] != "" {
												c.MenuOption[c.MenuSize] = var12.IOps[l] + " @lre@" + var18.Name
												if l == 0 {
													c.MenuAction[c.MenuSize] = 582
												}
												if l == 1 {
													c.MenuAction[c.MenuSize] = 113
												}
												if l == 2 {
													c.MenuAction[c.MenuSize] = 555
												}
												if l == 3 {
													c.MenuAction[c.MenuSize] = 331
												}
												if l == 4 {
													c.MenuAction[c.MenuSize] = 354
												}
												c.MenuParamA[c.MenuSize] = var18.Index
												c.MenuParamB[c.MenuSize] = var23
												c.MenuParamC[c.MenuSize] = var12.Id
												c.MenuSize++
											}
										}
									}
									c.MenuOption[c.MenuSize] = "Examine @lre@" + var18.Name + examineIDSuffix(var18.Index)
									c.MenuAction[c.MenuSize] = 1328
									c.MenuParamA[c.MenuSize] = var18.Index
									c.MenuParamB[c.MenuSize] = var23
									c.MenuParamC[c.MenuSize] = var12.Id
									c.MenuSize++
								} else if c.ActiveSpellFlags&0x10 == 16 {
									c.MenuOption[c.MenuSize] = c.SpellCaption + " @lre@" + var18.Name
									c.MenuAction[c.MenuSize] = 563
									c.MenuParamA[c.MenuSize] = var18.Index
									c.MenuParamB[c.MenuSize] = var23
									c.MenuParamC[c.MenuSize] = var12.Id
									c.MenuSize++
								}
							}
						}
						var23++
					}
				}
			}
		}
	}
}

// Java: handleChatModeInput() — the deob junk-byte slot and its PacketSize
// accumulator are dropped (audit client-04-06).
func (c *Client) HandleChatSettingsInput() {
	if c.MouseClickButton != 1 {
		return
	}
	if c.MouseClickX >= 6 && c.MouseClickX <= 106 && c.MouseClickY >= 467 && c.MouseClickY <= 499 {
		c.PublicChatSetting = (c.PublicChatSetting + 1) % 4
		c.RedrawPrivacySettings = true
		c.RedrawChatback = true
		c.Out.P1Isaac(CLIENTPROT_CHAT_SETMODE) // Java: pIsaac(8)
		c.Out.P1(c.PublicChatSetting)
		c.Out.P1(c.PrivateChatSetting)
		c.Out.P1(c.TradeChatSetting)
	}
	if c.MouseClickX >= 135 && c.MouseClickX <= 235 && c.MouseClickY >= 467 && c.MouseClickY <= 499 {
		c.PrivateChatSetting = (c.PrivateChatSetting + 1) % 3
		c.RedrawPrivacySettings = true
		c.RedrawChatback = true
		c.Out.P1Isaac(CLIENTPROT_CHAT_SETMODE) // Java: pIsaac(8)
		c.Out.P1(c.PublicChatSetting)
		c.Out.P1(c.PrivateChatSetting)
		c.Out.P1(c.TradeChatSetting)
	}
	if c.MouseClickX >= 273 && c.MouseClickX <= 373 && c.MouseClickY >= 467 && c.MouseClickY <= 499 {
		c.TradeChatSetting = (c.TradeChatSetting + 1) % 3
		c.RedrawPrivacySettings = true
		c.RedrawChatback = true
		c.Out.P1Isaac(CLIENTPROT_CHAT_SETMODE) // Java: pIsaac(8)
		c.Out.P1(c.PublicChatSetting)
		c.Out.P1(c.PrivateChatSetting)
		c.Out.P1(c.TradeChatSetting)
	}
	if c.MouseClickX < 412 || c.MouseClickX > 512 || c.MouseClickY < 467 || c.MouseClickY > 499 {
		return
	}
	// NEW in 289 (Client.java:4213 @6834c72): the report interface no longer
	// takes the place of an interface that is open.
	if c.MainLayerID != -1 {
		c.AddChat(0, "Please close the interface you have open before using 'report abuse'", "")
		return
	}
	c.CloseModal()
	c.ReportAbuseInput = ""
	c.ReportAbuseMuteOption = false
	for i := range len(iftype.List) {
		if iftype.List[i] != nil && iftype.List[i].ClientCode == 600 {
			c.MainLayerID = iftype.List[i].Layer
			c.ReportAbuseInterfaceID = c.MainLayerID
			return
		}
	}
}

// Java: handleChatMouseInput(int, int) (Client.java:3535-3610 @2e62978) — the
// dead second param and its Go-only PacketSize accumulator are dropped
// (audit client-04-02, per the handleChatModeInput precedent).
func (c *Client) HandleChatMouseInput(arg0 int) {
	var4 := 0
	for i := range 100 {
		if c.MessageTextSet[i] { // Java: chatText[i] != null (Client.java:4978, 6197, 6458, 6762 @32f3062)
			var6 := c.MessageType[i]
			var7 := 70 - var4*14 + c.ChatScrollOffset + 4
			if var7 < -20 {
				break
			}
			// Java: Client.java:3546-3553 @2e62978 — the @cr1@/@cr2@ crown tag
			// is stripped before the friend/self checks and all menu strings;
			// 254 uses two independent ifs (245.2's if/else-if reverted;
			// audit client-04-01).
			var10 := c.MessageSender[i]
			if strings.HasPrefix(var10, "@cr1@") { //nolint:staticcheck // S1017: mirrors Java's startsWith+substring pair
				var10 = var10[5:]
			}
			if strings.HasPrefix(var10, "@cr2@") { //nolint:staticcheck // S1017: mirrors Java's startsWith+substring pair
				var10 = var10[5:]
			}
			if var6 == 0 {
				var4++
			}
			// Java: chatUsername[i] may be null for a type-2 line (see
			// MessageSenderNull): isFriend(null) is false.
			senderNull := c.MessageSenderNull[i]
			if (var6 == 1 || var6 == 2) && (var6 == 1 || c.PublicChatSetting == 0 || c.PublicChatSetting == 1 && !senderNull && c.IsFriend(var10)) {
				// Java: `!var8.equals(localPlayer.name)` (Client.java:6779
				// @32f3062) — true while the local name is still null.
				// DEVIATION: for a null sender Java's var8.equals throws a
				// NullPointerException out of the game loop whenever the
				// mouse is over that row; Go adds no options for it.
				if arg0 > var7-14 && arg0 <= var7 && !senderNull && (c.LocalPlayer.NameNull || var10 != c.LocalPlayer.Name) {
					if c.StaffModLevel >= 1 {
						c.MenuOption[c.MenuSize] = "Report abuse @whi@" + var10
						c.MenuAction[c.MenuSize] = 524
						c.MenuSize++
					}
					c.MenuOption[c.MenuSize] = "Add ignore @whi@" + var10
					c.MenuAction[c.MenuSize] = 47
					c.MenuSize++
					c.MenuOption[c.MenuSize] = "Add friend @whi@" + var10
					c.MenuAction[c.MenuSize] = 605
					c.MenuSize++
				}
				var4++
			}
			if (var6 == 3 || var6 == 7) && c.SplitPrivateChat == 0 && (var6 == 7 || c.PrivateChatSetting == 0 || c.PrivateChatSetting == 1 && c.IsFriend(var10)) {
				if arg0 > var7-14 && arg0 <= var7 {
					if c.StaffModLevel >= 1 {
						c.MenuOption[c.MenuSize] = "Report abuse @whi@" + var10
						c.MenuAction[c.MenuSize] = 524
						c.MenuSize++
					}
					c.MenuOption[c.MenuSize] = "Add ignore @whi@" + var10
					c.MenuAction[c.MenuSize] = 47
					c.MenuSize++
					c.MenuOption[c.MenuSize] = "Add friend @whi@" + var10
					c.MenuAction[c.MenuSize] = 605
					c.MenuSize++
				}
				var4++
			}
			if var6 == 4 && (c.TradeChatSetting == 0 || c.TradeChatSetting == 1 && c.IsFriend(var10)) {
				if arg0 > var7-14 && arg0 <= var7 {
					c.MenuOption[c.MenuSize] = "Accept trade @whi@" + var10
					c.MenuAction[c.MenuSize] = 507
					c.MenuSize++
				}
				var4++
			}
			if (var6 == 5 || var6 == 6) && c.SplitPrivateChat == 0 && c.PrivateChatSetting < 2 {
				var4++
			}
			if var6 == 8 && (c.TradeChatSetting == 0 || c.TradeChatSetting == 1 && c.IsFriend(var10)) {
				if arg0 > var7-14 && arg0 <= var7 {
					c.MenuOption[c.MenuSize] = "Accept challenge @whi@" + var10
					c.MenuAction[c.MenuSize] = 957
					c.MenuSize++
				}
				var4++
			}
		}
	}
}

// AddPlayers submits visible players for the pass being drawn: the local
// player alone (arg0 true) or everyone else (arg0 false). Java:
// addPlayers(boolean) (Client.java:5400-5451 @2e62978) — 254 split 244's
// single pushPlayers walk into two passes; gameDrawMain calls it twice,
// before each addNpcs pass.
func (c *Client) AddPlayers(arg0 bool) {
	if c.LocalPlayer.X>>7 == c.FlagSceneTileX && c.LocalPlayer.Z>>7 == c.FlagSceneTileZ {
		c.FlagSceneTileX = 0
		// Java: field1587 (Client.java:5403-5410 @2e62978) — 254 CYCLELOGIC6
		// fires from the map-flag-reached check; the check sits in the method
		// head, so it runs on BOTH passes (twice per frame), like Java.
		CycleLogic6++
		if CycleLogic6 > 122 {
			CycleLogic6 = 0
			c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_CYCLELOGIC6) // Java: pIsaac(36) Client.java:5407
			c.Out.P1(62)
		}
	}
	var3 := c.PlayerCount
	if arg0 {
		var3 = 1
	}
	for var4 := range var3 {
		var var5 *playerentity.ClientPlayer
		var6 := 0
		if arg0 {
			var5 = c.LocalPlayer
			var6 = c.LOCAL_PLAYER_INDEX << 14
		} else {
			var5 = c.Players[c.PlayerIDs[var4]]
			var6 = c.PlayerIDs[var4] << 14
		}
		if var5 != nil && var5.IsReady() {
			var5.LowMemory = false
			if (LowMemory && c.PlayerCount > 50 || c.PlayerCount > 200) && !arg0 && var5.SecondarySeqID == var5.SeqStandID {
				var5.LowMemory = true
			}
			var7 := var5.X >> 7
			var8 := var5.Z >> 7
			if var7 >= 0 && var7 < 104 && var8 >= 0 && var8 < 104 {
				if var5.LocModel == nil || clientextras.LoopCycle < var5.LocStartCycle || clientextras.LoopCycle >= var5.LocStopCycle {
					if (var5.X&0x7F) == 64 && (var5.Z&0x7F) == 64 {
						// Java: 254 dropped 244's `&& i != -1` local-player
						// exemption (Client.java:5434-5437) — addPlayers(true)
						// is now gameDrawMain's first submission, so the local
						// player claims its tile before any always-on-top NPC.
						if c.TileLastOccupiedCycle[var7][var8] == c.SceneCycle {
							continue
						}
						c.TileLastOccupiedCycle[var7][var8] = c.SceneCycle
					}
					var5.Y = c.GetHeightMapY(c.CurrentLevel, var5.X, var5.Z)
					c.Scene.AddTemporary1(var5.Z, 60, var5.Yaw, var5.X, var6, var5.SeqStretches, var5, var5.Y, c.CurrentLevel)
				} else {
					var5.LowMemory = false
					var5.Y = c.GetHeightMapY(c.CurrentLevel, var5.X, var5.Z)
					c.Scene.AddTemporary2(var5.MaxTileX, var5.Z, var5.Y, var6, var5.Yaw, var5.MinTileZ, var5.MinTileX, var5, c.CurrentLevel, var5.MaxTileZ, var5.X)
				}
			}
		}
	}
}

func (c *Client) GetHeightMapY(arg0, arg1, arg3 int) int {
	var5 := arg1 >> 7
	var6 := arg3 >> 7
	// Java: tile-bounds guard (Client.java:6446-6448) — out-of-scene coords return 0
	if var5 < 0 || var6 < 0 || var5 > 103 || var6 > 103 {
		return 0
	}
	var7 := arg0
	if arg0 < 3 && c.LevelTileFlags[1][var5][var6]&0x2 == 2 {
		var7 = arg0 + 1
	}
	var8 := arg1 & 0x7F
	var9 := arg3 & 0x7F
	var10 := (c.LevelHeightMap[var7][var5][var6]*(128-var8) + c.LevelHeightMap[var7][var5+1][var6]*var8) >> 7
	var11 := (c.LevelHeightMap[var7][var5][var6+1]*(128-var8) + c.LevelHeightMap[var7][var5+1][var6+1]*var8) >> 7
	return (var10*(128-var9) + var11*var9) >> 7
}

func (c *Client) AddNPCOptions(arg0 *npctype.NpcType, arg2, arg3, arg4 int) {
	if c.MenuSize >= 400 {
		return
	}
	var6 := arg0.Name
	if arg0.VisLevel != 0 {
		var6 = var6 + CombatColourCode(c.LocalPlayer.CombatLevel, arg0.VisLevel) + " (level-" + strconv.Itoa(arg0.VisLevel) + ")"
	}
	if c.UseMode == 1 {
		c.MenuOption[c.MenuSize] = "Use " + c.ObjSelectedName + " with @yel@" + var6
		c.MenuAction[c.MenuSize] = 829
		c.MenuParamA[c.MenuSize] = arg4
		c.MenuParamB[c.MenuSize] = arg3
		c.MenuParamC[c.MenuSize] = arg2
		c.MenuSize++
	} else if c.SpellSelected != 1 {
		if arg0.Op != nil {
			for i := 4; i >= 0; i-- {
				if arg0.Op[i] != "" && !strings.EqualFold(arg0.Op[i], "attack") {
					c.MenuOption[c.MenuSize] = arg0.Op[i] + " @yel@" + var6
					if i == 0 {
						c.MenuAction[c.MenuSize] = 242
					}
					if i == 1 {
						c.MenuAction[c.MenuSize] = 209
					}
					if i == 2 {
						c.MenuAction[c.MenuSize] = 309
					}
					if i == 3 {
						c.MenuAction[c.MenuSize] = 852
					}
					if i == 4 {
						c.MenuAction[c.MenuSize] = 793
					}
					c.MenuParamA[c.MenuSize] = arg4
					c.MenuParamB[c.MenuSize] = arg3
					c.MenuParamC[c.MenuSize] = arg2
					c.MenuSize++
				}
			}
		}
		if arg0.Op != nil {
			for i := 4; i >= 0; i-- {
				if arg0.Op[i] != "" && strings.EqualFold(arg0.Op[i], "attack") {
					var8 := 0
					if arg0.VisLevel > c.LocalPlayer.CombatLevel {
						var8 = 2000
					}
					c.MenuOption[c.MenuSize] = arg0.Op[i] + " @yel@" + var6
					if i == 0 {
						c.MenuAction[c.MenuSize] = var8 + 242
					}
					if i == 1 {
						c.MenuAction[c.MenuSize] = var8 + 209
					}
					if i == 2 {
						c.MenuAction[c.MenuSize] = var8 + 309
					}
					if i == 3 {
						c.MenuAction[c.MenuSize] = var8 + 852
					}
					if i == 4 {
						c.MenuAction[c.MenuSize] = var8 + 793
					}
					c.MenuParamA[c.MenuSize] = arg4
					c.MenuParamB[c.MenuSize] = arg3
					c.MenuParamC[c.MenuSize] = arg2
					c.MenuSize++
				}
			}
		}
		c.MenuOption[c.MenuSize] = "Examine @yel@" + var6 + examineIDSuffix(int(arg0.Index))
		c.MenuAction[c.MenuSize] = 1714
		c.MenuParamA[c.MenuSize] = arg4
		c.MenuParamB[c.MenuSize] = arg3
		c.MenuParamC[c.MenuSize] = arg2
		c.MenuSize++
	} else if c.ActiveSpellFlags&0x2 == 2 {
		c.MenuOption[c.MenuSize] = c.SpellCaption + " @yel@" + var6
		c.MenuAction[c.MenuSize] = 240
		c.MenuParamA[c.MenuSize] = arg4
		c.MenuParamB[c.MenuSize] = arg3
		c.MenuParamC[c.MenuSize] = arg2
		c.MenuSize++
	}
}

// chatColourPrefixes are what a player types before a text to give it a colour;
// the index is the colour's number in MESSAGE_PUBLIC (0, yellow, is also the
// colour of a text without a prefix).
var chatColourPrefixes = [...]string{"yellow:", "red:", "green:", "cyan:", "purple:", "white:", "flash1:", "flash2:", "flash3:", "glow1:", "glow2:", "glow3:"}

// chatEffectPrefixes are the same for the text's movement, numbered from 1.
// "wave2:", "shake:" and "slide:" are NEW in 289, and "scroll:" was 2.
var chatEffectPrefixes = [...]string{"wave:", "wave2:", "shake:", "scroll:", "slide:"}

func (c *Client) HandleInputKey() {
	// Java: field1339 (Client.java:4264-4271 @2e62978) — 254 CYCLELOGIC4
	// preamble, NEW position (245.2 kept CYCLELOGIC4 in updateGame).
	CycleLogic4++
	if CycleLogic4 > 192 {
		CycleLogic4 = 0
		c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_CYCLELOGIC4) // Java: pIsaac(226) Client.java:4268
		c.Out.P1(232)
	}
	for {
		var2 := 0
		for ok := true; ok; ok = (var2 < 97 || var2 > 122) && (var2 < 65 || var2 > 90) && (var2 < 48 || var2 > 57) && var2 != 32 {
			for {
				var2 = c.PollKey()
				if var2 == -1 {
					return
				}
				if c.MainLayerID != -1 && c.MainLayerID == c.ReportAbuseInterfaceID {
					if var2 == 8 && len(c.ReportAbuseInput) > 0 {
						c.ReportAbuseInput = c.ReportAbuseInput[0 : len(c.ReportAbuseInput)-1]
					}
					break
				}
				var7 := 0
				if c.ShowSocialInput {
					// Java: deob/client.java:2758 — `var2 <= 122` (lowercase 'z'
					// upper bound). The prior `<= 132` was a digit-transposition
					// typo and wrongly accepted chars 123-132 ({ | } ~ etc.) into
					// social-input strings that downstream base37 packing then
					// silently drops or corrupts.
					if var2 >= 32 && var2 <= 122 && len(c.SocialInput) < 80 {
						c.SocialInput = c.SocialInput + string(rune(var2))
						c.RedrawChatback = true
					}
					if var2 == 8 && len(c.SocialInput) > 0 {
						c.SocialInput = c.SocialInput[0 : len(c.SocialInput)-1]
						c.RedrawChatback = true
					}
					if var2 == 13 || var2 == 10 {
						c.ShowSocialInput = false
						c.RedrawChatback = true
						var8 := int64(0)
						if c.SocialAction == 1 {
							var8 = jstring.ToBase37(c.SocialInput)
							c.AddFriend(var8)
						}
						if c.SocialAction == 2 && c.FriendCount > 0 {
							var8 = jstring.ToBase37(c.SocialInput)
							c.DelFriend(var8)
						}
						if c.SocialAction == 3 && len(c.SocialInput) > 0 {
							c.Out.P1Isaac(CLIENTPROT_MESSAGE_PRIVATE) // Java: pIsaac(99) Client.java:4626
							c.Out.P1(0)
							var7 = c.Out.Pos
							c.Out.P8(c.SocialName37)
							wordpack.Pack(c.Out, c.SocialInput)
							c.Out.PSize1(c.Out.Pos - var7)
							c.SocialInput = wordpack.Sanitize(c.SocialInput) // Java: WordPack.method306 (Client.java:4309 @6834c72; toSentenceCase up to 274)
							c.SocialInput = wordfilter.Filter(c.SocialInput)
							c.AddChat(6, c.SocialInput, jstring.FormatName(jstring.FromBase37(c.SocialName37)))
							if c.PrivateChatSetting == 2 {
								c.PrivateChatSetting = 1
								c.RedrawPrivacySettings = true
								c.Out.P1Isaac(CLIENTPROT_CHAT_SETMODE) // Java: pIsaac(8)
								c.Out.P1(c.PublicChatSetting)
								c.Out.P1(c.PrivateChatSetting)
								c.Out.P1(c.TradeChatSetting)
							}
						}
						if c.SocialAction == 4 && c.IgnoreCount < 100 {
							var8 = jstring.ToBase37(c.SocialInput)
							c.AddIgnore(var8)
						}
						if c.SocialAction == 5 && c.IgnoreCount > 0 {
							var8 = jstring.ToBase37(c.SocialInput)
							c.DelIgnore(var8)
						}
					}
				} else if c.ChatbackInputOpen {
					if var2 >= 48 && var2 <= 57 && len(c.ChatbackInput) < 10 {
						c.ChatbackInput = c.ChatbackInput + string(rune(var2))
						c.RedrawChatback = true
					}
					if var2 == 8 && len(c.ChatbackInput) > 0 {
						c.ChatbackInput = c.ChatbackInput[0 : len(c.ChatbackInput)-1]
						c.RedrawChatback = true
					}
					if var2 == 13 || var2 == 10 {
						if len(c.ChatbackInput) > 0 {
							// Java: var7 = 0; try { var7 = Integer.parseInt(chatbackInput); } catch {}.
							// parseInt rejects values outside int32 range (and non-numeric), leaving
							// var7 = 0; ParseInt with bitSize 32 errors identically. strconv.Atoi would
							// accept a 10-digit 64-bit value and P4 a bit-truncated nonzero amount.
							var7 = 0
							if v, perr := strconv.ParseInt(c.ChatbackInput, 10, 32); perr == nil {
								var7 = int(v)
							}
							c.Out.P1Isaac(CLIENTPROT_RESUME_P_COUNTDIALOG) // Java: pIsaac(241) Client.java:4676
							c.Out.P4(var7)
						}
						c.ChatbackInputOpen = false
						c.RedrawChatback = true
					}
				} else if c.ChatComId == -1 {
					// Java: Client.java:10285 @32f3062 — 274 drops 254's ::command
					// extension (chatTyped.startsWith("::") && c <= 126 for { | } ~);
					// only 32..122 is accepted now.
					if var2 >= 32 && var2 <= 122 && len(c.ChatInput) < 80 {
						c.ChatInput = c.ChatInput + string(rune(var2))
						c.RedrawChatback = true
					}
					if var2 == 8 && len(c.ChatInput) > 0 {
						c.ChatInput = c.ChatInput[0 : len(c.ChatInput)-1]
						c.RedrawChatback = true
					}
					if (var2 == 13 || var2 == 10) && len(c.ChatInput) > 0 {
						// Java 244 (Client.java:4700-4716): the local commands are
						// gated by staffmodlevel == 2 (no host check in 244), and the
						// CLIENT_CHEAT send is a SEPARATE non-else if — every
						// ::-prefixed line goes to the server regardless.
						if c.StaffModLevel == 2 {
							// Java: three separate ifs (Client.java:10295-10306
							// @32f3062).
							if c.ChatInput == "::clientdrop" {
								c.LostCon()
							}
							if c.ChatInput == "::lag" {
								c.Lag()
							}
							if c.ChatInput == "::prefetchmusic" {
								for i := range c.OnDemand.GetFileCount(2) {
									c.OnDemand.PrefetchPriority(2, i, 1)
								}
							}
						}
						if strings.HasPrefix(c.ChatInput, "::") {
							c.Out.P1Isaac(CLIENTPROT_CLIENT_CHEAT) // Java: pIsaac(11) Client.java:4709
							c.Out.P1(len(c.ChatInput) - 1)
							c.Out.PJStr(c.ChatInput[2:])
						} else {
							// NEW in 289 (Client.java:4376-4436 @6834c72): the
							// prefixes in any case, and at most one of each kind.
							var3 := 0
							for i, prefix := range chatColourPrefixes {
								if strings.HasPrefix(strings.ToLower(c.ChatInput), prefix) {
									var3 = i
									c.ChatInput = c.ChatInput[len(prefix):]
									break
								}
							}
							var4 := 0
							for i, prefix := range chatEffectPrefixes {
								if strings.HasPrefix(strings.ToLower(c.ChatInput), prefix) {
									var4 = i + 1
									c.ChatInput = c.ChatInput[len(prefix):]
									break
								}
							}
							c.Out.P1Isaac(CLIENTPROT_MESSAGE_PUBLIC) // Java: pIsaac(78) Client.java:4762
							c.Out.P1(0)
							var5 := c.Out.Pos
							c.Out.P1(var3)
							c.Out.P1(var4)
							wordpack.Pack(c.Out, c.ChatInput)
							c.Out.PSize1(c.Out.Pos - var5)
							c.ChatInput = wordpack.Sanitize(c.ChatInput) // Java: WordPack.method306 (Client.java:4444 @6834c72; toSentenceCase up to 274)
							c.ChatInput = wordfilter.Filter(c.ChatInput)
							c.LocalPlayer.Chat = c.ChatInput
							c.LocalPlayer.ChatSet = true
							c.LocalPlayer.ChatColor = var3
							c.LocalPlayer.ChatStyle = var4
							c.LocalPlayer.ChatTimer = 150
							// Java: Client.java:4796-4802 — local outgoing chat
							// carries the staff crown prefix too.
							if c.StaffModLevel == 2 {
								c.AddChat(2, c.LocalPlayer.Chat, "@cr2@"+c.LocalPlayer.Name)
							} else if c.StaffModLevel == 1 {
								c.AddChat(2, c.LocalPlayer.Chat, "@cr1@"+c.LocalPlayer.Name)
							} else {
								c.addChatSender(2, c.LocalPlayer.Chat, c.LocalPlayer.Name, c.LocalPlayer.NameNull) // Java: addChat(2, localPlayer.name, ...) (Client.java:10388 @32f3062)
							}
							if c.PublicChatSetting == 2 {
								c.PublicChatSetting = 3
								c.RedrawPrivacySettings = true
								c.Out.P1Isaac(CLIENTPROT_CHAT_SETMODE) // Java: pIsaac(8)
								c.Out.P1(c.PublicChatSetting)
								c.Out.P1(c.PrivateChatSetting)
								c.Out.P1(c.TradeChatSetting)
							}
						}
						c.ChatInput = ""
						c.RedrawChatback = true
					}
				}
			}
		}
		if len(c.ReportAbuseInput) < 12 {
			c.ReportAbuseInput = c.ReportAbuseInput + string(rune(var2))
		}
	}
}

func (c *Client) Draw() {
	if c.ErrorStarted || c.ErrorLoading || c.ErrorHost {
		c.DrawError()
		return
	}
	c.DrawCycle++ // Java: drawCycle++ (Client.java:7453 @32f3062)
	if c.InGame {
		c.DrawGame()
	} else {
		c.TitleScreenDraw()
	}
	c.DragCycles = 0
}

func (c *Client) TitleScreenLoop() {
	var2 := 0
	var3 := 0
	if c.TitleScreenState == 0 {
		var2 = c.ScreenWidth/2 - 80
		var3 = c.ScreenHeight/2 + 20
		var3 += 20
		if c.MouseClickButton == 1 && c.MouseClickX >= var2-75 && c.MouseClickX <= var2+75 && c.MouseClickY >= var3-20 && c.MouseClickY <= var3+20 {
			c.TitleScreenState = 3
			c.TitleLoginField = 0
		}
		var2 = c.ScreenWidth/2 + 80
		if c.MouseClickButton == 1 && c.MouseClickX >= var2-75 && c.MouseClickX <= var2+75 && c.MouseClickY >= var3-20 && c.MouseClickY <= var3+20 {
			c.LoginMessage0 = ""
			c.LoginMessage1 = "Enter your username & password."
			c.TitleScreenState = 2
			c.TitleLoginField = 0
		}
	} else if c.TitleScreenState == 2 {
		var2 = c.ScreenHeight/2 - 40
		var2 += 30
		var2 += 25
		if c.MouseClickButton == 1 && c.MouseClickY >= var2-15 && c.MouseClickY < var2 {
			c.TitleLoginField = 0
		}
		var2 += 15
		if c.MouseClickButton == 1 && c.MouseClickY >= var2-15 && c.MouseClickY < var2 {
			c.TitleLoginField = 1
		}
		var2 += 15 //nolint:ineffassign,staticcheck // Java: faithful dead final layout increment (var2 not read after)
		var3 = c.ScreenWidth/2 - 80
		var4 := c.ScreenHeight/2 + 50
		var9 := var4 + 20
		if c.MouseClickButton == 1 && c.MouseClickX >= var3-75 && c.MouseClickX <= var3+75 && c.MouseClickY >= var9-20 && c.MouseClickY <= var9+20 {
			c.LoginFunc(c.Username, c.Password, false)
			// Java: `if (this.ingame) return;` (Client.java:2542-2545) — on a
			// successful login bail before the title-screen key loop drains
			// queued keys into username/password.
			if c.InGame {
				return
			}
		}
		var3 = c.ScreenWidth/2 + 80
		if c.MouseClickButton == 1 && c.MouseClickX >= var3-75 && c.MouseClickX <= var3+75 && c.MouseClickY >= var9-20 && c.MouseClickY <= var9+20 {
			c.TitleScreenState = 0
			c.Username = ""
			c.Password = ""
		}
		for {
			var5 := c.PollKey()
			if var5 == -1 {
				return
			}
			var6 := false
			// Java: client.java:3001-3006 — CHARSET.charAt(i) returns a UTF-16
			// code unit (e.g. '£' = 0x00A3 as a single value). Byte-indexing the
			// Go string would split multi-byte UTF-8 sequences, so iterate runes.
			for _, r := range CHARSET {
				if var5 == int(r) {
					var6 = true
					break
				}
			}
			// Java: Client.java:6681-6707 @32f3062 — length() and
			// substring() count UTF-16 chars. CHARSET admits '£' (two UTF-8
			// bytes), so the backspace and the 12/20 caps work on runes, not
			// bytes: a byte slice would leave half a '£' behind.
			switch c.TitleLoginField {
			case 0:
				if r := []rune(c.Username); var5 == 8 && len(r) > 0 {
					c.Username = string(r[:len(r)-1])
				}
				if var5 == 9 || var5 == 10 || var5 == 13 {
					c.TitleLoginField = 1
				}
				if var6 {
					c.Username = c.Username + string(rune(var5))
				}
				if r := []rune(c.Username); len(r) > 12 {
					c.Username = string(r[:12])
				}
			case 1:
				if r := []rune(c.Password); var5 == 8 && len(r) > 0 {
					c.Password = string(r[:len(r)-1])
				}
				if var5 == 9 || var5 == 10 || var5 == 13 {
					c.TitleLoginField = 0
				}
				if var6 {
					c.Password = c.Password + string(rune(var5))
				}
				if r := []rune(c.Password); len(r) > 20 {
					c.Password = string(r[:20])
				}
			}
		}
	} else if c.TitleScreenState == 3 {
		var2 = c.ScreenWidth / 2
		var3 = c.ScreenHeight/2 + 50
		var8 := var3 + 20
		if c.MouseClickButton == 1 && c.MouseClickX >= var2-75 && c.MouseClickX <= var2+75 && c.MouseClickY >= var8-20 && c.MouseClickY <= var8+20 {
			c.TitleScreenState = 0
		}
	}
}

// Java: getJagFile (Client.java:4817-4920 @32f3062). The Java signature carries
// an explicit FileStore file-id (arg1: title=1, config=2, interface=3, media=4,
// versionlist=5, textures=6, wordenc=7, sounds=8) used by
// fileStreams[0].readFromFile/writeToFile. The Go port keeps that fileId and
// routes it through archiveCacheLoad/archiveCacheSave: on native those hit the
// shared FileStore at index 0 (faithful to Java, so main_file_cache.idx0 is
// populated), and on the browser they hit the IndexedDB seam under the TS-style
// "0.<fileId>" key (matching Client-TS db.read/write(0, fileId)). Exceptions ↔
// explicit error returns; Java's NullPointerException/ArrayIndexOutOfBoundsException/
// generic catches ("Null error"/"Bounds error"/"Unexpected error", each bailing
// out when !reporterror) have no Go equivalent — every Go failure surfaces on the
// connection path.
func (c *Client) GetJagFile(displayName string, fileId int, crc int, name string, progress int) *io.JagFile {
	retry := 5 // Java: retry
	data := c.archiveCacheLoad(fileId)

	if data != nil {
		// Java: int var9 = (int) crc32.getValue() (Client.java:4829 @32f3062)
		// — signed, like the jagChecksum word it is compared with.
		checksum := int(int32(crc32.ChecksumIEEE(data)))
		if checksum != crc {
			data = nil
		}
	}

	if data != nil {
		return io.NewJagFile(data)
	}

	loops := 0 // Java: loops
	// Java: Client.java:2403-2421 @176a85f — retry countdown shared by every
	// failure path, with exponential backoff (5, 10, 20, 40, 60s). After 3
	// checksum failures (loops >= 3) Java pins i = 10 every iteration and
	// shows the reload banner forever (deliberate hang). C-style loop: the
	// i = 10 mutation must persist (no range loop).
	loadingError := func(errorMessage string) {
		data = nil
		for i := retry; i > 0; i-- {
			if loops >= 3 {
				c.MessageBox("Game updated - please reload page", progress)
				i = 10
			} else {
				c.MessageBox(errorMessage+" - Retrying in "+strconv.Itoa(i), progress)
			}
			time.Sleep(1 * time.Second)
		}
		retry *= 2
		if retry > 60 {
			retry = 60
		}
		// NEW in 274: alternate between HTTP and the JAGGRAB socket
		// transport on every failed cycle (Client.java:4930 @32f3062 —
		// the only real delta in getJagFile vs 254).
		c.JaggrabEnabled = !c.JaggrabEnabled
	}

	for data == nil {
		c.MessageBox("Requesting "+displayName, progress)
		lastDownloaded := 0

		// Java: openUrl(arg2 + arg3) (Client.java:4844 @32f3062) — arg3 is the
		// signed int checksum, so an archive whose CRC has the top bit set is
		// requested as e.g. "title-1014372549".
		reader, err := c.OpenURL(name + strconv.Itoa(crc))
		if err != nil {
			log.Printf("client: GetJagFile error: %v", err)
			loadingError("Connection error")
			continue
		}

		header := make([]byte, 6)
		// Java: stream.readFully(header, 0, 6) (Client.java:2326) loops until 6
		// bytes; a bare Read may return short on a streaming transport (audit
		// client-02-17). ReadFull errors on short reads (ErrUnexpectedEOF).
		_, err = io2.ReadFull(reader, header)
		if err != nil {
			log.Printf("client: GetJagFile read error: %v", err)
			loadingError("Connection error")
			continue
		}

		buf := io.NewPacket(header)
		buf.Pos = 3
		packedSize := buf.G3() + 6
		pos := 6

		data = make([]byte, packedSize)
		for i := range 6 {
			data[i] = header[i]
		}

		readFailed := false
		for pos < packedSize {
			chunkSize := packedSize - pos
			chunkSize = min(chunkSize, 1000)

			// Java: an EOF here first builds a dead `new StringBuffer("Length
			// error: ").append(pos)…` whose result is discarded (Client.java:
			// 2338-2341 @176a85f, residue of a removed call) — intentionally
			// not ported.
			n, err := reader.Read(data[pos : pos+chunkSize])
			if err != nil {
				log.Printf("client: GetJagFile read error: %v", err)
				loadingError("Connection error")
				readFailed = true
				break
			}

			pos += n

			downloaded := pos * 100 / packedSize
			if downloaded != lastDownloaded {
				c.MessageBox("Loading "+displayName+" - "+strconv.Itoa(downloaded)+"%", progress)
			}
			lastDownloaded = downloaded
		}
		if readFailed {
			continue
		}

		// Java: Client.java:4872-4878 @32f3062 — the store write happens BEFORE
		// the CRC re-validation (a corrupt copy may be stored; a later good
		// download overwrites it).
		c.archiveCacheSave(fileId, data)
		// Java: int var23 = (int) crc32.getValue() (Client.java:4881 @32f3062).
		checksum := int(int32(crc32.ChecksumIEEE(data)))
		if checksum != crc {
			loops++
			loadingError("Checksum error: " + strconv.Itoa(checksum))
		}
	}
	return io.NewJagFile(data)
}

// startFlames starts the flame thread. Java sets flameThread as the thread's
// first act; it is set here, before the goroutine exists, so that stopFlames
// cannot find it clear while a goroutine that has not run yet still holds the
// buffers.
func (c *Client) startFlames() {
	c.FlamesThread = true
	c.FlameActive.Store(true)
	c.FlameThread.Store(true)
	go c.RenderFlames()
}

// stopFlames ends the flame thread and returns once it has ended: the loop
// Java has at the head of unloadTitle. Afterwards the flame buffers and
// TitleLeft / TitleRight belong to the caller's goroutine alone.
func (c *Client) stopFlames() {
	c.FlameActive.Store(false)
	for c.FlameThread.Load() {
		c.FlameActive.Store(false)
		time.Sleep(50 * time.Millisecond)
	}
}

func (c *Client) UnloadTitle() {
	c.stopFlames()
	// Java: deob/client.java:3119-3132 also nils imageTitlebox /
	// imageTitlebutton / imageRunes / flameGradient* / flameBuffer* /
	// imageFlamesLeft / imageFlamesRight here as a memory save. Go
	// keeps all of them alive: keeping ImageTitle2 alive ensures
	// PrepareTitle's early-return (the `if c.ImageTitle2 != nil` guard)
	// fires on the Logout → title transition, preventing PrepareTitle from
	// re-running LoadTitleImages → MessageBox from mid-render. The
	// keepalive preserves the original invariant and avoids that
	// PrepareTitle-mid-render path. Combined memory cost with the kept
	// ImageTitleN PixMaps is well under 2 MB — negligible.
}

func (c *Client) OrbitCamera(arg0, arg1, arg2, arg3, arg5, arg6 int) {
	var8 := (2048 - arg3) & 0x7FF
	var9 := (2048 - arg2) & 0x7FF
	var10 := 0
	var11 := 0
	var12 := arg6
	var13 := 0
	var14 := 0
	var15 := 0
	if var8 != 0 {
		var13 = model.Sin[var8]
		var14 = model.Cos[var8]
		var15 = (var11*var14 - arg6*var13) >> 16
		var12 = (var11*var13 + arg6*var14) >> 16
		var11 = var15
	}
	if var9 != 0 {
		var13 = model.Sin[var9]
		var14 = model.Cos[var9]
		var15 = (var12*var13 + var10*var14) >> 16
		var12 = (var12*var14 - var10*var13) >> 16
		var10 = var15
	}
	c.CameraX = arg1 - var10
	c.CameraY = arg0 - var11
	c.CameraZ = arg5 - var12
	c.CameraPitch = arg3
	c.CameraYaw = arg2
}

func FormatObjCountTagged(arg0 int) string {
	var2 := strconv.Itoa(arg0)
	for i := len(var2) - 3; i > 0; i -= 3 {
		var2 = var2[0:i] + "," + var2[i:]
	}
	if len(var2) > 8 {
		var2 = "@gre@" + var2[0:len(var2)-8] + " million @whi@(" + var2 + ")"
	} else if len(var2) > 4 {
		var2 = "@cya@" + var2[0:len(var2)-4] + "K @whi@(" + var2 + ")"
	}
	return " " + var2
}

func (c *Client) UpdateTextures(arg0 int) {
	if LowMemory {
		return
	}
	var var3 *pix8.Pix8
	var4 := 0
	var5 := 0
	var var6 []byte
	var var7 []byte
	if pix3d.TextureCycle[17] >= arg0 {
		var3 = pix3d.Textures[17]
		var4 = var3.Wi*var3.Hi - 1
		var5 = var3.Wi * c.SceneDelta * 2
		var6 = var3.Pixels
		var7 = c.TextureBuffer
		for i := 0; i <= var4; i++ {
			var7[i] = var6[(i-var5)&var4]
		}
		var3.Pixels = var7
		c.TextureBuffer = var6
		pix3d.PushTexture(17)
	}
	if pix3d.TextureCycle[24] < arg0 {
		return
	}
	var3 = pix3d.Textures[24]
	var4 = var3.Wi*var3.Hi - 1
	var5 = var3.Wi * c.SceneDelta * 2
	var6 = var3.Pixels
	var7 = c.TextureBuffer
	for i := 0; i <= var4; i++ {
		var7[i] = var6[(i-var5)&var4]
	}
	var3.Pixels = var7
	c.TextureBuffer = var6
	pix3d.PushTexture(24)
}

func (c *Client) UpdateFlames() {
	var2 := 256
	for i := 10; i < 117; i++ {
		var4 := int(rand.Float64() * 100.0)
		if var4 < 50 {
			c.FlameBuffer3[i+((var2-2)<<7)] = 0xFF
		}
	}
	var5 := 0
	var6 := 0
	var7 := 0
	for range 100 {
		var5 = int(rand.Float64()*124.0) + 2
		var6 = int(rand.Float64()*128.0) + 128
		var7 = var5 + (var6 << 7)
		c.FlameBuffer3[var7] = 192
	}
	for i := 1; i < var2-1; i++ {
		for j := 1; j < 127; j++ {
			var7 = j + (i << 7)
			c.FlameBuffer2[var7] = (c.FlameBuffer3[var7-1] + c.FlameBuffer3[var7+1] + c.FlameBuffer3[var7-128] + c.FlameBuffer3[var7+128]) / 4
		}
	}
	c.FlameCycle0 += 128
	if c.FlameCycle0 > len(c.FlameBuffer0) {
		c.FlameCycle0 -= len(c.FlameBuffer0)
		var6 = int(rand.Float64() * 12.0)
		c.GenerateFlameCoolingMap(c.Runes[var6])
	}
	var8 := 0
	for i := 1; i < var2-1; i++ {
		for j := 1; j < 127; j++ {
			var8 = j + (i << 7)
			var9 := c.FlameBuffer2[var8+128] - c.FlameBuffer0[(var8+c.FlameCycle0)&(len(c.FlameBuffer0)-1)]/5
			var9 = max(var9, 0)
			c.FlameBuffer3[var8] = var9
		}
	}
	for i := range var2 - 1 {
		c.FlameLineOffset[i] = c.FlameLineOffset[i+1]
	}
	// Java: Client.java:6599 @32f3062. Each product is rounded before the
	// sum (float64 conversions: no FMA fusion on arm64 / GOAMD64=v3).
	loopCycle := float64(clientextras.SharedLoopCycle.Load())
	c.FlameLineOffset[var2-1] = int(float64(math.Sin(loopCycle/14.0)*16.0) + float64(math.Sin(loopCycle/15.0)*14.0) + float64(math.Sin(loopCycle/16.0)*12.0))
	if c.FlameGradientCycle0 > 0 {
		c.FlameGradientCycle0 -= 4
	}
	if c.FlameGradientCycle1 > 0 {
		c.FlameGradientCycle1 -= 4
	}
	if c.FlameGradientCycle0 != 0 || c.FlameGradientCycle1 != 0 {
		return
	}
	var8 = int(rand.Float64() * 2000.0)
	if var8 == 0 {
		c.FlameGradientCycle0 = 0x400
	}
	if var8 == 1 {
		c.FlameGradientCycle1 = 0x400
	}
}

// Java: minimapDraw (Client.java:7463 @32f3062) — 274 rename of 254 drawMinimap.
func (c *Client) MinimapDraw() {
	c.AreaMapback.SetPixels()
	// Java: Client.java:7465-7477 @32f3062 — NEW in 274: minimap blackout
	// (state 2). Zero every pixel the mapback frame doesn't cover (mask
	// byte 0 = inside the round window), draw only the compass, rebind the
	// viewport, and skip the map/dots/hints entirely.
	if c.MinimapState == 2 {
		var2 := c.ImageMapback.Pixels
		var3 := pix2d.Data
		var4 := len(var2)
		for var5 := range var4 {
			if var2[var5] == 0 {
				var3[var5] = 0
			}
		}
		c.ImageCompass.ScanlineRotatePlotSprite(c.OrbitCameraYaw, 33, c.CompassMaskLineOffsets, 33, 25, 256, 25, 0, 0, c.CompassMaskLineLengths)
		c.AreaViewport.SetPixels()
		return
	}
	var2 := (c.OrbitCameraYaw + c.MinimapAnticheatAngle) & 0x7FF
	var3 := c.LocalPlayer.X/32 + 48
	var4 := 464 - c.LocalPlayer.Z/32
	// Java: Client.java:11965 — 244 blits the minimap ring at (25,5) inside
	// the mapback area (225: (21,9)), pairing with the Load mask rebase.
	c.ImageMinimap.ScanlineRotatePlotSprite(var2, 146, c.MinimapMaskLineOffsets, 151, var4, c.MinimapZoom+256, var3, 25, 5, c.MinimapMaskLineLengths)
	c.ImageCompass.ScanlineRotatePlotSprite(c.OrbitCameraYaw, 33, c.CompassMaskLineOffsets, 33, 25, 256, 25, 0, 0, c.CompassMaskLineLengths)
	for i := range c.ActiveMapFunctionCount {
		var3 = c.ActiveMapFunctionX[i]*4 + 2 - c.LocalPlayer.X/32
		var4 = c.ActiveMapFunctionZ[i]*4 + 2 - c.LocalPlayer.Z/32
		c.MinimapDrawDot(var4, c.ActiveMapFunctions[i], var3)
	}
	for i := range 104 {
		for j := range 104 {
			var8 := c.LevelObjStacks[c.CurrentLevel][i][j]
			if var8 != nil {
				var3 = i*4 + 2 - c.LocalPlayer.X/32
				var4 = j*4 + 2 - c.LocalPlayer.Z/32
				c.MinimapDrawDot(var4, c.ImageMapdot0, var3)
			}
		}
	}
	for i := range c.NPCCount {
		var14 := c.NPCs[c.NPCIDs[i]]
		if var14 != nil && var14.IsReady() && var14.Type.Minimap {
			var3 = var14.X/32 - c.LocalPlayer.X/32
			var4 = var14.Z/32 - c.LocalPlayer.Z/32
			c.MinimapDrawDot(var4, c.ImageMapdot1, var3)
		}
	}
	for i := range c.PlayerCount {
		var9 := c.Players[c.PlayerIDs[i]]
		if var9 != nil && var9.IsReady() {
			var3 = var9.X/32 - c.LocalPlayer.X/32
			var4 = var9.Z/32 - c.LocalPlayer.Z/32
			var10 := false
			var11 := jstring.ToBase37(var9.Name)
			for j := range c.FriendCount {
				if var11 == c.FriendName37[j] && c.FriendWorld[j] != 0 {
					var10 = true
					break
				}
			}
			// NEW in 289 (Client.java:11146-11152 @6834c72): between two players
			// with a team, the team decides and not the friend list.
			if c.LocalPlayer.Team != 0 && var9.Team != 0 {
				var10 = c.LocalPlayer.Team == var9.Team
			}
			if var10 {
				c.MinimapDrawDot(var4, c.ImageMapdot3, var3)
			} else {
				c.MinimapDrawDot(var4, c.ImageMapdot2, var3)
			}
		}
	}
	// Java: Client.java:12021-12043 — 244 minimap hint arrow (flashes at
	// loopCycle%20 < 10) for npc (type 1), tile (type 2) and player (type 10)
	// hints set by the HINT_ARROW handler.
	if c.HintType != 0 && clientextras.LoopCycle%20 < 10 {
		if c.HintType == 1 && c.HintNPC >= 0 && c.HintNPC < len(c.NPCs) {
			var14 := c.NPCs[c.HintNPC]
			if var14 != nil {
				var3 = var14.X/32 - c.LocalPlayer.X/32
				var4 = var14.Z/32 - c.LocalPlayer.Z/32
				c.MinimapDrawArrow(var3, var4, c.ImageMapmarker1)
			}
		} else if c.HintType == 2 {
			var3 = (c.HintTileX-c.SceneBaseTileX)*4 + 2 - c.LocalPlayer.X/32
			var4 = (c.HintTileZ-c.SceneBaseTileZ)*4 + 2 - c.LocalPlayer.Z/32
			c.MinimapDrawArrow(var3, var4, c.ImageMapmarker1)
		} else if c.HintType == 10 && c.HintPlayer >= 0 && c.HintPlayer < len(c.Players) {
			var9 := c.Players[c.HintPlayer]
			if var9 != nil {
				var3 = var9.X/32 - c.LocalPlayer.X/32
				var4 = var9.Z/32 - c.LocalPlayer.Z/32
				c.MinimapDrawArrow(var3, var4, c.ImageMapmarker1)
			}
		}
	}

	if c.FlagSceneTileX != 0 {
		var3 = c.FlagSceneTileX*4 + 2 - c.LocalPlayer.X/32
		var4 = c.FlagSceneTileZ*4 + 2 - c.LocalPlayer.Z/32
		// Java: Client.java:12044-12048 — imageMapmarker0 is the destination
		// flag (the role 225's imageMapflag played).
		c.MinimapDrawDot(var4, c.ImageMapmarker0, var3)
	}
	// Java: Pix2D.fillRect(16777215, 3, 3, 97, 78) (Client.java:12050) — the
	// white player dot moves with the 244 (+4,-4) minimap origin shift
	// (225: (93,82)).
	pix2d.FillRect(78, 97, 0xFFFFFF, 3, 3)
	c.AreaViewport.SetPixels()
}

// Decision: getBaseComponent is NOT being ported. See viewbox.go for the
// architectural precedent (another AWT-shaped helper kept as an intentional
// non-port).
//
// Java getBaseComponent() (deob/client.java:3343-3350) returns the AWT
// Component the game should draw on top of — either super.frame (the AWT
// Frame opened by ViewBox), `this` (the Applet itself), or signlink.mainapp
// when running under the signed-applet bridge. 245.2 collapses the frame
// branch: GameShell.getBaseComponent (GameShell.java:575 @176a85f) now
// always returns `this` (the shell), because the Swing ViewBox adds the
// shell as a real child component (see viewbox.go) — so the frame-vs-shell
// distinction this decision used to navigate is gone upstream, and the
// non-port stands a fortiori. Every caller in the Java source uses the
// result for one of two things:
//
//   1. As the first argument to `new PixMap(Component, w, h)` (~25 call
//      sites in Java client.java) — the AWT PixMap constructor needs a
//      Component to create a peer-backed Image. The Go pixmap package
//      (pkg/jagex2/graphics/pixmap) just allocates a width*height slice
//      directly via NewPixMap(width, height) — there is no Component
//      analogue and none is required.
//   2. drawError() and drawProgress() route AWT Graphics through it for
//      direct screen blits. Go renders everything through the central
//      pixmap.PixMap which is uploaded to the GPU once per frame by
//      gameshell.go, so the "draw to a component" path doesn't exist.
//
// In every case the Go translation already does the right thing without a
// Component reference, so exposing a `GetBaseComponent` method would just
// be a misleading stub that returns nil or *PixMap to no benefit.
//
// Java source: deob/client.java:3343-3350.

// UpdateLocChanges advances every pending LocChange one cycle: counting down
// endTime/startTime, applying the new loc when its startTime elapses, and
// reverting to the old loc (then unlinking) when endTime hits 0.
//
// Java: Client.updateLocChanges (Client.java:3539-3577).
func (c *Client) UpdateLocChanges() {
	if c.SceneState != 2 {
		return
	}
	for loc := c.LocChanges.Head(); loc != nil; loc = c.LocChanges.Next() {
		v := loc.Value
		if v.EndTime > 0 {
			v.EndTime--
		}

		if v.EndTime != 0 {
			if v.StartTime > 0 {
				v.StartTime--
			}

			// Java: Client.java:3568 @176a85f — 245.2 adds a tile-bounds guard
			// (x/z in [1,102]) before applying the queued newType change; the
			// oldType revert branch below stays unguarded.
			if v.StartTime == 0 && v.X >= 1 && v.Z >= 1 && v.X <= 102 && v.Z <= 102 && (v.NewType < 0 || clientbuild.ChangeLocAvailable(v.NewType, v.NewShape)) {
				c.AddLoc(v.NewAngle, v.X, v.Z, v.Layer, v.NewType, v.NewShape, v.Level)
				v.StartTime = -1

				if v.NewType == v.OldType && v.OldType == -1 {
					loc.Unlink()
				} else if v.NewType == v.OldType && v.NewAngle == v.OldAngle && v.NewShape == v.OldShape {
					loc.Unlink()
				}
			}
		} else if v.OldType < 0 || clientbuild.ChangeLocAvailable(v.OldType, v.OldShape) {
			c.AddLoc(v.OldAngle, v.X, v.Z, v.Layer, v.OldType, v.OldShape, v.Level)
			loc.Unlink()
		}
	}

	// 245.2's CYCLELOGIC5 tail here was removed in 254 (254 CYCLELOGIC5
	// lives in otherOverlays' crossMode==2 branch — Client.java:5952-5957
	// @2e62978).
}

// ClearLocChanges re-arms each permanent (endTime == -1) LocChange against the
// freshly-loaded scene by resetting its startTime and recapturing the old loc,
// while dropping every timed change. Called after a scene rebuild.
//
// Java: Client.clearLocChanges (Client.java:3431-3442).
func (c *Client) ClearLocChanges() {
	loc := c.LocChanges.Head()
	for loc != nil {
		v := loc.Value
		if v.EndTime == -1 {
			v.StartTime = 0
			c.StoreLoc(v)
		} else {
			loc.Unlink()
		}

		loc = c.LocChanges.Next()
	}
}

func (c *Client) CreateMinimap(arg0 int) {
	var3 := c.ImageMinimap.Pixels
	var4 := len(var3)
	for i := range var4 {
		var3[i] = 0
	}
	for i := 1; i < 103; i++ {
		var7 := (103-i)*512*4 + 24628
		for j := 1; j < 103; j++ {
			if c.LevelTileFlags[arg0][j][i]&0x18 == 0 {
				c.Scene.DrawMinimapTile(var3, var7, 512, arg0, j, i)
			}
			if arg0 < 3 && c.LevelTileFlags[arg0+1][j][i]&0x8 != 0 {
				c.Scene.DrawMinimapTile(var3, var7, 512, arg0+1, j, i)
			}
			var7 += 4
		}
	}
	var7 := ((int(rand.Float64()*20.0) + 238 - 10) << 16) + ((int(rand.Float64()*20.0) + 238 - 10) << 8) + (int(rand.Float64()*20.0) + 238 - 10)
	var8 := (int(rand.Float64()*20.0) + 238 - 10) << 16
	c.ImageMinimap.SetPixels()
	for i := 1; i < 103; i++ {
		for j := 1; j < 103; j++ {
			if c.LevelTileFlags[arg0][j][i]&0x18 == 0 {
				c.DrawMinimapLoc(arg0, var7, j, var8, i)
			}
			if arg0 < 3 && c.LevelTileFlags[arg0+1][j][i]&0x8 != 0 {
				c.DrawMinimapLoc(arg0+1, var7, j, var8, i)
			}
		}
	}
	c.AreaViewport.SetPixels()
	c.ActiveMapFunctionCount = 0
	for i := range 104 {
		for j := range 104 {
			var12 := c.Scene.GetGroundDecorationBitSet(c.CurrentLevel, i, j)
			if var12 != 0 {
				var12 = (var12 >> 14) & 0x7FFF
				var13 := loctype.List(var12).MapFunction
				if var13 >= 0 {
					var14 := i
					var15 := j
					if var13 != 22 && var13 != 29 && var13 != 34 && var13 != 36 && var13 != 46 && var13 != 47 && var13 != 48 {
						var16 := 104
						var17 := 104
						var18 := c.LevelCollisionMap[c.CurrentLevel].Flags
						for range 10 {
							var20 := int(rand.Float64() * 4.0)
							if var20 == 0 && var14 > 0 && var14 > i-3 && var18[var14-1][var15]&0x280108 == 0 {
								var14--
							}
							if var20 == 1 && var14 < var16-1 && var14 < i+3 && var18[var14+1][var15]&0x280180 == 0 {
								var14++
							}
							if var20 == 2 && var15 > 0 && var15 > j-3 && var18[var14][var15-1]&0x280102 == 0 {
								var15--
							}
							if var20 == 3 && var15 < var17-1 && var15 < j+3 && var18[var14][var15+1]&0x280120 == 0 {
								var15++
							}
						}
					}
					c.ActiveMapFunctions[c.ActiveMapFunctionCount] = c.ImageMapFunction[var13]
					c.ActiveMapFunctionX[c.ActiveMapFunctionCount] = var14
					c.ActiveMapFunctionZ[c.ActiveMapFunctionCount] = var15
					c.ActiveMapFunctionCount++
				}
			}
		}
	}
	// Java: field1354 (Client.java:3317-3323 @2e62978) — 254 CYCLELOGIC3
	// tail (moved here from 245.2's updateGame anchor).
	CycleLogic3++
	if CycleLogic3 > 112 {
		CycleLogic3 = 0
		c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_CYCLELOGIC3) // Java: pIsaac(4) Client.java:3321
		c.Out.P1(50)
	}
}

func (c *Client) DrawMinimapLoc(arg1, arg2, arg3, arg4, arg5 int) {
	var7 := c.Scene.GetWallBitSet(arg1, arg3, arg5)
	var8 := 0
	var9 := 0
	var10 := 0
	var11 := 0
	var13 := 0
	var14 := 0
	if var7 != 0 {
		var8 = c.Scene.GetInfo(arg1, arg3, arg5, var7)
		var9 = (var8 >> 6) & 0x3
		var10 = var8 & 0x1F
		var11 = arg2
		if var7 > 0 {
			var11 = arg4
		}
		var12 := c.ImageMinimap.Pixels
		var13 = arg3*4 + 24624 + (103-arg5)*512*4
		var14 = (var7 >> 14) & 0x7FFF
		var15 := loctype.List(var14)
		if var15.MapScene == -1 {
			if var10 == 0 || var10 == 2 {
				switch var9 {
				case 0:
					var12[var13] = var11
					var12[var13+512] = var11
					var12[var13+0x400] = var11
					var12[var13+1536] = var11
				case 1:
					var12[var13] = var11
					var12[var13+1] = var11
					var12[var13+2] = var11
					var12[var13+3] = var11
				case 2:
					var12[var13+3] = var11
					var12[var13+3+512] = var11
					var12[var13+3+0x400] = var11
					var12[var13+3+1536] = var11
				case 3:
					var12[var13+1536] = var11
					var12[var13+1536+1] = var11
					var12[var13+1536+2] = var11
					var12[var13+1536+3] = var11
				}
			}
			if var10 == 3 {
				switch var9 {
				case 0:
					var12[var13] = var11
				case 1:
					var12[var13+3] = var11
				case 2:
					var12[var13+3+1536] = var11
				case 3:
					var12[var13+1536] = var11
				}
			}
			if var10 == 2 {
				switch var9 {
				case 3:
					var12[var13] = var11
					var12[var13+512] = var11
					var12[var13+0x400] = var11
					var12[var13+1536] = var11
				case 0:
					var12[var13] = var11
					var12[var13+1] = var11
					var12[var13+2] = var11
					var12[var13+3] = var11
				case 1:
					var12[var13+3] = var11
					var12[var13+3+512] = var11
					var12[var13+3+0x400] = var11
					var12[var13+3+1536] = var11
				case 2:
					var12[var13+1536] = var11
					var12[var13+1536+1] = var11
					var12[var13+1536+2] = var11
					var12[var13+1536+3] = var11
				}
			}
		} else {
			var16 := c.ImageMapscene[var15.MapScene]
			if var16 != nil {
				var17 := (var15.Width*4 - var16.Wi) / 2
				var18 := (var15.Length*4 - var16.Hi) / 2
				var16.PlotSprite((104-arg5-var15.Length)*4+48+var18, arg3*4+48+var17)
			}
		}
	}
	var7 = c.Scene.GetLocBitSet(arg1, arg3, arg5)
	if var7 != 0 {
		var8 = c.Scene.GetInfo(arg1, arg3, arg5, var7)
		var9 = (var8 >> 6) & 0x3
		var10 = var8 & 0x1F
		var11 = (var7 >> 14) & 0x7FFF
		var22 := loctype.List(var11)
		var26 := 0
		if var22.MapScene != -1 {
			var24 := c.ImageMapscene[var22.MapScene]
			if var24 != nil {
				var14 = (var22.Width*4 - var24.Wi) / 2
				var26 = (var22.Length*4 - var24.Hi) / 2
				var24.PlotSprite((104-arg5-var22.Length)*4+48+var26, arg3*4+48+var14)
			}
		} else if var10 == 9 {
			var13 = 15658734
			if var7 > 0 {
				var13 = 15597568
			}
			var25 := c.ImageMinimap.Pixels
			var26 = arg3*4 + 24624 + (103-arg5)*512*4
			if var9 == 0 || var9 == 2 {
				var25[var26+1536] = var13
				var25[var26+0x400+1] = var13
				var25[var26+512+2] = var13
				var25[var26+3] = var13
			} else {
				var25[var26] = var13
				var25[var26+512+1] = var13
				var25[var26+0x400+2] = var13
				var25[var26+1536+3] = var13
			}
		}
	}
	var7 = c.Scene.GetGroundDecorationBitSet(arg1, arg3, arg5)
	if var7 == 0 {
		return
	}
	var8 = (var7 >> 14) & 0x7FFF
	var20 := loctype.List(var8)
	if var20.MapScene == -1 {
		return
	}
	var21 := c.ImageMapscene[var20.MapScene]
	if var21 != nil {
		var11 = (var20.Width*4 - var21.Wi) / 2
		var23 := (var20.Length*4 - var21.Hi) / 2
		var21.PlotSprite((104-arg5-var20.Length)*4+48+var23, arg3*4+48+var11)
	}
}

func (c *Client) GetNpcPos(arg0 *io.Packet, psize int) {
	c.EntityRemovalCount = 0
	c.EntityUpdateCount = 0
	c.GetNpcPosOldVis(arg0)
	c.GetNpcPosNewVis(arg0, psize)
	c.GetNpcPosExtended(arg0)
	for i := range c.EntityRemovalCount {
		var5 := c.EntityRemovalIDs[i]
		if c.NPCs[var5].Cycle != clientextras.LoopCycle {
			c.NPCs[var5].Type = nil
			c.NPCs[var5] = nil
		}
	}
	if arg0.Pos != psize {
		msg := c.Username + " size mismatch in getnpcpos - pos:" + strconv.Itoa(arg0.Pos) + " psize:" + strconv.Itoa(psize)
		signlink.ReportErrorFunc(msg)
		panic("eek") // Java: throw new RuntimeException("eek") (Client.java:11129 @32f3062)
	}
	for i := range c.NPCCount {
		if c.NPCs[c.NPCIDs[i]] == nil {
			msg := c.Username + " null entry in npc list - pos:" + strconv.Itoa(i) + " size:" + strconv.Itoa(c.NPCCount)
			signlink.ReportErrorFunc(msg)
			panic("eek") // Java: throw new RuntimeException("eek") (Client.java:11134 @32f3062)
		}
	}
}

// Decision: startThread is NOT being ported as a method. Java's
// startThread(Runnable, int) (deob/client.java:3611-3618) is a thin
// dispatcher: when running as an Applet (signlink.mainapp == null) it
// delegates to Applet.startThread(Runnable, int) — which under the hood
// calls `new Thread(runnable).start()` plus `setPriority(arg1)` — and
// when running under the signed-applet bridge it forwards to
// signlink.startthread which does the same thing inside the signed jar.
//
// The Go translation uses goroutines directly at every call site:
//   - client.go: `go c.RenderFlames()` for the flames thread
//     (Java: `this.startThread(this, 2)` at deob/client.java:3685)
//   - client.go: `go c.RunMidi()` for the MIDI loader thread
//     (Java: `this.startThread(this, 2)` at deob/client.java:5952)
//   - pkg/jagex2/io/clientstream NewClientStream: `go cs.readRun()`
//     (Java: `shell.startThread(this, 2)` from ClientStream's ctor)
//
// Go has no thread-priority concept, so the priority argument (always 2
// in client.java; sometimes other values elsewhere) is silently dropped.
// The Go scheduler is preemptive and the loops involved are not CPU-bound
// enough for the dropped priority hint to matter in practice.
//
// Java source: deob/client.java:3611-3618.

func (c *Client) LoadTitleImages() {
	c.Titlebox = pix8.NewPix8(c.Title, "titlebox", 0)
	c.Titlebutton = pix8.NewPix8(c.Title, "titlebutton", 0)
	c.Runes = make([]*pix8.Pix8, 12)
	// Java: NEW in 274 — an "fl_icon" applet param selects an alternate rune
	// set: when Integer.parseInt(getParameter("fl_icon")) is nonzero, the
	// loop loads sprite index (i & 3) + 12 instead of i
	// (Client.java:6835-6852 @32f3062). GetParameter is intentionally not
	// ported (Go client takes config from CLI args; same precedent as the
	// "music" param in Load) — Java's no-param path (parseInt(null) throws →
	// caught → 0) is exactly this plain loop.
	for i := range 12 {
		c.Runes[i] = pix8.NewPix8(c.Title, "runes", i)
	}
	c.FlameLeft = pix32.NewPix321(128, 265)
	c.FlameRight = pix32.NewPix321(128, 265)

	for i := range 33920 {
		c.FlameLeft.Pixels[i] = c.TitleLeft.Data[i]
	}
	for i := range 33920 {
		c.FlameRight.Pixels[i] = c.TitleRight.Data[i]
	}

	c.FlameGradient0 = make([]int, 256)
	for i := range 64 {
		c.FlameGradient0[i] = i * 0x40000
	}
	for i := range 64 {
		c.FlameGradient0[i+64] = i*0x400 + 0xFF0000
	}
	for i := range 64 {
		c.FlameGradient0[i+128] = i*0x4 + 0xFFFF00
	}
	for i := range 64 {
		c.FlameGradient0[i+192] = 0xFFFFFF
	}

	c.FlameGradient1 = make([]int, 256)
	for i := range 64 {
		c.FlameGradient1[i] = i * 0x400
	}
	for i := range 64 {
		c.FlameGradient1[i+64] = i*0x4 + 0xFF00
	}
	for i := range 64 {
		c.FlameGradient1[i+128] = i*0x40000 + 0xFFFF
	}
	for i := range 64 {
		c.FlameGradient1[i+192] = 0xFFFFFF
	}

	c.FlameGradient2 = make([]int, 256)
	for i := range 64 {
		c.FlameGradient2[i] = i * 0x4
	}
	for i := range 64 {
		c.FlameGradient2[i+64] = i*0x40000 + 0xFF
	}
	for i := range 64 {
		c.FlameGradient2[i+128] = i*0x400 + 0xFF00FF
	}
	for i := range 64 {
		c.FlameGradient2[i+192] = 0xFFFFFF
	}

	c.FlameGradient = make([]int, 256)
	c.FlameBuffer0 = make([]int, 32768)
	c.FlameBuffer1 = make([]int, 32768)
	c.GenerateFlameCoolingMap(nil)
	c.FlameBuffer3 = make([]int, 32768)
	c.FlameBuffer2 = make([]int, 32768)

	c.MessageBox("Connecting to fileserver", 10)
	if !c.FlameActive.Load() {
		c.startFlames()
	}
}

func (c *Client) GetPlayerOldVis(arg1 *io.Packet) {
	var4 := arg1.GBit(8)
	if var4 < c.PlayerCount {
		for i := var4; i < c.PlayerCount; i++ {
			c.EntityRemovalIDs[c.EntityRemovalCount] = c.PlayerIDs[i]
			c.EntityRemovalCount++
		}
	}
	if var4 > c.PlayerCount {
		msg := c.Username + " Too many players"
		signlink.ReportErrorFunc(msg)
		panic("eek") // Java: throw new RuntimeException("eek") (Client.java:6961 @32f3062)
	}
	c.PlayerCount = 0
	for i := range var4 {
		var6 := c.PlayerIDs[i]
		var7 := c.Players[var6]
		var8 := arg1.GBit(1)
		if var8 == 0 {
			c.PlayerIDs[c.PlayerCount] = var6
			c.PlayerCount++
			var7.Cycle = clientextras.LoopCycle
		} else {
			var9 := arg1.GBit(2)
			if var9 == 0 {
				c.PlayerIDs[c.PlayerCount] = var6
				c.PlayerCount++
				var7.Cycle = clientextras.LoopCycle
				c.EntityUpdateIDs[c.EntityUpdateCount] = var6
				c.EntityUpdateCount++
			} else {
				var10 := 0
				var11 := 0
				switch var9 {
				case 1:
					c.PlayerIDs[c.PlayerCount] = var6
					c.PlayerCount++
					var7.Cycle = clientextras.LoopCycle
					var10 = arg1.GBit(3)
					var7.MoveCode(false, var10)
					var11 = arg1.GBit(1)
					if var11 == 1 {
						c.EntityUpdateIDs[c.EntityUpdateCount] = var6
						c.EntityUpdateCount++
					}
				case 2:
					c.PlayerIDs[c.PlayerCount] = var6
					c.PlayerCount++
					var7.Cycle = clientextras.LoopCycle
					var10 = arg1.GBit(3)
					var7.MoveCode(true, var10)
					var11 = arg1.GBit(3)
					var7.MoveCode(true, var11)
					var12 := arg1.GBit(1)
					if var12 == 1 {
						c.EntityUpdateIDs[c.EntityUpdateCount] = var6
						c.EntityUpdateCount++
					}
				case 3:
					c.EntityRemovalIDs[c.EntityRemovalCount] = var6
					c.EntityRemovalCount++
				}
			}
		}
	}
}

func (c *Client) DrawScrollbar(arg1, arg2, arg3, arg4, arg5 int) {
	c.ImageScrollbar0.PlotSprite(arg2, arg1)
	c.ImageScrollbar1.PlotSprite(arg2+arg5-16, arg1)
	pix2d.FillRect(arg2+16, arg1, c.SCROLLBAR_TRACK, 16, arg5-32)
	var7 := (arg5 - 32) * arg5 / arg4
	var7 = max(var7, 8)
	var8 := (arg5 - 32 - var7) * arg3 / (arg4 - arg5)
	pix2d.FillRect(arg2+16+var8, arg1, c.SCROLLBAR_GRIP_FOREGROUND, 16, var7)
	pix2d.VLine(c.SCROLLBAR_GRIP_HIGHLIGHT, arg2+16+var8, var7, arg1)
	pix2d.VLine(c.SCROLLBAR_GRIP_HIGHLIGHT, arg2+16+var8, var7, arg1+1)
	pix2d.HLine(c.SCROLLBAR_GRIP_HIGHLIGHT, arg2+16+var8, 16, arg1)
	pix2d.HLine(c.SCROLLBAR_GRIP_HIGHLIGHT, arg2+17+var8, 16, arg1)
	pix2d.VLine(c.SCROLLBAR_GRIP_LOWLIGHT, arg2+16+var8, var7, arg1+15)
	pix2d.VLine(c.SCROLLBAR_GRIP_LOWLIGHT, arg2+17+var8, var7-1, arg1+14)
	pix2d.HLine(c.SCROLLBAR_GRIP_LOWLIGHT, arg2+15+var8+var7, 16, arg1)
	pix2d.HLine(c.SCROLLBAR_GRIP_LOWLIGHT, arg2+14+var8+var7, 15, arg1+1)
}

func (c *Client) ValidateCharacterDesign() {
	c.UpdateDesignModel = true
	for i := range 7 {
		c.DesignIdentikits[i] = -1
		for j := range idktype.Count {
			x := 7
			if c.DesignGenderMale {
				x = 0
			}
			if !idktype.Instances[j].Disable && idktype.Instances[j].Part == i+x {
				c.DesignIdentikits[i] = j
				break
			}
		}
	}
}

// SaveMidi hands a downloaded MIDI track to the audio consumer.
// Java: saveMidi(boolean fade, byte[] src) (Client.java:1447-1450) —
// SignLink.midifade = fade ? 1 : 0; SignLink.midisave(src, src.length).
// The Go port publishes the bytes in-memory through the signlink slot
// instead of midisave's jingle<pos>.mid disk round-trip (an applet
// process-boundary artifact); the consumer (audio.runAudioLoop) picks the
// slot up on its next 50ms tick, exactly like the Java wrapper thread did
// with the path. The fade flag must be published BEFORE the track so the
// consumer's playMidi reads the matching value (same ordering as Java).
func (c *Client) SaveMidi(fade bool, src []byte) {
	if fade {
		signlink.SetMidiFade(1)
	} else {
		signlink.SetMidiFade(0)
	}
	// Java: signlink.midisave silently drops payloads over 2,000,000 bytes
	// (signlink.java:281-284 @2e62978) — after midifade is already
	// published, matching Java's caller ordering (audit signlink-02). The
	// busy-slot (savereq) half of the guard is intentionally not reproduced
	// by the in-memory seam.
	if len(src) > 2000000 {
		return
	}
	signlink.SetMidiTrack(src)
}

// AddNpcs submits visible NPCs whose type's alwaysontop flag matches the
// pass being drawn. Java: addNpcs(boolean) (Client.java:5453-5472 @2e62978;
// gameDrawMain calls it twice, after each addPlayers pass).
func (c *Client) AddNpcs(alwaysOnTop bool) {
	for i := range c.NPCCount {
		var3 := c.NPCs[c.NPCIDs[i]]
		var4 := (c.NPCIDs[i] << 14) + 536870912
		if var3 != nil && var3.IsReady() && var3.Type.AlwaysOnTop == alwaysOnTop {
			var5 := var3.X >> 7
			var6 := var3.Z >> 7
			if var5 >= 0 && var5 < 104 && var6 >= 0 && var6 < 104 {
				if var3.Size == 1 && (var3.X&0x7F) == 64 && (var3.Z&0x7F) == 64 {
					if c.TileLastOccupiedCycle[var5][var6] == c.SceneCycle {
						continue
					}
					c.TileLastOccupiedCycle[var5][var6] = c.SceneCycle
				}
				c.Scene.AddTemporary1(var3.Z, (var3.Size-1)*64+60, var3.Yaw, var3.X, var4, var3.SeqStretches, var3, c.GetHeightMapY(c.CurrentLevel, var3.X, var3.Z), c.CurrentLevel)
			}
		}
	}
}

// SetMidiVolume publishes the music volume (245.2 centibel scale:
// 0/-400/-800/-1200; the audio seam converts back to its internal linear
// domain — see audio.centibelToVol128) and, when music is active, tells the
// consumer to re-read it. Param order flip-flopped across revs: 245.2
// (boolean,int) → 254 (int,boolean) → 274 (boolean,int) again. Go kept
// 245.2's order through the 254 port as a documented deviation, so it now
// matches 274 as-is.
// Java: setMidiVolume(boolean active, int volume) (Client.java:7712-7717 @32f3062).
func (c *Client) SetMidiVolume(active bool, volume int) {
	signlink.SetMidiVol(volume)
	if active {
		signlink.SetMidiCommand("voladjust")
	}
}

// TitleScreenDraw renders the title/login screen. Java: titleScreenDraw()
// (Client.java:3919-3991 @32f3062) — 274 drops 254's boolean (which hid the
// Login/Cancel buttons while a login attempt redrew out-of-band); the
// loginscreen==2 buttons are now always drawn.
func (c *Client) TitleScreenDraw() {
	c.PrepareTitle()
	c.ImageTitle4.SetPixels()
	c.Titlebox.PlotSprite(0, 0)
	var2 := 360
	var3 := 200
	var4 := 0
	var5 := 0
	var6 := 0
	if c.TitleScreenState == 0 {
		var4 = var3/2 - 20
		// Java: Client.java:5484-5485 (new in 244) — fileserver status line.
		c.P11.DrawStringTaggableCenter(var2/2, 0x75a9a9, true, var3/2+80, c.OnDemand.Message())
		c.B12.DrawStringTaggableCenter(var2/2, 0xFFFF00, true, var4, "Welcome to RuneScape")
		_ = var4 + 30
		var5 = var2/2 - 80
		var6 = var3/2 + 20
		c.Titlebutton.PlotSprite(var6-20, var5-73)
		// Java: "New User" — 274 capitalises the U (Client.java:3934 @32f3062).
		c.B12.DrawStringTaggableCenter(var5, 0xFFFFFF, true, var6+5, "New User")
		var8 := var2/2 + 80
		c.Titlebutton.PlotSprite(var6-20, var8-73)
		c.B12.DrawStringTaggableCenter(var8, 0xFFFFFF, true, var6+5, "Existing User")
	}
	if c.TitleScreenState == 2 {
		var4 = var3/2 - 40
		if len(c.LoginMessage0) > 0 {
			c.B12.DrawStringTaggableCenter(var2/2, 0xFFFF00, true, var4-15, c.LoginMessage0)
			c.B12.DrawStringTaggableCenter(var2/2, 0xFFFF00, true, var4, c.LoginMessage1)
			var4 += 30
		} else {
			c.B12.DrawStringTaggableCenter(var2/2, 0xFFFF00, true, var4-7, c.LoginMessage1)
			var4 += 30
		}
		tmp := ""
		if c.TitleLoginField == 0 && clientextras.LoopCycle%40 < 20 {
			tmp = "@yel@|"
		}
		c.B12.DrawStringTaggable(var2/2-90, var4, "Username: "+c.Username+tmp, true, 0xFFFFFF)
		var4 += 15
		tmp2 := ""
		if c.TitleLoginField == 1 && clientextras.LoopCycle%40 < 20 {
			tmp2 = "@yel@|"
		}
		c.B12.DrawStringTaggable(var2/2-88, var4, "Password: "+jstring.GetRepeatedCharacter(c.Password)+tmp2, true, 0xFFFFFF)
		var4 += 15 //nolint:ineffassign,staticcheck // Java: faithful dead final layout increment (var4 not read after)
		// Java: 254's `if (!arg0)` guard (hide Login/Cancel during an
		// in-flight login attempt) is gone in 274 — the buttons are always
		// drawn (Client.java:3954-3960 @32f3062).
		var5 = var2/2 - 80
		var6 = var3/2 + 50
		c.Titlebutton.PlotSprite(var6-20, var5-73)
		c.B12.DrawStringTaggableCenter(var5, 0xFFFFFF, true, var6+5, "Login")
		var5 = var2/2 + 80
		c.Titlebutton.PlotSprite(var6-20, var5-73)
		c.B12.DrawStringTaggableCenter(var5, 0xFFFFFF, true, var6+5, "Cancel")
	}
	if c.TitleScreenState == 3 {
		c.B12.DrawStringTaggableCenter(var2/2, 0xFFFF00, true, var3/2-60, "Create a free account")
		var4 = var3/2 - 35
		c.B12.DrawStringTaggableCenter(var2/2, 0xFFFFFF, true, var4, "To create a new account you need to")
		var4 += 15
		c.B12.DrawStringTaggableCenter(var2/2, 0xFFFFFF, true, var4, "go back to the main RuneScape webpage")
		var4 += 15
		c.B12.DrawStringTaggableCenter(var2/2, 0xFFFFFF, true, var4, "and choose the red 'create account'")
		var4 += 15
		c.B12.DrawStringTaggableCenter(var2/2, 0xFFFFFF, true, var4, "button at the top right of that page.")
		var4 += 15 //nolint:ineffassign,staticcheck // Java: faithful dead final layout increment (var4 not read after)
		var5 = var2 / 2
		var6 = var3/2 + 50
		c.Titlebutton.PlotSprite(var6-20, var5-73)
		c.B12.DrawStringTaggableCenter(var5, 0xFFFFFF, true, var6+5, "Cancel")
	}
	c.ImageTitle4.Draw(202, 171)
	// The back buffer used to retain pixels across frames (Java/AWT), so the
	// static background tiles only needed re-uploading on a full "dirty"
	// redraw (c.RedrawFrame). The upload-op must re-issue each frame. Hoist
	// the Draw calls out of the dirty-flag guard so they always run. The
	// flame tiles 0 and 1 are uploaded here too (DrawFlames now only updates
	// their pixel buffers; this entry point owns the GPU upload).
	c.RedrawFrame = false
	// flameMu: TitleLeft/TitleRight buffers are written by the RenderFlames goroutine.
	c.flameMu.Lock()
	c.TitleLeft.Draw(0, 0)
	c.TitleRight.Draw(637, 0)
	c.flameMu.Unlock()
	c.ImageTitle2.Draw(128, 0)
	c.ImageTitle3.Draw(202, 371)
	c.ImageTitle5.Draw(0, 265)
	c.ImageTitle6.Draw(562, 265)
	c.ImageTitle7.Draw(128, 171)
	c.ImageTitle8.Draw(562, 171)
}

func (c *Client) PrepareGameScreen() {
	if c.AreaChatback != nil {
		return
	}
	c.UnloadTitle()
	// Java: deob/client.java:3897-3902 nils imageTitle0..8 here for memory.
	// Go keeps all nine alive because:
	//   1. TitleLeft/TitleRight are uploaded every frame in DrawGame (the top-
	//      corner flame regions) via PixMap.Draw → platform.Active.Blit;
	//      pre-Gio (Java/AWT) the retained back buffer preserved them
	//      between frames, but the current platform model re-blits each frame.
	//   2. ImageTitle2..8 stay alive so c.TitleScreenDraw → c.PrepareTitle's
	//      early-return (the `if c.ImageTitle2 != nil` guard) fires on the
	//      Logout transition. Otherwise PrepareTitle would re-run LoadTitleImages
	//      → MessageBox from mid-render, re-initialising title assets
	//      while the render is in progress. The keepalive preserves the
	//      original invariant and avoids that PrepareTitle-mid-render path.
	// Combined memory cost ~1.7 MB — negligible.
	// Java: prepareGame PixMap dims (Client.java:2907-2920) — the classic
	// 765x503 chrome (the 225 port used the 789-wide variants).
	c.AreaChatback = pixmap.NewPixMap(479, 96)
	c.AreaMapback = pixmap.NewPixMap(172, 156)
	pix2d.Cls()
	c.ImageMapback.PlotSprite(0, 0)
	c.AreaSidebar = pixmap.NewPixMap(190, 261)
	c.AreaViewport = pixmap.NewPixMap(512, 334)
	// The viewport is re-rendered (DrawScene) almost every frame, so the
	// hashPixels change-detection is pure overhead — upload unconditionally.
	c.AreaViewport.AlwaysUpload = true
	pix2d.Cls()
	c.AreaBackbase1 = pixmap.NewPixMap(496, 50)
	c.AreaBackbase2 = pixmap.NewPixMap(269, 37)
	c.AreaBackhmid1 = pixmap.NewPixMap(249, 45)
	c.RedrawFrame = true
}

func (c *Client) GetPlayerNewVis(arg1 int, arg2 *io.Packet) {
	var4 := 0
	for arg2.BitPos+10 < arg1*8 {
		var4 = arg2.GBit(11)
		if var4 == 2047 {
			break
		}
		if c.Players[var4] == nil {
			c.Players[var4] = playerentity.NewClientPlayer()
			if c.PlayerAppearanceBuffer[var4] != nil {
				c.Players[var4].SetAppearance(c.PlayerAppearanceBuffer[var4])
			}
		}
		c.PlayerIDs[c.PlayerCount] = var4
		c.PlayerCount++
		var5 := c.Players[var4]
		var5.Cycle = clientextras.LoopCycle
		var6 := arg2.GBit(5)
		if var6 > 15 {
			var6 -= 32
		}
		var7 := arg2.GBit(5)
		if var7 > 15 {
			var7 -= 32
		}
		var8 := arg2.GBit(1)
		var5.Teleport(var8 == 1, c.LocalPlayer.PathTileX[0]+var6, c.LocalPlayer.PathTileZ[0]+var7)
		var9 := arg2.GBit(1)
		if var9 == 1 {
			c.EntityUpdateIDs[c.EntityUpdateCount] = var4
			c.EntityUpdateCount++
		}
	}
	arg2.AccessBytes()
}

func (c *Client) Logout() {
	if c.Stream != nil {
		c.Stream.Close()
	}
	c.Stream = nil
	// Java: deob/client.java:3963 — `this.ingame = false`. Without
	// this, the game-vs-title render dispatch (e.g. GameLoop's early
	// return at client.go:6818, and the InGame branches in the main draw
	// path) keeps treating the session as in-game and the title screen
	// never reappears.
	c.InGame = false
	c.TitleScreenState = 0
	c.Username = ""
	c.Password = ""
	c.ClearCaches()
	c.Scene.Reset()
	for i := range 4 {
		c.LevelCollisionMap[i].Reset()
	}
	c.StopMidi()
	// Java: Client.java:2872-2874 — reset the OnDemand song ids so the next
	// login's MIDI_SONG packet is not suppressed by the NextMidiSong != id guard.
	c.NextMidiSong = -1
	c.MidiSong = -1
	c.NextMusicDelay = 0
}

func (c *Client) DrawInterface(arg0 int, arg1 int, arg3 *iftype.IfType, arg4 int) {
	// Java: deob/client.java:3981 — `arg3.childId == null` (return when there
	// are no children). Java `== null` ports as Go `== nil`; the prior
	// translation flipped the operator to `!= nil`, which made every Type-0
	// layer with children early-return — silently blanking every interface.
	if arg3.Type != 0 || arg3.ChildID == nil || arg3.Hide && c.ViewportHoveredInterfaceIndex != arg3.Id && c.SidebarHoveredInterfaceIndex != arg3.Id && c.ChatHoveredInterfaceIndex != arg3.Id {
		return
	}
	var6 := pix2d.ClipMinX
	var7 := pix2d.ClipMinY
	var8 := pix2d.ClipMaxX
	var9 := pix2d.ClipMaxY
	pix2d.SetClipping(arg0+arg3.Height, arg0, arg1+arg3.Width, arg1)
	var10 := len(arg3.ChildID)
	for i := range var10 {
		var12 := arg3.ChildX[i] + arg1
		var13 := arg3.ChildY[i] + arg0 - arg4
		var14 := iftype.List[arg3.ChildID[i]]
		var25 := var12 + var14.X
		var26 := var13 + var14.Y
		if var14.ClientCode > 0 {
			c.UpdateInterfaceContent(var14)
		}
		if var14.Type == 0 {
			if var14.ScrollPosition > var14.Scroll-var14.Height {
				var14.ScrollPosition = var14.Scroll - var14.Height
			}
			if var14.ScrollPosition < 0 {
				var14.ScrollPosition = 0
			}
			c.DrawInterface(var26, var25, var14, var14.ScrollPosition)
			if var14.Scroll > var14.Height {
				c.DrawScrollbar(var25+var14.Width, var26, var14.ScrollPosition, var14.Scroll, var14.Height)
			}
		} else if var14.Type != 1 {
			var16 := 0
			var17 := 0
			var18 := 0
			var21 := 0
			var22 := 0
			var27 := 0
			var32 := 0
			var33 := 0
			if var14.Type == 2 {
				var27 = 0
				for j := range var14.Height {
					for k := range var14.Width {
						var18 = var25 + k*(var14.MarginX+32)
						var32 = var26 + j*(var14.MarginY+32)
						if var27 < 20 {
							var18 += var14.InvSlotOffsetX[var27]
							var32 += var14.InvSlotOffsetY[var27]
						}
						if var14.InvSlotObjId[var27] > 0 {
							var33 = 0
							var21 = 0
							var22 = var14.InvSlotObjId[var27] - 1
							// Java: slot visibility uses the CURRENT clip rectangle
							// (Client.java:10574), not hardcoded bounds.
							if var18 > pix2d.ClipMinX-32 && var18 < pix2d.ClipMaxX && var32 > pix2d.ClipMinY-32 && var32 < pix2d.ClipMaxY || c.ObjDragArea != 0 && c.ObjDragSlot == var27 {
								// Java: Client.java:10575-10580 (new in 244) — white
								// outline on the selected/being-used inventory item.
								outline := 0
								if c.UseMode == 1 && c.ObjSelectedSlot == var27 && c.ObjSelectedComId == var14.Id {
									outline = 16777215
								}
								// Java 274: ObjType.getSprite(id, outlineRgb, count) — id
								// moved first (ObjType.java:208 @32f3062).
								var23 := objtype.GetSprite(var22, outline, var14.InvSlotObjCount[var27])
								if var23 != nil {
									if c.ObjDragArea != 0 && c.ObjDragSlot == var27 && c.ObjDragInterfaceID == var14.Id {
										var33 = c.MouseX - c.ObjGrabX
										var21 = c.MouseY - c.ObjGrabY
										if var33 < 5 && var33 > -5 {
											var33 = 0
										}
										if var21 < 5 && var21 > -5 {
											var21 = 0
										}
										if c.ObjDragCycles < 5 {
											var33 = 0
											var21 = 0
										}
										var23.TransPlotSprite(128, var18+var33, var32+var21)
										// Java: Client.java:10602-10628 — drag-to-edge
										// autoscroll of the parent scrollable.
										if var32+var21 < pix2d.ClipMinY && arg3.ScrollPosition > 0 {
											var35 := (pix2d.ClipMinY - var32 - var21) * c.SceneDelta / 3
											if var35 > c.SceneDelta*10 {
												var35 = c.SceneDelta * 10
											}
											if var35 > arg3.ScrollPosition {
												var35 = arg3.ScrollPosition
											}
											arg3.ScrollPosition -= var35
											c.ObjGrabY += var35
										}
										if var32+var21+32 > pix2d.ClipMaxY && arg3.ScrollPosition < arg3.Scroll-arg3.Height {
											var35 := (var32 + var21 + 32 - pix2d.ClipMaxY) * c.SceneDelta / 3
											if var35 > c.SceneDelta*10 {
												var35 = c.SceneDelta * 10
											}
											if var35 > arg3.Scroll-arg3.Height-arg3.ScrollPosition {
												var35 = arg3.Scroll - arg3.Height - arg3.ScrollPosition
											}
											arg3.ScrollPosition += var35
											c.ObjGrabY -= var35
										}
									} else if c.SelectedArea != 0 && c.SelectedItem == var27 && c.SelectedInterface == var14.Id {
										var23.TransPlotSprite(128, var18, var32)
									} else {
										var23.PlotSprite(var32, var18)
									}
									if var23.OWi == 33 || var14.InvSlotObjCount[var27] != 1 {
										var24 := var14.InvSlotObjCount[var27]
										c.P11.DrawString(var18+1+var33, var32+10+var21, 0, FormatObjCount(var24))
										c.P11.DrawString(var18+var33, var32+9+var21, 0xFFFF00, FormatObjCount(var24))
									}
								}
							}
						} else if var14.InvSlotSprite != nil && var27 < 20 {
							var36 := var14.InvSlotSprite[var27]
							if var36 != nil {
								var36.PlotSprite(var32, var18)
							}
						}
						var27++
					}
				}
			} else if var14.Type != 3 {
				var var15 *pixfont.PixFont
				if var14.Type == 4 {
					var15 = var14.Font
					var29 := var14.Text // Java: var34
					// Java: Client.java:10076-10090 @176a85f — 245.2 selects the
					// colour script-first and adds the activeOverColour branch
					// (active + hovered). 244 applied overColour first and let
					// activeColour override it unconditionally.
					var35 := false // Java: var35 — hovered
					if c.ChatHoveredInterfaceIndex == var14.Id || c.SidebarHoveredInterfaceIndex == var14.Id || c.ViewportHoveredInterfaceIndex == var14.Id {
						var35 = true
					}
					// Java: var36 — resolved colour (Go keeps the outer var16)
					if c.GetIfActive(var14) {
						var16 = var14.ActiveColour
						if var35 && var14.ActiveOverColour != 0 {
							var16 = var14.ActiveOverColour
						}
						if len(var14.ActiveText) > 0 {
							var29 = var14.ActiveText
						}
					} else {
						var16 = var14.Colour
						if var35 && var14.OverColour != 0 {
							var16 = var14.OverColour
						}
					}
					if var14.ButtonType == 6 && c.PressedContinueOption {
						var29 = "Please wait..."
						var16 = var14.Colour
					}
					// Java: Client.java:10684-10692 — when bound to the 479-wide
					// chatback, remap yellow -> blue and green -> white so config
					// text stays legible on the parchment.
					if pix2d.Width2D == 479 {
						if var16 == 0xFFFF00 {
							var16 = 0xFF
						}
						if var16 == 0xC000 {
							var16 = 0xFFFFFF
						}
					}
					var32 = var26 + var15.Height
					for len(var29) > 0 {
						if strings.Contains(var29, "%") {
						label260:
							for {
								var33 = strings.Index(var29, "%1")
								// Java: deob/client.java:4093 — `== -1` (not found
								// → fall through to %2). The prior `== 1` typo dropped
								// the minus and would (a) skip the %1 substitution
								// whenever %1 sat at non-1 positions in text, and
								// (b) panic on var29[0:-1] when no "%1" was present.
								if var33 == -1 {
									for {
										var33 = strings.Index(var29, "%2")
										if var33 == -1 {
											for {
												var33 = strings.Index(var29, "%3")
												if var33 == -1 {
													for {
														var33 = strings.Index(var29, "%4")
														if var33 == -1 {
															for {
																var33 = strings.Index(var29, "%5")
																if var33 == -1 {
																	break label260
																}
																var29 = var29[0:var33] + c.GetIntString(c.GetIfVar(4, var14)) + var29[var33+2:]
															}
														}
														var29 = var29[0:var33] + c.GetIntString(c.GetIfVar(3, var14)) + var29[var33+2:]
													}
												}
												var29 = var29[0:var33] + c.GetIntString(c.GetIfVar(2, var14)) + var29[var33+2:]
											}
										}
										var29 = var29[0:var33] + c.GetIntString(c.GetIfVar(1, var14)) + var29[var33+2:]
									}
								}
								var29 = var29[0:var33] + c.GetIntString(c.GetIfVar(0, var14)) + var29[var33+2:]
							}
						}
						var33 = strings.Index(var29, "\\n")
						var var30 string
						if var33 == -1 {
							var30 = var29
							var29 = ""
						} else {
							var30 = var29[0:var33]
							var29 = var29[var33+2:]
						}
						if var14.Center {
							var15.DrawStringTaggableCenter(var25+var14.Width/2, var16, var14.Shadowed, var32, var30)
						} else {
							var15.DrawStringTaggable(var25, var32, var30, var14.Shadowed, var16)
						}
						var32 += var15.Height
					}
				} else if var14.Type == 5 {
					var var28 *pix32.Pix32
					if c.GetIfActive(var14) {
						var28 = var14.ActiveGraphic
					} else {
						var28 = var14.Graphic
					}
					if var28 != nil {
						var28.PlotSprite(var26, var25)
					}
				} else if var14.Type == 6 {
					var27 = pix3d.CenterW3D
					var16 = pix3d.CenterH3D
					pix3d.CenterW3D = var25 + var14.Width/2
					pix3d.CenterH3D = var26 + var14.Height/2
					// Java: `Pix3D.sinTable[xan] * zoom >> 16` is 32-bit int arithmetic;
					// the product overflows/wraps at 2^31 (reachable when zoom > 32768).
					// int32(...) reproduces that truncation before the arithmetic >>16,
					// which Go's 64-bit int would otherwise skip (deob/client.java:4159-4160).
					var17 = int(int32(pix3d.SinTable[var14.Xan]*var14.Zoom)) >> 16
					var18 = int(int32(pix3d.CosTable[var14.Xan]*var14.Zoom)) >> 16
					var31 := c.GetIfActive(var14)
					if var31 {
						var33 = var14.ActiveAnim
					} else {
						var33 = var14.Anim
					}
					var var34 *model.Model
					if var33 == -1 {
						var34 = var14.GetTempModel(-1, -1, var31, c.LocalPlayer)
					} else {
						var35 := seqtype.List[var33]
						var34 = var14.GetTempModel(var35.Frames[var14.SeqFrame], var35.IFrames[var14.SeqFrame], var31, c.LocalPlayer)
					}
					if var34 != nil {
						var34.DrawSimple(0, var14.Yan, 0, var14.Xan, 0, var17, var18)
					}
					pix3d.CenterW3D = var27
					pix3d.CenterH3D = var16
				} else if var14.Type == 7 {
					var15 = var14.Font
					var16 = 0
					for j := range var14.Height {
						for k := range var14.Width {
							if var14.InvSlotObjId[var16] > 0 {
								var19 := objtype.List(var14.InvSlotObjId[var16] - 1)
								var20 := var19.Name
								if var19.Stackable || var14.InvSlotObjCount[var16] != 1 {
									var20 = var20 + " x" + FormatObjCountTagged(var14.InvSlotObjCount[var16])
								} else if var19.NameNull {
									// Java: a null name reaches drawStringTag /
									// centreStringTag unconcatenated and nothing is
									// drawn (Client.java:9979-9987, PixFont.java:156
									// @32f3062).
									var20 = ""
								}
								var21 = var25 + k*(var14.MarginX+115)
								var22 = var26 + j*(var14.MarginY+12)
								if var14.Center {
									var15.DrawStringTaggableCenter(var21+var14.Width/2, var14.Colour, var14.Shadowed, var22, var20)
								} else {
									var15.DrawStringTaggable(var21, var22, var20, var14.Shadowed, var14.Colour)
								}
							}
							var16++
						}
					}
				}
			} else {
				// Java: type-3 rectangles (Client.java:10044-10071 @176a85f) —
				// 245.2 adds a hovered flag + script-driven active/over colour
				// selection (244 always drew com.colour); trans was named alpha.
				var31 := false // Java: var31 — hovered
				if c.ChatHoveredInterfaceIndex == var14.Id || c.SidebarHoveredInterfaceIndex == var14.Id || c.ViewportHoveredInterfaceIndex == var14.Id {
					var31 = true
				}
				// Java: var32 — resolved colour (reuses the outer scratch local)
				if c.GetIfActive(var14) {
					var32 = var14.ActiveColour
					if var31 && var14.ActiveOverColour != 0 {
						var32 = var14.ActiveOverColour
					}
				} else {
					var32 = var14.Colour
					if var31 && var14.OverColour != 0 {
						var32 = var14.OverColour
					}
				}
				if var14.Trans == 0 {
					if var14.Fill {
						pix2d.FillRect(var26, var25, var32, var14.Width, var14.Height)
					} else {
						pix2d.DrawRect(var25, var32, var14.Height, var26, var14.Width)
					}
				} else if var14.Fill {
					pix2d.FillRectTrans(var26, 256-(int(var14.Trans)&0xFF), var14.Height, var14.Width, var32, var25)
				} else {
					pix2d.DrawRectTrans(var14.Height, var32, var25, var26, var14.Width, 256-(int(var14.Trans)&0xFF))
				}
			}
		}
	}
	pix2d.SetClipping(var9, var7, var8, var6)
}

func (c *Client) GetPlayerExtended1(arg2 *io.Packet) {
	for i := range c.EntityUpdateCount {
		var5 := c.EntityUpdateIDs[i]
		var6 := c.Players[var5]
		var7 := arg2.G1()
		if var7&0x80 == 128 {
			var7 += arg2.G1() << 8
		}
		c.GetPlayerExtended2(var5, var7, arg2, var6)
	}
}

// Java: updateVarp (Client.java:10701-10789 @176a85f). 245.2 moves the
// music/SFX volume ladders to the centibel scale {0,-400,-800,-1200}
// (Client.java:10726-10738, 10758-10770) — see audio.centibelToVol128.
func (c *Client) UpdateVarp(arg1 int) {
	var4 := varptype.List[arg1].ClientCode
	if var4 == 0 {
		return
	}
	var5 := c.Varps[arg1]
	if var4 == 1 {
		switch var5 {
		case 1:
			pix3d.InitColourTable(0.9)
		case 2:
			pix3d.InitColourTable(0.8)
		case 3:
			pix3d.InitColourTable(0.7)
		case 4:
			pix3d.InitColourTable(0.6)
		}
		objtype.SpriteCache.Clear()
		c.RedrawFrame = true
	}
	if var4 == 3 {
		var6 := c.MidiActive
		switch var5 {
		case 0:
			c.SetMidiVolume(c.MidiActive, 0)
			c.MidiActive = true
		case 1:
			c.SetMidiVolume(c.MidiActive, -400)
			c.MidiActive = true
		case 2:
			c.SetMidiVolume(c.MidiActive, -800)
			c.MidiActive = true
		case 3:
			c.SetMidiVolume(c.MidiActive, -1200)
			c.MidiActive = true
		case 4:
			c.MidiActive = false
		}
		// Java: Client.java:3052-3062 @32f3062 — gated by !lowMem, and
		// reactivation re-requests the song by id over OnDemand archive 2.
		// 274 flips midiFading false→true here (re-enabled music fades in).
		if c.MidiActive != var6 && !LowMemory {
			if c.MidiActive {
				c.MidiSong = c.NextMidiSong
				c.MidiFading = true
				c.OnDemand.Request(2, c.MidiSong)
			} else {
				c.StopMidi()
			}
			c.NextMusicDelay = 0
		}
	}
	if var4 == 4 {
		switch var5 {
		case 0:
			c.WaveEnabled = true
			c.SetWaveVolume(0)
		case 1:
			c.WaveEnabled = true
			c.SetWaveVolume(-400)
		case 2:
			c.WaveEnabled = true
			c.SetWaveVolume(-800)
		case 3:
			c.WaveEnabled = true
			c.SetWaveVolume(-1200)
		case 4:
			c.WaveEnabled = false
		}
	}
	if var4 == 5 {
		c.MouseButtonsOption = var5
	}
	if var4 == 6 {
		c.ChatEffects = var5
	}
	if var4 == 8 {
		c.SplitPrivateChat = var5
		c.RedrawChatback = true
	}
	if var4 == 9 { // Java: Client.java:10786-10788 @176a85f (new in 244)
		c.BankArrangeMode = var5
	}
}

func (c *Client) UpdateNpcs() {
	for i := range c.NPCCount {
		var3 := c.NPCIDs[i]
		var4 := c.NPCs[var3]
		if var4 != nil {
			c.UpdateClientNpc(var4)
		}
	}
}

// Java: moveEntity (Client.java:10558-10586 @32f3062) — 274 drops the dead
// size param 254 carried (the body always read entity.size). Go splits the
// single Java method per concrete type; this is the player half.
func (c *Client) UpdateClientPlayer(arg0 *playerentity.ClientPlayer) {
	if arg0.X < 128 || arg0.Z < 128 || arg0.X >= 13184 || arg0.Z >= 13184 {
		arg0.PrimarySeqID = -1
		arg0.SpotanimID = -1
		arg0.ForceMoveEndCycle = 0
		arg0.ForceMoveStartCycle = 0
		arg0.X = arg0.PathTileX[0]*128 + arg0.Size*64
		arg0.Z = arg0.PathTileZ[0]*128 + arg0.Size*64
		arg0.AbortRoute() // Java: e.clearRoute() (Client.java:4915)
	}
	if arg0 == c.LocalPlayer && (arg0.X < 1536 || arg0.Z < 1536 || arg0.X >= 11776 || arg0.Z >= 11776) {
		arg0.PrimarySeqID = -1
		arg0.SpotanimID = -1
		arg0.ForceMoveEndCycle = 0
		arg0.ForceMoveStartCycle = 0
		arg0.X = arg0.PathTileX[0]*128 + arg0.Size*64
		arg0.Z = arg0.PathTileZ[0]*128 + arg0.Size*64
		arg0.AbortRoute() // Java: e.clearRoute() (Client.java:4925)
	}
	if arg0.ForceMoveEndCycle > clientextras.LoopCycle {
		c.UpdateForceMovement(&arg0.ClientEntity)
	} else if arg0.ForceMoveStartCycle >= clientextras.LoopCycle {
		c.StartForceMovement(&arg0.ClientEntity)
	} else {
		c.RouteMove(&arg0.ClientEntity)
	}
	c.EntityFace(&arg0.ClientEntity)
	c.UpdateSequences(&arg0.ClientEntity)
}

// Java: moveEntity (Client.java:10558-10586 @32f3062) — NPC half of the Go
// per-type split; the localPlayer bounds check is omitted (an NPC can never
// be localPlayer, so Java's second guard is dead here).
func (c *Client) UpdateClientNpc(arg0 *entity.ClientNpc) {
	if arg0.X < 128 || arg0.Z < 128 || arg0.X >= 13184 || arg0.Z >= 13184 {
		arg0.PrimarySeqID = -1
		arg0.SpotanimID = -1
		arg0.ForceMoveEndCycle = 0
		arg0.ForceMoveStartCycle = 0
		arg0.X = arg0.PathTileX[0]*128 + arg0.Size*64
		arg0.Z = arg0.PathTileZ[0]*128 + arg0.Size*64
		arg0.AbortRoute() // Java: e.clearRoute() (Client.java:4915)
	}
	if arg0.ForceMoveEndCycle > clientextras.LoopCycle {
		c.UpdateForceMovement(&arg0.ClientEntity)
	} else if arg0.ForceMoveStartCycle >= clientextras.LoopCycle {
		c.StartForceMovement(&arg0.ClientEntity)
	} else {
		c.RouteMove(&arg0.ClientEntity)
	}
	c.EntityFace(&arg0.ClientEntity)
	c.UpdateSequences(&arg0.ClientEntity)
}

func (c *Client) UpdateForceMovement(arg0 *entity.ClientEntity) {
	var3 := arg0.ForceMoveEndCycle - clientextras.LoopCycle
	var4 := arg0.ForceMoveStartSceneTileX*128 + arg0.Size*64
	var5 := arg0.ForceMoveStartSceneTileZ*128 + arg0.Size*64
	arg0.X += (var4 - arg0.X) / var3
	arg0.Z += (var5 - arg0.Z) / var3
	arg0.SeqTrigger = 0
	switch arg0.ForceMoveFaceDirection {
	case 0:
		arg0.DstYaw = 0x400
	case 1:
		arg0.DstYaw = 1536
	case 2:
		arg0.DstYaw = 0
	case 3:
		arg0.DstYaw = 512
	}
}

// Java: exactMove2(ClientEntity) (Client.java:10611 @32f3062) takes the entity
// only; an older deob's dummy int, which this port added to PacketSize, is gone.
func (c *Client) StartForceMovement(arg0 *entity.ClientEntity) {
	if arg0.ForceMoveStartCycle == clientextras.LoopCycle || arg0.PrimarySeqID == -1 || arg0.PrimarySeqDelay != 0 || arg0.PrimarySeqCycle+1 > seqtype.List[arg0.PrimarySeqID].GetDelay(arg0.PrimarySeqFrame) {
		var3 := arg0.ForceMoveStartCycle - arg0.ForceMoveEndCycle
		var4 := clientextras.LoopCycle - arg0.ForceMoveEndCycle
		var5 := arg0.ForceMoveStartSceneTileX*128 + arg0.Size*64
		var6 := arg0.ForceMoveStartSceneTileZ*128 + arg0.Size*64
		var7 := arg0.ForceMoveEndSceneTileX*128 + arg0.Size*64
		var8 := arg0.ForceMoveEndSceneTileZ*128 + arg0.Size*64
		arg0.X = (var5*(var3-var4) + var7*var4) / var3
		arg0.Z = (var6*(var3-var4) + var8*var4) / var3
	}
	arg0.SeqTrigger = 0
	switch arg0.ForceMoveFaceDirection {
	case 0:
		arg0.DstYaw = 0x400
	case 1:
		arg0.DstYaw = 1536
	case 2:
		arg0.DstYaw = 0
	case 3:
		arg0.DstYaw = 512
	}
	arg0.Yaw = arg0.DstYaw
}

// Java: routeMove (Client.java:4614-4726 @2e62978; was updateMovement at
// 245.2).
func (c *Client) RouteMove(arg1 *entity.ClientEntity) {
	arg1.SecondarySeqID = arg1.SeqStandID
	if arg1.PathLength == 0 {
		arg1.SeqTrigger = 0
		return
	}
	if arg1.PrimarySeqID != -1 && arg1.PrimarySeqDelay == 0 {
		// Java: 244 gates movement on preanimRouteLength + preanim_move /
		// postanim_mode (Client.java:5002-5014), replacing 225's
		// walkmerge==null test.
		var3 := seqtype.List[arg1.PrimarySeqID]
		if arg1.PreanimRouteLength > 0 && var3.PreanimMove == 0 {
			arg1.SeqTrigger++
			return
		}
		if arg1.PreanimRouteLength <= 0 && var3.PostanimMode == 0 {
			arg1.SeqTrigger++
			return
		}
	}
	var11 := arg1.X
	var4 := arg1.Z
	var5 := arg1.PathTileX[arg1.PathLength-1]*128 + arg1.Size*64
	var6 := arg1.PathTileZ[arg1.PathLength-1]*128 + arg1.Size*64
	if var5-var11 > 256 || var5-var11 < -256 || var6-var4 > 256 || var6-var4 < -256 {
		arg1.X = var5
		arg1.Z = var6
		return
	}
	if var11 < var5 {
		if var4 < var6 {
			arg1.DstYaw = 1280
		} else if var4 > var6 {
			arg1.DstYaw = 1792
		} else {
			arg1.DstYaw = 1536
		}
	} else if var11 > var5 {
		if var4 < var6 {
			arg1.DstYaw = 768
		} else if var4 > var6 {
			arg1.DstYaw = 256
		} else {
			arg1.DstYaw = 512
		}
	} else if var4 < var6 {
		arg1.DstYaw = 0x400
	} else {
		arg1.DstYaw = 0
	}
	var7 := (arg1.DstYaw - arg1.Yaw) & 0x7FF
	if var7 > 0x400 {
		var7 -= 2048
	}
	var8 := arg1.SeqTurnAroundID
	if var7 >= -256 && var7 <= 256 {
		var8 = arg1.SeqWalkID
	} else if var7 >= 256 && var7 < 768 {
		var8 = arg1.SeqTurnRightId
	} else if var7 >= -768 && var7 <= -256 {
		var8 = arg1.SeqTurnLeftID
	}
	if var8 == -1 {
		var8 = arg1.SeqWalkID
	}
	arg1.SecondarySeqID = var8
	var9 := 4
	// Java: `&& arg0.turnspeed != 0` (Client.java:4678 @2e62978) — NEW in
	// 254: an entity that cannot turn no longer slows down to turn.
	if arg1.Yaw != arg1.DstYaw && arg1.TargetID == -1 && arg1.TurnSpeed != 0 {
		var9 = 2
	}
	if arg1.PathLength > 2 {
		var9 = 6
	}
	if arg1.PathLength > 3 {
		var9 = 8
	}
	if arg1.SeqTrigger > 0 && arg1.PathLength > 1 {
		var9 = 8
		arg1.SeqTrigger--
	}
	if arg1.PathRunning[arg1.PathLength-1] {
		var9 <<= 0x1
	}
	if var9 >= 8 && arg1.SecondarySeqID == arg1.SeqWalkID && arg1.SeqRunID != -1 {
		arg1.SecondarySeqID = arg1.SeqRunID
	}
	if var11 < var5 {
		arg1.X += var9
		if arg1.X > var5 {
			arg1.X = var5
		}
	} else if var11 > var5 {
		arg1.X -= var9
		if arg1.X < var5 {
			arg1.X = var5
		}
	}
	if var4 < var6 {
		arg1.Z += var9
		if arg1.Z > var6 {
			arg1.Z = var6
		}
	} else if var4 > var6 {
		arg1.Z -= var9
		if arg1.Z < var6 {
			arg1.Z = var6
		}
	}
	if arg1.X == var5 && arg1.Z == var6 {
		arg1.PathLength--
		// Java: Client.java:5119-5121 (new in 244).
		if arg1.PreanimRouteLength > 0 {
			arg1.PreanimRouteLength--
		}
	}
}

// Java: entityFace (Client.java:4728-4785 @2e62978; was
// updateFacingDirection at 245.2).
func (c *Client) EntityFace(arg0 *entity.ClientEntity) {
	// Java: Client.java:4729-4731 @2e62978 — NEW in 254: turnspeed 0
	// disables facing updates entirely.
	if arg0.TurnSpeed == 0 {
		return
	}
	var4 := 0
	var5 := 0
	if arg0.TargetID != -1 && arg0.TargetID < 32768 {
		var3 := c.NPCs[arg0.TargetID]
		if var3 != nil {
			var4 = arg0.X - var3.X
			var5 = arg0.Z - var3.Z
			if var4 != 0 || var5 != 0 {
				arg0.DstYaw = int(math.Atan2(float64(var4), float64(var5))*325.949) & 0x7FF
			}
		}
	}
	var7 := 0
	if arg0.TargetID >= 32768 {
		var7 = arg0.TargetID - 32768
		if var7 == c.LocalPID {
			var7 = c.LOCAL_PLAYER_INDEX
		}
		var8 := c.Players[var7]
		if var8 != nil {
			var5 = arg0.X - var8.X
			var6 := arg0.Z - var8.Z
			if var5 != 0 || var6 != 0 {
				arg0.DstYaw = int(math.Atan2(float64(var5), float64(var6))*325.949) & 0x7FF
			}
		}
	}
	if (arg0.TargetTileX != 0 || arg0.TargetTileZ != 0) && (arg0.PathLength == 0 || arg0.SeqTrigger > 0) {
		var7 = arg0.X - (arg0.TargetTileX-c.SceneBaseTileX-c.SceneBaseTileX)*64
		var4 = arg0.Z - (arg0.TargetTileZ-c.SceneBaseTileZ-c.SceneBaseTileZ)*64
		if var7 != 0 || var4 != 0 {
			arg0.DstYaw = int(math.Atan2(float64(var7), float64(var4))*325.949) & 0x7FF
		}
		arg0.TargetTileX = 0
		arg0.TargetTileZ = 0
	}
	var7 = (arg0.DstYaw - arg0.Yaw) & 0x7FF
	if var7 == 0 {
		return
	}
	// Java: Client.java:4767-4772 @2e62978 — 254 replaces the hardcoded
	// 32/2016 yaw step with the per-entity turnspeed.
	if var7 < arg0.TurnSpeed || var7 > 2048-arg0.TurnSpeed {
		arg0.Yaw = arg0.DstYaw
	} else if var7 > 0x400 {
		arg0.Yaw -= arg0.TurnSpeed
	} else {
		arg0.Yaw += arg0.TurnSpeed
	}
	arg0.Yaw &= 0x7FF
	if arg0.SecondarySeqID != arg0.SeqStandID || arg0.Yaw == arg0.DstYaw {
		return
	}
	if arg0.SeqTurnID != -1 {
		arg0.SecondarySeqID = arg0.SeqTurnID
		return
	}
	arg0.SecondarySeqID = arg0.SeqWalkID
}

// UpdateSequences advances the secondary/spotanim/primary seq frames.
// Java: updateSequences (Client.java:5193-5265). 244 order: secondary,
// spotanim, preanim early-trigger, primary-advance, delay decrement.
func (c *Client) UpdateSequences(arg1 *entity.ClientEntity) {
	arg1.SeqStretches = false
	var var3 *seqtype.SeqType
	if arg1.SecondarySeqID != -1 {
		var3 = seqtype.List[arg1.SecondarySeqID]
		arg1.SecondarySeqCycle++
		if arg1.SecondarySeqFrame < var3.NumFrames && arg1.SecondarySeqCycle > var3.GetDelay(arg1.SecondarySeqFrame) {
			arg1.SecondarySeqCycle = 0
			arg1.SecondarySeqFrame++
		}
		if arg1.SecondarySeqFrame >= var3.NumFrames {
			arg1.SecondarySeqCycle = 0
			arg1.SecondarySeqFrame = 0
		}
	}
	if arg1.SpotanimID != -1 && clientextras.LoopCycle >= arg1.SpotanimLastCycle {
		if arg1.SpotanimFrame < 0 {
			arg1.SpotanimFrame = 0
		}
		var3 = spottype.List[arg1.SpotanimID].Seq
		arg1.SpotanimCycle++
		for arg1.SpotanimFrame < var3.NumFrames && arg1.SpotanimCycle > var3.GetDelay(arg1.SpotanimFrame) {
			arg1.SpotanimCycle -= var3.GetDelay(arg1.SpotanimFrame)
			arg1.SpotanimFrame++
		}
		if arg1.SpotanimFrame >= var3.NumFrames && (arg1.SpotanimFrame < 0 || arg1.SpotanimFrame >= var3.NumFrames) {
			arg1.SpotanimID = -1
		}
	}
	// Java: Client.java:5229-5235 (new in 244) — while a preanim_move==1 seq
	// still has route to walk, hold the primary seq on delay 1 instead of
	// advancing it.
	if arg1.PrimarySeqID != -1 && arg1.PrimarySeqDelay <= 1 {
		var3 = seqtype.List[arg1.PrimarySeqID]
		if var3.PreanimMove == 1 && arg1.PreanimRouteLength > 0 && arg1.ForceMoveEndCycle <= clientextras.LoopCycle && arg1.ForceMoveStartCycle < clientextras.LoopCycle {
			arg1.PrimarySeqDelay = 1
			return
		}
	}
	if arg1.PrimarySeqID != -1 && arg1.PrimarySeqDelay == 0 {
		var3 = seqtype.List[arg1.PrimarySeqID]
		arg1.PrimarySeqCycle++
		for arg1.PrimarySeqFrame < var3.NumFrames && arg1.PrimarySeqCycle > var3.GetDelay(arg1.PrimarySeqFrame) {
			arg1.PrimarySeqCycle -= var3.GetDelay(arg1.PrimarySeqFrame)
			arg1.PrimarySeqFrame++
		}
		if arg1.PrimarySeqFrame >= var3.NumFrames {
			arg1.PrimarySeqFrame -= var3.ReplayOff
			arg1.PrimarySeqLoop++
			if arg1.PrimarySeqLoop >= var3.ReplayCount {
				arg1.PrimarySeqID = -1
			}
			if arg1.PrimarySeqFrame < 0 || arg1.PrimarySeqFrame >= var3.NumFrames {
				arg1.PrimarySeqID = -1
			}
		}
		arg1.SeqStretches = var3.Stretches
	}
	if arg1.PrimarySeqDelay > 0 {
		arg1.PrimarySeqDelay--
	}
}

func (c *Client) DrawGame() {
	// Always upload the static frame-chrome tiles. Pre-Gio (Java/AWT)
	// these were gated by c.RedrawFrame because AWT retained the back
	// buffer; PixMap.Draw → platform.Active.Blit re-blits each frame.
	// Flame tiles (TitleLeft/TitleRight) too — DrawFlames now only updates
	// their pixel buffers, this entry point uploads. The pixmaps stay
	// alive past PrepareGameScreen so the top-left/top-right corners
	// render the last flame-animation frame (matching Java's retained-
	// back-buffer visual). Nil-guarded for the Logout → PrepareTitle
	// transition window where the buffers are briefly nil before
	// being re-allocated.
	//
	// flameMu: TitleLeft/TitleRight buffers are written by the RenderFlames goroutine.
	c.flameMu.Lock()
	if c.TitleLeft != nil {
		c.TitleLeft.Draw(0, 0)
	}
	if c.TitleRight != nil {
		c.TitleRight.Draw(637, 0)
	}
	c.flameMu.Unlock()
	c.AreaBackleft1.Draw(0, 4)
	c.AreaBackleft2.Draw(0, 357)
	c.AreaBackright1.Draw(722, 4)
	c.AreaBackright2.Draw(743, 205)
	c.AreaBacktop1.Draw(0, 0)
	c.AreaBackvmid1.Draw(516, 4)
	c.AreaBackvmid2.Draw(516, 205)
	c.AreaBackvmid3.Draw(496, 357)
	c.AreaBackhmid2.Draw(0, 338)
	if c.SceneState != 2 {
		c.AreaViewport.Draw(4, 4)
		c.AreaMapback.Draw(550, 4)
	}
	if c.RedrawFrame {
		c.RedrawFrame = false
		// Java set redrawSidebar/Chatback/SideIcons/PrivacySettings
		// here to force a content rebuild on full-frame dirty. Retained
		// because the inner repaints in those sub-draws are still
		// expensive enough to gate.
		c.RedrawSidebar = true
		c.RedrawChatback = true
		c.RedrawSideIcons = true
		c.RedrawPrivacySettings = true
	}
	if c.SceneState == 2 {
		c.DrawScene()
	}
	if c.MenuVisible && c.MenuArea == 1 {
		c.RedrawSidebar = true
	}
	var2 := false
	if c.SideLayerID != -1 {
		var2 = c.UpdateInterfaceAnimation(c.SideLayerID, c.SceneDelta)
		if var2 {
			c.RedrawSidebar = true
		}
	}
	if c.SelectedArea == 2 {
		c.RedrawSidebar = true
	}
	if c.ObjDragArea == 2 {
		c.RedrawSidebar = true
	}
	// DrawSidebar always runs — it internally gates the expensive pixel
	// repaint on c.RedrawSidebar but unconditionally blits AreaSidebar
	// via PixMap.Draw so the GPU always sees the current state.
	c.DrawSidebar()
	if c.ChatComId == -1 {
		c.ChatInterface.ScrollPosition = c.ChatScrollHeight - c.ChatScrollOffset - 77
		if c.MouseX > 448 && c.MouseX < 560 && c.MouseY > 332 {
			c.HandleScrollInput(c.MouseX-17, c.MouseY-357, c.ChatScrollHeight, 77, false, 463, 0, c.ChatInterface)
		}
		var3 := c.ChatScrollHeight - 77 - c.ChatInterface.ScrollPosition
		var3 = max(var3, 0)
		var3 = min(var3, c.ChatScrollHeight-77)
		if c.ChatScrollOffset != var3 {
			c.ChatScrollOffset = var3
			c.RedrawChatback = true
		}
	}
	if c.ChatComId != -1 {
		var2 = c.UpdateInterfaceAnimation(c.ChatComId, c.SceneDelta)
		if var2 {
			c.RedrawChatback = true
		}
	}
	if c.SelectedArea == 3 {
		c.RedrawChatback = true
	}
	if c.ObjDragArea == 3 {
		c.RedrawChatback = true
	}
	if c.ModalMessageSet { // Java: tutComMessage != null (Client.java:10948 @32f3062)
		c.RedrawChatback = true
	}
	if c.MenuVisible && c.MenuArea == 2 {
		c.RedrawChatback = true
	}
	// DrawChatback always runs — same rationale as DrawSidebar above.
	c.DrawChatback()
	if c.SceneState == 2 {
		c.MinimapDraw()
		c.AreaMapback.Draw(550, 4)
	}
	if c.FlashingTab != -1 {
		c.RedrawSideIcons = true
	}
	if c.RedrawSideIcons {
		if c.FlashingTab != -1 && c.FlashingTab == c.SideTab {
			c.FlashingTab = -1
			c.Out.P1Isaac(CLIENTPROT_TUTORIAL_CLICKSIDE) // Java: pIsaac(243) Client.java:5650
			c.Out.P1(c.SideTab)
		}
		c.RedrawSideIcons = false
		c.AreaBackhmid1.SetPixels()
		c.ImageBackhmid1.PlotSprite(0, 0)
		if c.SideLayerID == -1 {
			if c.TabInterfaceID[c.SideTab] != -1 {
				switch c.SideTab {
				case 0:
					c.ImageRedstone1.PlotSprite(10, 22)
				case 1:
					c.ImageRedstone2.PlotSprite(8, 54)
				case 2:
					c.ImageRedstone2.PlotSprite(8, 82)
				case 3:
					c.ImageRedstone3.PlotSprite(8, 110)
				case 4:
					c.ImageRedstone2h.PlotSprite(8, 153)
				case 5:
					c.ImageRedstone2h.PlotSprite(8, 181)
				case 6:
					c.ImageRedstone1h.PlotSprite(9, 209)
				}
			}
			if c.TabInterfaceID[0] != -1 && (c.FlashingTab != 0 || clientextras.LoopCycle%20 < 10) {
				c.ImageSideIcons[0].PlotSprite(13, 29)
			}
			if c.TabInterfaceID[1] != -1 && (c.FlashingTab != 1 || clientextras.LoopCycle%20 < 10) {
				c.ImageSideIcons[1].PlotSprite(11, 53)
			}
			if c.TabInterfaceID[2] != -1 && (c.FlashingTab != 2 || clientextras.LoopCycle%20 < 10) {
				c.ImageSideIcons[2].PlotSprite(11, 82)
			}
			if c.TabInterfaceID[3] != -1 && (c.FlashingTab != 3 || clientextras.LoopCycle%20 < 10) {
				c.ImageSideIcons[3].PlotSprite(12, 115)
			}
			if c.TabInterfaceID[4] != -1 && (c.FlashingTab != 4 || clientextras.LoopCycle%20 < 10) {
				c.ImageSideIcons[4].PlotSprite(13, 153)
			}
			if c.TabInterfaceID[5] != -1 && (c.FlashingTab != 5 || clientextras.LoopCycle%20 < 10) {
				c.ImageSideIcons[5].PlotSprite(11, 180)
			}
			if c.TabInterfaceID[6] != -1 && (c.FlashingTab != 6 || clientextras.LoopCycle%20 < 10) {
				c.ImageSideIcons[6].PlotSprite(13, 208)
			}
		}
		c.AreaBackbase2.SetPixels()
		c.ImageBackbase2.PlotSprite(0, 0)
		if c.SideLayerID == -1 {
			if c.TabInterfaceID[c.SideTab] != -1 {
				switch c.SideTab {
				case 7:
					c.ImageRedstone1v.PlotSprite(0, 42)
				case 8:
					c.ImageRedstone2v.PlotSprite(0, 74)
				case 9:
					c.ImageRedstone2v.PlotSprite(0, 102)
				case 10:
					c.ImageRedstone3v.PlotSprite(1, 130)
				case 11:
					c.ImageRedstone2hv.PlotSprite(0, 173)
				case 12:
					c.ImageRedstone2hv.PlotSprite(0, 201)
				case 13:
					c.ImageRedstone1hv.PlotSprite(0, 229)
				}
			}
			// Java: deob/client.java:4828-4845 — `!= -1` (TabInterfaceID
			// defaults to -1 meaning "no interface assigned"). The prior
			// port dropped the minus on six consecutive sibling branches,
			// so the bottom-row side icons (Friends / Ignore / Logout
			// etc., tabs 8-13) rendered even when no interface was set.
			// Same defect-class as the `%1` typo just fixed at line 3553.
			if c.TabInterfaceID[8] != -1 && (c.FlashingTab != 8 || clientextras.LoopCycle%20 < 10) {
				c.ImageSideIcons[7].PlotSprite(2, 74)
			}
			if c.TabInterfaceID[9] != -1 && (c.FlashingTab != 9 || clientextras.LoopCycle%20 < 10) {
				c.ImageSideIcons[8].PlotSprite(3, 102)
			}
			if c.TabInterfaceID[10] != -1 && (c.FlashingTab != 10 || clientextras.LoopCycle%20 < 10) {
				c.ImageSideIcons[9].PlotSprite(4, 137)
			}
			if c.TabInterfaceID[11] != -1 && (c.FlashingTab != 11 || clientextras.LoopCycle%20 < 10) {
				c.ImageSideIcons[10].PlotSprite(2, 174)
			}
			if c.TabInterfaceID[12] != -1 && (c.FlashingTab != 12 || clientextras.LoopCycle%20 < 10) {
				c.ImageSideIcons[11].PlotSprite(2, 201)
			}
			if c.TabInterfaceID[13] != -1 && (c.FlashingTab != 13 || clientextras.LoopCycle%20 < 10) {
				c.ImageSideIcons[12].PlotSprite(2, 226)
			}
		}
		c.AreaViewport.SetPixels()
	}
	// Always upload the two SideIcons pixmaps. Pixel content edits
	// above were gated by RedrawSideIcons; the GPU upload runs every
	// frame so they don't go white between dirty cycles.
	c.AreaBackhmid1.Draw(516, 160)
	c.AreaBackbase2.Draw(496, 466)
	if c.RedrawPrivacySettings {
		c.RedrawPrivacySettings = false
		c.AreaBackbase1.SetPixels()
		c.ImageBackbase1.PlotSprite(0, 0)
		c.P12.DrawStringTaggableCenter(55, 0xFFFFFF, true, 28, "Public chat")
		switch c.PublicChatSetting {
		case 0:
			c.P12.DrawStringTaggableCenter(55, 0xFF00, true, 41, "On")
		case 1:
			c.P12.DrawStringTaggableCenter(55, 0xFFFF00, true, 41, "Friends")
		case 2:
			c.P12.DrawStringTaggableCenter(55, 0xFF0000, true, 41, "Off")
		case 3:
			c.P12.DrawStringTaggableCenter(55, 0xFFFF, true, 41, "Hide")
		}
		c.P12.DrawStringTaggableCenter(184, 0xFFFFFF, true, 28, "Private chat")
		switch c.PrivateChatSetting {
		case 0:
			c.P12.DrawStringTaggableCenter(184, 0xFF00, true, 41, "On")
		case 1:
			c.P12.DrawStringTaggableCenter(184, 0xFFFF00, true, 41, "Friends")
		case 2:
			c.P12.DrawStringTaggableCenter(184, 0xFF0000, true, 41, "Off")
		}
		c.P12.DrawStringTaggableCenter(324, 0xFFFFFF, true, 28, "Trade/compete")
		switch c.TradeChatSetting {
		case 0:
			c.P12.DrawStringTaggableCenter(324, 0xFF00, true, 41, "On")
		case 1:
			c.P12.DrawStringTaggableCenter(324, 0xFFFF00, true, 41, "Friends")
		case 2:
			c.P12.DrawStringTaggableCenter(324, 0xFF0000, true, 41, "Off")
		}
		c.P12.DrawStringTaggableCenter(458, 0xFFFFFF, true, 33, "Report abuse")
		c.AreaViewport.SetPixels()
	}
	// Always upload the PrivacySettings pixmap. Pixel content edits
	// above were gated by RedrawPrivacySettings.
	c.AreaBackbase1.Draw(0, 453)
	c.SceneDelta = 0
}

// blitIf blits p with its top-left at (x, y) when p is allocated. Out-of-band
// repaints can run in transition windows where a few area pixmaps are briefly
// nil (e.g. Logout → PrepareTitle), so guard rather than panic.
func (c *Client) blitIf(p *pixmap.PixMap, x, y int) {
	if p != nil {
		p.Draw(x, y)
	}
}

// blitRetainedScreen re-blits the full in-game screen from the retained area
// pixmaps WITHOUT re-rendering the 3D scene or touching redraw state. Positions
// mirror DrawGame's composite (keep them in sync). The GL backend clears the
// framebuffer on every BeginFrame, so an out-of-band present that blits only
// AreaViewport blacks out the surrounding UI for a frame — Java/AWT retained it
// across the partial drawImage. Re-blitting every area reproduces that retained
// screen; PixMap.Draw re-uploads only the pixmaps whose pixels changed.
func (c *Client) blitRetainedScreen() {
	c.flameMu.Lock()
	c.blitIf(c.TitleLeft, 0, 0)
	c.blitIf(c.TitleRight, 637, 0)
	c.flameMu.Unlock()
	c.blitIf(c.AreaBackleft1, 0, 4)
	c.blitIf(c.AreaBackleft2, 0, 357)
	c.blitIf(c.AreaBackright1, 722, 4)
	c.blitIf(c.AreaBackright2, 743, 205)
	c.blitIf(c.AreaBacktop1, 0, 0)
	c.blitIf(c.AreaBackvmid1, 516, 4)
	c.blitIf(c.AreaBackvmid2, 516, 205)
	c.blitIf(c.AreaBackvmid3, 496, 357)
	c.blitIf(c.AreaBackhmid1, 516, 160)
	c.blitIf(c.AreaBackhmid2, 0, 338)
	c.blitIf(c.AreaBackbase1, 0, 453)
	c.blitIf(c.AreaBackbase2, 496, 466)
	c.blitIf(c.AreaViewport, 4, 4)
	c.blitIf(c.AreaMapback, 550, 4)
	c.blitIf(c.AreaSidebar, 553, 205)
	c.blitIf(c.AreaChatback, 17, 357)
}

// presentLoadingMessage shows the current full game screen with the caller's
// "Loading - please wait." text (already drawn into AreaViewport) overlaid in
// the viewport, without re-rendering the scene. Replaces the old
// present(AreaViewport.Draw) repaints, which blacked out everything but the
// viewport for a frame. See blitRetainedScreen.
func (c *Client) presentLoadingMessage() {
	c.present(c.blitRetainedScreen)
}

func (c *Client) IsAddFriendOption(arg1 int) bool {
	if arg1 < 0 {
		return false
	}
	var3 := c.MenuAction[arg1]
	if var3 >= 2000 {
		var3 -= 2000
	}
	return var3 == 605
}

func (c *Client) UseMenuOption(arg1 int) {
	if arg1 < 0 {
		return
	}
	if c.ChatbackInputOpen {
		c.ChatbackInputOpen = false
		c.RedrawChatback = true
	}
	var3 := c.MenuParamB[arg1]
	var4 := c.MenuParamC[arg1]
	var5 := c.MenuAction[arg1]
	var6 := c.MenuParamA[arg1]
	if var5 >= 2000 {
		var5 -= 2000
	}
	var7 := ""
	var8 := 0
	var9 := ""
	var11 := 0
	// Java: Client.java:8872-8911 @2e62978 — chat-driven trade/duel by name.
	if var5 == 507 || var5 == 957 {
		var7 = c.MenuOption[arg1]
		var8 = strings.Index(var7, "@whi@")
		if var8 != -1 {
			var7 = strings.TrimSpace(var7[var8+5:])
			var9 = jstring.FormatName(jstring.FromBase37(jstring.ToBase37(var7)))
			var10 := false
			for i := range c.PlayerCount {
				var12 := c.Players[c.PlayerIDs[i]]
				if var12 != nil && !var12.NameNull && strings.EqualFold(var12.Name, var9) { // Java: var45.name != null (Client.java:4626 @32f3062)
					c.TryMove(c.LocalPlayer.PathTileX[0], 1, false, var12.PathTileX[0], c.LocalPlayer.PathTileZ[0], 2, 1, var12.PathTileZ[0], 0, 0, 0)
					if var5 == 507 {
						OpLogic5 += var6
						if OpLogic5 >= 66 {
							c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_OPLOGIC5) // Java: pIsaac(233) Client.java:8887
							c.Out.P1(154)
						}
						c.Out.P1Isaac(CLIENTPROT_OPPLAYER4) // Java: pIsaac(72) Client.java:8891
					}
					if var5 == 957 {
						OpLogic4++
						if OpLogic4 >= 52 {
							c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_OPLOGIC4) // Java: pIsaac(121) Client.java:8897
							c.Out.P1(131)
						}
						c.Out.P1Isaac(CLIENTPROT_OPPLAYER1) // Java: pIsaac(192) Client.java:8901
					}
					c.Out.P2(c.PlayerIDs[i])
					var10 = true
					break
				}
			}
			if !var10 {
				c.AddChat(0, "Unable to find "+var9, "")
			}
		}
	}
	if var5 == 810 && c.InteractWithLoc(CLIENTPROT_OPLOCU, var3, var4, var6) { // Java: interactWithLoc(147,...)
		c.Out.P2(c.ObjComId)
		c.Out.P2(c.ObjSelectedSlot)
		c.Out.P2(c.ObjSelectedComId)
	}
	if var5 == 694 || var5 == 962 || var5 == 795 || var5 == 681 || var5 == 100 {
		if var5 == 681 {
			// Java: oplogic9 (Client.java:8605-8611 @2e62978) — 254 moves
			// OPLOGIC9 here (unconditional increment; 245.2 had a &3-gated
			// oplogic5 at this block).
			OpLogic9++
			if OpLogic9 >= 116 {
				c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_OPLOGIC9) // Java: pIsaac(162) Client.java:8609
				c.Out.P3(13018169)
			}
			c.Out.P1Isaac(CLIENTPROT_OPHELD4) // Java: pIsaac(163) Client.java:8613
		}
		if var5 == 100 {
			c.Out.P1Isaac(CLIENTPROT_OPHELD5) // Java: pIsaac(9) Client.java:9404
		}
		if var5 == 795 {
			c.Out.P1Isaac(CLIENTPROT_OPHELD3) // Java: pIsaac(115) Client.java:9419
		}
		if var5 == 694 {
			// 245.2's oplogic3 here was removed in 254 (254 OPLOGIC3 lives
			// in the OPOBJ5 block — Client.java:8833-8838 @2e62978).
			c.Out.P1Isaac(CLIENTPROT_OPHELD1) // Java: pIsaac(243) Client.java:8621
		}
		if var5 == 962 {
			c.Out.P1Isaac(CLIENTPROT_OPHELD2) // Java: pIsaac(193) Client.java:9400
		}
		c.Out.P2(var6)
		c.Out.P2(var3)
		c.Out.P2(var4)
		c.SelectedCycle = 0
		c.SelectedInterface = var4
		c.SelectedItem = var3
		c.SelectedArea = 2
		if iftype.List[var4].Layer == c.MainLayerID {
			c.SelectedArea = 1
		}
		if iftype.List[var4].Layer == c.ChatComId {
			c.SelectedArea = 3
		}
	}
	var var13 *entity.ClientNpc
	if var5 == 242 || var5 == 209 || var5 == 309 || var5 == 852 || var5 == 793 {
		var13 = c.NPCs[var6]
		if var13 != nil {
			c.TryMove(c.LocalPlayer.PathTileX[0], 1, false, var13.PathTileX[0], c.LocalPlayer.PathTileZ[0], 2, 1, var13.PathTileZ[0], 0, 0, 0)
			c.CrossX = c.MouseClickX
			c.CrossY = c.MouseClickY
			c.CrossMode = 2
			c.CrossCycle = 0
			if var5 == 209 {
				c.Out.P1Isaac(CLIENTPROT_OPNPC2) // Java: pIsaac(252) Client.java:9231
			}
			if var5 == 309 {
				// 245.2's oplogic2 here was removed in 254 (254 OPLOGIC2
				// lives in the OPLOC3 block — Client.java:9179-9186).
				c.Out.P1Isaac(CLIENTPROT_OPNPC3) // Java: pIsaac(69) Client.java:8724
			}
			if var5 == 852 {
				c.Out.P1Isaac(CLIENTPROT_OPNPC4) // Java: pIsaac(107) Client.java:9227
			}
			if var5 == 242 {
				c.Out.P1Isaac(CLIENTPROT_OPNPC1) // Java: pIsaac(180) Client.java:9223
			}
			if var5 == 793 {
				// 245.2's oplogic4 here was removed in 254 (254 OPLOGIC4
				// lives at the OPPLAYER1 sites — Client.java:9066-9072).
				c.Out.P1Isaac(CLIENTPROT_OPNPC5) // Java: pIsaac(118) Client.java:8736
			}
			c.Out.P2(var6)
		}
	}
	var14 := false
	if var5 == 111 {
		var14 = c.TryMove(c.LocalPlayer.PathTileX[0], 0, false, var3, c.LocalPlayer.PathTileZ[0], 2, 0, var4, 0, 0, 0)
		if !var14 {
			c.TryMove(c.LocalPlayer.PathTileX[0], 1, false, var3, c.LocalPlayer.PathTileZ[0], 2, 1, var4, 0, 0, 0)
		}
		c.CrossX = c.MouseClickX
		c.CrossY = c.MouseClickY
		c.CrossMode = 2
		c.CrossCycle = 0
		c.Out.P1Isaac(CLIENTPROT_OPOBJU) // Java: pIsaac(143) Client.java:9308
		c.Out.P2(var3 + c.SceneBaseTileX)
		c.Out.P2(var4 + c.SceneBaseTileZ)
		c.Out.P2(var6)
		c.Out.P2(c.ObjComId)
		c.Out.P2(c.ObjSelectedSlot)
		c.Out.P2(c.ObjSelectedComId)
	}
	if var5 == 1381 {
		var15 := (var6 >> 14) & 0x7FFF
		var16 := loctype.List(var15)
		if var16.Desc == nil {
			var9 = "It's a " + var16.Name + "."
		} else {
			var9 = io.Latin1ToUTF8(var16.Desc) // Java: new String(byte[]) — default (Latin-1) charset
		}
		c.AddChat(0, var9, "")
	}
	if var5 == 625 {
		c.InteractWithLoc(CLIENTPROT_OPLOC1, var3, var4, var6) // Java: interactWithLoc(1,...)
	}
	if var5 == 398 {
		c.Out.P1Isaac(CLIENTPROT_OPHELDU) // Java: pIsaac(126) Client.java:9150
		c.Out.P2(var6)
		c.Out.P2(var3)
		c.Out.P2(var4)
		c.Out.P2(c.ObjComId)
		c.Out.P2(c.ObjSelectedSlot)
		c.Out.P2(c.ObjSelectedComId)
		c.SelectedCycle = 0
		c.SelectedInterface = var4
		c.SelectedItem = var3
		c.SelectedArea = 2
		if iftype.List[var4].Layer == c.MainLayerID {
			c.SelectedArea = 1
		}
		if iftype.List[var4].Layer == c.ChatComId {
			c.SelectedArea = 3
		}
	}
	if var5 == 563 {
		c.Out.P1Isaac(CLIENTPROT_OPHELDT) // Java: pIsaac(188) Client.java:9720
		c.Out.P2(var6)
		c.Out.P2(var3)
		c.Out.P2(var4)
		c.Out.P2(c.ActiveSpellID)
		c.SelectedCycle = 0
		c.SelectedInterface = var4
		c.SelectedItem = var3
		c.SelectedArea = 2
		if iftype.List[var4].Layer == c.MainLayerID {
			c.SelectedArea = 1
		}
		if iftype.List[var4].Layer == c.ChatComId {
			c.SelectedArea = 3
		}
	}
	if var5 == 718 {
		if c.MenuVisible {
			c.Scene.Click(var4-4, var3-4) // Java: scene.click(c - 4, b - 4) (Client.java:10190)
		} else {
			c.Scene.Click(c.MouseClickY-4, c.MouseClickX-4) // Java: Client.java:10192
		}
	}
	if var5 == 102 {
		c.UseMode = 1
		c.ObjSelectedSlot = var3
		c.ObjSelectedComId = var4
		c.ObjComId = var6
		c.ObjSelectedName = objtype.List(var6).Name
		c.SpellSelected = 0
		c.RedrawSidebar = true
		return
	}
	if var5 == 997 && !c.PressedContinueOption {
		c.Out.P1Isaac(CLIENTPROT_RESUME_PAUSEBUTTON) // Java: pIsaac(239) Client.java:9482
		c.Out.P2(var4)
		c.PressedContinueOption = true
	}
	var var17 *objtype.ObjType
	var18 := ""
	if var5 == 1328 {
		var17 = objtype.List(var6)
		// Java: var19 = IfType.list[var4]; var19 != null &&
		// var19.linkObjCount[var3] >= 100000 (Client.java:8765-8768 @2e62978)
		// — 254 reads the stack count from the inventory component's slot
		// (with a nil guard) instead of the raw menu param var4.
		var19If := iftype.List[var4]
		if var19If != nil && var19If.InvSlotObjCount[var3] >= 100000 {
			var18 = strconv.Itoa(var19If.InvSlotObjCount[var3]) + " x " + var17.Name
		} else if var17.Desc == nil {
			var18 = "It's a " + var17.Name + "."
		} else {
			var18 = io.Latin1ToUTF8(var17.Desc) // Java: new String(byte[]) — default (Latin-1) charset
		}
		c.AddChat(0, var18, "")
	}
	if var5 == 829 {
		var13 = c.NPCs[var6]
		if var13 != nil {
			c.TryMove(c.LocalPlayer.PathTileX[0], 1, false, var13.PathTileX[0], c.LocalPlayer.PathTileZ[0], 2, 1, var13.PathTileZ[0], 0, 0, 0)
			c.CrossX = c.MouseClickX
			c.CrossY = c.MouseClickY
			c.CrossMode = 2
			c.CrossCycle = 0
			c.Out.P1Isaac(CLIENTPROT_OPNPCU) // Java: pIsaac(14) Client.java:9291
			c.Out.P2(var6)
			c.Out.P2(c.ObjComId)
			c.Out.P2(c.ObjSelectedSlot)
			c.Out.P2(c.ObjSelectedComId)
		}
	}
	var var19 *playerentity.ClientPlayer
	// Java: Client.java:9043-9085 @2e62978 — 254 replaces the fixed
	// follow/trade/attack/fight/duel player blocks with one slot-driven
	// dispatch for the five server-set options (addPlayerOptions slots 0-4 →
	// actions 639/499/27/387/185 → OPPLAYER1-5).
	if var5 == 639 || var5 == 499 || var5 == 27 || var5 == 387 || var5 == 185 {
		var19 = c.Players[var6]
		if var19 != nil {
			c.TryMove(c.LocalPlayer.PathTileX[0], 1, false, var19.PathTileX[0], c.LocalPlayer.PathTileZ[0], 2, 1, var19.PathTileZ[0], 0, 0, 0)
			c.CrossX = c.MouseClickX
			c.CrossY = c.MouseClickY
			c.CrossMode = 2
			c.CrossCycle = 0
			if var5 == 387 {
				OpLogic5 += var6
				if OpLogic5 >= 66 {
					c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_OPLOGIC5) // Java: pIsaac(233) Client.java:9055
					c.Out.P1(154)
				}
				c.Out.P1Isaac(CLIENTPROT_OPPLAYER4) // Java: pIsaac(72) Client.java:9059
			}
			if var5 == 27 {
				c.Out.P1Isaac(CLIENTPROT_OPPLAYER3) // Java: pIsaac(18) Client.java:9063
			}
			if var5 == 639 {
				OpLogic4++
				if OpLogic4 >= 52 {
					c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_OPLOGIC4) // Java: pIsaac(121) Client.java:9069
					c.Out.P1(131)
				}
				c.Out.P1Isaac(CLIENTPROT_OPPLAYER1) // Java: pIsaac(192) Client.java:9073
			}
			if var5 == 185 {
				c.Out.P1Isaac(CLIENTPROT_OPPLAYER5) // Java: pIsaac(230) Client.java:9077
			}
			if var5 == 499 {
				c.Out.P1Isaac(CLIENTPROT_OPPLAYER2) // Java: pIsaac(17) Client.java:9081
			}
			c.Out.P2(var6)
		}
	}
	if var5 == 240 {
		var13 = c.NPCs[var6]
		if var13 != nil {
			c.TryMove(c.LocalPlayer.PathTileX[0], 1, false, var13.PathTileX[0], c.LocalPlayer.PathTileZ[0], 2, 1, var13.PathTileZ[0], 0, 0, 0)
			c.CrossX = c.MouseClickX
			c.CrossY = c.MouseClickY
			c.CrossMode = 2
			c.CrossCycle = 0
			c.Out.P1Isaac(CLIENTPROT_OPNPCT) // Java: pIsaac(141) Client.java:9593
			c.Out.P2(var6)
			c.Out.P2(c.ActiveSpellID)
		}
	}
	var20 := int64(0)
	if var5 == 902 {
		var7 = c.MenuOption[arg1]
		var8 = strings.Index(var7, "@whi@")
		if var8 != -1 {
			var20 = jstring.ToBase37(strings.TrimSpace(var7[var8+5:]))
			var11 = -1
			for i := range c.FriendCount {
				if c.FriendName37[i] == var20 {
					var11 = i
					break
				}
			}
			if var11 != -1 && c.FriendWorld[var11] > 0 {
				c.RedrawChatback = true
				c.ChatbackInputOpen = false
				c.ShowSocialInput = true
				c.SocialInput = ""
				c.SocialAction = 3
				c.SocialName37 = c.FriendName37[var11]
				c.SocialMessage = "Enter message to send to " + c.FriendName[var11]
			}
		}
	}
	if var5 == 899 && c.InteractWithLoc(CLIENTPROT_OPLOCT, var3, var4, var6) { // Java: interactWithLoc(208,...)
		c.Out.P2(c.ActiveSpellID)
	}
	if var5 == 139 || var5 == 778 || var5 == 617 || var5 == 224 || var5 == 662 {
		var14 = c.TryMove(c.LocalPlayer.PathTileX[0], 0, false, var3, c.LocalPlayer.PathTileZ[0], 2, 0, var4, 0, 0, 0)
		if !var14 {
			c.TryMove(c.LocalPlayer.PathTileX[0], 1, false, var3, c.LocalPlayer.PathTileZ[0], 2, 1, var4, 0, 0, 0)
		}
		c.CrossX = c.MouseClickX
		c.CrossY = c.MouseClickY
		c.CrossMode = 2
		c.CrossCycle = 0
		if var5 == 139 {
			// Java: oplogic7 (Client.java:8846-8855 @2e62978) — NEW 254
			// position (&3-gated on menuParamB).
			if var3&0x3 == 0 {
				OpLogic7++
			}
			if OpLogic7 >= 123 {
				c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_OPLOGIC7) // Java: pIsaac(187) Client.java:8852
				c.Out.P4(0)
			}
			c.Out.P1Isaac(CLIENTPROT_OPOBJ1) // Java: pIsaac(141) Client.java:8856
		}
		if var5 == 224 {
			// Java: oplogic8 (Client.java:8858-8864 @2e62978) — NEW 254
			// position (was at the player-attack block in 245.2).
			OpLogic8 += var4
			if OpLogic8 >= 75 {
				c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_OPLOGIC8) // Java: pIsaac(206) Client.java:8862
				c.Out.P1(19)
			}
			c.Out.P1Isaac(CLIENTPROT_OPOBJ4) // Java: pIsaac(47) Client.java:8866
		}
		if var5 == 662 {
			// Java: oplogic3 (Client.java:8832-8838 @2e62978) — NEW 254
			// position (was at the OPHELD1 block in 245.2).
			OpLogic3 += c.SceneBaseTileZ
			if OpLogic3 >= 118 {
				c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_OPLOGIC3) // Java: pIsaac(56) Client.java:8836
				c.Out.P4(0)
			}
			c.Out.P1Isaac(CLIENTPROT_OPOBJ5) // Java: pIsaac(97) Client.java:8840
		}
		if var5 == 617 {
			c.Out.P1Isaac(CLIENTPROT_OPOBJ3) // Java: pIsaac(55) Client.java:9650
		}
		if var5 == 778 {
			c.Out.P1Isaac(CLIENTPROT_OPOBJ2) // Java: pIsaac(238) Client.java:9654
		}
		c.Out.P2(var3 + c.SceneBaseTileX)
		c.Out.P2(var4 + c.SceneBaseTileZ)
		c.Out.P2(var6)
	}
	if var5 == 1714 {
		var13 = c.NPCs[var6]
		if var13 != nil {
			if var13.Type.Desc == nil {
				var18 = "It's a " + var13.Type.Name + "."
			} else {
				var18 = io.Latin1ToUTF8(var13.Type.Desc) // Java: new String(byte[]) — default (Latin-1) charset
			}
			c.AddChat(0, var18, "")
		}
	}
	if var5 == 721 {
		// Java: oplogic1 (Client.java:8705-8710 @2e62978) — NEW 254 position.
		OpLogic1 += var4
		if OpLogic1 >= 139 {
			c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_OPLOGIC1) // Java: pIsaac(28) Client.java:8708
			c.Out.P4(0)
		}
		c.InteractWithLoc(CLIENTPROT_OPLOC2, var3, var4, var6) // Java: interactWithLoc(..., 213) Client.java:8712
	}
	var var22 *iftype.IfType
	if var5 == 274 {
		var22 = iftype.List[var4]
		c.SpellSelected = 1
		c.ActiveSpellID = var4
		c.ActiveSpellFlags = var22.ActionTarget
		c.UseMode = 0
		c.RedrawSidebar = true
		var18 = var22.ActionVerb
		if strings.Contains(var18, " ") {
			var18 = var18[0:strings.Index(var18, " ")]
		}
		var9 = var22.ActionVerb
		if strings.Contains(var9, " ") {
			var9 = var9[strings.Index(var9, " ")+1:]
		}
		c.SpellCaption = var18 + " " + var22.Action + " " + var9
		if c.ActiveSpellFlags == 16 {
			c.RedrawSidebar = true
			c.SideTab = 3
			c.RedrawSideIcons = true
		}
		return
	}
	if var5 == 231 {
		var22 = iftype.List[var4]
		var23 := true
		if var22.ClientCode > 0 {
			var23 = c.HandleInterfaceAction(var22)
		}
		if var23 {
			c.Out.P1Isaac(CLIENTPROT_IF_BUTTON) // Java: pIsaac(177)
			c.Out.P2(var4)
		}
	}
	if var5 == 582 || var5 == 113 || var5 == 555 || var5 == 331 || var5 == 354 {
		if var5 == 555 {
			c.Out.P1Isaac(CLIENTPROT_INV_BUTTON3) // Java: pIsaac(48) Client.java:9333
		}
		if var5 == 354 {
			// 245.2's oplogic7 here was removed in 254 (254 OPLOGIC7 lives
			// in the OPOBJ1 block — Client.java:8846-8854).
			c.Out.P1Isaac(CLIENTPROT_INV_BUTTON5) // Java: pIsaac(62) Client.java:8980
		}
		if var5 == 582 {
			// Java: oplogic6 (Client.java:8958-8966 @2e62978) — NEW 254
			// position (&3-gated on menuParamA; was at the OPLOC5 block).
			if var6&0x3 == 0 {
				OpLogic6++
			}
			if OpLogic6 >= 133 {
				c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_OPLOGIC6) // Java: pIsaac(131) Client.java:8964
				c.Out.P2(6118)
			}
			c.Out.P1Isaac(CLIENTPROT_INV_BUTTON1) // Java: pIsaac(181) Client.java:8968
		}
		if var5 == 331 {
			// 245.2's oplogic9 here was removed in 254 (254 OPLOGIC9 lives
			// in the OPHELD4 block — Client.java:8605-8611).
			c.Out.P1Isaac(CLIENTPROT_INV_BUTTON4) // Java: pIsaac(160) Client.java:8956
		}
		if var5 == 113 {
			c.Out.P1Isaac(CLIENTPROT_INV_BUTTON2) // Java: pIsaac(58) Client.java:9365
		}
		c.Out.P2(var6)
		c.Out.P2(var3)
		c.Out.P2(var4)
		c.SelectedCycle = 0
		c.SelectedInterface = var4
		c.SelectedItem = var3
		c.SelectedArea = 2
		if iftype.List[var4].Layer == c.MainLayerID {
			c.SelectedArea = 1
		}
		if iftype.List[var4].Layer == c.ChatComId {
			c.SelectedArea = 3
		}
	}
	if var5 == 357 {
		// 245.2's oplogic1 here was removed in 254 (254 OPLOGIC1 lives in
		// the OPLOC2 block — Client.java:8705-8710).
		c.InteractWithLoc(CLIENTPROT_OPLOC4, var3, var4, var6) // Java: interactWithLoc(..., 87) Client.java:8801
	}
	if var5 == 370 {
		var14 = c.TryMove(c.LocalPlayer.PathTileX[0], 0, false, var3, c.LocalPlayer.PathTileZ[0], 2, 0, var4, 0, 0, 0)
		if !var14 {
			c.TryMove(c.LocalPlayer.PathTileX[0], 1, false, var3, c.LocalPlayer.PathTileZ[0], 2, 1, var4, 0, 0, 0)
		}
		c.CrossX = c.MouseClickX
		c.CrossY = c.MouseClickY
		c.CrossMode = 2
		c.CrossCycle = 0
		c.Out.P1Isaac(CLIENTPROT_OPOBJT) // Java: pIsaac(122) Client.java:9455
		c.Out.P2(var3 + c.SceneBaseTileX)
		c.Out.P2(var4 + c.SceneBaseTileZ)
		c.Out.P2(var6)
		c.Out.P2(c.ActiveSpellID)
	}
	if var5 == 1071 {
		// 245.2's oplogic6 here was removed in 254 (254 OPLOGIC6 lives in
		// the INV_BUTTON1 block — Client.java:8959-8966).
		c.InteractWithLoc(CLIENTPROT_OPLOC5, var3, var4, var6) // Java: interactWithLoc(..., 147) Client.java:9128
	}
	if var5 == 743 {
		// Java: oplogic2 (Client.java:9180-9185 @2e62978) — NEW 254 position
		// (was at the OPNPC3 block in 245.2).
		OpLogic2++
		if OpLogic2 >= 124 {
			c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_OPLOGIC2) // Java: pIsaac(77) Client.java:9183
			c.Out.P2(37954)
		}
		c.InteractWithLoc(CLIENTPROT_OPLOC3, var3, var4, var6) // Java: interactWithLoc(..., 98) Client.java:9187
	}
	if var5 == 1152 {
		var17 = objtype.List(var6)
		if var17.Desc == nil {
			var18 = "It's a " + var17.Name + "."
		} else {
			var18 = io.Latin1ToUTF8(var17.Desc) // Java: new String(byte[]) — default (Latin-1) charset
		}
		c.AddChat(0, var18, "")
	}
	if var5 == 225 {
		c.Out.P1Isaac(CLIENTPROT_IF_BUTTON) // Java: pIsaac(177)
		c.Out.P2(var4)
		var22 = iftype.List[var4]
		if var22.Scripts != nil && var22.Scripts[0][0] == 5 {
			var8 = var22.Scripts[0][1]
			if c.Varps[var8] != var22.ScriptOperand[0] {
				c.Varps[var8] = var22.ScriptOperand[0]
				c.UpdateVarp(var8)
				c.RedrawSidebar = true
			}
		}
	}
	if var5 == 524 {
		var7 = c.MenuOption[arg1]
		var8 = strings.Index(var7, "@whi@")
		if var8 != -1 && c.MainLayerID != -1 {
			c.AddChat(0, "Please close the interface you have open before using 'report abuse'", "") // NEW in 289 (Client.java:8887 @6834c72)
		} else if var8 != -1 {
			c.CloseModal()
			c.ReportAbuseInput = strings.TrimSpace(var7[var8+5:])
			c.ReportAbuseMuteOption = false
			for i := range len(iftype.List) {
				if iftype.List[i] != nil && iftype.List[i].ClientCode == 600 {
					c.MainLayerID = iftype.List[i].Layer
					c.ReportAbuseInterfaceID = c.MainLayerID
					break
				}
			}
		}
	}
	if var5 == 737 {
		c.CloseModal()
	}
	if var5 == 275 { // Java: 254 id (was 367); pushed by addPlayerOptions
		var19 = c.Players[var6]
		if var19 != nil {
			c.TryMove(c.LocalPlayer.PathTileX[0], 1, false, var19.PathTileX[0], c.LocalPlayer.PathTileZ[0], 2, 1, var19.PathTileZ[0], 0, 0, 0)
			c.CrossX = c.MouseClickX
			c.CrossY = c.MouseClickY
			c.CrossMode = 2
			c.CrossCycle = 0
			c.Out.P1Isaac(CLIENTPROT_OPPLAYERU) // Java: pIsaac(113) Client.java:9172
			c.Out.P2(var6)
			c.Out.P2(c.ObjComId)
			c.Out.P2(c.ObjSelectedSlot)
			c.Out.P2(c.ObjSelectedComId)
		}
	}
	if var5 == 435 {
		c.Out.P1Isaac(CLIENTPROT_IF_BUTTON) // Java: pIsaac(177)
		c.Out.P2(var4)
		var22 = iftype.List[var4]
		if var22.Scripts != nil && var22.Scripts[0][0] == 5 {
			var8 = var22.Scripts[0][1]
			c.Varps[var8] = 1 - c.Varps[var8]
			c.UpdateVarp(var8)
			c.RedrawSidebar = true
		}
	}
	if var5 == 605 || var5 == 47 || var5 == 513 || var5 == 884 {
		var7 = c.MenuOption[arg1]
		var8 = strings.Index(var7, "@whi@")
		if var8 != -1 {
			var20 = jstring.ToBase37(strings.TrimSpace(var7[var8+5:]))
			if var5 == 605 {
				c.AddFriend(var20)
			}
			if var5 == 47 {
				c.AddIgnore(var20)
			}
			if var5 == 513 {
				c.DelFriend(var20)
			}
			if var5 == 884 {
				c.DelIgnore(var20)
			}
		}
	}
	if var5 == 131 { // Java: 254 id (was 651); pushed by addPlayerOptions
		var19 = c.Players[var6]
		if var19 != nil {
			c.TryMove(c.LocalPlayer.PathTileX[0], 1, false, var19.PathTileX[0], c.LocalPlayer.PathTileZ[0], 2, 1, var19.PathTileZ[0], 0, 0, 0)
			c.CrossX = c.MouseClickX
			c.CrossY = c.MouseClickY
			c.CrossMode = 2
			c.CrossCycle = 0
			c.Out.P1Isaac(CLIENTPROT_OPPLAYERT) // Java: pIsaac(68) Client.java:9111
			c.Out.P2(var6)
			c.Out.P2(c.ActiveSpellID)
		}
	}
	c.UseMode = 0
	c.SpellSelected = 0
	c.RedrawSidebar = true // Java: Client.java:10317 (new in 244)
}

// Java: combatColourCode (Client.java:1356 @32f3062; was getCombatLevelTag in
// ≤254). Go's (local, other) arg order is the compensated reverse of Java's
// (other, local) — the difference computed is local-other in both.
func CombatColourCode(arg0 int, arg2 int) string {
	var3 := arg0 - arg2
	if var3 < -9 {
		return "@red@"
	}
	if var3 < -6 {
		return "@or3@"
	}
	if var3 < -3 {
		return "@or2@"
	}
	if var3 < 0 {
		return "@or1@"
	}
	if var3 > 9 {
		return "@gre@"
	}
	if var3 > 6 {
		return "@gr3@"
	}
	if var3 > 3 {
		return "@gr2@"
	}
	if var3 > 0 {
		return "@gr1@"
	}
	return "@yel@"
}

func (c *Client) GetHost() string {
	// Java: getHost() (deob/client.java:5508-5513). The applet branch
	// (signlink.mainapp != null) and the standalone branch both apply
	// .toLowerCase(); callers (e.g. ::clientdrop, host validation in
	// startApplication) compare against lowercase literals.
	return strings.ToLower(clientextras.Host)
}

func (c *Client) DrawMenu() {
	var2 := c.MenuX
	var3 := c.MenuY
	var4 := c.MenuWidth
	var5 := c.MenuHeight
	var6 := 6116423
	pix2d.FillRect(var3, var2, var6, var4, var5)
	pix2d.FillRect(var3+1, var2+1, 0, var4-2, 16)
	pix2d.DrawRect(var2+1, 0, var5-19, var3+18, var4-2)
	c.B12.DrawString(var2+3, var3+14, var6, "Choose Option")
	var7 := c.MouseX
	var8 := c.MouseY
	switch c.MenuArea {
	case 0:
		var7 -= 4
		var8 -= 4
	case 1:
		var7 -= 553
		var8 -= 205
	case 2:
		var7 -= 17
		var8 -= 357
	}
	for i := range c.MenuSize {
		var10 := var3 + 31 + (c.MenuSize-1-i)*15
		var11 := 0xFFFFFF
		if var7 > var2 && var7 < var2+var4 && var8 > var10-13 && var8 < var10+3 {
			var11 = 0xFFFF00
		}
		c.B12.DrawStringTaggable(var2+3, var10, c.MenuOption[i], true, var11)
	}
}

func (c *Client) HandlePrivateChatInput(arg2 int) {
	if c.SplitPrivateChat == 0 {
		return
	}
	var4 := 0
	if c.SystemUpdateTimer != 0 {
		var4 = 1
	}
	for i := range 100 {
		if c.MessageTextSet[i] { // Java: chatText[i] != null (Client.java:4978, 6197, 6458, 6762 @32f3062)
			var6 := c.MessageType[i]
			// Java: Client.java:3490-3497 @2e62978 — strip the @cr1@/@cr2@
			// crown tag before isFriend() and the menu strings; 254 uses two
			// independent ifs (245.2's if/else-if reverted; audit client-04-01).
			var10 := c.MessageSender[i]
			if strings.HasPrefix(var10, "@cr1@") { //nolint:staticcheck // S1017: mirrors Java's startsWith+substring pair
				var10 = var10[5:]
			}
			if strings.HasPrefix(var10, "@cr2@") { //nolint:staticcheck // S1017: mirrors Java's startsWith+substring pair
				var10 = var10[5:]
			}
			if (var6 == 3 || var6 == 7) && (var6 == 7 || c.PrivateChatSetting == 0 || c.PrivateChatSetting == 1 && c.IsFriend(var10)) {
				var7 := 329 - var4*13
				// Java: Client.java:3764-3782 @176a85f — 245.2 drops the fixed
				// x<516 bound; the right-click region becomes the message's
				// rendered width (capped at 450).
				if c.MouseX > 4 && arg2-4 > var7-10 && arg2-4 <= var7+3 {
					width := c.P12.StringWidthTag("From:  "+var10+c.MessageText[i]) + 25 // Java: width (Client.java:3765 @176a85f)
					if width > 450 {
						width = 450
					}
					if c.MouseX < width+4 {
						if c.StaffModLevel >= 1 {
							c.MenuOption[c.MenuSize] = "Report abuse @whi@" + var10
							c.MenuAction[c.MenuSize] = 2524
							c.MenuSize++
						}
						c.MenuOption[c.MenuSize] = "Add ignore @whi@" + var10
						c.MenuAction[c.MenuSize] = 2047
						c.MenuSize++
						c.MenuOption[c.MenuSize] = "Add friend @whi@" + var10
						c.MenuAction[c.MenuSize] = 2605
						c.MenuSize++
					}
				}
				var4++
				if var4 >= 5 {
					return
				}
			}
			if (var6 == 5 || var6 == 6) && c.PrivateChatSetting < 2 {
				var4++
				if var4 >= 5 {
					return
				}
			}
		}
	}
}

func (c *Client) UpdateInterfaceContent(arg1 *iftype.IfType) {
	var3 := arg1.ClientCode
	// Java: Client.java:10792-10825 @176a85f — friends-list page 2.
	// 7NN/8NN are the name/world columns for friends 101..200. 245.2
	// tightens the name guard 900->800 so 801..900 reach the world branch
	// below (-701 -> friendWorld[100..199]); at 244 they matched here and
	// indexed past friendCount, blanking page 2's world column.
	if (var3 >= 1 && var3 <= 100) || (var3 >= 701 && var3 <= 800) {
		// Java: Client.java:10481-10508 @2e62978 — NEW in 254: while the
		// friend server is not yet connected (friendListStatus != 2), the
		// first list slots show connection progress and the name list is
		// forced empty.
		if var3 == 1 && c.FriendListStatus == 0 {
			arg1.Text = "Loading friend list"
			arg1.ButtonType = 0
			return
		}
		if var3 == 1 && c.FriendListStatus == 1 {
			arg1.Text = "Connecting to friendserver"
			arg1.ButtonType = 0
			return
		}
		if var3 == 2 && c.FriendListStatus != 2 {
			arg1.Text = "Please wait..."
			arg1.ButtonType = 0
			return
		}
		var4 := c.FriendCount // Java: var4 (Client.java:10491)
		if c.FriendListStatus != 2 {
			var4 = 0
		}
		if var3 > 700 {
			var3 -= 601
		} else {
			var3--
		}
		if var3 >= var4 {
			arg1.Text = ""
			arg1.ButtonType = 0
		} else {
			arg1.Text = c.FriendName[var3]
			arg1.ButtonType = 1
		}
	} else if (var3 >= 101 && var3 <= 200) || !(var3 < 801 || var3 > 900) { //nolint:staticcheck // QF1001: mirrors Java's literal `!(var3 < 801 || var3 > 900)` (Client.java:10807 @176a85f)
		// Java: var5 = friendCount clamped to 0 unless friendListStatus == 2
		// (Client.java:10285-10288 @2e62978) — NEW in 254.
		var5 := c.FriendCount
		if c.FriendListStatus != 2 {
			var5 = 0
		}
		if var3 > 800 {
			var3 -= 701
		} else {
			var3 -= 101
		}
		if var3 >= var5 {
			arg1.Text = ""
			arg1.ButtonType = 0
		} else {
			switch c.FriendWorld[var3] {
			case 0:
				arg1.Text = "@red@Offline"
			case NodeID:
				arg1.Text = "@gre@World-" + strconv.Itoa(c.FriendWorld[var3]-9)
			default:
				arg1.Text = "@yel@World-" + strconv.Itoa(c.FriendWorld[var3]-9)
			}
			arg1.ButtonType = 1
		}
	} else if var3 == 203 {
		// Java: var6 = friendCount clamped to 0 unless friendListStatus == 2
		// (Client.java:10308-10311 @2e62978) — NEW in 254.
		var6 := c.FriendCount
		if c.FriendListStatus != 2 {
			var6 = 0
		}
		arg1.Scroll = var6*15 + 20
		if arg1.Scroll <= arg1.Height {
			arg1.Scroll = arg1.Height + 1
		}
	} else if var3 >= 401 && var3 <= 500 {
		var3 -= 401
		// NEW in 289 (Client.java:10583-10595 @6834c72): the list arrives with
		// the friend server's answer, as the friend list's does.
		if var3 == 0 && c.FriendListStatus == 0 {
			arg1.Text = "Loading ignore list"
			arg1.ButtonType = 0
			return
		}
		if var3 == 1 && c.FriendListStatus == 0 {
			arg1.Text = "Please wait..."
			arg1.ButtonType = 0
			return
		}
		if var3 >= c.IgnoreCount || c.FriendListStatus == 0 {
			arg1.Text = ""
			arg1.ButtonType = 0
		} else {
			arg1.Text = jstring.FormatName(jstring.FromBase37(c.IgnoreName37[var3]))
			arg1.ButtonType = 1
		}
	} else if var3 == 503 {
		arg1.Scroll = c.IgnoreCount*15 + 20
		if arg1.Scroll <= arg1.Height {
			arg1.Scroll = arg1.Height + 1
		}
	} else if var3 == 327 {
		arg1.Xan = 150
		arg1.Yan = int(math.Sin(float64(clientextras.LoopCycle)/40.0)*256.0) & 0x7FF
		if c.UpdateDesignModel {
			// Java: Client.java:11496-11501 — 244 lazy-model barrier: keep
			// requesting the selected kits' models and bail out (retrying
			// next frame) until every one is resident; only then build.
			for i := range 7 {
				var7 := c.DesignIdentikits[i]
				if var7 >= 0 && !idktype.Instances[var7].CheckModel() {
					return
				}
			}
			c.UpdateDesignModel = false
			var9 := make([]*model.Model, 7)
			var5 := 0
			for i := range 7 {
				var7 := c.DesignIdentikits[i]
				if var7 >= 0 {
					var9[var5] = idktype.Instances[var7].GetModel()
					var5++
				}
			}
			var10 := model.NewModel2(var9, var5)
			for i := range 5 {
				if c.DesignColors[i] != 0 {
					var10.Recolor(clientextras.Field1307[i][0], clientextras.Field1307[i][c.DesignColors[i]])
					if i == 1 {
						var10.Recolor(clientextras.Field1438[0], clientextras.Field1438[c.DesignColors[i]])
					}
				}
			}
			var10.PrepareAnim()
			var10.Animate(seqtype.List[c.LocalPlayer.SeqStandID].Frames[0])
			var10.CalculateNormals(64, 850, -30, -50, -30, true)
			arg1.ModelType = 5
			arg1.Model = 0
			iftype.CacheModel(var10, 0, 5)
		}
	} else if var3 == 324 {
		if c.GenderButtonImage0 == nil {
			c.GenderButtonImage0 = arg1.Graphic
			c.GenderButtonImage1 = arg1.ActiveGraphic
		}
		if c.DesignGenderMale {
			arg1.Graphic = c.GenderButtonImage1
		} else {
			arg1.Graphic = c.GenderButtonImage0
		}
	} else if var3 == 325 {
		if c.GenderButtonImage0 == nil {
			c.GenderButtonImage0 = arg1.Graphic
			c.GenderButtonImage1 = arg1.ActiveGraphic
		}
		if c.DesignGenderMale {
			arg1.Graphic = c.GenderButtonImage0
		} else {
			arg1.Graphic = c.GenderButtonImage1
		}
	} else if var3 == 600 {
		arg1.Text = c.ReportAbuseInput
		if clientextras.LoopCycle%20 < 10 {
			arg1.Text = arg1.Text + "|"
		} else {
			arg1.Text = arg1.Text + " "
		}
	} else {
		if var3 == 613 {
			if c.StaffModLevel < 1 {
				arg1.Text = ""
			} else if c.ReportAbuseMuteOption {
				arg1.Colour = 0xFF0000
				arg1.Text = "Moderator option: Mute player for 48 hours: <ON>"
			} else {
				arg1.Colour = 0xFFFFFF
				arg1.Text = "Moderator option: Mute player for 48 hours: <OFF>"
			}
		}
		var4 := ""
		if var3 == 650 || var3 == 655 {
			if c.LastAddress == 0 {
				arg1.Text = ""
			} else {
				switch c.DaysSinceLastLogin {
				case 0:
					var4 = "earlier today"
				case 1:
					var4 = "yesterday"
				default:
					var4 = strconv.Itoa(c.DaysSinceLastLogin) + " days ago"
				}
				arg1.Text = "You last logged in " + var4 + " from: " + signlink.ReadDNS()
			}
		}
		if var3 == 651 {
			if c.UnreadMessages == 0 {
				arg1.Text = "0 unread messages"
				arg1.Colour = 0xFFFF00
			}
			if c.UnreadMessages == 1 {
				arg1.Text = "1 unread message"
				arg1.Colour = 0xFF00
			}
			if c.UnreadMessages > 1 {
				arg1.Text = strconv.Itoa(c.UnreadMessages) + " unread messages"
				arg1.Colour = 0xFF00
			}
		}
		if var3 == 652 {
			switch c.DaysSinceRecoveriesChanged {
			case 201:
				// Java: Client.java:11600-11605 — members-on-free-world warning.
				if c.WarnMembersInNonMembers == 1 {
					arg1.Text = "@yel@This is a non-members world: @whi@Since you are a member we"
				} else {
					arg1.Text = ""
				}
			case 200:
				arg1.Text = "You have not yet set any password recovery questions."
			default:
				switch c.DaysSinceRecoveriesChanged {
				case 0:
					var4 = "Earlier today"
				case 1:
					var4 = "Yesterday"
				default:
					var4 = strconv.Itoa(c.DaysSinceRecoveriesChanged) + " days ago"
				}
				arg1.Text = var4 + " you changed your recovery questions"
			}
		}
		if var3 == 653 {
			switch c.DaysSinceRecoveriesChanged {
			case 201:
				// Java: Client.java:11621-11626.
				if c.WarnMembersInNonMembers == 1 {
					arg1.Text = "@whi@recommend you use a members world instead. You may use"
				} else {
					arg1.Text = ""
				}
			case 200:
				arg1.Text = "We strongly recommend you do so now to secure your account."
			default:
				arg1.Text = "If you do not remember making this change then cancel it immediately"
			}
		}
		if var3 == 654 {
			switch c.DaysSinceRecoveriesChanged {
			case 201:
				// Java: Client.java:2568-2572
				if c.WarnMembersInNonMembers == 1 {
					arg1.Text = "@whi@this world but member benefits are unavailable whilst here."
				} else {
					arg1.Text = ""
				}
			case 200:
				arg1.Text = "Do this from the 'account management' area on our front webpage"
			default:
				arg1.Text = "Do this from the 'account management' area on our front webpage"
			}
		}
	}
}

func (c *Client) SaveWave(arg0 []byte, arg1 int) bool {
	// Java: Client.java:11206-11208 — `arg0 == null ? true :
	// signlink.wavesave(arg0, arg1)`, so the nil check wins before
	// wavesave's >2,000,000-byte reject (signlink.java:256-258 @32f3062);
	// the busy-slot (savereq) retry path is intentionally not reproduced
	// by the in-memory audio seam (audit signlink-02).
	if arg0 == nil {
		return true
	}
	if arg1 > 2000000 {
		return false
	}
	audio.PlayWave(arg0[:arg1])
	return true
}

func (c *Client) ReplayWave() bool {
	audio.ReplayWave()
	return true
}

// SetWaveVolume publishes the SFX volume (245.2 centibel scale, see
// SetMidiVolume). Java: setWaveVolume(int volume) (Client.java:1467-1469 @176a85f).
func (c *Client) SetWaveVolume(volume int) {
	signlink.SetWaveVol(volume)
}

func (c *Client) GetNpcPosNewVis(arg1 *io.Packet, arg2 int) {
	for arg1.BitPos+21 < arg2*8 {
		// Java: gBit(14), sentinel 16383 (Client.java:8352-8355 @2e62978; 254
		// widened the NPC local-index field from 13 bits/8191).
		var4 := arg1.GBit(14)
		if var4 == 16383 {
			break
		}
		if c.NPCs[var4] == nil {
			c.NPCs[var4] = entity.NewClientNpc()
		}
		var5 := c.NPCs[var4]
		c.NPCIDs[c.NPCCount] = var4
		c.NPCCount++
		var5.Cycle = clientextras.LoopCycle
		var5.Type = npctype.List(arg1.GBit(11))
		var5.Size = int(var5.Type.Size)
		// Java: var5.turnspeed = var5.type.turnspeed (Client.java:8364
		// @2e62978) — NEW in 254.
		var5.TurnSpeed = var5.Type.TurnSpeed
		// Java: 245.2 assigns walkanim_l/_r directly (Client.java:8921-8925
		// @176a85f); 244 cross-swapped. Compensates the NpcType opcode-17
		// read-order swap — net behaviour identical.
		var5.SeqWalkID = var5.Type.WalkAnim
		var5.SeqTurnAroundID = var5.Type.WalkAnimB
		var5.SeqTurnLeftID = var5.Type.WalkAnimL
		var5.SeqTurnRightId = var5.Type.WalkAnimR
		var5.SeqStandID = var5.Type.RunAnim
		var6 := arg1.GBit(5)
		if var6 > 15 {
			var6 -= 32
		}
		var7 := arg1.GBit(5)
		if var7 > 15 {
			var7 -= 32
		}
		// NEW in 274: a 1-bit jump flag precedes the teleport and feeds its
		// jump arg (37 bits per NPC vs 254's 36). Java: var8 = gBit(1);
		// teleport(routeX[0]+var6, var8 == 1, routeZ[0]+var7)
		// (Client.java:1940-1941 @32f3062).
		var8 := arg1.GBit(1)
		var5.Teleport(var8 == 1, c.LocalPlayer.PathTileX[0]+var6, c.LocalPlayer.PathTileZ[0]+var7)
		var9 := arg1.GBit(1)
		if var9 == 1 {
			c.EntityUpdateIDs[c.EntityUpdateCount] = var4
			c.EntityUpdateCount++
		}
	}
	arg1.AccessBytes()
}

func (c *Client) HandleInterfaceAction(arg1 *iftype.IfType) bool {
	var3 := arg1.ClientCode
	switch var3 {
	case 201:
		// Java: Client.java:10513-10522 @2e62978 — NEW in 254: friend
		// add/delete prompts only respond once the friend server is
		// connected (friendListStatus == 2).
		if c.FriendListStatus == 2 {
			c.RedrawChatback = true
			c.ChatbackInputOpen = false
			c.ShowSocialInput = true
			c.SocialInput = ""
			c.SocialAction = 1
			c.SocialMessage = "Enter name of friend to add to list"
		}
	case 202:
		// Java: Client.java:10523-10530 @2e62978 — same status==2 gate.
		if c.FriendListStatus == 2 {
			c.RedrawChatback = true
			c.ChatbackInputOpen = false
			c.ShowSocialInput = true
			c.SocialInput = ""
			c.SocialAction = 2
			c.SocialMessage = "Enter name of friend to delete from list"
		}
	case 205:
		c.PendingLogout = 250
		return true
	case 501:
		c.RedrawChatback = true
		c.ChatbackInputOpen = false
		c.ShowSocialInput = true
		c.SocialInput = ""
		c.SocialAction = 4
		c.SocialMessage = "Enter name of player to add to list"
	case 502:
		c.RedrawChatback = true
		c.ChatbackInputOpen = false
		c.ShowSocialInput = true
		c.SocialInput = ""
		c.SocialAction = 5
		c.SocialMessage = "Enter name of player to delete from list"
	}
	var4 := 0
	var5 := 0
	var6 := 0
	if var3 >= 300 && var3 <= 313 {
		var4 = (var3 - 300) / 2
		var5 = var3 & 0x1
		var6 = c.DesignIdentikits[var4]
		if var6 != -1 {
			for {
				if var5 == 0 {
					var6--
					if var6 < 0 {
						var6 = idktype.Count - 1
					}
				}
				if var5 == 1 {
					var6++
					if var6 >= idktype.Count {
						var6 = 0
					}
				}
				tmp := 0
				if !c.DesignGenderMale {
					tmp = 7
				}
				if !idktype.Instances[var6].Disable && idktype.Instances[var6].Part == var4+tmp {
					c.DesignIdentikits[var4] = var6
					c.UpdateDesignModel = true
					break
				}
			}
		}
	}
	if var3 >= 314 && var3 <= 323 {
		var4 = (var3 - 314) / 2
		var5 = var3 & 0x1
		var6 = c.DesignColors[var4]
		if var5 == 0 {
			var6--
			if var6 < 0 {
				var6 = len(clientextras.Field1307[var4]) - 1
			}
		}
		if var5 == 1 {
			var6++
			if var6 >= len(clientextras.Field1307[var4]) {
				var6 = 0
			}
		}
		c.DesignColors[var4] = var6
		c.UpdateDesignModel = true
	}
	if var3 == 324 && !c.DesignGenderMale {
		c.DesignGenderMale = true
		c.ValidateCharacterDesign()
	}
	if var3 == 325 && c.DesignGenderMale {
		c.DesignGenderMale = false
		c.ValidateCharacterDesign()
	}
	if var3 == 326 {
		c.Out.P1Isaac(CLIENTPROT_IF_PLAYERDESIGN) // Java: pIsaac(150) Client.java:11092
		if c.DesignGenderMale {
			c.Out.P1(0)
		} else {
			c.Out.P1(1)
		}
		for i := range 7 {
			c.Out.P1(c.DesignIdentikits[i])
		}
		for i := range 5 {
			c.Out.P1(c.DesignColors[i])
		}
		return true
	}
	if var3 == 613 {
		c.ReportAbuseMuteOption = !c.ReportAbuseMuteOption
	}
	if var3 >= 601 && var3 <= 612 {
		c.CloseModal()
		if len(c.ReportAbuseInput) > 0 {
			c.Out.P1Isaac(CLIENTPROT_REPORT_ABUSE) // Java: pIsaac(205) Client.java:11109
			c.Out.P8(jstring.ToBase37(c.ReportAbuseInput))
			c.Out.P1(var3 - 601)
			if c.ReportAbuseMuteOption {
				c.Out.P1(1)
			} else {
				c.Out.P1(0)
			}
		}
	}
	return false
}

func (c *Client) Load() {
	// Java: NEW in 274 — maininit opens with a messageBox before anything
	// else (Client.java:5089 @32f3062).
	c.MessageBox("Starting up", 20)
	if signlink.SunJava {
		c.MinDel = 5
	}

	// Java 244 load() starts no MIDI worker and requests no scape_main jingle;
	// its only MIDI is the OnDemand archive-2 request further down
	// (Client.java:1601-1603). The 225-era block that lived here was removed.

	if AlreadyStarted {
		c.ErrorStarted = true
		return
	}

	AlreadyStarted = true
	entity.App = c // Java: ClientLocAnim.app

	// Java host allowlist (deob/client.java:5962-5987): the applet set
	// errorHost (refusing to load) unless getCodeBase().getHost() ended in
	// jagex.com / runescape.com / a few 192.168.1.x dev IPs / 127.0.0.1.
	//
	// Intentionally NOT enforced in this standalone Go port: there is no
	// browser codebase host to validate, and the optional [host] CLI arg — plus
	// the ws://|wss:// WebSocket transport — exist precisely to point the client
	// at an operator-chosen server, which the allowlist would otherwise reject
	// (the source of the ErrorHost screen for any non-loopback host). Go-original
	// deviation; c.ErrorHost and DrawError's handling of it are left in place but
	// are no longer triggered here.

	// Java: try { ... } catch (Exception) { this.errorLoading = true; } —
	// wraps the entire archive-load / scene-init body below (client.java
	// 5990-6222). Recovering from a panic mirrors Java's swallow-and-flag
	// behavior so GameShell.Update can paint the error screen instead of
	// crashing.
	defer func() {
		if r := recover(); r != nil {
			// Go-side ops diagnostic (not in Java, which swallows silently):
			// a panic escaping to this recover is always a porting defect, so
			// print the stack to make the failing unpack stage identifiable.
			log.Printf("client: Client.Load panic: %v\n%s", r, debug.Stack())
			c.ErrorLoading = true
		}
	}()
	// Open the shared main_file_cache store before any archive load, mirroring
	// Java maininit, which creates fileStreams[0..4] (sharing signlink.cache_dat)
	// before getJagChecksums/getJagFile (Client.java:5131-5137 @32f3062). Index 0
	// then backs the startup archives (GetJagFile -> archiveCacheLoad/Save) and
	// indices 1-4 back OnDemand below. nil (open failure, or always on the
	// browser) degrades to fetch-only, exactly as Java tolerates a null
	// signlink.cache_dat.
	c.Cache = newOnDemandCache()

	// 274 splits the checksum fetch out of load() into getJagChecksums()
	// with a rewritten body (call site: Client.java:5137 @32f3062).
	c.GetJagChecksums()

	c.Title = c.GetJagFile("title screen", 1, c.JagChecksum[1], "title", 25)
	// Java: Client.java:5139-5142 @32f3062 — 274 renames the font archive
	// entries p11/p12/b12/q8 → *_full and the ctor gains the "wide" bool
	// (true only for q8, selecting the 'I' space advance; see NewPixFont).
	// The Java trailing (byte) 0 is an unread obfuscation dummy, not ported.
	c.P11 = pixfont.NewPixFont(c.Title, false, "p11_full")
	c.P12 = pixfont.NewPixFont(c.Title, false, "p12_full")
	c.B12 = pixfont.NewPixFont(c.Title, false, "b12_full")
	c.Q8 = pixfont.NewPixFont(c.Title, true, "q8_full")

	c.LoadTitleBackground()
	c.LoadTitleImages()

	jagConfig := c.GetJagFile("config", 2, c.JagChecksum[2], "config", 30)
	jagInterface := c.GetJagFile("interface", 3, c.JagChecksum[3], "interface", 35)
	jagMedia := c.GetJagFile("2d graphics", 4, c.JagChecksum[4], "media", 40)
	jagTextures := c.GetJagFile("textures", 6, c.JagChecksum[6], "textures", 45)
	jagWordEnc := c.GetJagFile("chat system", 7, c.JagChecksum[7], "wordenc", 50)
	jagSounds := c.GetJagFile("sound effects", 8, c.JagChecksum[8], "sounds", 55)

	c.LevelTileFlags = make([][][]int8, 4)
	for level := range c.LevelTileFlags {
		c.LevelTileFlags[level] = make([][]int8, 104)
		for x := range c.LevelTileFlags[level] {
			c.LevelTileFlags[level][x] = make([]int8, 104)
		}
	}

	c.LevelHeightMap = make([][][]int, 4)
	for level := range c.LevelHeightMap {
		c.LevelHeightMap[level] = make([][]int, 105)
		for x := range c.LevelHeightMap[level] {
			c.LevelHeightMap[level][x] = make([]int, 105)
		}
	}

	c.Scene = world.NewWorld(c.LevelHeightMap, 104, 4, 104)
	for i := range 4 {
		c.LevelCollisionMap[i] = dash3d.NewCollisionMap(104, 104)
	}

	c.ImageMinimap = pix32.NewPix321(512, 512)

	jagVersionList := c.GetJagFile("update list", 5, c.JagChecksum[5], "versionlist", 60)

	c.MessageBox("Connecting to update server", 60)
	// Java: rev-244 replaces the 225 bulk model/anim archives with an on-demand
	// versionlist + per-id blobs. The OnDemand is created here and the model/anim
	// index tables are sized from it; the actual blobs are faulted in at runtime
	// by the request loops.
	//
	// OnDemand shares the same main_file_cache store opened above (c.Cache); it
	// uses indices 1-4 (archive+1) for models/anims/midi/maps while GetJagFile
	// uses index 0. A non-nil cache enables disk persistence and the background
	// prefetch path ("Loading extra files"); a nil cache degrades to fetch-only,
	// exactly as Java tolerates a null signlink.cache_dat. Java: maininit creates
	// fileStreams[] then passes the client to onDemand.init.
	c.OnDemand = ondemand.New(jagVersionList, onDemandApp{c}, c.Cache)
	animframe.Init(c.OnDemand.GetAnimCount())
	model.Init(c.OnDemand.GetFileCount(0), c.OnDemand)

	// Boot on-demand request loops: MIDI, animations, flagged models, maps.
	// Java: Client.load (Client.java:5165-5250 @32f3062). Java polls each
	// wait loop at Thread.sleep(100) while the OnDemand worker thread pumps
	// every 20 ms (50 ms while it has a cache and no prefetch priority —
	// Run() skips calls itself to keep that slower cadence); here Run() is
	// driven inside OnDemandLoop() on this goroutine (no worker), so each
	// wait loop sleeps the WORKER's 20 ms cadence — the socket transport's
	// resend/keepalive/teardown counters (50/500/750 passes) assume at
	// least 20 ms per Run(). A bare loop would spin packetCycle past 750 in
	// microseconds and churn connections forever.

	if !LowMemory {
		// Java: Client.java:5165-5171 @32f3062 — 274 flips midiFading
		// false→true (the boot song fades in) and NEW: parses applet param
		// "music" into midiSong (parseInt(null) throws → caught → stays 0).
		// GetParameter is intentionally not ported (Go client takes config
		// from CLI args), which is exactly Java's no-param default of 0.
		c.MidiSong = 0
		c.MidiFading = true
		c.OnDemand.Request(2, c.MidiSong)
		for c.OnDemand.Remaining() > 0 {
			time.Sleep(20 * time.Millisecond) // Java: Thread.sleep(100L) poll (Client.java:5175/5196/5220/5246 @32f3062); 20 ms = the worker cadence, see above
			c.OnDemandLoop()
			// NEW in 274 (Client.java:5178-5181 @32f3062): bounded
			// transport failure escapes to the load-error screen instead
			// of waiting forever. Only this and the animations loop carry
			// the guard; the models/maps loops stay bare, as in Java.
			if c.OnDemand.FailCount > 3 {
				c.ShowLoadError("ondemand")
				return // Java shape; unreachable (ShowLoadError hangs)
			}
		}
	}

	c.MessageBox("Requesting animations", 65)
	animCount := c.OnDemand.GetFileCount(1)
	for i := range animCount {
		c.OnDemand.Request(1, i)
	}
	for c.OnDemand.Remaining() > 0 {
		time.Sleep(20 * time.Millisecond) // Java: Thread.sleep(100L) poll (Client.java:5175/5196/5220/5246 @32f3062); 20 ms = the worker cadence, see above
		progress := animCount - c.OnDemand.Remaining()
		if progress > 0 {
			c.MessageBox("Loading animations - "+strconv.Itoa(progress*100/animCount)+"%", 65)
		}
		c.OnDemandLoop()
		// NEW in 274 (Client.java:5199-5202 @32f3062).
		if c.OnDemand.FailCount > 3 {
			c.ShowLoadError("ondemand")
			return // Java shape; unreachable (ShowLoadError hangs)
		}
	}

	c.MessageBox("Requesting models", 70)
	modelCount := c.OnDemand.GetFileCount(0)
	for i := range modelCount {
		if c.OnDemand.GetModelFlags(i)&0x1 != 0 {
			c.OnDemand.Request(0, i)
		}
	}
	modelPrefetch := c.OnDemand.Remaining()
	for c.OnDemand.Remaining() > 0 {
		time.Sleep(20 * time.Millisecond) // Java: Thread.sleep(100L) poll (Client.java:5175/5196/5220/5246 @32f3062); 20 ms = the worker cadence, see above
		progress := modelPrefetch - c.OnDemand.Remaining()
		if progress > 0 {
			c.MessageBox("Loading models - "+strconv.Itoa(progress*100/modelPrefetch)+"%", 70)
		}
		c.OnDemandLoop()
	}

	// Boot map prefetch block.
	// Java: Client.load (Client.java:1662-1690), gated if (fileStreams[0] != null).
	// Client-TS: load (Client.ts:677-704).
	if c.OnDemand.HasCache() {
		c.MessageBox("Requesting maps", 75)
		// tutorial-island + Lumbridge spawn regions
		c.OnDemand.Request(3, c.OnDemand.GetMapFile(48, 47, 0))
		c.OnDemand.Request(3, c.OnDemand.GetMapFile(48, 47, 1))
		c.OnDemand.Request(3, c.OnDemand.GetMapFile(48, 48, 0))
		c.OnDemand.Request(3, c.OnDemand.GetMapFile(48, 48, 1))
		c.OnDemand.Request(3, c.OnDemand.GetMapFile(48, 49, 0))
		c.OnDemand.Request(3, c.OnDemand.GetMapFile(48, 49, 1))
		c.OnDemand.Request(3, c.OnDemand.GetMapFile(47, 47, 0))
		c.OnDemand.Request(3, c.OnDemand.GetMapFile(47, 47, 1))
		c.OnDemand.Request(3, c.OnDemand.GetMapFile(47, 48, 0))
		c.OnDemand.Request(3, c.OnDemand.GetMapFile(47, 48, 1))
		c.OnDemand.Request(3, c.OnDemand.GetMapFile(148, 48, 0))
		c.OnDemand.Request(3, c.OnDemand.GetMapFile(148, 48, 1))
		mapPrefetch := c.OnDemand.Remaining()
		for c.OnDemand.Remaining() > 0 {
			time.Sleep(20 * time.Millisecond) // Java: Thread.sleep(100L) poll (Client.java:5175/5196/5220/5246 @32f3062); 20 ms = the worker cadence, see above
			progress := mapPrefetch - c.OnDemand.Remaining()
			if progress > 0 {
				c.MessageBox("Loading maps - "+strconv.Itoa(progress*100/mapPrefetch)+"%", 75)
			}
			c.OnDemandLoop()
		}
	}

	// Background model-priority prefetch.
	// Java: Client.load (Client.java:1698–1736).
	// Client-TS: load (Client.ts:706–745).
	// With a disk cache present these calls populate priorities/topPriority and
	// drive the "Loading extra files" prefetch; with a nil cache (browser, or an
	// unopenable store) PrefetchPriority is a no-op, matching Java's
	// fileStreams[0] == null guard.
	modelCount2 := c.OnDemand.GetFileCount(0)
	for i := range modelCount2 {
		flags := c.OnDemand.GetModelFlags(i)
		var priority int8 // Java: byte var25 (Client.java:5254 @32f3062)
		if flags&0x8 != 0 {
			priority = 10
		} else if flags&0x20 != 0 {
			priority = 9
		} else if flags&0x10 != 0 {
			priority = 8
		} else if flags&0x40 != 0 {
			priority = 7
		} else if flags&0x80 != 0 {
			priority = 6
		} else if flags&0x2 != 0 {
			priority = 5
		} else if flags&0x4 != 0 {
			priority = 4
		}
		if flags&0x1 != 0 {
			priority = 3
		}
		if priority != 0 {
			c.OnDemand.PrefetchPriority(0, i, priority)
		}
	}
	// Java: Client.load (Client.java:1728).
	c.OnDemand.PrefetchMaps(MembersWorld)
	if !LowMemory {
		midiCount := c.OnDemand.GetFileCount(2)
		for i := 1; i < midiCount; i++ {
			if c.OnDemand.ShouldPrefetchMidi(i) {
				c.OnDemand.PrefetchPriority(2, i, 1)
			}
		}
	}

	c.MessageBox("Unpacking media", 80)

	c.ImageInvback = pix8.NewPix8(jagMedia, "invback", 0)
	c.ImageChatback = pix8.NewPix8(jagMedia, "chatback", 0)
	c.ImageMapback = pix8.NewPix8(jagMedia, "mapback", 0)

	c.ImageBackbase1 = pix8.NewPix8(jagMedia, "backbase1", 0)
	c.ImageBackbase2 = pix8.NewPix8(jagMedia, "backbase2", 0)
	c.ImageBackhmid1 = pix8.NewPix8(jagMedia, "backhmid1", 0)

	for i := range 13 {
		c.ImageSideIcons[i] = pix8.NewPix8(jagMedia, "sideicons", i)
	}

	c.ImageCompass = pix32.NewPix323(jagMedia, "compass", 0)

	// Java: Client.java:1755-1756 — mapedge is new in 244 (the minimap
	// hint-arrow edge sprite); drawn rotated at the minimap rim by
	// MinimapDrawArrow from MinimapDraw's hint-arrow block.
	c.ImageMapedge = pix32.NewPix323(jagMedia, "mapedge", 0)
	c.ImageMapedge.Trim()

	// Java: load() wraps the mapscene loop in its own try { ... } catch (Exception) {}
	// so a media archive with fewer than 100 mapscene sprites leaves the missing
	// entries nil and lets the rest of load() continue (Client.java:5299-5304
	// @32f3062; 274 raises the bound 50→100).
	func() {
		defer RecoverPanic()
		for i := range 100 {
			c.ImageMapscene[i] = pix8.NewPix8(jagMedia, "mapscene", i)
		}
	}()

	// Java: same per-loop try/catch for mapfunction (Client.java:5305-5310
	// @32f3062; 274 raises the bound 50→100).
	func() {
		defer RecoverPanic()
		for i := range 100 {
			c.ImageMapFunction[i] = pix32.NewPix323(jagMedia, "mapfunction", i)
		}
	}()

	func() {
		defer func() {
			if err := recover(); err != nil {
				// Java: catch (Exception var30) { System.out.println("hitmarks error: " + var30); }
				// (the only one of the four sprite loops that prints a diagnostic).
				fmt.Println("hitmarks error: " + fmt.Sprint(err))
			}
		}()
		for i := range 20 {
			c.ImageHitmarks[i] = pix32.NewPix323(jagMedia, "hitmarks", i)
		}
	}()

	func() {
		defer RecoverPanic()
		for i := range 20 {
			c.ImageHeadIcons[i] = pix32.NewPix323(jagMedia, "headicons", i)
		}
	}()

	// Java: Client.java:1786-1787 — 244 replaces 225's single "mapflag"
	// sprite with "mapmarker" 0 (destination flag) and 1 (hint arrow); the
	// 244 media archive has no "mapflag" member.
	c.ImageMapmarker0 = pix32.NewPix323(jagMedia, "mapmarker", 0)
	c.ImageMapmarker1 = pix32.NewPix323(jagMedia, "mapmarker", 1)

	for i := range 8 {
		c.ImageCrosses[i] = pix32.NewPix323(jagMedia, "cross", i)
	}

	c.ImageMapdot0 = pix32.NewPix323(jagMedia, "mapdots", 0)
	c.ImageMapdot1 = pix32.NewPix323(jagMedia, "mapdots", 1)
	c.ImageMapdot2 = pix32.NewPix323(jagMedia, "mapdots", 2)
	c.ImageMapdot3 = pix32.NewPix323(jagMedia, "mapdots", 3)

	c.ImageScrollbar0 = pix8.NewPix8(jagMedia, "scrollbar", 0)
	c.ImageScrollbar1 = pix8.NewPix8(jagMedia, "scrollbar", 1)

	c.ImageRedstone1 = pix8.NewPix8(jagMedia, "redstone1", 0)
	c.ImageRedstone2 = pix8.NewPix8(jagMedia, "redstone2", 0)
	c.ImageRedstone3 = pix8.NewPix8(jagMedia, "redstone3", 0)

	c.ImageRedstone1h = pix8.NewPix8(jagMedia, "redstone1", 0)
	c.ImageRedstone1h.HFlip()

	c.ImageRedstone2h = pix8.NewPix8(jagMedia, "redstone2", 0)
	c.ImageRedstone2h.HFlip()

	c.ImageRedstone1v = pix8.NewPix8(jagMedia, "redstone1", 0)
	c.ImageRedstone1v.VFlip()

	c.ImageRedstone2v = pix8.NewPix8(jagMedia, "redstone2", 0)
	c.ImageRedstone2v.VFlip()

	c.ImageRedstone3v = pix8.NewPix8(jagMedia, "redstone3", 0)
	c.ImageRedstone3v.VFlip()

	c.ImageRedstone1hv = pix8.NewPix8(jagMedia, "redstone1", 0)
	c.ImageRedstone1hv.HFlip()
	c.ImageRedstone1hv.VFlip()

	c.ImageRedstone2hv = pix8.NewPix8(jagMedia, "redstone2", 0)
	c.ImageRedstone2hv.HFlip()
	c.ImageRedstone2hv.VFlip()

	// Java: Client.java:1828-1830 — mod/admin chat-crown sprites (new in
	// 244), consumed by the @cr1@/@cr2@ rendering in DrawChatback and
	// DrawPrivateMessages.
	for i := range 2 {
		c.ImageModIcons[i] = pix8.NewPix8(jagMedia, "mod_icons", i)
	}

	backleft1 := pix32.NewPix323(jagMedia, "backleft1", 0)
	c.AreaBackleft1 = pixmap.NewPixMap(backleft1.Wi, backleft1.Hi)
	backleft1.QuickPlotSprite(0, 0)

	backleft2 := pix32.NewPix323(jagMedia, "backleft2", 0)
	c.AreaBackleft2 = pixmap.NewPixMap(backleft2.Wi, backleft2.Hi)
	backleft2.QuickPlotSprite(0, 0)

	backright1 := pix32.NewPix323(jagMedia, "backright1", 0)
	c.AreaBackright1 = pixmap.NewPixMap(backright1.Wi, backright1.Hi)
	backright1.QuickPlotSprite(0, 0)

	backright2 := pix32.NewPix323(jagMedia, "backright2", 0)
	c.AreaBackright2 = pixmap.NewPixMap(backright2.Wi, backright2.Hi)
	backright2.QuickPlotSprite(0, 0)

	backtop1 := pix32.NewPix323(jagMedia, "backtop1", 0)
	c.AreaBacktop1 = pixmap.NewPixMap(backtop1.Wi, backtop1.Hi)
	backtop1.QuickPlotSprite(0, 0)

	// Java: 244 drops 225's backtop2/areaBacktop2 entirely (Client.java:1849
	// loads only backtop1; the 244 media archive has no "backtop2" member).

	backvmid1 := pix32.NewPix323(jagMedia, "backvmid1", 0)
	c.AreaBackvmid1 = pixmap.NewPixMap(backvmid1.Wi, backvmid1.Hi)
	backvmid1.QuickPlotSprite(0, 0)

	backvmid2 := pix32.NewPix323(jagMedia, "backvmid2", 0)
	c.AreaBackvmid2 = pixmap.NewPixMap(backvmid2.Wi, backvmid2.Hi)
	backvmid2.QuickPlotSprite(0, 0)

	backvmid3 := pix32.NewPix323(jagMedia, "backvmid3", 0)
	c.AreaBackvmid3 = pixmap.NewPixMap(backvmid3.Wi, backvmid3.Hi)
	backvmid3.QuickPlotSprite(0, 0)

	backhmid2 := pix32.NewPix323(jagMedia, "backhmid2", 0)
	c.AreaBackhmid2 = pixmap.NewPixMap(backhmid2.Wi, backhmid2.Hi)
	backhmid2.QuickPlotSprite(0, 0)

	randomR := int(rand.Float64()*21.0) - 10
	randomG := int(rand.Float64()*21.0) - 10
	randomB := int(rand.Float64()*21.0) - 10
	random := int(rand.Float64()*41.0) - 20

	// Java: Client.java:5387-5394 @32f3062 — 274 raises the bound 50→100.
	for i := range 100 {
		if c.ImageMapFunction[i] != nil {
			c.ImageMapFunction[i].RGBAdjust(randomR+random, randomG+random, randomB+random)
		}
		if c.ImageMapscene[i] != nil {
			c.ImageMapscene[i].RGBAdjust(randomR+random, randomG+random, randomB+random)
		}
	}

	c.MessageBox("Unpacking textures", 83)
	pix3d.UnpackTextures(jagTextures)
	pix3d.InitColourTable(0.8)
	pix3d.InitPool(20)

	c.MessageBox("Unpacking config", 86)
	seqtype.Init(jagConfig)
	loctype.Init(jagConfig)
	flotype.Init(jagConfig)
	objtype.Init(jagConfig)
	npctype.Init(jagConfig)
	idktype.Init(jagConfig)
	spottype.Init(jagConfig)
	varptype.Init(jagConfig)
	varbittype.Init(jagConfig) // Java: VarBitType.unpack(var9) (Client.java:1800 @2e62978) — NEW in 254
	objtype.MembersWorld = MembersWorld
	if !LowMemory {
		c.MessageBox("Unpacking sounds", 90)
		var20 := jagSounds.Read("sounds.dat", nil)
		var21 := io.NewPacket(var20)
		jagfx.Init(var21) // Java: JagFX.init (274; was unpack ≤254)
	}
	c.MessageBox("Unpacking interfaces", 95)
	var48 := []*pixfont.PixFont{c.P11, c.P12, c.B12, c.Q8}
	// Java 274: IfType.init(data, media, fonts) (@32f3062) — param order
	// changed from 254's unpack(media, fonts, data).
	iftype.Init(jagInterface, jagMedia, var48)
	c.MessageBox("Preparing game engine", 100)
	// Java: Client.java:1917-1933 — compass mask. 244 narrows the scan width
	// to x < 34 (225 scanned 35 columns).
	for i := range 33 {
		var22 := 999
		var23 := 0
		for j := range 34 {
			if c.ImageMapback.Pixels[j+i*c.ImageMapback.Wi] == 0 {
				if var22 == 999 {
					var22 = j
				}
			} else if var22 != 999 {
				var23 = j
				break
			}
		}
		c.CompassMaskLineOffsets[i] = var22
		c.CompassMaskLineLengths[i] = var23 - var22
	}
	// Java: Client.java:1935-1952 — minimap mask. 244 moves the scan window
	// to rows 5..155 / cols 25..171 (225: rows 9..159 / cols 10..167) and
	// rebases offsets to -25 (225: -21), pairing with the (25,5) blit origin
	// in DrawMinimap. The 244 mapback sprite is 172x156: 225's row bound of
	// 160 read past its pixel buffer.
	for i := 5; i < 156; i++ {
		var23 := 999
		var24 := 0
		for j := 25; j < 172; j++ {
			if c.ImageMapback.Pixels[j+i*c.ImageMapback.Wi] == 0 && (j > 34 || i > 34) {
				if var23 == 999 {
					var23 = j
				}
			} else if var23 != 999 {
				var24 = j
				break
			}
		}
		c.MinimapMaskLineOffsets[i-5] = var23 - 25
		c.MinimapMaskLineLengths[i-5] = var24 - var23
	}
	pix3d.InitWH(96, 479)
	c.AreaChatbackOffsets = pix3d.LineOffset
	pix3d.InitWH(261, 190)
	c.AreaSidebarOffsets = pix3d.LineOffset
	pix3d.InitWH(334, 512)
	c.AreaViewportOffsets = pix3d.LineOffset
	var50 := make([]int, 9)
	for i := range 9 {
		var25 := i*32 + 128 + 15
		var26 := var25*3 + 600
		var27 := pix3d.SinTable[var25]
		var50[i] = (var26 * var27) >> 16
	}
	world.Init(var50, 800, 512, 334, 500)
	wordfilter.Unpack(jagWordEnc)
	// Java: Client.java:1859-1860 @2e62978 — NEW in 254: start the 50ms
	// mouse sampler (consumed by WS5 gameLoop telemetry).
	// startThread(mouseTracking, 10) → plain goroutine (priority not ported).
	c.MouseTracking = NewMouseTracking(c)
	go c.MouseTracking.Run()
}

func (c *Client) HandleInput() {
	if c.ObjDragArea != 0 {
		return
	}
	c.MenuOption[0] = "Cancel"
	c.MenuAction[0] = 1106
	c.MenuSize = 1
	c.HandlePrivateChatInput(c.MouseY)
	c.LastHoveredInterfaceID = 0
	// Java: handleInput hit regions + base origins (Client.java:3649-3682),
	// 244's 765x503 layout — viewport at (4,4), sidebar at (553,205), chat
	// at (17,357).
	if c.MouseX > 4 && c.MouseY > 4 && c.MouseX < 516 && c.MouseY < 338 {
		if c.MainLayerID == -1 {
			c.AddWorldOptions()
		} else {
			c.HandleComponentInput(c.MouseY, c.MouseX, 4, iftype.List[c.MainLayerID], 4, 0)
		}
	}
	if c.LastHoveredInterfaceID != c.ViewportHoveredInterfaceIndex {
		c.ViewportHoveredInterfaceIndex = c.LastHoveredInterfaceID
	}
	c.LastHoveredInterfaceID = 0
	if c.MouseX > 553 && c.MouseY > 205 && c.MouseX < 743 && c.MouseY < 466 {
		if c.SideLayerID != -1 {
			c.HandleComponentInput(c.MouseY, c.MouseX, 205, iftype.List[c.SideLayerID], 553, 0)
		} else if c.TabInterfaceID[c.SideTab] != -1 {
			c.HandleComponentInput(c.MouseY, c.MouseX, 205, iftype.List[c.TabInterfaceID[c.SideTab]], 553, 0)
		}
	}
	if c.LastHoveredInterfaceID != c.SidebarHoveredInterfaceIndex {
		c.RedrawSidebar = true
		c.SidebarHoveredInterfaceIndex = c.LastHoveredInterfaceID
	}
	c.LastHoveredInterfaceID = 0
	// Java: Client.java:3691-3697 @176a85f — 245.2 widens the chatback
	// hit-box to x<496 (interface input); plain chat rows stay re-guarded
	// to y<434 && x<426.
	if c.MouseX > 17 && c.MouseY > 357 && c.MouseX < 496 && c.MouseY < 453 {
		if c.ChatComId != -1 {
			c.HandleComponentInput(c.MouseY, c.MouseX, 357, iftype.List[c.ChatComId], 17, 0)
		} else if c.MouseY < 434 && c.MouseX < 426 { // Java: Client.java:3694 @176a85f — message rows only
			c.HandleChatMouseInput(c.MouseY - 357)
		}
	}
	if c.ChatComId != -1 && c.LastHoveredInterfaceID != c.ChatHoveredInterfaceIndex {
		c.RedrawChatback = true
		c.ChatHoveredInterfaceIndex = c.LastHoveredInterfaceID
	}
	var2 := false
	for !var2 {
		var2 = true
		for i := range c.MenuSize - 1 {
			if c.MenuAction[i] < 1000 && c.MenuAction[i+1] > 1000 {
				var4 := c.MenuOption[i]
				c.MenuOption[i] = c.MenuOption[i+1]
				c.MenuOption[i+1] = var4
				var5 := c.MenuAction[i]
				c.MenuAction[i] = c.MenuAction[i+1]
				c.MenuAction[i+1] = var5
				var7 := c.MenuParamB[i]
				c.MenuParamB[i] = c.MenuParamB[i+1]
				c.MenuParamB[i+1] = var7
				var8 := c.MenuParamC[i]
				c.MenuParamC[i] = c.MenuParamC[i+1]
				c.MenuParamC[i+1] = var8
				var9 := c.MenuParamA[i]
				c.MenuParamA[i] = c.MenuParamA[i+1]
				c.MenuParamA[i+1] = var9
				var2 = false
			}
		}
	}
}

func (c *Client) ClearCaches() {
	loctype.ModelCacheStatic.Clear()
	loctype.ModelCacheDynamic.Clear()
	npctype.ModelCache.Clear()
	objtype.ModelCache.Clear()
	objtype.SpriteCache.Clear()
	playerentity.ModelCache.Clear()
	spottype.ModelCache.Clear()
}

// OtherOverlays draws the viewport-anchored overlays: private messages,
// click crosses, viewport interfaces, menus/tooltips, the multizone icon,
// and the system-update countdown. Java: otherOverlays
// (Client.java:5945-5988 @2e62978; was 245.2 draw3DEntityElements — 254
// removed the field1504 yellow-flash overlay [gone since WS1 with
// VIEWPORT_FLASH] and the wilderness/arena HUD).
func (c *Client) OtherOverlays() {
	c.DrawPrivateMessages()
	if c.CrossMode == 1 {
		c.ImageCrosses[c.CrossCycle/100].PlotSprite(c.CrossY-8-4, c.CrossX-8-4)
	}
	if c.CrossMode == 2 {
		c.ImageCrosses[c.CrossCycle/100+4].PlotSprite(c.CrossY-8-4, c.CrossX-8-4)
		// Java: field1511 (Client.java:5952-5957 @2e62978) — 254 CYCLELOGIC5
		// fires from the red-cross (interact) branch only.
		CycleLogic5++
		if CycleLogic5 > 57 {
			CycleLogic5 = 0
			c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_CYCLELOGIC5) // Java: pIsaac(100) Client.java:5956
		}
	}
	// Java: Client.java:6555-6558 (new in 244) — the viewport overlay
	// interface (IF_OPENOVERLAY) renders before the main viewport interface.
	if c.MainOverlayLayerID != -1 {
		c.UpdateInterfaceAnimation(c.MainOverlayLayerID, c.SceneDelta)
		c.DrawInterface(0, 0, iftype.List[c.MainOverlayLayerID], 0)
	}
	if c.MainLayerID != -1 {
		c.UpdateInterfaceAnimation(c.MainLayerID, c.SceneDelta)
		c.DrawInterface(0, 0, iftype.List[c.MainLayerID], 0)
	}
	c.GetSpecialArea()
	if !c.MenuVisible {
		c.HandleInput()
		c.DrawTooltip()
	} else if c.MenuArea == 0 {
		c.DrawMenu()
	}
	// Java: Client.java:5974-5976 @2e62978 — with the wilderness/arena HUD
	// gone, the multizone icon always sits at its lower slot (472,296); the
	// (472,258) raised variant was 245.2-only.
	if c.InMultizone == 1 {
		c.ImageHeadIcons[1].PlotSprite(296, 472)
	}
	if c.SystemUpdateTimer == 0 {
		return
	}
	var2 := c.SystemUpdateTimer / 50
	var3 := var2 / 60
	var2 %= 60
	if var2 < 10 {
		c.P12.DrawString(4, 329, 0xFFFF00, "System update in: "+strconv.Itoa(var3)+":0"+strconv.Itoa(var2))
	} else {
		c.P12.DrawString(4, 329, 0xFFFF00, "System update in: "+strconv.Itoa(var3)+":"+strconv.Itoa(var2))
	}
}

func (c *Client) UpdateOrbitCamera() {
	// Java: Client.java:4476-4480 — the catch reports camera state via
	// signlink.reporterror then rethrows RuntimeException("eek").
	defer func() {
		if r := recover(); r != nil {
			signlink.ReportErrorFunc("glfc_ex " + strconv.Itoa(c.LocalPlayer.X) + "," + strconv.Itoa(c.LocalPlayer.Z) + "," + strconv.Itoa(c.OrbitCameraX) + "," + strconv.Itoa(c.OrbitCameraZ) + "," + strconv.Itoa(c.SceneCenterZoneX) + "," + strconv.Itoa(c.SceneCenterZoneZ) + "," + strconv.Itoa(c.SceneBaseTileX) + "," + strconv.Itoa(c.SceneBaseTileZ))
			panic("eek")
		}
	}()
	var2 := c.LocalPlayer.X + c.CameraAnticheatOffsetX
	var3 := c.LocalPlayer.Z + c.CameraAnticheatOffsetZ
	if c.OrbitCameraX-var2 < -500 || c.OrbitCameraX-var2 > 500 || c.OrbitCameraZ-var3 < -500 || c.OrbitCameraZ-var3 > 500 {
		c.OrbitCameraX = var2
		c.OrbitCameraZ = var3
	}
	if c.OrbitCameraX != var2 {
		c.OrbitCameraX += (var2 - c.OrbitCameraX) / 16
	}
	if c.OrbitCameraZ != var3 {
		c.OrbitCameraZ += (var3 - c.OrbitCameraZ) / 16
	}
	if c.KeyHeld[1] == 1 {
		c.OrbitCameraYawVelocity += (-24 - c.OrbitCameraYawVelocity) / 2
	} else if c.KeyHeld[2] == 1 {
		c.OrbitCameraYawVelocity += (24 - c.OrbitCameraYawVelocity) / 2
	} else {
		c.OrbitCameraYawVelocity /= 2
	}
	if c.KeyHeld[3] == 1 {
		c.OrbitCameraPitchVelocity += (12 - c.OrbitCameraPitchVelocity) / 2
	} else if c.KeyHeld[4] == 1 {
		c.OrbitCameraPitchVelocity += (-12 - c.OrbitCameraPitchVelocity) / 2
	} else {
		c.OrbitCameraPitchVelocity /= 2
	}
	c.OrbitCameraYaw = (c.OrbitCameraYaw + c.OrbitCameraYawVelocity/2) & 0x7FF
	c.OrbitCameraPitch += c.OrbitCameraPitchVelocity / 2
	if c.OrbitCameraPitch < 128 {
		c.OrbitCameraPitch = 128
	}
	if c.OrbitCameraPitch > 383 {
		c.OrbitCameraPitch = 383
	}
	var4 := c.OrbitCameraX >> 7
	var5 := c.OrbitCameraZ >> 7
	var6 := c.GetHeightMapY(c.CurrentLevel, c.OrbitCameraX, c.OrbitCameraZ)
	var7 := 0
	if var4 > 3 && var5 > 3 && var4 < 100 && var5 < 100 {
		for i := var4 - 4; i <= var4+4; i++ {
			for j := var5 - 4; j <= var5+4; j++ {
				var10 := c.CurrentLevel
				if var10 < 3 && c.LevelTileFlags[1][i][j]&0x2 == 2 {
					var10++
				}
				var11 := var6 - c.LevelHeightMap[var10][i][j]
				if var11 > var7 {
					var7 = var11
				}
			}
		}
	}
	var8 := var7 * 192
	var8 = min(var8, 98048)
	var8 = max(var8, 32768)
	if var8 > c.CameraPitchClamp {
		c.CameraPitchClamp += (var8 - c.CameraPitchClamp) / 24
	} else if var8 < c.CameraPitchClamp {
		c.CameraPitchClamp += (var8 - c.CameraPitchClamp) / 80
	}
}

// Java: addProjectiles (Client.java:5474-5529 @2e62978; was pushProjectiles).
// javaD2I converts a double the way Java's (int) cast does (JLS 5.1.3): NaN
// becomes 0 and values beyond the int range saturate. Go's own conversion
// is implementation-defined in both cases (NaN is math.MinInt64 on amd64).
func javaD2I(f float64) int {
	switch {
	case math.IsNaN(f):
		return 0
	case f >= math.MaxInt32:
		return math.MaxInt32
	case f <= math.MinInt32:
		return math.MinInt32
	}
	return int(f)
}

func (c *Client) AddProjectiles() {
	for var2 := c.Projectiles.Head(); var2 != nil; var2 = c.Projectiles.Next() {
		v := var2.Value
		if v.Level != c.CurrentLevel || clientextras.LoopCycle > v.LastCycle {
			var2.Unlink()
		} else if clientextras.LoopCycle >= v.StartCycle {
			if v.Target > 0 {
				var3 := c.NPCs[v.Target-1]
				// Java: Client.java:6040 also requires the target to be on-grid
				// (x/z in [0,13312)) before homing on it.
				if var3 != nil && var3.X >= 0 && var3.X < 13312 && var3.Z >= 0 && var3.Z < 13312 {
					v.UpdateVelocity(c.GetHeightMapY(v.Level, var3.X, var3.Z)-v.OffsetY, var3.Z, var3.X, clientextras.LoopCycle)
				}
			}
			if v.Target < 0 {
				var4 := -v.Target - 1
				var var5 *playerentity.ClientPlayer
				if var4 == c.LocalPID {
					var5 = c.LocalPlayer
				} else {
					var5 = c.Players[var4]
				}
				// Java: Client.java:6054 — same on-grid guard for the player branch.
				if var5 != nil && var5.X >= 0 && var5.X < 13312 && var5.Z >= 0 && var5.Z < 13312 {
					v.UpdateVelocity(c.GetHeightMapY(v.Level, var5.X, var5.Z)-v.OffsetY, var5.Z, var5.X, clientextras.LoopCycle)
				}
			}
			v.Update(c.SceneDelta)
			// Java: (int) var2.y, (int) var2.x, (int) var2.z (Client.java:4015
			// @32f3062). A projectile aimed at its own source point has NaN
			// coordinates, which Java's cast turns into 0.
			c.Scene.AddTemporary1(javaD2I(v.Z), 60, v.Yaw, javaD2I(v.X), -1, false, v, javaD2I(v.Y), c.CurrentLevel)
		}
	}
	// Java: field1294 (Client.java:5501-5527 @2e62978) — 254 CYCLELOGIC1
	// tail with a randomized junk payload, length backpatched via psize1.
	CycleLogic1++
	if CycleLogic1 > 1174 {
		CycleLogic1 = 0
		c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_CYCLELOGIC1) // Java: pIsaac(51) Client.java:5505
		c.Out.P1(0)
		var7 := c.Out.Pos
		if int(rand.Float64()*2.0) == 0 {
			c.Out.P2(11499)
		}
		c.Out.P2(10548)
		if int(rand.Float64()*2.0) == 0 {
			c.Out.P1(139)
		}
		if int(rand.Float64()*2.0) == 0 {
			c.Out.P1(94)
		}
		c.Out.P2(51693)
		c.Out.P1(16)
		c.Out.P2(15036)
		if int(rand.Float64()*2.0) == 0 {
			c.Out.P1(65)
		}
		c.Out.P1(int(rand.Float64() * 256.0))
		c.Out.P2(22990)
		c.Out.PSize1(c.Out.Pos - var7)
	}
}

func (c *Client) RefreshFunc() {
	c.RedrawFrame = true
}

// Java: drawMinimapArrow (Client.java:12056-12080) — new in 244: when the
// hint target is moderately far away (65..300 map units) the imageMapedge
// arrow is drawn rotated at the minimap rim pointing toward it; nearer or
// very distant targets fall back to the plain on-minimap marker.
func (c *Client) MinimapDrawArrow(dx int, dy int, image *pix32.Pix32) {
	distance := dx*dx + dy*dy
	if distance <= 4225 || distance >= 90000 {
		// Go MinimapDrawDot keeps the 225-deob arg order (dy, image, dx).
		c.MinimapDrawDot(dy, image, dx)
		return
	}

	angle := (c.OrbitCameraYaw + c.MinimapAnticheatAngle) & 0x7FF
	sinAngle := model.Sin[angle]
	cosAngle := model.Cos[angle]
	sinAngle = sinAngle * 256 / (c.MinimapZoom + 256)
	cosAngle = cosAngle * 256 / (c.MinimapZoom + 256)

	var11 := (dx*cosAngle + dy*sinAngle) >> 16
	var12 := (dy*cosAngle - dx*sinAngle) >> 16

	var13 := math.Atan2(float64(var11), float64(var12))
	var15 := int(math.Sin(var13) * 63.0)
	var16 := int(math.Cos(var13) * 57.0)

	c.ImageMapedge.RotatePlotSprite(83-var16-20, var13, 256, 15, 15, 20, 20, var15+94+4-10)
}

// Java: drawOnMinimap (Client.java:12083-12108). 244 shifts the plot origin
// by (+4,-4) versus 225, pairing with the (25,5) minimap mask/blit origin.
func (c *Client) MinimapDrawDot(arg0 int, arg2 *pix32.Pix32, arg3 int) {
	var5 := (c.OrbitCameraYaw + c.MinimapAnticheatAngle) & 0x7FF
	var6 := arg3*arg3 + arg0*arg0
	if var6 > 6400 {
		return
	}
	var7 := model.Sin[var5]
	var8 := model.Cos[var5]
	var11 := var7 * 256 / (c.MinimapZoom + 256)
	var12 := var8 * 256 / (c.MinimapZoom + 256)
	var9 := (arg0*var11 + arg3*var12) >> 16
	var10 := (arg0*var12 - arg3*var11) >> 16
	if var6 > 2500 {
		arg2.ScanlinePlotSprite(c.ImageMapback, 83-var10-arg2.OHi/2-4, var9+94-arg2.OWi/2+4)
	} else {
		arg2.PlotSprite(83-var10-arg2.OHi/2-4, var9+94-arg2.OWi/2+4)
	}
}

func (c *Client) Mix(arg0, arg1, arg2 int) int {
	var5 := 256 - arg1
	return ((((arg0&0xFF00FF)*var5 + (arg2&0xFF00FF)*arg1) & 0xFF00FF00) + (((arg0&0xFF00)*var5 + (arg2&0xFF00)*arg1) & 0xFF0000)) >> 8
}

func (c *Client) GetIntString(arg0 int) string {
	if arg0 < 999999999 {
		return strconv.Itoa(arg0)
	}
	return "*"
}

func (c *Client) ProjectFromGround1(arg0 int, arg2 *entity.ClientEntity) {
	c.ProjectFromGround2(arg2.Z, arg2.X, arg0)
}

func (c *Client) ProjectFromGround2(arg0, arg1, arg3 int) {
	if arg1 < 128 || arg0 < 128 || arg1 > 13056 || arg0 > 13056 {
		c.ProjectX = -1
		c.ProjectY = -1
		return
	}
	var5 := c.GetHeightMapY(c.CurrentLevel, arg1, arg0) - arg3
	var13 := arg1 - c.CameraX
	var14 := var5 - c.CameraY
	var11 := arg0 - c.CameraZ
	var6 := model.Sin[c.CameraPitch]
	var7 := model.Cos[c.CameraPitch]
	var8 := model.Sin[c.CameraYaw]
	var9 := model.Cos[c.CameraYaw]
	var10 := (var11*var8 + var13*var9) >> 16
	var12 := (var11*var9 - var13*var8) >> 16
	var13 = var10
	var10 = (var14*var7 - var12*var6) >> 16
	var11 = (var14*var6 + var12*var7) >> 16
	if var11 >= 50 {
		c.ProjectX = pix3d.CenterW3D + (var13<<9)/var11
		c.ProjectY = pix3d.CenterH3D + (var10<<9)/var11
	} else {
		c.ProjectX = -1
		c.ProjectY = -1
	}
}

func (c *Client) InteractWithLoc(arg0, arg1, arg2, arg3 int) bool {
	var6 := (arg3 >> 14) & 0x7FFF
	var7 := c.Scene.GetInfo(c.CurrentLevel, arg1, arg2, arg3)
	if var7 == -1 {
		return false
	}
	var8 := var7 & 0x1F
	var9 := (var7 >> 6) & 0x3
	// Java: field1285 (Client.java:6266-6288 @2e62978) — 254 CYCLELOGIC2
	// with a randomized junk payload, length backpatched via psize1.
	CycleLogic2++
	if CycleLogic2 > 1086 {
		CycleLogic2 = 0
		c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_CYCLELOGIC2) // Java: pIsaac(225) Client.java:6270
		c.Out.P1(0)
		var10 := c.Out.Pos
		if int(rand.Float64()*2.0) == 0 {
			c.Out.P2(16791)
		}
		c.Out.P1(254)
		c.Out.P2(int(rand.Float64() * 65536.0))
		c.Out.P2(16128)
		c.Out.P2(52610)
		c.Out.P2(int(rand.Float64() * 65536.0))
		c.Out.P2(55420)
		if int(rand.Float64()*2.0) == 0 {
			c.Out.P2(35025)
		}
		c.Out.P2(46628)
		c.Out.P1(int(rand.Float64() * 256.0))
		c.Out.PSize1(c.Out.Pos - var10)
	}
	if var8 == 10 || var8 == 11 || var8 == 22 {
		var10 := loctype.List(var6)
		var11 := 0
		var12 := 0
		if var9 == 0 || var9 == 2 {
			var11 = var10.Width
			var12 = var10.Length
		} else {
			var11 = var10.Length
			var12 = var10.Width
		}
		var13 := var10.ForceApproach
		if var9 != 0 {
			var13 = ((var13 << var9) & 0xF) + (var13 >> (4 - var9))
		}
		c.TryMove(c.LocalPlayer.PathTileX[0], var11, false, arg1, c.LocalPlayer.PathTileZ[0], 2, var12, arg2, 0, 0, var13)
	} else {
		c.TryMove(c.LocalPlayer.PathTileX[0], 0, false, arg1, c.LocalPlayer.PathTileZ[0], 2, 0, arg2, var9, var8+1, 0)
	}
	c.CrossX = c.MouseClickX
	c.CrossY = c.MouseClickY
	c.CrossMode = 2
	c.CrossCycle = 0
	c.Out.P1Isaac(arg0)
	c.Out.P2(arg1 + c.SceneBaseTileX)
	c.Out.P2(arg2 + c.SceneBaseTileZ)
	c.Out.P2(var6)
	return true
}

func (c *Client) ShowContextMenu() {
	var2 := c.B12.StringWidthTag("Choose Option")
	for i := range c.MenuSize {
		var4 := c.B12.StringWidthTag(c.MenuOption[i])
		if var4 > var2 {
			var2 = var4
		}
	}
	var2 += 8
	var4 := c.MenuSize*15 + 21
	var5 := 0
	var6 := 0
	if c.MouseClickX > 4 && c.MouseClickY > 4 && c.MouseClickX < 516 && c.MouseClickY < 338 {
		var5 = c.MouseClickX - 4 - var2/2
		if var5+var2 > 512 {
			var5 = 512 - var2
		}
		if var5 < 0 {
			var5 = 0
		}
		var6 = c.MouseClickY - 4
		if var6+var4 > 334 {
			var6 = 334 - var4
		}
		if var6 < 0 {
			var6 = 0
		}
		c.MenuVisible = true
		c.MenuArea = 0
		c.MenuX = var5
		c.MenuY = var6
		c.MenuWidth = var2
		c.MenuHeight = c.MenuSize*15 + 22
	}
	if c.MouseClickX > 553 && c.MouseClickY > 205 && c.MouseClickX < 743 && c.MouseClickY < 466 {
		var5 = c.MouseClickX - 553 - var2/2
		if var5 < 0 {
			var5 = 0
		} else if var5+var2 > 190 {
			var5 = 190 - var2
		}
		var6 = c.MouseClickY - 205
		if var6 < 0 {
			var6 = 0
		} else if var6+var4 > 261 {
			var6 = 261 - var4
		}
		c.MenuVisible = true
		c.MenuArea = 1
		c.MenuX = var5
		c.MenuY = var6
		c.MenuWidth = var2
		c.MenuHeight = c.MenuSize*15 + 22
	}
	if c.MouseClickX <= 17 || c.MouseClickY <= 357 || c.MouseClickX >= 496 || c.MouseClickY >= 453 {
		return
	}
	var5 = c.MouseClickX - 17 - var2/2
	if var5 < 0 {
		var5 = 0
	} else if var5+var2 > 479 {
		var5 = 479 - var2
	}
	var6 = c.MouseClickY - 357
	if var6 < 0 {
		var6 = 0
	} else if var6+var4 > 96 {
		var6 = 96 - var4
	}
	c.MenuVisible = true
	c.MenuArea = 2
	c.MenuX = var5
	c.MenuY = var6
	c.MenuWidth = var2
	c.MenuHeight = c.MenuSize*15 + 22
}

// jaggrabReadTimeout is the JAGGRAB socket's read timeout. Java:
// jaggrabSocket.setSoTimeout(10000) (Client.java:6514 @32f3062). A variable
// so tests can shorten it.
var jaggrabReadTimeout = 10 * time.Second

func (c *Client) OpenURL(arg0 string) (*bytes.Reader, error) {
	// JAGGRAB fallback (NEW in 274): a one-shot socket protocol on port
	// 43595 — write "JAGGRAB /<path>\n\n", read the response, the server
	// closes.
	// DEVIATION: Java's openUrl (Client.java:6504-6518 @32f3062) returns a
	// stream over the socket — the caller reads only as many bytes as it
	// wants — and closes it on the NEXT openUrl call. Go reads to
	// end-of-stream and closes at once to keep OpenURL's *bytes.Reader
	// contract (jaggrabSocket field not ported, see the JaggrabEnabled
	// declaration): a server that answered without closing the connection
	// would satisfy Java and time out here. Dialing goes through OpenSocket → signlink.OpenSocket so
	// the TCP/WebSocket transport seam is preserved. The port is the Java
	// literal 43595, NOT derived from -world-server: Java's port-offset
	// applies only to the game socket.
	if c.JaggrabEnabled {
		conn, err := c.OpenSocket(43595)
		if err != nil {
			return nil, fmt.Errorf("jaggrab open: %w", err)
		}
		defer func() { _ = conn.Close() }()
		if _, err := conn.Write([]byte("JAGGRAB /" + arg0 + "\n\n")); err != nil {
			return nil, fmt.Errorf("jaggrab write: %w", err)
		}
		// Java: jaggrabSocket.setSoTimeout(10000) (Client.java:6514 @32f3062)
		// — SO_TIMEOUT bounds each blocking read, not the transfer: an
		// archive that keeps arriving may take as long as it needs, and only
		// a 10 s silence fails. So the deadline is re-armed before every read.
		var b []byte
		chunk := make([]byte, 4096)
		for {
			if err := conn.SetReadDeadline(time.Now().Add(jaggrabReadTimeout)); err != nil {
				return nil, fmt.Errorf("jaggrab deadline: %w", err)
			}
			n, err := conn.Read(chunk)
			b = append(b, chunk[:n]...)
			if errors.Is(err, io2.EOF) {
				break
			}
			if err != nil {
				return nil, fmt.Errorf("jaggrab read: %w", err)
			}
		}
		return bytes.NewReader(b), nil
	}
	// Go client is standalone; the Java applet branch (signlink.openurl) is intentionally absent.
	resp, err := clientextras.HTTPClient.Get(c.GetCodeBase() + "/" + arg0)
	if err != nil {
		return nil, fmt.Errorf("failed to open url: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openurl %s: HTTP %d", arg0, resp.StatusCode)
	}
	b, err := io2.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	return bytes.NewReader(b), nil
}

// GetJagChecksums fetches the nine archive CRCs from the web server and
// self-validates them against a trailing checksum word, retrying with
// doubling backoff (5..60s) and flipping the JAGGRAB transport each failed
// cycle; after 10 failures it pins the "Game updated" banner forever.
// Java: getJagChecksums (Client.java:11211-11269 @32f3062) — NEW in 274,
// split out of 254 load() (Client.java:1516-1541 @2e62978) and rewritten:
// the crc URL gains a version suffix, the response grows 36→40 bytes (10th
// word = validation), error reporting is widened, and the 10-failure hard
// stop is new.
func (c *Client) GetJagChecksums() {
	retry := 5    // Java: var2 — backoff seconds
	failures := 0 // Java: var3
	c.JagChecksum[8] = 0
	for c.JagChecksum[8] == 0 {
		problem := "Unknown problem" // Java: var4
		c.MessageBox("Connecting to web server", 20)

		// Java wraps the attempt in try/catch; the Go error paths set
		// problem + JagChecksum[8]=0 and fall through to the shared retry
		// block, mirroring the catches. Java's catch(Exception) "logic
		// problem" arm (guarded by signlink.reporterror) has no Go
		// counterpart: nothing in this block panics, and Load()'s recover
		// covers the impossible.
		//
		// URL: Java "crc"+rand+"-"+289 (the
		// trailing literal is the constant-folded clientversion — Go uses
		// the named constant, see signlink.ClientVersion).
		reader, err := c.OpenURL("crc" + strconv.Itoa(int(rand.Float64()*9.9999999e7)) + "-" + strconv.Itoa(signlink.ClientVersion))
		if err != nil {
			log.Printf("client: Client.GetJagChecksums OpenURL error: %v", err)
			problem = "connection problem"
			c.JagChecksum[8] = 0
		} else {
			crc := io.NewPacket(make([]byte, 40))
			// Java: var5.readFully(var6.pos, 0, 40) — fill exactly 40 bytes.
			if _, err := io2.ReadFull(reader, crc.Data[:40]); err != nil {
				log.Printf("client: Client.GetJagChecksums read error: %v", err)
				// Java separates EOFException ("EOF problem") from
				// IOException ("connection problem").
				if errors.Is(err, io2.EOF) || errors.Is(err, io2.ErrUnexpectedEOF) {
					problem = "EOF problem"
				} else {
					problem = "connection problem"
				}
				c.JagChecksum[8] = 0
			} else {
				for i := range 9 {
					c.JagChecksum[i] = crc.G4()
				}
				// The 10th word self-validates the nine checksums.
				// Java: var8/var9 (Client.java:11226-11233 @32f3062) — int
				// arithmetic, overflow wraps at 32 bits, hence int32 here.
				expected := crc.G4()
				acc := int32(1234)
				for i := range 9 {
					acc = acc<<1 + int32(c.JagChecksum[i])
				}
				if int32(expected) != acc {
					problem = "checksum problem"
					c.JagChecksum[8] = 0
				}
			}
		}

		if c.JagChecksum[8] == 0 {
			failures++
			// C-style loop: the i = 10 mutation must persist (no range
			// loop) — at >= 10 failures Java re-pins i every iteration,
			// showing the reload banner forever (deliberate hang).
			for i := retry; i > 0; i-- {
				if failures >= 10 {
					c.MessageBox("Game updated - please reload page", 10)
					i = 10
				} else {
					c.MessageBox(problem+" - Will retry in "+strconv.Itoa(i)+" secs.", 10)
				}
				time.Sleep(1 * time.Second)
			}
			retry *= 2
			if retry > 60 {
				retry = 60
			}
			// NEW in 274: alternate HTTP ↔ JAGGRAB per failed cycle
			// (Client.java:11266 @32f3062).
			c.JaggrabEnabled = !c.JaggrabEnabled
		}
	}
}

// ShowLoadError prints the failing subsystem and halts the loading goroutine
// forever, leaving the last progress frame on screen. Java: showLoadError
// (Client.java:10412-10427 @32f3062, NEW in 274) — Java also navigates the
// browser to loaderror_<name>.html via the new getAppletContext() shim
// (Client.java:6620, delegating through signlink.mainapp); the Go client is
// standalone, so the redirect is logged instead. Java's trailing
// while(true) sleep never returns; neither does this.
func (c *Client) ShowLoadError(arg0 string) {
	fmt.Println(arg0) // Java: System.out.println(arg0)
	log.Printf("client: load error %q — halting loader (Java navigates to loaderror_%s.html)", arg0, arg0)
	for {
		time.Sleep(1 * time.Second)
	}
}

// onDemandApp adapts the client to ondemand.App.
// Java: OnDemand.app (ub.q) — init() receives the Client itself
// (OnDemand.java:214 @32f3062).
type onDemandApp struct{ c *Client }

// OpenSocket dials the world server for the ondemand service.
// Java: app.openSocket(Client.portOff + 43594) (OnDemand.java:700 @32f3062)
// — portOff+43594 is the game port; the Go client carries the full port in
// clientextras.WorldPort (from -world-server).
func (a onDemandApp) OpenSocket() (net.Conn, error) {
	return a.c.OpenSocket(clientextras.WorldPort)
}

// InGame mirrors Java app.ingame.
func (a onDemandApp) InGame() bool { return a.c.InGame }

func (c *Client) PrepareTitle() {
	// Nil the in-game pixmaps unconditionally — Java does this inside
	// the loadTitle body (deob/client.java:6661-6668) and relies on
	// imageTitle2 being nil on Logout transitions to enter. The Go
	// port keeps ImageTitle2 alive past PrepareGameScreen (0f2d815)
	// so the early-return below fires on Logout; hoisting the nils
	// out keeps them firing too. Without this, AreaViewport /
	// AreaMapback retain the last in-game frame's pixel data, and
	// re-login briefly shows the previous session's world + minimap
	// before DrawScene/DrawMinimap repaint (PrepareGameScreen also
	// early-returns when AreaChatback is non-nil, skipping the
	// re-allocation). These assignments are no-ops on boot (already
	// nil) and during continuous title-screen rendering (already nil
	// from a prior PrepareTitle).
	c.AreaChatback = nil
	c.AreaMapback = nil
	c.AreaSidebar = nil
	c.AreaViewport = nil
	c.AreaBackbase1 = nil
	c.AreaBackbase2 = nil
	c.AreaBackhmid1 = nil

	if c.ImageTitle2 != nil {
		// Already loaded path. Two cases:
		//   1. Boot, before LoadTitleImages has run — first PrepareTitle
		//      allocated TitleLeft/TitleRight + ImageTitle2..8 but the flame buffers
		//      (FlameBuffer3 etc.) aren't ready yet. Don't start the
		//      flame goroutine; LoadTitleImages will do it once the
		//      buffers exist.
		//   2. Logout → re-enter title — both ImageTitle2 and the flame
		//      buffers stayed alive across UnloadTitle (b45b14e).
		//      Restart the flame goroutine if it isn't running.
		// `c.FlameBuffer3 != nil` distinguishes the two cases —
		// LoadTitleImages allocates FlameBuffer3 at line 3180, which
		// is the latest of the flame buffers, so its presence
		// guarantees the rest are ready too.
		if !c.FlameActive.Load() && c.FlameBuffer3 != nil {
			c.startFlames()
		}
		return
	}
	c.TitleLeft = pixmap.NewPixMap(128, 265)
	pix2d.Cls()
	c.TitleRight = pixmap.NewPixMap(128, 265)
	pix2d.Cls()
	c.ImageTitle2 = pixmap.NewPixMap(509, 171)
	pix2d.Cls()
	c.ImageTitle3 = pixmap.NewPixMap(360, 132)
	pix2d.Cls()
	c.ImageTitle4 = pixmap.NewPixMap(360, 200)
	pix2d.Cls()
	c.ImageTitle5 = pixmap.NewPixMap(202, 238)
	pix2d.Cls()
	c.ImageTitle6 = pixmap.NewPixMap(203, 238)
	pix2d.Cls()
	c.ImageTitle7 = pixmap.NewPixMap(74, 94)
	pix2d.Cls()
	c.ImageTitle8 = pixmap.NewPixMap(75, 94)
	pix2d.Cls()
	if c.Title != nil {
		c.LoadTitleBackground()
		c.LoadTitleImages()
	}
	c.RedrawFrame = true
}

// Lag ports lag (Client.java:9181-9195 @32f3062), the "::lag" console dump:
// the counters of the flame thread, the on-demand worker, the game loop and
// the draw loop, the packet being read, the stream's state, and — by setting
// GameShell.debug — the run loop's timing state after the next draw
// (RunShell).
func (c *Client) Lag() {
	fmt.Println("============")
	fmt.Println("flame-cycle:" + strconv.Itoa(int(c.FlameCycle.Load())))
	if c.OnDemand != nil {
		fmt.Println("Od-cycle:" + strconv.Itoa(int(c.OnDemand.CycleCount)))
	}
	fmt.Println("loop-cycle:" + strconv.Itoa(clientextras.LoopCycle))
	fmt.Println("draw-cycle:" + strconv.Itoa(int(c.DrawCycle)))
	fmt.Println("ptype:" + strconv.Itoa(c.PacketType))
	fmt.Println("psize:" + strconv.Itoa(c.PacketSize))
	if c.Stream != nil {
		c.Stream.Debug()
	}
	c.Debug = true
}

// RenderFlames ports renderFlames (Client.java:6527-6557 @32f3062): the
// flame thread's loop runs inside `try { ... } catch (Exception var10) { }`,
// and flameThread is cleared after it whether or not the loop threw.
func (c *Client) RenderFlames() {
	c.FlameThread.Store(true)
	c.renderFlamesTry()
	c.FlameThread.Store(false)
}

// renderFlamesTry is the body of renderFlames's try block
// (Client.java:6530-6553 @32f3062). Java's empty catch (6554) swallows any
// Exception updateFlames or drawFlames throws — an ArrayIndexOutOfBounds on a
// flame buffer, a NullPointerException on a buffer or title image that is not
// there — and the thread ends: the flames stop and the client runs on.
// flameActive stays set, so nothing starts them again until something
// clears it. The recover reproduces that; without it the panic would end the
// process. The log line is the only addition (Java is silent).
func (c *Client) renderFlamesTry() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("client: renderFlames: flames stopped, as Java's empty catch stops them: %v", r)
		}
	}()
	var2 := time.Now().UnixMilli()
	var4 := 0
	var5 := 20
	for c.FlameActive.Load() {
		c.FlameCycle.Add(1) // Java: flameCycle++ (Client.java:6534 @32f3062)
		c.UpdateFlames()
		c.UpdateFlames()
		c.DrawFlames()
		var4++
		if var4 > 10 {
			var6 := time.Now().UnixMilli()
			var8 := int(var6-var2)/10 - var5
			var5 = 40 - var8
			var5 = max(var5, 5)
			var4 = 0
			var2 = var6
		}
		time.Sleep(time.Duration(var5) * time.Millisecond)
	}
}

// Java: handleScrollInput has 8 params in 245.2 (Client.java:10280); the
// former 2nd int and its `packetSize +=` deob anti-tamper accumulator are
// gone upstream — dropped here per the DrawScene precedent (audit client-11-02).
func (c *Client) HandleScrollInput(arg0, arg2, arg3, arg4 int, arg5 bool, arg6 int, arg7 int, arg8 *iftype.IfType) {
	if c.ScrollGrabbed {
		c.ScrollInputPadding = 32
	} else {
		c.ScrollInputPadding = 0
	}
	c.ScrollGrabbed = false
	if arg0 >= arg6 && arg0 < arg6+16 && arg2 >= arg7 && arg2 < arg7+16 {
		arg8.ScrollPosition -= c.DragCycles * 4
		if arg5 {
			c.RedrawSidebar = true
			return
		}
	} else if arg0 >= arg6 && arg0 < arg6+16 && arg2 >= arg7+arg4-16 && arg2 < arg7+arg4 {
		arg8.ScrollPosition += c.DragCycles * 4
		if arg5 {
			c.RedrawSidebar = true
			return
		}
	} else if arg0 >= arg6-c.ScrollInputPadding && arg0 < arg6+16+c.ScrollInputPadding && arg2 >= arg7+16 && arg2 < arg7+arg4-16 && c.DragCycles > 0 {
		var10 := (arg4 - 32) * arg4 / arg3
		var10 = max(var10, 8)
		var11 := arg2 - arg7 - 16 - var10/2
		var12 := arg4 - 32 - var10
		arg8.ScrollPosition = (arg3 - arg4) * var11 / var12
		if arg5 {
			c.RedrawSidebar = true
		}
		c.ScrollGrabbed = true
	}
}

func (c *Client) LoginFunc(arg0 string, arg1 string, arg2 bool) {
	signlink.ErrorName = arg0
	if !arg2 {
		c.LoginMessage0 = ""
		c.LoginMessage1 = "Connecting to server..."
		// Out-of-band repaint: show "Connecting to server..." before blocking
		// on the socket dial. Runs on the game goroutine, not the main loop
		// iteration, so we present explicitly.
		c.present(func() { c.TitleScreenDraw() }) // Java: titleScreenDraw() (Client.java:3551 @32f3062)
	}
	// Java: openSocket(portOffset + 43594) (deob/client.java:6786). The port
	// offset is not ported; instead the full game-server port comes from the
	// -world-server flag via clientextras.WorldPort (default 43594). See
	// cmd/client/main.go.
	conn, err := c.OpenSocket(clientextras.WorldPort)
	if err != nil {
		c.LoginMessage0 = ""
		c.LoginMessage1 = "Error connecting to server."
		return
	}
	c.Stream = clientstream.NewClientStream(conn)
	// Java: Client.login (Client.java:2602-2619). Prefix + 8 dummy reads + reply gate.
	username37 := jstring.ToBase37(arg0) // Java: username37 (Client.java:2602)
	loginServer := int(username37 >> 16 & 0x1F)
	c.Out.Pos = 0
	c.Out.P1(14)
	c.Out.P1(loginServer)
	if err := c.Stream.Write(c.Out.Data, c.Out.Pos, 0); err != nil {
		c.LoginMessage0 = ""
		c.LoginMessage1 = "Error connecting to server."
		return
	}
	for range 8 {
		if _, err := c.Stream.Read(); err != nil {
			c.LoginMessage0 = ""
			c.LoginMessage1 = "Error connecting to server."
			return
		}
	}
	var7, err := c.Stream.Read()
	if err != nil {
		c.LoginMessage0 = ""
		c.LoginMessage1 = "Error connecting to server."
		return
	}
	if var7 == 0 {
		if err := c.Stream.ReadFully(c.In.Data, 0, 8); err != nil {
			c.LoginMessage0 = ""
			c.LoginMessage1 = "Error connecting to server."
			return
		}
		c.In.Pos = 0
		c.ServerSeed = c.In.G8()
		var4 := [4]int{int(rand.Float64() * 9.9999999e7), int(rand.Float64() * 9.9999999e7), int(c.ServerSeed >> 32), int(c.ServerSeed)}
		c.Out.Pos = 0
		c.Out.P1(10)
		c.Out.P4(var4[0])
		c.Out.P4(var4[1])
		c.Out.P4(var4[2])
		c.Out.P4(var4[3])
		c.Out.P4(signlink.ReadUID())
		c.Out.PJStr(arg0)
		c.Out.PJStr(arg1)
		c.Out.RSAEnc(RSA_MODULUS, RSA_EXPONENT)
		c.Login.Pos = 0
		if arg2 {
			c.Login.P1(18)
		} else {
			c.Login.P1(16)
		}
		c.Login.P1(c.Out.Pos + 36 + 1 + 1 + 2)
		// 274 handshake: the version no longer fits a byte, so a
		// p1(255) sentinel is followed by the real version as p2.
		// Java: Client.java:3585-3587 @32f3062.
		c.Login.P1(255)
		c.Login.P2(signlink.ClientVersion)
		if LowMemory {
			c.Login.P1(1)
		} else {
			c.Login.P1(0)
		}
		for i := range 9 {
			c.Login.P4(c.JagChecksum[i])
		}
		c.Login.PData(c.Out.Data, c.Out.Pos, 0)
		c.Out.Random = io.NewIsaac(var4)
		for i := range 4 {
			var4[i] += 50
		}
		c.RandomIn = io.NewIsaac(var4)
		if err := c.Stream.Write(c.Login.Data, c.Login.Pos, 0); err != nil {
			c.LoginMessage0 = ""
			c.LoginMessage1 = "Error connecting to server."
			return
		}
		var7, err = c.Stream.Read()
		if err != nil {
			c.LoginMessage0 = ""
			c.LoginMessage1 = "Error connecting to server."
			return
		}
	}
	if var7 == 1 {
		time.Sleep(2000 * time.Millisecond)
		c.LoginFunc(arg0, arg1, arg2)
		return
	}
	if var7 == 2 {
		// Java: Client.java:2451-2452 @2e62978 — 254 reads staffmodlevel and
		// mouseTracked from the reply stream (245.2's staffmod reply variants
		// 18/19 are gone). EOF reads -1 into staffmodlevel, like Java.
		c.StaffModLevel, err = c.Stream.Read()
		if err != nil {
			c.LoginMessage0 = ""
			c.LoginMessage1 = "Error connecting to server."
			return
		}
		var mouseTrackedByte int // Java: inline `this.stream.read() == 1` (Client.java:2452)
		mouseTrackedByte, err = c.Stream.Read()
		if err != nil {
			c.LoginMessage0 = ""
			c.LoginMessage1 = "Error connecting to server."
			return
		}
		MouseTracked = mouseTrackedByte == 1
		// Java: Client.java:2454-2458 @2e62978 — NEW in 254: reset the
		// gameLoop telemetry state on login. The Length reset takes the
		// sampler lock (Java's bare write is a tolerated race; the Go port
		// keeps all Length access under Lock per the MouseTracking audit).
		c.PrevMousePressTime = 0
		c.MouseTrackedDelta = 0
		c.MouseTracking.Lock.Lock()
		c.MouseTracking.Length = 0
		c.MouseTracking.Lock.Unlock()
		c.HasFocus = true // Java: super.hasFocus = true (Client.java:2457)
		c.Focused = true
		c.InGame = true
		c.Out.Pos = 0
		c.In.Pos = 0
		c.PacketType = -1
		c.LastPacketType0 = -1
		c.LastPacketType1 = -1
		c.LastPacketType2 = -1
		c.PacketSize = 0
		c.PacketCycle = 0
		c.SystemUpdateTimer = 0
		c.PendingLogout = 0
		c.HintType = 0
		c.MenuSize = 0
		c.MenuVisible = false
		c.IdleCycles = 0
		for i := range 100 {
			c.MessageText[i] = ""
			c.MessageTextSet[i] = false // Java: chatText[i] = null (Client.java:3631 @32f3062)
		}
		c.UseMode = 0
		c.SpellSelected = 0
		c.SceneState = 0
		c.WaveCount = 0
		c.CameraAnticheatOffsetX = int(rand.Float64()*100.0) - 50
		c.CameraAnticheatOffsetZ = int(rand.Float64()*110.0) - 55
		c.CameraAnticheatAngle = int(rand.Float64()*80.0) - 40
		c.MinimapAnticheatAngle = int(rand.Float64()*120.0) - 60
		c.MinimapZoom = int(rand.Float64()*30.0) - 20
		c.OrbitCameraYaw = (int(rand.Float64()*20.0) - 10) & 0x7FF
		c.MinimapState = 0 // Java: Client.java:3643 @32f3062 — NEW in 274
		c.MinimapLevel = -1
		c.FlagSceneTileX = 0
		c.FlagSceneTileZ = 0
		c.PlayerCount = 0
		c.NPCCount = 0
		for i := range c.MAX_PLAYER_COUNT {
			c.Players[i] = nil
			c.PlayerAppearanceBuffer[i] = nil
		}
		for i := range 16384 { // Java: Client.java:2496 @2e62978 (254 doubled from 8192)
			c.NPCs[i] = nil
		}
		c.Players[c.LOCAL_PLAYER_INDEX] = playerentity.NewClientPlayer()
		c.LocalPlayer = c.Players[c.LOCAL_PLAYER_INDEX]
		c.Projectiles.Clear()
		c.Spotanims.Clear()
		for i := range 4 {
			for j := range 104 {
				for k := range 104 {
					c.LevelObjStacks[i][j][k] = nil
				}
			}
		}
		c.LocChanges = datastruct.NewLinkList[*entity.LocChange]() // Java: this.locChanges = new LinkList() (Client.java:2742)
		c.FriendListStatus = 0                                     // Java: Client.java:2510 @2e62978 (NEW in 254)
		c.FriendCount = 0
		c.TutLayerID = -1
		c.ChatComId = -1
		c.MainLayerID = -1
		c.SideLayerID = -1
		c.MainOverlayLayerID = -1 // Java: Client.java:2748
		c.PressedContinueOption = false
		c.SideTab = 3
		c.ChatbackInputOpen = false
		c.MenuVisible = false
		c.ShowSocialInput = false
		c.ModalMessage = ""
		c.ModalMessageSet = false // Java: tutComMessage = null (Client.java:3679 @32f3062)
		c.InMultizone = 0
		c.FlashingTab = -1
		c.DesignGenderMale = true
		c.ValidateCharacterDesign()
		for i := range 5 {
			c.DesignColors[i] = 0
		}
		// Java: Client.java:2530-2533 @2e62978 (NEW in 254) — clear the
		// server-driven player options on login.
		for i := range 5 {
			c.PlayerOptions[i] = ""
			c.PlayerOptionsSet[i] = false // Java: playerOp[var19] = null (Client.java:3688 @32f3062)
			c.PlayerOptionsPushDown[i] = false
		}
		OpLogic1 = 0
		OpLogic2 = 0
		OpLogic3 = 0
		OpLogic4 = 0
		OpLogic5 = 0
		OpLogic6 = 0
		OpLogic7 = 0
		OpLogic8 = 0
		OpLogic9 = 0
		// 254's tenth slot (`field1382`/oplogic10, assigned once, never
		// read) was never ported as a deob artifact; 274 deletes the field
		// tree-wide — the reset is oplogic1..9 only (Client.java:3691-3699
		// @32f3062), so the Go shape is now exact.
		c.PrepareGameScreen()
		return
	}
	if var7 == 3 {
		c.LoginMessage0 = ""
		c.LoginMessage1 = "Invalid username or password."
		return
	}
	if var7 == 4 {
		c.LoginMessage0 = "Your account has been disabled."
		c.LoginMessage1 = "Please check your message-centre for details."
		return
	}
	if var7 == 5 {
		c.LoginMessage0 = "Your account is already logged in."
		c.LoginMessage1 = "Try again in 60 secs..."
		return
	}
	if var7 == 6 {
		c.LoginMessage0 = "RuneScape has been updated!"
		c.LoginMessage1 = "Please reload this page."
		return
	}
	if var7 == 7 {
		c.LoginMessage0 = "This world is full."
		c.LoginMessage1 = "Please use a different world."
		return
	}
	if var7 == 8 {
		c.LoginMessage0 = "Unable to connect."
		c.LoginMessage1 = "Login server offline."
		return
	}
	if var7 == 9 {
		c.LoginMessage0 = "Login limit exceeded."
		c.LoginMessage1 = "Too many connections from your address."
		return
	}
	if var7 == 10 {
		c.LoginMessage0 = "Unable to connect."
		c.LoginMessage1 = "Bad session id."
		return
	}
	if var7 == 11 {
		c.LoginMessage1 = "Login server rejected session."
		c.LoginMessage1 = "Please try again."
		return
	}
	if var7 == 12 {
		c.LoginMessage0 = "You need a members account to login to this world."
		c.LoginMessage1 = "Please subscribe, or use a different world."
		return
	}
	if var7 == 13 {
		c.LoginMessage0 = "Could not complete login."
		c.LoginMessage1 = "Please try using a different world."
		return
	}
	if var7 == 14 {
		c.LoginMessage0 = "The server is being updated."
		c.LoginMessage1 = "Please wait 1 minute and try again."
		return
	}
	if var7 == 15 {
		c.InGame = true
		c.Out.Pos = 0
		c.In.Pos = 0
		c.PacketType = -1
		c.LastPacketType0 = -1
		c.LastPacketType1 = -1
		c.LastPacketType2 = -1
		c.PacketSize = 0
		c.PacketCycle = 0
		c.SystemUpdateTimer = 0
		c.MenuSize = 0
		c.MenuVisible = false
		c.SceneLoadStartTime = time.Now().UnixMilli() // Java: Client.java:2807
		return
	}
	if var7 == 16 {
		c.LoginMessage0 = "Login attempts exceeded."
		c.LoginMessage1 = "Please wait 1 minute and try again."
		return
	}
	if var7 == 17 {
		c.LoginMessage0 = "You are standing in a members-only area."
		c.LoginMessage1 = "To play on this world move to a free area first"
		return
	}
	if var7 == 20 {
		c.LoginMessage0 = "Invalid loginserver requested"
		c.LoginMessage1 = "Please try using a different world."
		return
	}
	if var7 == 21 {
		// Java: Client.java:2604-2614 @2e62978 (NEW in 254) — profile-transfer
		// countdown: redraw the title screen once per second while counting
		// down, then retry the login. EOF reads -1, skipping the loop.
		var20, err := c.Stream.Read() // Java: var20 — seconds remaining
		if err != nil {
			c.LoginMessage0 = ""
			c.LoginMessage1 = "Error connecting to server."
			return
		}
		for ; var20 >= 0; var20-- {
			c.LoginMessage0 = "You have only just left another world"
			// Java 274 fixes the "transfered" typo (Client.java:3763 @32f3062).
			c.LoginMessage1 = "Your profile will be transferred in: " + strconv.Itoa(var20) + " seconds"
			// Out-of-band repaint, same mechanism as the "Connecting to
			// server..." draw above.
			c.present(func() { c.TitleScreenDraw() }) // Java: Client.java:3764 @32f3062
			time.Sleep(1000 * time.Millisecond)
		}
		c.LoginFunc(arg0, arg1, arg2)
		return
	}
	// Java: Client.java:2615-2617 @2e62978 (NEW in 254) — stream.read()
	// returns -1 at EOF without throwing; clientstream mirrors this.
	if var7 == -1 {
		c.LoginMessage0 = "No response from server"
		c.LoginMessage1 = "Please try using a different world."
		return
	}
	fmt.Println("response:" + strconv.Itoa(var7)) // Java: System.out.println (Client.java:2619 @2e62978; NEW in 254)
	c.LoginMessage0 = "Unexpected server response"
	c.LoginMessage1 = "Please try using a different world."
}

func (c *Client) AddLoc(arg0, arg1, arg2, arg3, arg4, arg5, arg7 int) {
	if arg1 < 1 || arg2 < 1 || arg1 > 102 || arg2 > 102 {
		return
	}
	if LowMemory && arg7 != c.CurrentLevel {
		return
	}
	var9 := 0
	if arg3 == 0 {
		var9 = c.Scene.GetWallBitSet(arg7, arg1, arg2)
	}
	if arg3 == 1 {
		var9 = c.Scene.GetWallDecorationBitSet(arg7, arg2, arg1)
	}
	if arg3 == 2 {
		var9 = c.Scene.GetLocBitSet(arg7, arg1, arg2)
	}
	if arg3 == 3 {
		var9 = c.Scene.GetGroundDecorationBitSet(arg7, arg1, arg2)
	}
	if var9 != 0 {
		var13 := c.Scene.GetInfo(arg7, arg1, arg2, var9)
		var15 := (var9 >> 14) & 0x7FFF
		var16 := var13 & 0x1F
		var17 := var13 >> 6
		var var14 *loctype.LocType
		if arg3 == 0 {
			c.Scene.RemoveWall(arg1, arg7, arg2)
			var14 = loctype.List(var15)
			if var14.BlockWalk {
				c.LevelCollisionMap[arg7].DelWall(var14.BlockRange, var17, arg1, arg2, var16)
			}
		}
		if arg3 == 1 {
			c.Scene.RemoveWallDecoration(arg7, arg2, arg1)
		}
		if arg3 == 2 {
			c.Scene.RemoveLoc2(arg1, arg2, arg7)
			var14 = loctype.List(var15)
			if arg1+var14.Width > 103 || arg2+var14.Width > 103 || arg1+var14.Length > 103 || arg2+var14.Length > 103 {
				return
			}
			if var14.BlockWalk {
				c.LevelCollisionMap[arg7].DelLoc(arg2, arg1, var17, var14.Width, var14.BlockRange, var14.Length)
			}
		}
		if arg3 == 3 {
			c.Scene.RemoveGroundDecoration(arg7, arg1, arg2)
			var14 = loctype.List(var15)
			if var14.BlockWalk && var14.Active {
				c.LevelCollisionMap[arg7].RemoveBlocked(arg2, arg1)
			}
		}
	}
	if arg4 < 0 {
		return
	}
	var13 := arg7
	if arg7 < 3 && c.LevelTileFlags[1][arg1][arg2]&0x2 == 2 {
		var13 = arg7 + 1
	}
	clientbuild.ChangeLocUnchecked(arg1, c.LevelCollisionMap[arg7], arg2, arg0, c.LevelHeightMap, arg7, arg4, arg5, c.Scene, var13)
}

// AppendLoc finds-or-creates the LocChange at (level,x,z,layer) and records the
// pending new loc plus its timing window. A fresh change captures the loc it
// replaces via StoreLoc before being pushed.
//
// Java: Client.appendLoc (Client.java:8760-8784).
func (c *Client) AppendLoc(x, shape, endTime, typ, angle, layer, z, currentLevel, startTime int) {
	var loc *entity.LocChange
	for next := c.LocChanges.Head(); next != nil; next = c.LocChanges.Next() {
		v := next.Value
		if v.Level == currentLevel && v.X == x && v.Z == z && v.Layer == layer {
			loc = v
			break
		}
	}

	if loc == nil {
		loc = entity.NewLocChange()
		loc.Level = currentLevel
		loc.Layer = layer
		loc.X = x
		loc.Z = z
		c.StoreLoc(loc)
		c.LocChanges.Push(datastruct.NewLinkable(loc))
	}

	loc.NewType = typ
	loc.NewShape = shape
	loc.NewAngle = angle
	loc.StartTime = startTime
	loc.EndTime = endTime
}

// StoreLoc captures the loc currently in the scene at the change's tile into the
// LocChange's Old* fields, so the change can be reverted later.
//
// Java: Client.storeLoc (Client.java:8788-8814).
func (c *Client) StoreLoc(loc *entity.LocChange) {
	typecode := 0
	otherId := -1
	otherShape := 0
	otherAngle := 0

	if loc.Layer == 0 {
		typecode = c.Scene.GetWallBitSet(loc.Level, loc.X, loc.Z)
	} else if loc.Layer == 1 {
		typecode = c.Scene.GetWallDecorationBitSet(loc.Level, loc.Z, loc.X)
	} else if loc.Layer == 2 {
		typecode = c.Scene.GetLocBitSet(loc.Level, loc.X, loc.Z)
	} else if loc.Layer == 3 {
		typecode = c.Scene.GetGroundDecorationBitSet(loc.Level, loc.X, loc.Z)
	}

	if typecode != 0 {
		var7 := c.Scene.GetInfo(loc.Level, loc.X, loc.Z, typecode)
		otherId = (typecode >> 14) & 0x7FFF
		otherShape = var7 & 0x1F
		otherAngle = var7 >> 6
	}

	loc.OldType = otherId
	loc.OldShape = otherShape
	loc.OldAngle = otherAngle
}

func (c *Client) AddFriend(arg0 int64) {
	if arg0 == 0 {
		return
	}
	// Java: two-tier cap (Client.java:12154-12159) — free users 100, members 200.
	if c.FriendCount >= 100 && c.MembersAccount != 1 {
		c.AddChat(0, "Your friendlist is full. Max of 100 for free users, and 200 for members", "")
		return
	} else if c.FriendCount >= 200 {
		c.AddChat(0, "Your friendlist is full. Max of 100 for free users, and 200 for members", "")
		return
	}
	var4 := jstring.FormatName(jstring.FromBase37(arg0))
	for i := range c.FriendCount {
		if c.FriendName37[i] == arg0 {
			c.AddChat(0, var4+" is already on your friend list", "")
			return
		}
	}
	for i := range c.IgnoreCount {
		if c.IgnoreName37[i] == arg0 {
			c.AddChat(0, "Please remove "+var4+" from your ignore list first", "")
			return
		}
	}
	// Java: `if (!var3.equals(localPlayer.name))` (Client.java:7434 @32f3062)
	// — equals(null) is false, so a null local name never blocks the add.
	if !c.LocalPlayer.NameNull && var4 == c.LocalPlayer.Name {
		return
	}
	c.FriendName[c.FriendCount] = var4
	c.FriendName37[c.FriendCount] = arg0
	c.FriendWorld[c.FriendCount] = 0
	c.FriendCount++
	c.RedrawSidebar = true
	c.Out.P1Isaac(CLIENTPROT_FRIENDLIST_ADD) // Java: pIsaac(116) Client.java:11464
	c.Out.P8(arg0)
}

func (c *Client) Unload() {
	signlink.ReportError = false
	// Java clears titleLeft / titleRight further down while the flame
	// thread may still be drawing into them, and that thread's catch takes the
	// NullPointerException. unloadTitle waits for the thread in any case; the
	// wait is done before the fields are cleared, because in Go the
	// unsynchronized write is a data race.
	c.stopFlames()
	if c.Stream != nil {
		c.Stream.Close()
	}
	c.Stream = nil
	c.StopMidi()
	// Java: Client.java:1907-1910 @2e62978 — stop the mouse sampler. (The
	// 245.2 port skipped MouseTracking as a deob artifact; 254 made it live.)
	if c.MouseTracking != nil {
		c.MouseTracking.Active.Store(false)
	}
	c.MouseTracking = nil
	c.OnDemand.Stop() // Java: Client.java:1911-1912 @2e62978
	c.OnDemand = nil
	c.Out = nil
	c.Login = nil
	c.In = nil
	c.SceneMapIndex = nil
	c.SceneMapLandData = nil
	c.SceneMapLocData = nil
	c.SceneMapLandFile = nil
	c.SceneMapLocFile = nil
	c.LevelHeightMap = nil
	c.LevelTileFlags = nil
	c.Scene = nil
	c.LevelCollisionMap = nil
	c.BFSDirection = nil
	c.BFSCost = nil
	c.BFSStepX = nil
	c.BFSStepZ = nil
	c.TextureBuffer = nil
	c.AreaSidebar = nil
	c.AreaMapback = nil
	c.AreaViewport = nil
	c.AreaChatback = nil
	c.AreaBackbase1 = nil
	c.AreaBackbase2 = nil
	c.AreaBackhmid1 = nil
	c.AreaBackleft1 = nil
	c.AreaBackleft2 = nil
	c.AreaBackright1 = nil
	c.AreaBackright2 = nil
	c.AreaBacktop1 = nil
	c.AreaBackvmid1 = nil
	c.AreaBackvmid2 = nil
	c.AreaBackvmid3 = nil
	c.AreaBackhmid2 = nil
	c.ImageInvback = nil
	c.ImageMapback = nil
	c.ImageChatback = nil
	c.ImageBackbase1 = nil
	c.ImageBackbase2 = nil
	c.ImageBackhmid1 = nil
	c.ImageSideIcons = nil
	c.ImageRedstone1 = nil
	c.ImageRedstone2 = nil
	c.ImageRedstone3 = nil
	c.ImageRedstone1h = nil
	c.ImageRedstone2h = nil
	c.ImageRedstone1v = nil
	c.ImageRedstone2v = nil
	c.ImageRedstone3v = nil
	c.ImageRedstone1hv = nil
	c.ImageRedstone2hv = nil
	c.ImageCompass = nil
	c.ImageHitmarks = nil
	c.ImageHeadIcons = nil
	c.ImageCrosses = nil
	c.ImageMapdot0 = nil
	c.ImageMapdot1 = nil
	c.ImageMapdot2 = nil
	c.ImageMapdot3 = nil
	c.ImageMapscene = nil
	c.ImageMapFunction = nil
	c.TileLastOccupiedCycle = nil
	c.Players = nil
	c.PlayerIDs = nil
	c.EntityUpdateIDs = nil
	c.PlayerAppearanceBuffer = nil
	c.EntityRemovalIDs = nil
	c.NPCs = nil
	c.NPCIDs = nil
	c.LevelObjStacks = nil
	c.LocChanges = nil
	c.Projectiles = nil
	c.Spotanims = nil
	c.MenuParamB = nil
	c.MenuParamC = nil
	c.MenuAction = nil
	c.MenuParamA = nil
	c.MenuOption = nil
	c.Varps = nil
	c.ActiveMapFunctionX = nil
	c.ActiveMapFunctionZ = nil
	c.ActiveMapFunctions = nil
	c.ImageMinimap = nil
	c.FriendName = nil
	c.FriendName37 = nil
	c.FriendWorld = nil
	c.TitleLeft = nil
	c.TitleRight = nil
	c.ImageTitle2 = nil
	c.ImageTitle3 = nil
	c.ImageTitle4 = nil
	c.ImageTitle5 = nil
	c.ImageTitle6 = nil
	c.ImageTitle7 = nil
	c.ImageTitle8 = nil
	c.UnloadTitle()
	loctype.Unload()
	npctype.Unload()
	objtype.Unload()
	flotype.List = nil
	idktype.Instances = nil
	iftype.List = nil
	// Java: `UnkType.list = null` (Client.java @2e62978; was UnkType.types).
	// Intentionally not ported: UnkType is a deobfuscator-emitted
	// stub class (never instantiated or read; re-verified at 245.2 and
	// again at 254 — its new 7th boolean field1109 (mc.l, UnkType.java:42
	// @2e62978) is equally dead). Project policy excludes pure deob
	// artifacts.
	seqtype.List = nil
	spottype.List = nil
	spottype.ModelCache = nil
	varptype.List = nil
	playerentity.ModelCache = nil
	pix3d.Unload()
	world.Unload()
	model.Unload(1) // Java: Model.unload((byte) 1) (Client.java:2246 @32f3062)
	animframe.List = nil
}

// OpenSocket dials the game server on the given port.
//
// Java: openSocket (deob/client.java:7243-7245). The Java version branches on
// signlink.mainapp: standalone clients dial directly via Socket, applet
// clients delegate to the privileged signlink.opensocket polling path. Go is
// always standalone (signlink.mainapp is always nil), so both branches
// collapse to a single delegation to signlink.OpenSocket.
func (c *Client) OpenSocket(port int) (net.Conn, error) {
	return signlink.OpenSocket(port)
}

// Java: addPlayerOptions (Client.java:9297-9359 @2e62978) — rewritten in 254:
// the fixed Follow/Trade-with/Attack/Fight/Duel-with options are replaced by
// the five server-driven playerOptions slots (SET_PLAYER_OP), walked 4→0 so
// slot 0 lands on top. Action ids are slot-fixed (639/499/27/387/185); +2000
// pushes the entry below "Walk here" (an "attack" option auto-pushes when the
// target outlevels the local player; other slots when the server set the
// pushdown flag).
func (c *Client) AddPlayerOptions(arg1 int, arg2 int, arg3 *playerentity.ClientPlayer, arg4 int) {
	if arg3 == c.LocalPlayer || c.MenuSize >= 400 {
		return
	}
	// Java: Client.java:2615-2620 @32f3062 — new in 274: a player whose
	// appearance carries a non-zero skillLevel is captioned "(skill-N)"
	// instead of the combat-level tag.
	var var6 string
	if arg3.SkillLevel == 0 {
		var6 = arg3.Name + CombatColourCode(c.LocalPlayer.CombatLevel, arg3.CombatLevel) + " (level-" + strconv.Itoa(arg3.CombatLevel) + ")"
	} else {
		var6 = arg3.Name + " (skill-" + strconv.Itoa(arg3.SkillLevel) + ")"
	}
	if c.UseMode == 1 {
		c.MenuOption[c.MenuSize] = "Use " + c.ObjSelectedName + " with @whi@" + var6
		c.MenuAction[c.MenuSize] = 275 // Java: Client.java:9305 (254 id; was 367)
		c.MenuParamA[c.MenuSize] = arg2
		c.MenuParamB[c.MenuSize] = arg4
		c.MenuParamC[c.MenuSize] = arg1
		c.MenuSize++
	} else if c.SpellSelected == 1 {
		if c.ActiveSpellFlags&0x8 == 8 {
			c.MenuOption[c.MenuSize] = c.SpellCaption + " @whi@" + var6
			c.MenuAction[c.MenuSize] = 131 // Java: Client.java:9313 (254 id; was 651)
			c.MenuParamA[c.MenuSize] = arg2
			c.MenuParamB[c.MenuSize] = arg4
			c.MenuParamC[c.MenuSize] = arg1
			c.MenuSize++
		}
	} else {
		for var7 := 4; var7 >= 0; var7-- {
			if c.PlayerOptionsSet[var7] { // Java: playerOp[var7] != null (Client.java:2630 @32f3062)
				c.MenuOption[c.MenuSize] = c.PlayerOptions[var7] + " @whi@" + var6
				var8 := 0 // Java: short var8 — pushdown action offset
				if strings.EqualFold(c.PlayerOptions[var7], "attack") {
					if arg3.CombatLevel > c.LocalPlayer.CombatLevel {
						var8 = 2000
					}
					// NEW in 289 (Client.java:9577-9583 @6834c72): between two
					// players with a team, the team decides and not the level.
					if c.LocalPlayer.Team != 0 && arg3.Team != 0 {
						if c.LocalPlayer.Team == arg3.Team {
							var8 = 2000
						} else {
							var8 = 0
						}
					}
				} else if c.PlayerOptionsPushDown[var7] {
					var8 = 2000
				}
				if var7 == 0 {
					c.MenuAction[c.MenuSize] = var8 + 639
				}
				if var7 == 1 {
					c.MenuAction[c.MenuSize] = var8 + 499
				}
				if var7 == 2 {
					c.MenuAction[c.MenuSize] = var8 + 27
				}
				if var7 == 3 {
					c.MenuAction[c.MenuSize] = var8 + 387
				}
				if var7 == 4 {
					c.MenuAction[c.MenuSize] = var8 + 185
				}
				c.MenuParamA[c.MenuSize] = arg2
				c.MenuParamB[c.MenuSize] = arg4
				c.MenuParamC[c.MenuSize] = arg1
				c.MenuSize++
			}
		}
	}
	for i := range c.MenuSize {
		// Java: menuAction[var9] == 718 (Client.java:9353 @2e62978)
		if c.MenuAction[i] == 718 {
			c.MenuOption[i] = "Walk here @whi@" + var6
			break
		}
	}
}

// flushMouseTracking serializes the 50 ms mouse samples into
// EVENT_MOUSE_MOVE. Java has this inline in the game loop
// (Client.java:9347-9396 @32f3062); it is a method here so it can be tested.
func (c *Client) flushMouseTracking() {
	// Java: synchronized (this.mouseTracking.lock) (Client.java:2706-2767
	// @2e62978) — NEW in 254: serialize the 50ms sampler ring buffer into
	// EVENT_MOUSE_MOVE. Real mutex audit: the sampler goroutine appends
	// under the same Lock (mousetracking.go), so the Go critical section
	// matches the Java monitor exactly.
	c.MouseTracking.Lock.Lock()
	if !MouseTracked {
		c.MouseTracking.Length = 0
	} else if c.MouseClickButton != 0 || c.MouseTracking.Length >= 40 {
		c.Out.P1Isaac(CLIENTPROT_EVENT_MOUSE_MOVE) // Java: pIsaac(232) Client.java:2711
		c.Out.P1(0)                                // size placeholder, backpatched below
		var4 := c.Out.Pos
		var5 := 0 // Java: var5 — samples consumed this flush
		// Java: `var4 - out.data < 240` (Client.java:9356 @32f3062) — inert
		// as written (var4 is the START position, so the difference is never
		// positive and the 240-byte cap never trips); ported as written. See
		// the DEVIATION below for what the missing cap leads to.
		for var6 := 0; var6 < c.MouseTracking.Length && var4-c.Out.Pos < 240; var6++ {
			var5++
			var7 := c.MouseTracking.Y[var6]
			if var7 < 0 {
				var7 = 0
			} else if var7 > 502 {
				var7 = 502
			}
			var8 := c.MouseTracking.X[var6]
			if var8 < 0 {
				var8 = 0
			} else if var8 > 764 {
				var8 = 764
			}
			var9 := var7*765 + var8
			// Java: Client.java:2730-2734 — (-1,-1) is the mouse-left-window
			// sample; sentinel position 524287.
			if c.MouseTracking.Y[var6] == -1 && c.MouseTracking.X[var6] == -1 {
				var8 = -1
				var7 = -1
				var9 = 524287
			}
			if var8 != c.MouseTrackedX || var7 != c.MouseTrackedY {
				var10 := var8 - c.MouseTrackedX
				var11 := var7 - c.MouseTrackedY
				// DEVIATION: Java writes every queued sample. After a stall
				// of the game loop the sampler holds up to 500 positions
				// (2-4 bytes each); once the payload passes 255 bytes the
				// one-byte length written by psize1 wraps (run against the
				// Java loop: 200 moving samples -> 309 bytes, length byte
				// 53) and the server, which reads exactly that many bytes
				// for this var-byte packet, takes the rest as opcodes: the
				// outgoing stream is corrupt. Go stops before the sample
				// whose encoding would take the payload past 255 and leaves
				// it, and everything after it, for the next flush (the
				// shift below, dead code in Java, does that); the delta
				// state carries over, so the bytes are the ones Java's loop
				// would have gone on to write. A flush is therefore
				// byte-identical to Java's whenever Java's packet is
				// well-formed (payload <= 255 bytes) and differs only where
				// Java's length byte would wrap.
				size := 4
				if c.MouseTrackedDelta < 8 {
					size = 3
					if var10 >= -32 && var10 <= 31 && var11 >= -32 && var11 <= 31 {
						size = 2
					}
				}
				if c.Out.Pos-var4+size > 255 {
					var5-- // this sample is not consumed
					break
				}
				c.MouseTrackedX = var8
				c.MouseTrackedY = var7
				// Java: Client.java:2740-2752 — 2-byte packed small delta
				// (4-bit idle run + two 6-bit offsets), else 3-byte absolute
				// (flag 0x800000), else 4-byte absolute (flag 0xC0000000).
				if c.MouseTrackedDelta < 8 && var10 >= -32 && var10 <= 31 && var11 >= -32 && var11 <= 31 {
					var10 += 32
					var11 += 32
					c.Out.P2((c.MouseTrackedDelta << 12) + (var10 << 6) + var11)
					c.MouseTrackedDelta = 0
				} else if c.MouseTrackedDelta < 8 {
					c.Out.P3((c.MouseTrackedDelta << 19) + 8388608 + var9)
					c.MouseTrackedDelta = 0
				} else {
					c.Out.P4((c.MouseTrackedDelta << 19) + -1073741824 + var9)
					c.MouseTrackedDelta = 0
				}
			} else if c.MouseTrackedDelta < 2047 {
				c.MouseTrackedDelta++
			}
		}
		c.Out.PSize1(c.Out.Pos - var4)
		// Java: Client.java:2757-2766 — drop the consumed prefix; shift any
		// remainder down.
		if var5 >= c.MouseTracking.Length {
			c.MouseTracking.Length = 0
		} else {
			c.MouseTracking.Length -= var5
			for var12 := 0; var12 < c.MouseTracking.Length; var12++ {
				c.MouseTracking.X[var12] = c.MouseTracking.X[var12+var5]
				c.MouseTracking.Y[var12] = c.MouseTracking.Y[var12+var5]
			}
		}
	}
	c.MouseTracking.Lock.Unlock()
}

func (c *Client) GameLoop() {
	if c.SystemUpdateTimer > 1 {
		c.SystemUpdateTimer--
	}
	if c.PendingLogout > 0 {
		c.PendingLogout--
	}
	for i := 0; i < 5 && c.TcpIn(); i++ {
	}
	if !c.InGame {
		return
	}
	c.flushMouseTracking() // Java: inline, Client.java:9347-9396 @32f3062
	// Java: Client.java:2768-2794 @2e62978 — NEW in 254: EVENT_MOUSE_CLICK
	// with a 50ms-quantized time delta (cap 4095), button bit and y*765+x
	// position packed into one word.
	if c.MouseClickButton != 0 {
		var13 := (c.MouseClickTime - c.PrevMousePressTime) / 50
		if var13 > 4095 {
			var13 = 4095
		}
		c.PrevMousePressTime = c.MouseClickTime
		var15 := c.MouseClickY
		if var15 < 0 {
			var15 = 0
		} else if var15 > 502 {
			var15 = 502
		}
		var16 := c.MouseClickX
		if var16 < 0 {
			var16 = 0
		} else if var16 > 764 {
			var16 = 764
		}
		var17 := var15*765 + var16
		var18 := 0 // Java: byte var18 — 1 = right button
		if c.MouseClickButton == 2 {
			var18 = 1
		}
		var19 := int(var13)
		c.Out.P1Isaac(CLIENTPROT_EVENT_MOUSE_CLICK) // Java: pIsaac(234) Client.java:2793
		c.Out.P4((var19 << 20) + (var18 << 19) + var17)
	}
	// Java: Client.java:2796-2809 @2e62978 — NEW in 254: camera key state
	// sends EVENT_CAMERA_POSITION at most once per 20 cycles.
	if c.SendCameraDelay > 0 {
		c.SendCameraDelay--
	}
	if c.KeyHeld[1] == 1 || c.KeyHeld[2] == 1 || c.KeyHeld[3] == 1 || c.KeyHeld[4] == 1 {
		c.SendCamera = true
	}
	if c.SendCamera && c.SendCameraDelay <= 0 {
		c.SendCameraDelay = 20
		c.SendCamera = false
		c.Out.P1Isaac(CLIENTPROT_EVENT_CAMERA_POSITION) // Java: pIsaac(91) Client.java:2806
		c.Out.P2(c.OrbitCameraPitch)
		c.Out.P2(c.OrbitCameraYaw)
	}
	// Java: Client.java:2810-2822 @2e62978 — NEW in 254: EVENT_APPLET_FOCUS
	// on focus edges (focused trails hasFocus).
	if c.HasFocus && !c.Focused {
		c.Focused = true
		c.Out.P1Isaac(CLIENTPROT_EVENT_APPLET_FOCUS) // Java: pIsaac(8) Client.java:2813
		c.Out.P1(1)
	}
	if !c.HasFocus && c.Focused {
		c.Focused = false
		c.Out.P1Isaac(CLIENTPROT_EVENT_APPLET_FOCUS) // Java: pIsaac(8) Client.java:2819
		c.Out.P1(0)
	}
	// Java: client.updateGame (Client.java:2943) — updateSceneState() runs first
	// inside the in-game block, before updateLocChanges/updateAudio. Guarded so it
	// only fires once the OnDemand loader and a pending scene map exist.
	if c.OnDemand != nil && c.SceneMapLandData != nil {
		c.UpdateSceneState()
	}
	// Java: updateLocChanges() runs immediately after updateSceneState(),
	// before updateAudio and the entity updates (Client.java:2944). The 225
	// deob ran it after the entity updates; relocated for 244 parity.
	c.UpdateLocChanges()
	for i := 0; i < c.WaveCount; i++ {
		if c.WaveDelay[i] <= 0 {
			var4 := false
			// Java: try { ... } catch (Exception var10) {} (client.java:7336-7353)
			// — a per-wave audio exception (Wave.Generate/SaveWave/ReplayWave) is
			// silently swallowed so one bad sound can't crash the game loop. The
			// var4 retry flag (captured by reference) and the wave-removal logic
			// below stay OUTSIDE the guard, matching Java.
			func() {
				defer func() { _ = recover() }()
				if c.WaveIDs[i] != c.LastWaveID || c.WaveLoops[i] != c.LastWaveLoops {
					// Java: Wave.generate(waveIds[wave], waveLoops[wave]) (Client.java:3601 @176a85f)
					var5 := jagfx.Generate(c.WaveIDs[i], c.WaveLoops[i])
					if time.Now().UnixMilli()+int64(var5.Pos/22) > c.LastWaveStartTime+int64(c.LastWaveLength/22) {
						c.LastWaveLength = var5.Pos
						c.LastWaveStartTime = time.Now().UnixMilli()
						if c.SaveWave(var5.Data, var5.Pos) {
							c.LastWaveID = c.WaveIDs[i]
							c.LastWaveLoops = c.WaveLoops[i]
						} else {
							var4 = true
						}
					}
				} else if !c.ReplayWave() {
					var4 = true
				}
			}()
			if var4 && c.WaveDelay[i] != -5 {
				c.WaveDelay[i] = -5
			} else {
				c.WaveCount--
				for j := i; j < c.WaveCount; j++ {
					c.WaveIDs[j] = c.WaveIDs[j+1]
					c.WaveLoops[j] = c.WaveLoops[j+1]
					c.WaveDelay[j] = c.WaveDelay[j+1]
				}
				i--
			}
		} else {
			c.WaveDelay[i]--
		}
	}
	if c.NextMusicDelay > 0 {
		c.NextMusicDelay -= 20
		if c.NextMusicDelay < 0 {
			c.NextMusicDelay = 0
		}
		// Java: Client.java:2003-2008 @32f3062 — resume the deferred
		// background song by id over OnDemand archive 2 (the 225 SetMidi
		// name/CRC mechanism has no 244 source and its fields are never
		// populated here). 274 flips midiFading false→true (the resumed
		// song fades in).
		if c.NextMusicDelay == 0 && c.MidiActive && !LowMemory {
			c.MidiSong = c.NextMidiSong
			c.MidiFading = true
			c.OnDemand.Request(2, c.MidiSong)
		}
	}
	c.PacketCycle++
	if c.PacketCycle > 750 {
		c.LostCon()
	}
	c.UpdatePlayers()
	c.UpdateNpcs()
	c.UpdateEntityChats()
	// Java: 225 camera-key packet (opcode 189: arrow-key cameraMovedWrite send),
	// no 244 equivalent — the entire if(actionKey[1..4]) cameraMovedWrite/pIsaac(189)
	// block and the cameraMovedWrite field are absent in Java 244 (Client.java:2960
	// goes straight from updateEntityChats() to sceneDelta++) — removed.
	c.SceneDelta++
	if c.CrossMode != 0 {
		c.CrossCycle += 20
		if c.CrossCycle >= 400 {
			c.CrossMode = 0
		}
	}
	if c.SelectedArea != 0 {
		c.SelectedCycle++
		if c.SelectedCycle >= 15 {
			if c.SelectedArea == 2 {
				c.RedrawSidebar = true
			}
			if c.SelectedArea == 3 {
				c.RedrawChatback = true
			}
			c.SelectedArea = 0
		}
	}
	var6 := 0
	if c.ObjDragArea != 0 {
		c.ObjDragCycles++
		if c.MouseX > c.ObjGrabX+5 || c.MouseX < c.ObjGrabX-5 || c.MouseY > c.ObjGrabY+5 || c.MouseY < c.ObjGrabY-5 {
			c.ObjGrabThreshold = true
		}
		if c.MouseButton == 0 {
			if c.ObjDragArea == 2 {
				c.RedrawSidebar = true
			}
			if c.ObjDragArea == 3 {
				c.RedrawChatback = true
			}
			c.ObjDragArea = 0
			if c.ObjGrabThreshold && c.ObjDragCycles >= 5 {
				c.HoveredSlotParentID = -1
				c.HandleInput()
				if c.HoveredSlotParentID == c.ObjDragInterfaceID && c.HoveredSlot != c.ObjDragSlot {
					var13 := iftype.List[c.ObjDragInterfaceID]
					// Java: Client.java:3010-3033 (new in 244) — bank arrange-by-insert.
					// mode 1 shifts items between src and dst via successive swaps;
					// mode 0 is the plain swap. The mode byte is also sent to the server.
					mode := 0
					if c.BankArrangeMode == 1 && var13.ClientCode == 206 {
						mode = 1
					}
					if var13.InvSlotObjId[c.HoveredSlot] <= 0 {
						mode = 0
					}
					// Java: Client.java:3023-3030 @176a85f — new at 245.2:
					// swappable inventories move the dragged stack directly
					// into the target slot instead of swapping/inserting.
					if var13.Swappable {
						var6 := c.ObjDragSlot // Java: var6
						var7 := c.HoveredSlot // Java: var7
						var13.InvSlotObjId[var7] = var13.InvSlotObjId[var6]
						var13.InvSlotObjCount[var7] = var13.InvSlotObjCount[var6]
						var13.InvSlotObjId[var6] = -1
						var13.InvSlotObjCount[var6] = 0
					} else if mode == 1 {
						src := c.ObjDragSlot
						dst := c.HoveredSlot
						for src != dst {
							if src > dst {
								var13.SwapSlots(src, src-1)
								src--
							} else if src < dst {
								var13.SwapSlots(src, src+1)
								src++
							}
						}
					} else {
						var13.SwapSlots(c.ObjDragSlot, c.HoveredSlot)
					}
					c.Out.P1Isaac(CLIENTPROT_INV_BUTTOND) // Java: pIsaac(7) Client.java:3048
					c.Out.P2(c.ObjDragInterfaceID)
					c.Out.P2(c.ObjDragSlot)
					c.Out.P2(c.HoveredSlot)
					c.Out.P1(mode) // Java: Client.java:3041 — INV_BUTTOND is fixed length 7
				}
			} else if (c.MouseButtonsOption == 1 || c.IsAddFriendOption(c.MenuSize-1)) && c.MenuSize > 2 {
				c.ShowContextMenu()
			} else if c.MenuSize > 0 {
				c.UseMenuOption(c.MenuSize - 1)
			}
			c.SelectedCycle = 10
			c.MouseClickButton = 0
		}
	}
	// Java: field1596 (Client.java:2923-2928 @2e62978) — 254 CYCLELOGIC7,
	// NEW counter at the same updateGame anchor where 245.2 kept its
	// CYCLELOGIC3 (which moved to createMinimap).
	CycleLogic7++
	if CycleLogic7 > 62 {
		CycleLogic7 = 0
		c.Out.P1Isaac(CLIENTPROT_ANTICHEAT_CYCLELOGIC7) // Java: pIsaac(182) Client.java:2927
	}
	if world.ClickTileX != -1 {
		var12 := world.ClickTileX
		var6 = world.ClickTileZ
		var7 := c.TryMove(c.LocalPlayer.PathTileX[0], 0, true, var12, c.LocalPlayer.PathTileZ[0], 0, 0, var6, 0, 0, 0)
		world.ClickTileX = -1
		if var7 {
			c.CrossX = c.MouseClickX
			c.CrossY = c.MouseClickY
			c.CrossMode = 1
			c.CrossCycle = 0
		}
	}
	if c.MouseClickButton == 1 && c.ModalMessageSet { // Java: tutComMessage != null (Client.java:9567 @32f3062)
		c.ModalMessage = ""
		c.ModalMessageSet = false
		c.RedrawChatback = true
		c.MouseClickButton = 0
	}
	c.HandleMouseInput()
	c.MinimapLoop()
	c.HandleTabInput()
	c.HandleChatSettingsInput()
	if c.MouseButton == 1 || c.MouseClickButton == 1 {
		c.DragCycles++
	}
	if c.SceneState == 2 {
		c.UpdateOrbitCamera()
	}
	if c.SceneState == 2 && c.Cutscene {
		c.ApplyCutscene()
	}
	for i := range 5 {
		c.CameraModifierCycle[i]++
	}
	c.HandleInputKey()
	c.IdleCycles++
	if c.IdleCycles > 4500 {
		c.PendingLogout = 250
		c.IdleCycles -= 500
		c.Out.P1Isaac(CLIENTPROT_IDLE_TIMER) // Java: pIsaac(102) Client.java:3122
	}
	c.CameraOffsetCycle++
	if c.CameraOffsetCycle > 500 {
		c.CameraOffsetCycle = 0
		var6 = int(rand.Float64() * 8.0)
		if var6&0x1 == 1 {
			c.CameraAnticheatOffsetX += c.CameraOffsetXModifier
		}
		if var6&0x2 == 2 {
			c.CameraAnticheatOffsetZ += c.CameraOffsetZModifier
		}
		if var6&0x4 == 4 {
			c.CameraAnticheatAngle += c.CameraOffsetYawModifier
		}
	}
	if c.CameraAnticheatOffsetX < -50 {
		c.CameraOffsetXModifier = 2
	}
	if c.CameraAnticheatOffsetX > 50 {
		c.CameraOffsetXModifier = -2
	}
	if c.CameraAnticheatOffsetZ < -55 {
		c.CameraOffsetZModifier = 2
	}
	if c.CameraAnticheatOffsetZ > 55 {
		c.CameraOffsetZModifier = -2
	}
	if c.CameraAnticheatAngle < -40 {
		c.CameraOffsetYawModifier = 1
	}
	// Java: deob/client.java:7534 — `> 40`, symmetric with the `< -40` lower bound.
	if c.CameraAnticheatAngle > 40 {
		c.CameraOffsetYawModifier = -1
	}
	c.MinimapOffsetCycle++
	if c.MinimapOffsetCycle > 500 {
		c.MinimapOffsetCycle = 0
		var6 = int(rand.Float64() * 8.0)
		if var6&0x1 == 1 {
			c.MinimapAnticheatAngle += c.MinimapAngleModifier
		}
		if var6&0x2 == 2 {
			c.MinimapZoom += c.MinimapZoomModifier
		}
	}
	if c.MinimapAnticheatAngle < -60 {
		c.MinimapAngleModifier = 2
	}
	if c.MinimapAnticheatAngle > 60 {
		c.MinimapAngleModifier = -2
	}
	if c.MinimapZoom < -20 {
		c.MinimapZoomModifier = 1
	}
	if c.MinimapZoom > 10 {
		c.MinimapZoomModifier = -1
	}
	// 245.2's CYCLELOGIC4 block here was removed in 254 (254 CYCLELOGIC4
	// is the handleInputKey preamble — Client.java:4264-4271 @2e62978).
	c.HeartbeatTimer++
	if c.HeartbeatTimer > 50 {
		c.Out.P1Isaac(CLIENTPROT_NO_TIMEOUT) // Java: pIsaac(206)
	}
	if c.Stream != nil && c.Out.Pos > 0 {
		// Java: try { stream.write(...); out.pos = 0; heartbeatTimer = 0; }
		//   catch (IOException) { tryReconnect(); }
		//   catch (Exception)   { logout(); }
		// (client.java:7569-7580). ClientStream.Write returns a single untyped
		// error for the IOException arm (-> LostCon); a genuine runtime
		// panic maps to Java's catch (Exception) -> logout via this recover.
		func() {
			defer func() {
				if recover() != nil {
					c.Logout()
				}
			}()
			if err := c.Stream.Write(c.Out.Data, c.Out.Pos, 0); err != nil {
				c.LostCon()
			} else {
				c.Out.Pos = 0
				c.HeartbeatTimer = 0
			}
		}()
	}
}

func (c *Client) DrawTooltip() {
	if c.MenuSize < 2 && c.UseMode == 0 && c.SpellSelected == 0 {
		return
	}
	var2 := ""
	if c.UseMode == 1 && c.MenuSize < 2 {
		var2 = "Use " + c.ObjSelectedName + " with..."
	} else if c.SpellSelected == 1 && c.MenuSize < 2 {
		var2 = c.SpellCaption + "..."
	} else {
		var2 = c.MenuOption[c.MenuSize-1]
	}
	if c.MenuSize > 2 {
		var2 = var2 + "@whi@ / " + strconv.Itoa(c.MenuSize-2) + " more options"
	}
	c.B12.DrawStringTooltip(clientextras.LoopCycle/1000, true, 15, 0xFFFFFF, var2, 4)
}

// Java: addMapAnim (Client.java:5531+ @2e62978; was pushSpotanims).
func (c *Client) AddMapAnim() {
	for var2 := c.Spotanims.Head(); var2 != nil; var2 = c.Spotanims.Next() {
		v := var2.Value
		if v.Level != c.CurrentLevel || v.SeqComplete {
			var2.Unlink()
		} else if clientextras.LoopCycle >= v.StartCycle {
			v.Update(c.SceneDelta)
			if v.SeqComplete {
				var2.Unlink()
			} else {
				c.Scene.AddTemporary1(v.Z, 60, 0, v.X, -1, false, v, v.Y, v.Level)
			}
		}
	}
}

func (c *Client) GetCodeBase() string {
	// Java: getCodeBase() (deob/client.java:7618-7628) — applet API. The URL is
	// platform-specific (see codebase_native.go / codebase_js.go): the native
	// standalone build returns the configured -ondemand-server base URL
	// (clientextras.OndemandBaseURL; default http://127.0.0.1:8080; Java's
	// frame!=null STANDALONE branch), while the js/wasm browser build returns
	// the page's own origin so cache fetches are same-origin — matching the
	// applet's document-base semantics (frame==null branch) and the Client-TS
	// relative-path fetches, and pairing with signlink.ConfigureTransport, which
	// derives the WebSocket target from the same window.location.
	return codeBaseURL()
}

// SetHighMem is Java: setHighMemory (deob/client.java:7632).
func SetHighMem() {
	world.LowMemory = false
	pix3d.LowMem = false
	LowMemory = false
	clientbuild.LowMemory = false
}

func (c *Client) TryMove(arg0, arg1 int, arg2 bool, arg3, arg4, arg6, arg7, arg8, arg9, arg10, arg11 int) bool {
	var13 := 104
	var14 := 104
	for i := range var13 {
		for j := range var14 {
			c.BFSDirection[i][j] = 0
			c.BFSCost[i][j] = 99999999
		}
	}
	var16 := arg0
	var17 := arg4
	c.BFSDirection[arg0][arg4] = 99
	c.BFSCost[arg0][arg4] = 0
	var18 := 0
	var19 := 0
	c.BFSStepX[var18] = arg0
	var28 := var18 + 1
	c.BFSStepZ[var18] = arg4
	var20 := false
	var21 := len(c.BFSStepX)
	var22 := c.LevelCollisionMap[c.CurrentLevel].Flags
	var23 := 0
	for var19 != var28 {
		var16 = c.BFSStepX[var19]
		var17 = c.BFSStepZ[var19]
		var19 = (var19 + 1) % var21
		if var16 == arg3 && var17 == arg8 {
			var20 = true
			break
		}
		if arg10 != 0 {
			if (arg10 < 5 || arg10 == 10) && c.LevelCollisionMap[c.CurrentLevel].TestWall(arg9, arg8, arg10-1, var17, arg3, var16) {
				var20 = true
				break
			}
			if arg10 < 10 && c.LevelCollisionMap[c.CurrentLevel].TestWDecor(arg9, arg10-1, var16, arg3, var17, arg8) {
				var20 = true
				break
			}
		}
		if arg1 != 0 && arg7 != 0 && c.LevelCollisionMap[c.CurrentLevel].TestLoc(var17, arg7, var16, arg3, arg11, arg8, arg1) {
			var20 = true
			break
		}
		var23 = c.BFSCost[var16][var17] + 1
		if var16 > 0 && c.BFSDirection[var16-1][var17] == 0 && var22[var16-1][var17]&0x280108 == 0 {
			c.BFSStepX[var28] = var16 - 1
			c.BFSStepZ[var28] = var17
			var28 = (var28 + 1) % var21
			c.BFSDirection[var16-1][var17] = 2
			c.BFSCost[var16-1][var17] = var23
		}
		if var16 < var13-1 && c.BFSDirection[var16+1][var17] == 0 && var22[var16+1][var17]&0x280180 == 0 {
			c.BFSStepX[var28] = var16 + 1
			c.BFSStepZ[var28] = var17
			var28 = (var28 + 1) % var21
			c.BFSDirection[var16+1][var17] = 8
			c.BFSCost[var16+1][var17] = var23
		}
		if var17 > 0 && c.BFSDirection[var16][var17-1] == 0 && var22[var16][var17-1]&0x280102 == 0 {
			c.BFSStepX[var28] = var16
			c.BFSStepZ[var28] = var17 - 1
			var28 = (var28 + 1) % var21
			c.BFSDirection[var16][var17-1] = 1
			c.BFSCost[var16][var17-1] = var23
		}
		if var17 < var14-1 && c.BFSDirection[var16][var17+1] == 0 && var22[var16][var17+1]&0x280120 == 0 {
			c.BFSStepX[var28] = var16
			c.BFSStepZ[var28] = var17 + 1
			var28 = (var28 + 1) % var21
			c.BFSDirection[var16][var17+1] = 4
			c.BFSCost[var16][var17+1] = var23
		}
		if var16 > 0 && var17 > 0 && c.BFSDirection[var16-1][var17-1] == 0 && var22[var16-1][var17-1]&0x28010E == 0 && var22[var16-1][var17]&0x280108 == 0 && var22[var16][var17-1]&0x280102 == 0 {
			c.BFSStepX[var28] = var16 - 1
			c.BFSStepZ[var28] = var17 - 1
			var28 = (var28 + 1) % var21
			c.BFSDirection[var16-1][var17-1] = 3
			c.BFSCost[var16-1][var17-1] = var23
		}
		if var16 < var13-1 && var17 > 0 && c.BFSDirection[var16+1][var17-1] == 0 && var22[var16+1][var17-1]&0x280183 == 0 && var22[var16+1][var17]&0x280180 == 0 && var22[var16][var17-1]&0x280102 == 0 {
			c.BFSStepX[var28] = var16 + 1
			c.BFSStepZ[var28] = var17 - 1
			var28 = (var28 + 1) % var21
			c.BFSDirection[var16+1][var17-1] = 9
			c.BFSCost[var16+1][var17-1] = var23
		}
		if var16 > 0 && var17 < var14-1 && c.BFSDirection[var16-1][var17+1] == 0 && var22[var16-1][var17+1]&0x280138 == 0 && var22[var16-1][var17]&0x280108 == 0 && var22[var16][var17+1]&0x280120 == 0 {
			c.BFSStepX[var28] = var16 - 1
			c.BFSStepZ[var28] = var17 + 1
			var28 = (var28 + 1) % var21
			c.BFSDirection[var16-1][var17+1] = 6
			c.BFSCost[var16-1][var17+1] = var23
		}
		if var16 < var13-1 && var17 < var14-1 && c.BFSDirection[var16+1][var17+1] == 0 && var22[var16+1][var17+1]&0x2801E0 == 0 && var22[var16+1][var17]&0x280180 == 0 && var22[var16][var17+1]&0x280120 == 0 {
			c.BFSStepX[var28] = var16 + 1
			c.BFSStepZ[var28] = var17 + 1
			var28 = (var28 + 1) % var21
			c.BFSDirection[var16+1][var17+1] = 12
			c.BFSCost[var16+1][var17+1] = var23
		}
	}
	c.TryMoveNearest = 0
	if !var20 {
		if arg2 {
			var23 = 100
			for i := 1; i < 2; i++ {
				for j := arg3 - i; j <= arg3+i; j++ {
					for k := arg8 - i; k <= arg8+i; k++ {
						if j >= 0 && k >= 0 && j < 104 && k < 104 && c.BFSCost[j][k] < var23 {
							var23 = c.BFSCost[j][k]
							var16 = j
							var17 = k
							c.TryMoveNearest = 1
							var20 = true
						}
					}
				}
				if var20 {
					break
				}
			}
		}
		if !var20 {
			return false
		}
	}
	var29 := 0
	c.BFSStepX[var29] = var16
	var19 = var29 + 1
	c.BFSStepZ[var29] = var17
	var24 := c.BFSDirection[var16][var17]
	var23 = var24
	for var16 != arg0 || var17 != arg4 {
		if var23 != var24 {
			var24 = var23
			c.BFSStepX[var19] = var16
			c.BFSStepZ[var19] = var17
			var19++
		}
		if var23&0x2 != 0 {
			var16++
		} else if var23&0x8 != 0 {
			var16--
		}
		if var23&0x1 != 0 {
			var17++
		} else if var23&0x4 != 0 {
			var17--
		}
		var23 = c.BFSDirection[var16][var17]
	}
	if var19 > 0 {
		var21 = min(var19, 25)
		var19--
		var25 := c.BFSStepX[var19]
		var26 := c.BFSStepZ[var19]
		if arg6 == 0 {
			c.Out.P1Isaac(CLIENTPROT_MOVE_GAMECLICK) // Java: pIsaac(182) Client.java:7065
			c.Out.P1(var21 + var21 + 3)
		}
		if arg6 == 1 {
			c.Out.P1Isaac(CLIENTPROT_MOVE_MINIMAPCLICK) // Java: pIsaac(198) Client.java:7070
			c.Out.P1(var21 + var21 + 3 + 14)
		}
		if arg6 == 2 {
			c.Out.P1Isaac(CLIENTPROT_MOVE_OPCLICK) // Java: pIsaac(216) Client.java:7075
			c.Out.P1(var21 + var21 + 3)
		}
		if c.KeyHeld[5] == 1 {
			c.Out.P1(1)
		} else {
			c.Out.P1(0)
		}
		c.Out.P2(var25 + c.SceneBaseTileX)
		c.Out.P2(var26 + c.SceneBaseTileZ)
		c.FlagSceneTileX = c.BFSStepX[0]
		c.FlagSceneTileZ = c.BFSStepZ[0]
		for i := 1; i < var21; i++ {
			var19--
			c.Out.P1(c.BFSStepX[var19] - var25)
			c.Out.P1(c.BFSStepZ[var19] - var26)
		}
		return true
	} else if arg6 == 1 {
		return false
	} else {
		return true
	}
}

func FormatObjCount(arg1 int) string {
	if arg1 < 100_000 {
		return strconv.Itoa(arg1)
	}
	if arg1 < 10_000_000 {
		return strconv.Itoa(arg1/1_000) + "K"
	}
	return strconv.Itoa(arg1/1_000_000) + "M"
}

func (c *Client) GetPlayer(arg0 *io.Packet, arg1 int) {
	c.EntityRemovalCount = 0
	c.EntityUpdateCount = 0
	c.GetPlayerLocal(arg0)
	c.GetPlayerOldVis(arg0)
	c.GetPlayerNewVis(arg1, arg0)
	c.GetPlayerExtended1(arg0)
	for i := range c.EntityRemovalCount {
		var5 := c.EntityRemovalIDs[i]
		if c.Players[var5].Cycle != clientextras.LoopCycle {
			c.Players[var5] = nil
		}
	}
	if arg0.Pos != arg1 {
		msg := "Error packet size mismatch in getplayer pos:" + strconv.Itoa(arg0.Pos) + " psize:" + strconv.Itoa(arg1)
		signlink.ReportErrorFunc(msg)
		panic("eek") // Java: throw new RuntimeException("eek") (Client.java:7735 @32f3062)
	}
	for i := range c.PlayerCount {
		if c.Players[c.PlayerIDs[i]] == nil {
			msg := c.Username + " null entry in pl list - pos:" + strconv.Itoa(i) + " size:" + strconv.Itoa(c.PlayerCount)
			signlink.ReportErrorFunc(msg)
			panic("eek") // Java: throw new RuntimeException("eek") (Client.java:7740 @32f3062)
		}
	}
}

func (c *Client) UpdateInterfaceAnimation(arg0, arg1 int) bool {
	var4 := false
	var5 := iftype.List[arg0]
	for i := 0; i < len(var5.ChildID) && var5.ChildID[i] != -1; i++ {
		var7 := iftype.List[var5.ChildID[i]]
		if var7.Type == 1 {
			// Java `|=` evaluates both sides; Go `||` short-circuits, which
			// would skip the recursive tick once var4 is true.
			if c.UpdateInterfaceAnimation(var7.Id, arg1) {
				var4 = true
			}
		}
		if var7.Type == 6 && (var7.Anim != -1 || var7.ActiveAnim != -1) {
			var8 := c.GetIfActive(var7)
			var9 := 0
			if var8 {
				var9 = var7.ActiveAnim
			} else {
				var9 = var7.Anim
			}
			if var9 != -1 {
				var10 := seqtype.List[var9]
				var7.SeqCycle += arg1
				for var7.SeqCycle > var10.GetDelay(var7.SeqFrame) {
					var7.SeqCycle -= var10.GetDelay(var7.SeqFrame) + 1
					var7.SeqFrame++
					if var7.SeqFrame >= var10.NumFrames {
						var7.SeqFrame -= var10.ReplayOff
						if var7.SeqFrame < 0 || var7.SeqFrame >= var10.NumFrames {
							var7.SeqFrame = 0
						}
					}
					var4 = true
				}
			}
		}
	}
	return var4
}

func (c *Client) AddChat(arg0 int, arg1 string, arg3 string) {
	if arg0 == 0 && c.TutLayerID != -1 {
		c.ModalMessage = arg1
		c.ModalMessageSet = true // Java: tutComMessage = arg3, non-null even when empty (Client.java:3788 @32f3062)
		c.MouseClickButton = 0
	}
	if c.ChatComId == -1 {
		c.RedrawChatback = true
	}
	for i := 99; i > 0; i-- {
		c.MessageType[i] = c.MessageType[i-1]
		c.MessageSender[i] = c.MessageSender[i-1]
		c.MessageSenderNull[i] = c.MessageSenderNull[i-1]
		c.MessageText[i] = c.MessageText[i-1]
		c.MessageTextSet[i] = c.MessageTextSet[i-1]
	}
	c.MessageType[0] = arg0
	c.MessageSender[0] = arg3
	c.MessageSenderNull[0] = false
	c.MessageText[0] = arg1
	c.MessageTextSet[0] = true // Java: chatText[0] = arg3 — non-null even when empty (Client.java:3801 @32f3062)
}

// addChatSender is addChat with Java's nullable username argument: the two
// callers that pass a player's name pass null while that player has no
// appearance yet (Client.java:7324, 10388 @32f3062). name then holds "null".
func (c *Client) addChatSender(arg0 int, arg1 string, name string, nameNull bool) {
	c.AddChat(arg0, arg1, name)
	c.MessageSenderNull[0] = nameNull
}

func (c *Client) ResetInterfaceAnimation(arg1 int) {
	var3 := iftype.List[arg1]
	for i := 0; i < len(var3.ChildID) && var3.ChildID[i] != -1; i++ {
		var5 := iftype.List[var3.ChildID[i]]
		if var5.Type == 1 {
			c.ResetInterfaceAnimation(var5.Id)
		}
		var5.SeqFrame = 0
		var5.SeqCycle = 0
	}
}

func (c *Client) DelFriend(arg1 int64) {
	if arg1 == 0 {
		return
	}
	for i := range c.FriendCount {
		if c.FriendName37[i] == arg1 {
			c.FriendCount--
			c.RedrawSidebar = true
			for j := i; j < c.FriendCount; j++ {
				c.FriendName[j] = c.FriendName[j+1]
				c.FriendWorld[j] = c.FriendWorld[j+1]
				c.FriendName37[j] = c.FriendName37[j+1]
			}
			c.Out.P1Isaac(CLIENTPROT_FRIENDLIST_DEL) // Java: pIsaac(61) Client.java:11485
			c.Out.P8(arg1)
			return
		}
	}
}

// GetIfActive — Java: getIfActive (Client.java:9756 @2e62978; was
// executeInterfaceScript / Go ExecuteInterfaceScript in 245.2; body
// unchanged, rename adopted with the GetIfVar rework).
func (c *Client) GetIfActive(arg1 *iftype.IfType) bool {
	if arg1.ScriptComparator == nil {
		return false
	}
	for i := range len(arg1.ScriptComparator) {
		var4 := c.GetIfVar(i, arg1)
		var5 := arg1.ScriptOperand[i]
		if arg1.ScriptComparator[i] == 2 {
			if var4 >= var5 {
				return false
			}
		} else if arg1.ScriptComparator[i] == 3 {
			if var4 <= var5 {
				return false
			}
		} else if arg1.ScriptComparator[i] == 4 {
			if var4 == var5 {
				return false
			}
		} else if var4 != var5 {
			return false
		}
	}
	return true
}

// Java: minimapLoop (Client.java:10154 @32f3062) — 274 rename of 254 handleMinimapInput.
func (c *Client) MinimapLoop() {
	// Java: Client.java:10155 @32f3062 — 274 adds the minimapState gate:
	// click-to-walk on the minimap is disabled unless state is 0.
	if c.MinimapState != 0 || c.MouseClickButton != 1 {
		return
	}
	var2 := c.MouseClickX - 25 - 550 // Java: Client.java:10157 @32f3062
	var3 := c.MouseClickY - 5 - 4    // Java: Client.java:10158 @32f3062
	if var2 < 0 || var3 < 0 || var2 >= 146 || var3 >= 151 {
		return
	}
	var2 -= 73
	var3 -= 75
	var4 := (c.OrbitCameraYaw + c.MinimapAnticheatAngle) & 0x7FF
	var5 := pix3d.SinTable[var4]
	var6 := pix3d.CosTable[var4]
	var12 := (var5 * (c.MinimapZoom + 256)) >> 8
	var13 := (var6 * (c.MinimapZoom + 256)) >> 8
	var7 := (var3*var12 + var2*var13) >> 11
	var8 := (var3*var13 - var2*var12) >> 11
	var9 := (c.LocalPlayer.X + var7) >> 7
	var10 := (c.LocalPlayer.Z - var8) >> 7
	var11 := c.TryMove(c.LocalPlayer.PathTileX[0], 0, true, var9, c.LocalPlayer.PathTileZ[0], 1, 0, var10, 0, 0, 0)
	if !var11 {
		return
	}
	c.Out.P1(var2)
	c.Out.P1(var3)
	c.Out.P2(c.OrbitCameraYaw)
	c.Out.P1(57)
	c.Out.P1(c.MinimapAnticheatAngle)
	c.Out.P1(c.MinimapZoom)
	c.Out.P1(89)
	c.Out.P2(c.LocalPlayer.X)
	c.Out.P2(c.LocalPlayer.Z)
	c.Out.P1(c.TryMoveNearest)
	c.Out.P1(63)
}

func (c *Client) HandleMouseInput() {
	if c.ObjDragArea != 0 {
		return
	}
	var2 := c.MouseClickButton
	if c.SpellSelected == 1 && c.MouseClickX >= 516 && c.MouseClickY >= 160 && c.MouseClickX <= 765 && c.MouseClickY <= 205 {
		var2 = 0
	}
	var3 := 0
	var4 := 0
	var5 := 0
	if !c.MenuVisible {
		if var2 == 1 && c.MenuSize > 0 {
			var3 = c.MenuAction[c.MenuSize-1]
			if var3 == 582 || var3 == 113 || var3 == 555 || var3 == 331 || var3 == 354 || var3 == 694 || var3 == 962 || var3 == 795 || var3 == 681 || var3 == 100 || var3 == 102 || var3 == 1328 {
				var4 = c.MenuParamB[c.MenuSize-1]
				var5 = c.MenuParamC[c.MenuSize-1]
				var6 := iftype.List[var5]
				// Java: com.draggable || com.swappable (Client.java:4081
				// @176a85f) — 245.2 widens drag eligibility to swappable
				// inventories.
				if var6.Draggable || var6.Swappable {
					c.ObjGrabThreshold = false
					c.ObjDragCycles = 0
					c.ObjDragInterfaceID = var5
					c.ObjDragSlot = var4
					c.ObjDragArea = 2
					c.ObjGrabX = c.MouseClickX
					c.ObjGrabY = c.MouseClickY
					if iftype.List[var5].Layer == c.MainLayerID {
						c.ObjDragArea = 1
					}
					if iftype.List[var5].Layer == c.ChatComId {
						c.ObjDragArea = 3
					}
					return
				}
			}
		}
		if var2 == 1 && (c.MouseButtonsOption == 1 || c.IsAddFriendOption(c.MenuSize-1)) && c.MenuSize > 2 {
			var2 = 2
		}
		if var2 == 1 && c.MenuSize > 0 {
			c.UseMenuOption(c.MenuSize - 1)
		}
		if var2 != 2 || c.MenuSize <= 0 {
			return
		}
		c.ShowContextMenu()
		return
	}
	if var2 != 1 {
		var3 = c.MouseX
		var4 = c.MouseY
		if c.MenuArea == 0 {
			var3 -= 4
			var4 -= 4
		}
		if c.MenuArea == 1 {
			var3 -= 553
			var4 -= 205
		}
		if c.MenuArea == 2 {
			var3 -= 17
			var4 -= 357
		}
		if var3 < c.MenuX-10 || var3 > c.MenuX+c.MenuWidth+10 || var4 < c.MenuY-10 || var4 > c.MenuY+c.MenuHeight+10 {
			c.MenuVisible = false
			if c.MenuArea == 1 {
				c.RedrawSidebar = true
			}
			if c.MenuArea == 2 {
				c.RedrawChatback = true
			}
		}
	}
	if var2 != 1 {
		return
	}
	var3 = c.MenuX
	var4 = c.MenuY
	var5 = c.MenuWidth
	var11 := c.MouseClickX
	var7 := c.MouseClickY
	if c.MenuArea == 0 {
		var11 -= 4
		var7 -= 4
	}
	if c.MenuArea == 1 {
		var11 -= 553
		var7 -= 205
	}
	if c.MenuArea == 2 {
		var11 -= 17
		var7 -= 357
	}
	var8 := -1
	for i := range c.MenuSize {
		var10 := var4 + 31 + (c.MenuSize-1-i)*15
		if var11 > var3 && var11 < var3+var5 && var7 > var10-13 && var7 < var10+3 {
			var8 = i
		}
	}
	if var8 != -1 {
		c.UseMenuOption(var8)
	}
	c.MenuVisible = false
	if c.MenuArea == 1 {
		c.RedrawSidebar = true
	}
	if c.MenuArea == 2 {
		c.RedrawChatback = true
	}
}

func (c *Client) ApplyCutscene() {
	var2 := c.CutsceneSrcLocalTileX*128 + 64
	var3 := c.CutsceneSrcLocalTileZ*128 + 64
	// Java: getHeightmapY takes SCENE coords (tile*128+64) and >>7s them
	// internally (Client.java:4478); passing raw tile indices sampled the
	// heightmap near the origin.
	var4 := c.GetHeightMapY(c.CurrentLevel, var2, var3) - c.CutsceneSrcHeight
	if c.CameraX < var2 {
		c.CameraX += c.CutsceneMoveSpeed + (var2-c.CameraX)*c.CutsceneMoveAcceleration/1000
		if c.CameraX > var2 {
			c.CameraX = var2
		}
	}
	if c.CameraX > var2 {
		c.CameraX -= c.CutsceneMoveSpeed + (c.CameraX-var2)*c.CutsceneMoveAcceleration/1000
		if c.CameraX < var2 {
			c.CameraX = var2
		}
	}
	if c.CameraY < var4 {
		c.CameraY += c.CutsceneMoveSpeed + (var4-c.CameraY)*c.CutsceneMoveAcceleration/1000
		if c.CameraY > var4 {
			c.CameraY = var4
		}
	}
	if c.CameraY > var4 {
		c.CameraY -= c.CutsceneMoveSpeed + (c.CameraY-var4)*c.CutsceneMoveAcceleration/1000
		if c.CameraY < var4 {
			c.CameraY = var4
		}
	}
	if c.CameraZ < var3 {
		c.CameraZ += c.CutsceneMoveSpeed + (var3-c.CameraZ)*c.CutsceneMoveAcceleration/1000
		if c.CameraZ > var3 {
			c.CameraZ = var3
		}
	}
	if c.CameraZ > var3 {
		c.CameraZ -= c.CutsceneMoveSpeed + (c.CameraZ-var3)*c.CutsceneMoveAcceleration/1000
		if c.CameraZ < var3 {
			c.CameraZ = var3
		}
	}
	var2 = c.CutsceneDstLocalTileX*128 + 64
	var3 = c.CutsceneDstLocalTileZ*128 + 64
	var4 = c.GetHeightMapY(c.CurrentLevel, var2, var3) - c.CutsceneDstHeight // Java: scene coords (Client.java:4642)
	var5 := var2 - c.CameraX
	var6 := var4 - c.CameraY
	var7 := var3 - c.CameraZ
	var8 := int(math.Sqrt(float64(var5*var5 + var7*var7)))
	var9 := int(math.Atan2(float64(var6), float64(var8))*325.949) & 0x7FF
	var10 := int(math.Atan2(float64(var5), float64(var7))*-325.949) & 0x7FF
	if var9 < 128 {
		var9 = 128
	}
	if var9 > 383 {
		var9 = 383
	}
	if c.CameraPitch < var9 {
		c.CameraPitch += c.CutsceneRotateSpeed + (var9-c.CameraPitch)*c.CutsceneRotateAcceleration/1000
		if c.CameraPitch > var9 {
			c.CameraPitch = var9
		}
	}
	if c.CameraPitch > var9 {
		c.CameraPitch -= c.CutsceneRotateSpeed + (c.CameraPitch-var9)*c.CutsceneRotateAcceleration/1000
		if c.CameraPitch < var9 {
			c.CameraPitch = var9
		}
	}
	var11 := var10 - c.CameraYaw
	if var11 > 0x400 {
		var11 -= 2048
	}
	if var11 < -0x400 {
		var11 += 2048
	}
	if var11 > 0 {
		c.CameraYaw += c.CutsceneRotateSpeed + var11*c.CutsceneRotateAcceleration/1000
		c.CameraYaw &= 0x7FF
	}
	if var11 < 0 {
		c.CameraYaw -= c.CutsceneRotateSpeed + -var11*c.CutsceneRotateAcceleration/1000
		c.CameraYaw &= 0x7FF
	}
	var12 := var10 - c.CameraYaw
	if var12 > 0x400 {
		var12 -= 2048
	}
	if var12 < -0x400 {
		var12 += 2048
	}
	if var12 < 0 && var11 > 0 || var12 > 0 && var11 < 0 {
		c.CameraYaw = var10
	}
}

// HandleTabInput selects a sidebar tab from a click in the tab strips.
// Java: handleTabInput (Client.java:3923-3996 @2e62978) — 254 turned the
// 245.2 else-if chain into independent ifs. NOT cosmetic: adjacent tab
// rects overlap by a few pixels (e.g. 569-573 between tabs 0 and 1), so
// independent ifs make boundary clicks last-match-wins where the chain was
// first-match-wins.
func (c *Client) HandleTabInput() {
	if c.MouseClickButton != 1 {
		return
	}
	if c.MouseClickX >= 539 && c.MouseClickX <= 573 && c.MouseClickY >= 169 && c.MouseClickY < 205 && c.TabInterfaceID[0] != -1 {
		c.RedrawSidebar = true
		c.SideTab = 0
		c.RedrawSideIcons = true
	}
	if c.MouseClickX >= 569 && c.MouseClickX <= 599 && c.MouseClickY >= 168 && c.MouseClickY < 205 && c.TabInterfaceID[1] != -1 {
		c.RedrawSidebar = true
		c.SideTab = 1
		c.RedrawSideIcons = true
	}
	if c.MouseClickX >= 597 && c.MouseClickX <= 627 && c.MouseClickY >= 168 && c.MouseClickY < 205 && c.TabInterfaceID[2] != -1 {
		c.RedrawSidebar = true
		c.SideTab = 2
		c.RedrawSideIcons = true
	}
	if c.MouseClickX >= 625 && c.MouseClickX <= 669 && c.MouseClickY >= 168 && c.MouseClickY < 203 && c.TabInterfaceID[3] != -1 {
		c.RedrawSidebar = true
		c.SideTab = 3
		c.RedrawSideIcons = true
	}
	if c.MouseClickX >= 666 && c.MouseClickX <= 696 && c.MouseClickY >= 168 && c.MouseClickY < 205 && c.TabInterfaceID[4] != -1 {
		c.RedrawSidebar = true
		c.SideTab = 4
		c.RedrawSideIcons = true
	}
	if c.MouseClickX >= 694 && c.MouseClickX <= 724 && c.MouseClickY >= 168 && c.MouseClickY < 205 && c.TabInterfaceID[5] != -1 {
		c.RedrawSidebar = true
		c.SideTab = 5
		c.RedrawSideIcons = true
	}
	if c.MouseClickX >= 722 && c.MouseClickX <= 756 && c.MouseClickY >= 169 && c.MouseClickY < 205 && c.TabInterfaceID[6] != -1 {
		c.RedrawSidebar = true
		c.SideTab = 6
		c.RedrawSideIcons = true
	}
	if c.MouseClickX >= 540 && c.MouseClickX <= 574 && c.MouseClickY >= 466 && c.MouseClickY < 502 && c.TabInterfaceID[7] != -1 {
		c.RedrawSidebar = true
		c.SideTab = 7
		c.RedrawSideIcons = true
	}
	if c.MouseClickX >= 572 && c.MouseClickX <= 602 && c.MouseClickY >= 466 && c.MouseClickY < 503 && c.TabInterfaceID[8] != -1 {
		c.RedrawSidebar = true
		c.SideTab = 8
		c.RedrawSideIcons = true
	}
	if c.MouseClickX >= 599 && c.MouseClickX <= 629 && c.MouseClickY >= 466 && c.MouseClickY < 503 && c.TabInterfaceID[9] != -1 {
		c.RedrawSidebar = true
		c.SideTab = 9
		c.RedrawSideIcons = true
	}
	if c.MouseClickX >= 627 && c.MouseClickX <= 671 && c.MouseClickY >= 467 && c.MouseClickY < 502 && c.TabInterfaceID[10] != -1 {
		c.RedrawSidebar = true
		c.SideTab = 10
		c.RedrawSideIcons = true
	}
	if c.MouseClickX >= 669 && c.MouseClickX <= 699 && c.MouseClickY >= 466 && c.MouseClickY < 503 && c.TabInterfaceID[11] != -1 {
		c.RedrawSidebar = true
		c.SideTab = 11
		c.RedrawSideIcons = true
	}
	if c.MouseClickX >= 696 && c.MouseClickX <= 726 && c.MouseClickY >= 466 && c.MouseClickY < 503 && c.TabInterfaceID[12] != -1 {
		c.RedrawSidebar = true
		c.SideTab = 12
		c.RedrawSideIcons = true
	}
	if c.MouseClickX >= 724 && c.MouseClickX <= 758 && c.MouseClickY >= 466 && c.MouseClickY < 502 && c.TabInterfaceID[13] != -1 {
		c.RedrawSidebar = true
		c.SideTab = 13
		c.RedrawSideIcons = true
	}
	// 245.2's trailing CYCLELOGIC1 block here was removed in 254
	// (handleTabInput delta also noted by WS6; 254 CYCLELOGIC1 lives in
	// addProjectiles — Client.java:5501-5527 @2e62978).
}

func (c *Client) HandleSocialMenuOption(arg0 *iftype.IfType) bool {
	var3 := arg0.ClientCode
	// Java: 244 extends the friend ranges with 701-900 (friends 100..199)
	// and a 4-way index adjust (Client.java:11255-11263).
	if (var3 >= 1 && var3 <= 200) || (var3 >= 701 && var3 <= 900) {
		if var3 >= 801 {
			var3 -= 701
		} else if var3 >= 701 {
			var3 -= 601
		} else if var3 >= 101 {
			var3 -= 101
		} else {
			var3--
		}
		c.MenuOption[c.MenuSize] = "Remove @whi@" + c.FriendName[var3]
		c.MenuAction[c.MenuSize] = 513
		c.MenuSize++
		c.MenuOption[c.MenuSize] = "Message @whi@" + c.FriendName[var3]
		c.MenuAction[c.MenuSize] = 902
		c.MenuSize++
		return true
	} else if var3 >= 401 && var3 <= 500 {
		c.MenuOption[c.MenuSize] = "Remove @whi@" + arg0.Text
		c.MenuAction[c.MenuSize] = 884
		c.MenuSize++
		return true
	} else {
		return false
	}
}

func (c *Client) GetNpcPosOldVis(arg1 *io.Packet) {
	arg1.AccessBits()
	var4 := arg1.GBit(8)
	if var4 < c.NPCCount {
		for i := var4; i < c.NPCCount; i++ {
			c.EntityRemovalIDs[c.EntityRemovalCount] = c.NPCIDs[i]
			c.EntityRemovalCount++
		}
	}
	if var4 > c.NPCCount {
		msg := c.Username + " Too many npcs"
		signlink.ReportErrorFunc(msg)
		panic("eek") // Java: throw new RuntimeException("eek") (Client.java:5535 @32f3062)
	}
	c.NPCCount = 0
	for i := range var4 {
		var6 := c.NPCIDs[i]
		var7 := c.NPCs[var6]
		var8 := arg1.GBit(1)
		if var8 == 0 {
			c.NPCIDs[c.NPCCount] = var6
			c.NPCCount++
			var7.Cycle = clientextras.LoopCycle
		} else {
			var9 := arg1.GBit(2)
			if var9 == 0 {
				c.NPCIDs[c.NPCCount] = var6
				c.NPCCount++
				var7.Cycle = clientextras.LoopCycle
				c.EntityUpdateIDs[c.EntityUpdateCount] = var6
				c.EntityUpdateCount++
			} else {
				var10 := 0
				var11 := 0
				switch var9 {
				case 1:
					c.NPCIDs[c.NPCCount] = var6
					c.NPCCount++
					var7.Cycle = clientextras.LoopCycle
					var10 = arg1.GBit(3)
					var7.MoveCode(false, var10)
					var11 = arg1.GBit(1)
					if var11 == 1 {
						c.EntityUpdateIDs[c.EntityUpdateCount] = var6
						c.EntityUpdateCount++
					}
				case 2:
					c.NPCIDs[c.NPCCount] = var6
					c.NPCCount++
					var7.Cycle = clientextras.LoopCycle
					var10 = arg1.GBit(3)
					var7.MoveCode(true, var10)
					var11 = arg1.GBit(3)
					var7.MoveCode(true, var11)
					var12 := arg1.GBit(1)
					if var12 == 1 {
						c.EntityUpdateIDs[c.EntityUpdateCount] = var6
						c.EntityUpdateCount++
					}
				case 3:
					c.EntityRemovalIDs[c.EntityRemovalCount] = var6
					c.EntityRemovalCount++
				}
			}
		}
	}
}

// GetParameter (applet HTML <param>) intentionally not ported: Go client takes config from CLI args / clientextras.

// Java: lostCon (Client.java:6147-6170 @32f3062; was tryReconnect in ≤254).
func (c *Client) LostCon() {
	if c.PendingLogout > 0 {
		c.Logout()
		return
	}
	c.AreaViewport.SetPixels()
	c.P12.CentreString(144, 0, "Connection lost", 257)
	c.P12.CentreString(143, 0xFFFFFF, "Connection lost", 256)
	c.P12.CentreString(159, 0, "Please wait - attempting to reestablish", 257)
	c.P12.CentreString(158, 0xFFFFFF, "Please wait - attempting to reestablish", 256)
	c.presentLoadingMessage()
	c.MinimapState = 0 // Java: Client.java:6158 @32f3062 — NEW in 274
	c.FlagSceneTileX = 0
	var2 := c.Stream
	c.InGame = false
	c.LoginFunc(c.Username, c.Password, true)
	if !c.InGame {
		c.Logout()
	}
	if var2 != nil {
		// Java's `try { var2.close(); } catch (Exception) {}` swallows a
		// possible NPE on null stream; Go must nil-check to avoid panic.
		var2.Close()
	}
}

func (c *Client) GenerateFlameCoolingMap(image *pix8.Pix8) {
	height := 256

	for i := range len(c.FlameBuffer0) {
		c.FlameBuffer0[i] = 0
	}

	for range 5000 {
		random := int(rand.Float64() * 128.0 * float64(height))
		c.FlameBuffer0[random] = int(rand.Float64() * 256.0)
	}

	for range 20 {
		for y := 1; y < height-1; y++ {
			for x := 1; x < 127; x++ {
				index := x + (y << 7)
				c.FlameBuffer1[index] = (c.FlameBuffer0[index-1] + c.FlameBuffer0[index+1] + c.FlameBuffer0[index-128] + c.FlameBuffer0[index+128]) / 4
			}
		}

		last := c.FlameBuffer0
		c.FlameBuffer0 = c.FlameBuffer1
		c.FlameBuffer1 = last
	}

	if image != nil {
		off := 0

		for y := range image.Hi {
			for x := range image.Wi {
				off++
				if image.Pixels[off-1] != 0 {
					x0 := x + 16 + image.XOf
					y0 := y + 16 + image.YOf
					index := x0 + (y0 << 7)

					c.FlameBuffer0[index] = 0
				}
			}
		}
	}
}

func (c *Client) SortObjStacks(arg0, arg1 int) {
	var3 := c.LevelObjStacks[c.CurrentLevel][arg0][arg1]
	if var3 == nil {
		c.Scene.RemoveObjStack(c.CurrentLevel, arg0, arg1)
		return
	}
	var4 := -99999999
	var var5 *entity.ClientObj
	// Java: ClientObj extends Linkable, so addHead(var5) moves the
	// existing list node. In Go, *Linkable is a wrapper around the entity
	// pointer; track the wrapper from the iteration so we re-add it rather
	// than allocating a duplicate. See deob/client.java:8490.
	var var5Link *datastruct.Linkable[*entity.ClientObj]
	for var6 := var3.Head(); var6 != nil; var6 = var3.Next() {
		v := var6.Value
		var7 := objtype.List(v.Index)
		var8 := var7.Cost
		if var7.Stackable {
			// Java: var8 *= var6.count + 1 on ints (Client.java:3896
			// @32f3062) — a large pile of a costly stackable wraps, usually
			// negative, and then ranks below everything else on the tile.
			var8 = int(int32(var8) * (int32(v.Count) + 1))
		}
		if var8 > var4 {
			var4 = var8
			var5 = v
			var5Link = var6
		}
	}
	var3.PushFront(var5Link)
	// Java: showObject keeps the second/third most-valuable ClientObj refs
	// (var9/var10) and hands the ENTITIES to the scene (Client.java:3904-3915
	// @32f3062) — their models resolve lazily per frame via GetTempModel, so
	// an obj whose model is still in on-demand flight appears the moment the
	// model arrives. The old Go shape baked Models here at sort time, which
	// froze a nil for a not-yet-loaded model until the next re-sort: drops
	// showed on the minimap (drawn from LevelObjStacks directly) but not on
	// the ground until relog rebuilt the scene.
	var var9 *entity.ClientObj
	var var10 *entity.ClientObj
	for var6 := var3.Head(); var6 != nil; var6 = var3.Next() {
		v := var6.Value
		if v.Index != var5.Index && var9 == nil {
			var9 = v
		}
		// Java evaluates var9.id only after var11.id != var5.id, by which
		// point var9 is always set; Go's && short-circuits identically.
		if v.Index != var5.Index && v.Index != var9.Index && var10 == nil {
			var10 = v
		}
	}
	var13 := arg0 + (arg1 << 7) + 1610612736
	c.Scene.AddObjStack(entity.ObjSourceOf(var5), entity.ObjSourceOf(var9), c.GetHeightMapY(c.CurrentLevel, arg0*128+64, arg1*128+64), c.CurrentLevel, var13, arg1, arg0, entity.ObjSourceOf(var10))
}

// UpdateSceneState drives the scene load/rebuild state machine each game cycle.
// Java: client.updateSceneState (Client.java:3235-3256). Called from updateGame
// once per cycle while in-game. Three blocks: (a) low-mem level-switch rebuild,
// (b) sceneState==1 → checkScene + 6-minute load-timeout error report, (c)
// minimap re-create when the current level changes.
func (c *Client) UpdateSceneState() {
	if LowMemory && c.SceneState == 2 && clientbuild.LevelBuilt != c.CurrentLevel {
		c.AreaViewport.SetPixels()
		c.P12.CentreString(151, 0, "Loading - please wait.", 257)
		c.P12.CentreString(150, 0xFFFFFF, "Loading - please wait.", 256)
		c.presentLoadingMessage()
		c.SceneState = 1
		c.SceneLoadStartTime = time.Now().UnixMilli()
	}
	if c.SceneState == 1 {
		status := c.CheckScene()
		if status != 0 && time.Now().UnixMilli()-c.SceneLoadStartTime > 360000 {
			// Java: SignLink.reporterror(this.username + " glcfb " + ...
			// + this.fileStreams[0] + ...) (Client.java:3248). Go has no
			// fileStreams[] field; the closest analogue is the OnDemand cache
			// presence (Java's fileStreams[0] is the OnDemand cache file stream),
			// so we report c.OnDemand.HasCache() in its place. This path only
			// fires after 6 minutes of failed scene loading and is diagnostic.
			signlink.ReportErrorFunc(fmt.Sprintf("%s glcfb %d,%d,%t,%t,%d,%d,%d,%d", c.Username, c.ServerSeed, status, LowMemory, c.OnDemand.HasCache(), c.OnDemand.Remaining(), c.CurrentLevel, c.SceneCenterZoneX, c.SceneCenterZoneZ))
			c.SceneLoadStartTime = time.Now().UnixMilli()
		}
	}
	if c.SceneState == 2 && c.CurrentLevel != c.MinimapLevel {
		c.MinimapLevel = c.CurrentLevel
		c.CreateMinimap(c.CurrentLevel)
	}
}

// CheckScene tests whether all requested map land/loc files have arrived (and
// loc-data prefetch is complete) and, if so, builds the scene. Returns 0 on a
// successful build, or a negative status code identifying what is still
// pending. Java: client.checkScene (Client.java:3260-3291).
func (c *Client) CheckScene() int {
	for i := range len(c.SceneMapLandData) {
		if c.SceneMapLandData[i] == nil && c.SceneMapLandFile[i] != -1 {
			return -1
		}
		if c.SceneMapLocData[i] == nil && c.SceneMapLocFile[i] != -1 {
			return -2
		}
	}
	ready := true
	for i := range len(c.SceneMapLandData) {
		data := c.SceneMapLocData[i]
		if data != nil {
			x := (c.SceneMapIndex[i]>>8)*64 - c.SceneBaseTileX
			z := (c.SceneMapIndex[i]&0xFF)*64 - c.SceneBaseTileZ
			// Java: ready &= World.checkLocations(x, z, data) — bitwise &= is
			// unconditional; checkLocations has model.Request side effects, so we
			// must NOT short-circuit. Evaluate first, then AND into ready.
			ok := clientbuild.CheckLocations(x, z, data)
			ready = ready && ok
		}
	}
	if !ready {
		return -3
	} else if c.AwaitingSync {
		return -4
	}
	c.SceneState = 2
	clientbuild.LevelBuilt = c.CurrentLevel
	c.MapBuild()
	// Java: this.out.pIsaac(134) — MAP_BUILD_COMPLETE, NEW in 254; zero-length
	// notification sent right after mapBuild() (Client.java:3121 @2e62978).
	c.Out.P1Isaac(CLIENTPROT_MAP_BUILD_COMPLETE)
	return 0
}

// MapBuild ports mapBuild (Client.java:1588-1690 @32f3062): the scene
// assembly runs inside `try { ... } catch (Exception var34) { }`, and the
// tail after it runs whether or not the assembly threw.
func (c *Client) MapBuild() {
	c.mapBuildTry()
	c.mapBuildTail()
}

// mapBuildTry is the body of mapBuild's try block (Client.java:1589-1650
// @32f3062). Java's empty catch (1651) swallows any Exception the build
// throws — an ArrayIndexOutOfBounds on a loc id, level or occluder count
// that bad map data pushes out of range, an ArithmeticException on a zero
// blend total, the NullPointerException of showObject's pushFront(null) —
// and carries on with the partly built scene. The recover reproduces that;
// the log line is the only addition (Java is silent).
func (c *Client) mapBuildTry() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("client: mapBuild: build failed, continuing as Java's empty catch does: %v", r)
		}
	}()
	c.MinimapLevel = -1
	c.Spotanims.Clear()
	c.Projectiles.Clear()
	pix3d.ClearTexels()
	c.ClearCaches()
	c.Scene.Reset()
	for i := range 4 {
		c.LevelCollisionMap[i].Reset()
	}
	var3 := clientbuild.NewClientBuild(104, c.LevelTileFlags, 104, c.LevelHeightMap)
	var5 := len(c.SceneMapLandData)
	clientbuild.LowMemory = world.LowMemory
	for i := range var5 {
		var7 := c.SceneMapIndex[i] >> 8
		var8 := c.SceneMapIndex[i] & 0xFF
		if var7 == 33 && var8 >= 71 && var8 <= 73 {
			clientbuild.LowMemory = false
		}
	}
	if clientbuild.LowMemory {
		c.Scene.SetMinLevel(c.CurrentLevel)
	} else {
		c.Scene.SetMinLevel(0)
	}
	c.Out.P1Isaac(CLIENTPROT_NO_TIMEOUT) // Java: pIsaac(206)
	// Java: Client.java:3331-3340 — 244 passes the map data straight through:
	// the OnDemand layer already gunzipped it (OnDemand.cycle()), so 225's
	// G4-length + headerless-bzip2 decode here is gone.
	for i := range var5 {
		var8 := (c.SceneMapIndex[i]>>8)*64 - c.SceneBaseTileX
		var9 := (c.SceneMapIndex[i]&0xFF)*64 - c.SceneBaseTileZ
		var10 := c.SceneMapLandData[i]
		if var10 != nil {
			var3.LoadGround(var10, (c.SceneCenterZoneX-6)*8, var9, var8, (c.SceneCenterZoneZ-6)*8)
		}
	}
	// Java: Client.java:3342-3350 — 244 handles absent neighbour squares in a
	// separate pass that spreads the loaded edge heights inward (225 instead
	// water-filled them inline via clearLandscape, deleted in 244).
	for i := range var5 {
		var8 := (c.SceneMapIndex[i]>>8)*64 - c.SceneBaseTileX
		var9 := (c.SceneMapIndex[i]&0xFF)*64 - c.SceneBaseTileZ
		if c.SceneMapLandData[i] == nil && c.SceneCenterZoneZ < 800 {
			var3.SpreadHeight(var8, var9, 64, 64)
		}
	}
	c.Out.P1Isaac(CLIENTPROT_NO_TIMEOUT) // Java: pIsaac(206)
	// Java: Client.java:3354-3363 — loc data likewise arrives pre-gunzipped.
	for i := range var5 {
		var14 := c.SceneMapLocData[i]
		if var14 != nil {
			var11 := (c.SceneMapIndex[i]>>8)*64 - c.SceneBaseTileX
			var12 := (c.SceneMapIndex[i]&0xFF)*64 - c.SceneBaseTileZ
			var3.LoadLocations(var14, c.Scene, c.LevelCollisionMap, var12, var11)
		}
	}
	c.Out.P1Isaac(CLIENTPROT_NO_TIMEOUT) // Java: pIsaac(206)
	var3.Build(c.Scene, c.LevelCollisionMap)
	c.AreaViewport.SetPixels()
	c.Out.P1Isaac(CLIENTPROT_NO_TIMEOUT) // Java: pIsaac(206)
	// Java: rev-244 buildScene has no LocList bridge-level post-pass — animated
	// locs are stored directly as scene-node ModelSources (self-animating
	// ClientLocAnim) at the level World.build placed them; the rev-225 list pass
	// that demoted loc levels on bridge tiles is removed.
	for i := range 104 {
		for j := range 104 {
			c.SortObjStacks(i, j)
		}
	}
	c.ClearLocChanges() // Java: this.clearLocChanges() (Client.java:3379)
}

// mapBuildTail is what mapBuild runs after its try block, unconditionally
// (Client.java:1653-1689 @32f3062).
func (c *Client) mapBuildTail() {
	loctype.ModelCacheStatic.Clear()
	// Java: buildScene post-build tail (Client.java:3383-3428). The lowMem
	// gate also requires the disk cache (SignLink.cache_dat != null); the Go
	// storage seam exposes that as OnDemand.HasCache().
	if LowMemory && c.OnDemand.HasCache() {
		var20 := c.OnDemand.GetFileCount(0)
		for i := range var20 {
			if c.OnDemand.GetModelFlags(i)&0x79 == 0 {
				model.UnloadOne(i)
			}
		}
	}
	// Java: System.gc() — intentionally not ported (Go GC is automatic).
	pix3d.InitPool(20)
	// Java: prefetch the land+loc map files of every perimeter zone so the
	// cache is warm when the player crosses a map-square edge.
	c.OnDemand.ClearPrefetches()
	var21 := (c.SceneCenterZoneX-6)/8 - 1
	var22 := (c.SceneCenterZoneX+6)/8 + 1
	var23 := (c.SceneCenterZoneZ-6)/8 - 1
	var24 := (c.SceneCenterZoneZ+6)/8 + 1
	if c.WithinTutorialIsland {
		var21 = 49
		var22 = 50
		var23 = 49
		var24 = 50
	}
	for x := var21; x <= var22; x++ {
		for z := var23; z <= var24; z++ {
			if x == var21 || x == var22 || z == var23 || z == var24 {
				var27 := c.OnDemand.GetMapFile(z, x, 0)
				if var27 != -1 {
					c.OnDemand.Prefetch(3, var27)
				}
				var28 := c.OnDemand.GetMapFile(z, x, 1)
				if var28 != -1 {
					c.OnDemand.Prefetch(3, var28)
				}
			}
		}
	}
}

// OnDemandLoop dispatches completed on-demand responses for archives 0
// (models), 1 (anim frames), 2 (MIDI), and 3/93 (map tiles) — all handled in
// the switch below.
//
// The Java worker thread pumps I/O continuously and Client.onDemandLoop only
// drains OnDemand.loop() — 274's name for 254's cycle(); the Go method keeps
// its established Cycle() name. With no worker, Run() is pumped here first,
// then the drain — same data flow, one goroutine.
// Java: Client.onDemandLoop (Client.java:1837 @32f3062).
func (c *Client) OnDemandLoop() {
	if c.OnDemand == nil {
		return
	}
	c.OnDemand.Run()
	for {
		req := c.OnDemand.Cycle()
		if req == nil {
			return
		}
		switch {
		case req.Archive == 0:
			model.Unpack(req.File, req.Data)
			if c.OnDemand.GetModelFlags(req.File)&0x62 != 0 {
				c.RedrawSidebar = true
				if c.ChatComId != -1 {
					c.RedrawChatback = true
				}
			}
		case req.Archive == 1 && req.Data != nil:
			animframe.Unpack(req.Data)
		case req.Archive == 2 && c.MidiSong == req.File && req.Data != nil:
			// Java: this.saveMidi(this.midiFading, req.data) (Client.java:2445).
			c.SaveMidi(c.MidiFading, req.Data)
		case req.Archive == 3 && c.SceneState == 1:
			// Java: Client.updateOnDemand (Client.java:2448-2467).
			for i := range len(c.SceneMapLandData) {
				if c.SceneMapLandFile[i] == req.File {
					c.SceneMapLandData[i] = req.Data
					if req.Data == nil {
						c.SceneMapLandFile[i] = -1
					}
					break
				}
				if c.SceneMapLocFile[i] == req.File {
					c.SceneMapLocData[i] = req.Data
					if req.Data == nil {
						c.SceneMapLocFile[i] = -1
					}
					break
				}
			}
		case req.Archive == 93 && c.OnDemand.HasMapLocFile(req.File):
			// Java: Client.updateOnDemand (Client.java:2469).
			clientbuild.PrefetchLocations(io.NewPacket(req.Data), c.OnDemand)
		}
	}
}

// Loop is the per-tick logic hook driven by RunShell's catch-up loop. Java:
// Client.loop (Client.java:1868 @2e62978) — 254 renames the GameShell hook
// update()→loop() (GameShell.java:538); was Client.update in ≤245.2.
func (c *Client) Loop() {
	if c.ErrorStarted || c.ErrorLoading || c.ErrorHost {
		return
	}
	clientextras.LoopCycle++
	clientextras.SharedLoopCycle.Store(int64(clientextras.LoopCycle))
	if c.InGame {
		c.GameLoop()
	} else {
		c.TitleScreenLoop()
	}
	c.OnDemandLoop()
}

func (c *Client) UpdateEntityChats() {
	var3 := 0
	for i := -1; i < c.PlayerCount; i++ {
		if i == -1 {
			var3 = c.LOCAL_PLAYER_INDEX
		} else {
			var3 = c.PlayerIDs[i]
		}
		var4 := c.Players[var3]
		if var4 != nil && var4.ChatTimer > 0 {
			var4.ChatTimer--
			if var4.ChatTimer == 0 {
				var4.Chat = ""
				var4.ChatSet = false // Java: var4.chatMessage = null (Client.java:9164 @32f3062)
			}
		}
	}
	for i := range c.NPCCount {
		var6 := c.NPCIDs[i]
		var5 := c.NPCs[var6]
		if var5 != nil && var5.ChatTimer > 0 {
			var5.ChatTimer--
			if var5.ChatTimer == 0 {
				var5.Chat = ""
				var5.ChatSet = false // Java: var7.chatMessage = null (Client.java:9174 @32f3062)
			}
		}
	}
}

// GetIfVar evaluates interface script arg0 of component arg2 — 254's
// clientscript value VM. Java: getIfVar (Client.java:9783 @2e62978; was
// executeClientScript / Go ExecuteClientscript1 in 245.2). 254 turns the
// pure accumulator into an operator state machine: ops 15/16/17 set a
// pending operator (subtract / divide-with-≠0-guard / multiply; default
// add) applied to the next value. New value sources: varbit read (14),
// local-player world tile X/Z (18/19), inline literal (20); ops 4/10 gain
// a members gate; op 9's skill total is Stats-table-driven.
// Varbit reads the bits a varbit names out of its varp. Java has the same
// lines in getIfVar, addWorldOptions and ClientLocAnim.getTempModel
// (Client.java:9284-9289 @6834c72).
func (c *Client) Varbit(id int) int {
	varbit := varbittype.List[id]
	// Java: int >> implicitly masks the shift count to 5 bits (JLS 15.19); Go
	// does not, so mask explicitly.
	return (c.Varps[varbit.BaseVar] >> (varbit.StartBit & 0x1F)) & Bitmask[varbit.EndBit-varbit.StartBit]
}

func (c *Client) GetIfVar(arg0 int, arg2 *iftype.IfType) (result int) {
	if arg2.Scripts == nil || arg0 >= len(arg2.Scripts) {
		return -2
	}
	// Java: catch (Exception) { return -1; } — primarily guards against
	// malformed scripts that walk off the end of the int[] (Java's
	// ArrayIndexOutOfBoundsException). Mirror with a deferred recover that
	// converts any panic (e.g. Go slice-bounds) into the same -1 sentinel.
	defer func() {
		if r := recover(); r != nil {
			result = -1
		}
	}()
	var4 := arg2.Scripts[arg0]
	var5 := 0 // accumulator
	var6 := 0 // program counter
	var7 := 0 // pending operator: 0 add, 1 sub, 2 div, 3 mul (Java: byte)
	for {
		var8 := var4[var6]
		var6++
		var9 := 0  // value produced by this opcode
		var10 := 0 // operator opcode seen this iteration (Java: byte)
		if var8 == 0 {
			return var5
		}
		if var8 == 1 {
			var9 = c.SkillLevel[var4[var6]] // Java: statEffectiveLevel
			var6++
		}
		if var8 == 2 {
			var9 = c.SkillBaseLevel[var4[var6]] // Java: statBaseLevel
			var6++
		}
		if var8 == 3 {
			var9 = c.SkillExperience[var4[var6]] // Java: statXP
			var6++
		}
		if var8 == 4 {
			var11 := iftype.List[var4[var6]]
			var6++
			var12 := var4[var6]
			var6++
			// 254 adds the members gate (Client.java:9812 @2e62978).
			if var12 >= 0 && var12 < objtype.Count && (!objtype.List(var12).Members || MembersWorld) {
				for var13 := range len(var11.InvSlotObjId) {
					if var11.InvSlotObjId[var13] == var12+1 {
						// Java: Client.java:2283 — int += wraps mod 2^32
						// (audit client-01-01).
						var9 = int(int32(var9 + var11.InvSlotObjCount[var13]))
					}
				}
			}
		}
		if var8 == 5 {
			var9 = c.Varps[var4[var6]]
			var6++
		}
		if var8 == 6 {
			var9 = LevelExperience[c.SkillBaseLevel[var4[var6]]-1]
			var6++
		}
		if var8 == 7 {
			// Java: Client.java:2295 — varp*100 is a 32-bit int product that
			// wraps mod 2^32 before the /46875 (audit client-01-01).
			var9 = int(int32(c.Varps[var4[var6]]*100)) / 46875
			var6++
		}
		if var8 == 8 {
			var9 = c.LocalPlayer.CombatLevel
		}
		if var8 == 9 {
			// 254: Stats-table-driven (245.2 hardcoded a skip-slayer loop).
			for var14 := range SkillCount {
				if SkillUsed[var14] {
					var9 += c.SkillBaseLevel[var14]
				}
			}
		}
		if var8 == 10 {
			var15 := iftype.List[var4[var6]]
			var6++
			var16 := var4[var6] + 1
			var6++
			// 254 adds the members gate. Faithful Java quirk: unlike op 4 it
			// range/members-checks var16 (= raw id + 1), not the raw id
			// (Client.java:9839 @2e62978).
			if var16 >= 0 && var16 < objtype.Count && (!objtype.List(var16).Members || MembersWorld) {
				for var17 := range len(var15.InvSlotObjId) {
					if var15.InvSlotObjId[var17] == var16 {
						var9 = 999999999
						break
					}
				}
			}
		}
		if var8 == 11 {
			var9 = c.Energy // Java: runenergy
		}
		if var8 == 12 {
			var9 = c.WeightCarried // Java: runweight
		}
		if var8 == 13 {
			var18 := c.Varps[var4[var6]]
			var6++
			var19 := var4[var6]
			var6++
			// Java: int << implicitly masks the shift count to 5 bits
			// (JLS 15.19); Go does not, so mask explicitly.
			if var18&(0x1<<(var19&0x1F)) == 0 {
				var9 = 0
			} else {
				var9 = 1
			}
		}
		if var8 == 14 {
			// NEW in 254: varbit read (Client.java:9861-9868 @2e62978).
			var9 = c.Varbit(var4[var6])
			var6++
		}
		if var8 == 15 {
			var10 = 1
		}
		if var8 == 16 {
			var10 = 2
		}
		if var8 == 17 {
			var10 = 3
		}
		if var8 == 18 {
			var9 = (c.LocalPlayer.X >> 7) + c.SceneBaseTileX
		}
		if var8 == 19 {
			var9 = (c.LocalPlayer.Z >> 7) + c.SceneBaseTileZ
		}
		if var8 == 20 {
			var9 = var4[var6]
			var6++
		}
		if var10 == 0 {
			// Java: Client.java:2358-2369 — the operator-apply ops are 32-bit
			// int arithmetic wrapping mod 2^32; the /= wrap also reproduces
			// Java's MIN_INT/-1 overflow (audit client-01-01).
			if var7 == 0 {
				var5 = int(int32(var5 + var9))
			}
			if var7 == 1 {
				var5 = int(int32(var5 - var9))
			}
			if var7 == 2 && var9 != 0 {
				var5 = int(int32(var5 / var9))
			}
			if var7 == 3 {
				var5 = int(int32(var5 * var9))
			}
			var7 = 0
		} else {
			var7 = var10
		}
	}
}

// DrawError renders the user-facing error screen for the three error
// modes (ErrorLoading, ErrorHost, ErrorStarted). Java: drawError() at
// client.java:8727-8781.
//
// Java painted directly to the AWT base component's Graphics; the Go
// port clears a shared overlay PixMap (via ensureOverlay), draws text with
// the errorfont package (the "Go" bold typeface), then composites via
// OverlayPixMap.Draw. errorfont substitutes for Java's Helvetica BOLD 16/20
// and is always available even when the error fires before the cache fonts
// load (the cause of the nil-B12 SIGSEGV when a host was specified).
// The branch ordering, frame-rate
// throttle, and FlameActive=false side effects mirror Java exactly so
// the rest of the client stays in sync. The early return on
// !ErrorStarted composites first (so any ErrorLoading/ErrorHost draws
// already in the overlay are flushed before returning) — this differs
// from Java only because Java drew directly to the window, where each
// drawString was immediately visible.
func (c *Client) DrawError() {
	c.ensureOverlay()
	c.OverlayPixMap.SetPixels()
	pix2d.FillRect(0, 0, 0x000000, c.ScreenWidth, c.ScreenHeight)

	c.SetFrameRate(1)

	// DrawError can run before the title fonts are loaded: Client.Load flags
	// ErrorHost/ErrorLoading and returns before the cache "b12" PixFont is
	// built, and the recover() defer can likewise flag ErrorLoading on an early
	// panic. Java drew these screens with an always-available AWT system font
	// (GameShell.java:541), so the original code never depended on game assets
	// being loaded. The errorfont package (the embedded "Go" bold typeface) is
	// the Go analogue — always available and a close match for Java's Helvetica
	// BOLD — so route the error text through it (writing straight to the
	// overlay) instead of the cache-loaded B12, which is nil on these
	// early-error paths. Baseline-y semantics match AWT drawString.
	drawText := func(x, y, color int, s string) {
		errorfont.DrawString(c.OverlayPixMap, x, y, color, s)
	}

	if c.ErrorLoading {
		c.FlameActive.Store(false)
		// Java: Font Helvetica BOLD 16, yellow header; BOLD 12 white body.
		// Go: B12 throughout — same divergence as elsewhere.
		drawText(30, 35, 0xFFFF00,
			"Sorry, an error has occured whilst loading RuneScape")
		drawText(30, 85, 0xFFFFFF,
			"To fix this try the following (in order):")
		drawText(30, 135, 0xFFFFFF,
			"1: Try closing ALL open web-browser windows, and reloading")
		drawText(30, 165, 0xFFFFFF,
			"2: Try clearing your web-browsers cache from tools->internet options")
		drawText(30, 195, 0xFFFFFF,
			"3: Try using a different game-world")
		drawText(30, 225, 0xFFFFFF,
			"4: Try rebooting your computer")
		drawText(30, 255, 0xFFFFFF,
			"5: Try selecting a different version of Java from the play-game menu")
	}
	if c.ErrorHost {
		c.FlameActive.Store(false)
		// Java: Font Helvetica BOLD 20, white. Go: B12.
		drawText(50, 50, 0xFFFFFF, "Error - unable to load game!")
		drawText(50, 100, 0xFFFFFF, "To play RuneScape make sure you play from")
		drawText(50, 150, 0xFFFFFF, "http://www.runescape.com")
	}
	if !c.ErrorStarted {
		c.OverlayPixMap.Draw(0, 0)
		return
	}
	c.FlameActive.Store(false)
	drawText(30, 35, 0xFFFF00,
		"Error a copy of RuneScape already appears to be loaded")
	drawText(30, 85, 0xFFFFFF,
		"To fix this try the following (in order):")
	drawText(30, 135, 0xFFFFFF,
		"1: Try closing ALL open web-browser windows, and reloading")
	drawText(30, 165, 0xFFFFFF,
		"2: Try rebooting your computer, and reloading")
	c.OverlayPixMap.Draw(0, 0)
}

func (c *Client) LoadTitleBackground() {
	src := c.Title.Read("title.dat", nil)
	background := pix32.NewPix322(src)

	c.TitleLeft.SetPixels()
	background.QuickPlotSprite(0, 0)

	c.TitleRight.SetPixels()
	background.QuickPlotSprite(-637, 0)

	c.ImageTitle2.SetPixels()
	background.QuickPlotSprite(-128, 0)

	c.ImageTitle3.SetPixels()
	background.QuickPlotSprite(-202, -371)

	c.ImageTitle4.SetPixels()
	background.QuickPlotSprite(-202, -171)

	c.ImageTitle5.SetPixels()
	background.QuickPlotSprite(0, -265)

	c.ImageTitle6.SetPixels()
	background.QuickPlotSprite(-562, -265)

	c.ImageTitle7.SetPixels()
	background.QuickPlotSprite(-128, -171)

	c.ImageTitle8.SetPixels()
	background.QuickPlotSprite(-562, -171)

	// draw right side (mirror image)
	pixels := make([]int, background.Wi)
	for y := range background.Hi {
		for x := range background.Wi {
			pixels[x] = background.Pixels[background.Wi-x-1+background.Wi*y]
		}

		for x := range background.Wi {
			background.Pixels[x+background.Wi*y] = pixels[x]
		}
	}

	c.TitleLeft.SetPixels()
	background.QuickPlotSprite(382, 0)

	c.TitleRight.SetPixels()
	background.QuickPlotSprite(-255, 0)

	c.ImageTitle2.SetPixels()
	background.QuickPlotSprite(254, 0)

	c.ImageTitle3.SetPixels()
	background.QuickPlotSprite(180, -371)

	c.ImageTitle4.SetPixels()
	background.QuickPlotSprite(180, -171)

	c.ImageTitle5.SetPixels()
	background.QuickPlotSprite(382, -265)

	c.ImageTitle6.SetPixels()
	background.QuickPlotSprite(-180, -265)

	c.ImageTitle7.SetPixels()
	background.QuickPlotSprite(254, -171)

	c.ImageTitle8.SetPixels()
	background.QuickPlotSprite(-180, -171)

	logo := pix32.NewPix323(c.Title, "logo", 0)
	c.ImageTitle2.SetPixels()
	logo.PlotSprite(18, 382-logo.Wi/2-128) // Java: hard 382 (= 765/2), Client.java:5391
}

func (c *Client) DelIgnore(arg1 int64) {
	if arg1 == 0 {
		return
	}
	for i := range c.IgnoreCount {
		if c.IgnoreName37[i] == arg1 {
			c.IgnoreCount--
			c.RedrawSidebar = true
			for j := i; j < c.IgnoreCount; j++ {
				c.IgnoreName37[j] = c.IgnoreName37[j+1]
			}
			c.Out.P1Isaac(CLIENTPROT_IGNORELIST_DEL) // Java: pIsaac(4) Client.java:11534
			c.Out.P8(arg1)
			return
		}
	}
}

// Java: addWorldOptions (Client.java:3375 @32f3062; was handleViewportOptions
// in ≤254).
func (c *Client) AddWorldOptions() {
	if c.UseMode == 0 && c.SpellSelected == 0 {
		c.MenuOption[c.MenuSize] = "Walk here"
		c.MenuAction[c.MenuSize] = 718
		c.MenuParamB[c.MenuSize] = c.MouseX
		c.MenuParamC[c.MenuSize] = c.MouseY
		c.MenuSize++
	}
	var2 := -1
	for i := range model.PickedCount {
		var4 := model.PickedBitsets[i]
		var5 := var4 & 0x7F
		var6 := (var4 >> 7) & 0x7F
		var7 := (var4 >> 29) & 0x3
		var8 := (var4 >> 14) & 0x7FFF
		if var4 != var2 {
			var2 = var4
			//var10 := 0
			if var7 == 2 && c.Scene.GetInfo(c.CurrentLevel, var5, var6, var4) >= 0 {
				var9 := loctype.List(var8)
				if var9.MultiLoc != nil {
					// NEW in 289 (Client.java:9283-9295 @6834c72): the options
					// of the loc it shows as, and none while it shows nothing.
					value := c.Varbit(var9.MultiVarbit)
					if value < 0 || value >= len(var9.MultiLoc) || var9.MultiLoc[value] == -1 {
						continue
					}
					var9 = loctype.List(var9.MultiLoc[value])
				}
				if c.UseMode == 1 {
					c.MenuOption[c.MenuSize] = "Use " + c.ObjSelectedName + " with @cya@" + var9.Name
					c.MenuAction[c.MenuSize] = 810
					c.MenuParamA[c.MenuSize] = var4
					c.MenuParamB[c.MenuSize] = var5
					c.MenuParamC[c.MenuSize] = var6
					c.MenuSize++
				} else if c.SpellSelected != 1 {
					if var9.Op != nil {
						for j := 4; j >= 0; j-- {
							if var9.Op[j] != "" {
								c.MenuOption[c.MenuSize] = var9.Op[j] + " @cya@" + var9.Name
								switch j {
								case 0:
									c.MenuAction[c.MenuSize] = 625
								case 1:
									c.MenuAction[c.MenuSize] = 721
								case 2:
									c.MenuAction[c.MenuSize] = 743
								case 3:
									c.MenuAction[c.MenuSize] = 357
								case 4:
									c.MenuAction[c.MenuSize] = 1071
								}
								c.MenuParamA[c.MenuSize] = var4
								c.MenuParamB[c.MenuSize] = var5
								c.MenuParamC[c.MenuSize] = var6
								c.MenuSize++
							}
						}
					}
					c.MenuOption[c.MenuSize] = "Examine @cya@" + var9.Name + examineIDSuffix(var9.Index)
					c.MenuAction[c.MenuSize] = 1381
					// Java: `var8.id << 14` (Client.java:9336 @6834c72); 274 put
					// the typecode here, which names the loc of the map.
					c.MenuParamA[c.MenuSize] = int(var9.Index) << 14
					c.MenuParamB[c.MenuSize] = var5
					c.MenuParamC[c.MenuSize] = var6
					c.MenuSize++
				} else if c.ActiveSpellFlags&0x4 == 4 {
					c.MenuOption[c.MenuSize] = c.SpellCaption + " @cya@" + var9.Name
					c.MenuAction[c.MenuSize] = 899
					c.MenuParamA[c.MenuSize] = var4
					c.MenuParamB[c.MenuSize] = var5
					c.MenuParamC[c.MenuSize] = var6
					c.MenuSize++
				}
			}
			var var11 *entity.ClientNpc
			if var7 == 1 {
				var13 := c.NPCs[var8]
				if var13.Type.Size == 1 && var13.X&0x7F == 64 && var13.Z&0x7F == 64 {
					for j := range c.NPCCount {
						var11 = c.NPCs[c.NPCIDs[j]]
						if var11 != nil && var11 != var13 && var11.Type.Size == 1 && var11.X == var13.X && var11.Z == var13.Z {
							c.AddNPCOptions(var11.Type, var6, var5, c.NPCIDs[j])
						}
					}
					// Java: Client.java:3452-3457 @32f3062 — new in 274: players
					// co-located with the clicked size-1 NPC get their options too.
					for j := range c.PlayerCount {
						var15 := c.Players[c.PlayerIDs[j]]
						if var15 != nil && var15.X == var13.X && var15.Z == var13.Z {
							c.AddPlayerOptions(var6, c.PlayerIDs[j], var15, var5)
						}
					}
				}
				c.AddNPCOptions(var13.Type, var6, var5, var8)
			}
			if var7 == 0 {
				var14 := c.Players[var8]
				if var14.X&0x7F == 64 && var14.Z&0x7F == 64 {
					for j := range c.NPCCount {
						var11 = c.NPCs[c.NPCIDs[j]]
						if var11 != nil && var11.Type.Size == 1 && var11.X == var14.X && var11.Z == var14.Z {
							c.AddNPCOptions(var11.Type, var6, var5, c.NPCIDs[j])
						}
					}
					for j := range c.PlayerCount {
						var12 := c.Players[c.PlayerIDs[j]]
						if var12 != nil && var12 != var14 && var12.X == var14.X && var12.Z == var14.Z {
							c.AddPlayerOptions(var6, c.PlayerIDs[j], var12, var5)
						}
					}
				}
				c.AddPlayerOptions(var6, var8, var14, var5)
			}
			if var7 == 3 {
				var15 := c.LevelObjStacks[c.CurrentLevel][var5][var6]
				if var15 != nil {
					for var17 := var15.Tail(); var17 != nil; var17 = var15.Prev() {
						v := var17.Value
						var18 := objtype.List(v.Index)
						if c.UseMode == 1 {
							c.MenuOption[c.MenuSize] = "Use " + c.ObjSelectedName + " with @lre@" + var18.Name
							c.MenuAction[c.MenuSize] = 111
							c.MenuParamA[c.MenuSize] = v.Index
							c.MenuParamB[c.MenuSize] = var5
							c.MenuParamC[c.MenuSize] = var6
							c.MenuSize++
						} else if c.SpellSelected != 1 {
							for j := 4; j >= 0; j-- {
								if var18.Op != nil && var18.Op[j] != "" {
									c.MenuOption[c.MenuSize] = var18.Op[j] + " @lre@" + var18.Name
									switch j {
									case 0:
										c.MenuAction[c.MenuSize] = 139
									case 1:
										c.MenuAction[c.MenuSize] = 778
									case 2:
										c.MenuAction[c.MenuSize] = 617
									case 3:
										c.MenuAction[c.MenuSize] = 224
									case 4:
										c.MenuAction[c.MenuSize] = 662
									}
									c.MenuParamA[c.MenuSize] = v.Index
									c.MenuParamB[c.MenuSize] = var5
									c.MenuParamC[c.MenuSize] = var6
									c.MenuSize++
								} else if j == 2 {
									c.MenuOption[c.MenuSize] = "Take @lre@" + var18.Name
									c.MenuAction[c.MenuSize] = 617
									c.MenuParamA[c.MenuSize] = v.Index
									c.MenuParamB[c.MenuSize] = var5
									c.MenuParamC[c.MenuSize] = var6
									c.MenuSize++
								}
							}
							c.MenuOption[c.MenuSize] = "Examine @lre@" + var18.Name + examineIDSuffix(var18.Index)
							c.MenuAction[c.MenuSize] = 1152
							c.MenuParamA[c.MenuSize] = v.Index
							c.MenuParamB[c.MenuSize] = var5
							c.MenuParamC[c.MenuSize] = var6
							c.MenuSize++
						} else if c.ActiveSpellFlags&0x1 == 1 {
							c.MenuOption[c.MenuSize] = c.SpellCaption + " @lre@" + var18.Name
							c.MenuAction[c.MenuSize] = 370
							c.MenuParamA[c.MenuSize] = v.Index
							c.MenuParamB[c.MenuSize] = var5
							c.MenuParamC[c.MenuSize] = var6
							c.MenuSize++
						}
					}
				}
			}
		}
	}
}

func (c *Client) UpdatePlayers() {
	var3 := 0
	for i := -1; i < c.PlayerCount; i++ {
		if i == -1 {
			var3 = c.LOCAL_PLAYER_INDEX
		} else {
			var3 = c.PlayerIDs[i]
		}
		var4 := c.Players[var3]
		if var4 != nil {
			c.UpdateClientPlayer(var4)
		}
	}
	// 245.2's trailing CYCLELOGIC6 block here was removed in 254 (254
	// CYCLELOGIC6 lives in addPlayers' map-flag check — Client.java:
	// 5401-5410 @2e62978).
}

func (c *Client) DrawTileHint() {
	if c.HintType != 2 {
		return
	}
	c.ProjectFromGround2(((c.HintTileZ-c.SceneBaseTileZ)<<7)+c.HintOffsetZ, ((c.HintTileX-c.SceneBaseTileX)<<7)+c.HintOffsetX, c.HintHeight*2)
	if c.ProjectX > -1 && clientextras.LoopCycle%20 < 10 {
		c.ImageHeadIcons[2].PlotSprite(c.ProjectY-28, c.ProjectX-12)
	}
}

func (c *Client) GetPlayerLocal(arg2 *io.Packet) {
	arg2.AccessBits()
	var4 := arg2.GBit(1)
	if var4 == 0 {
		return
	}
	var5 := arg2.GBit(2)
	if var5 == 0 {
		c.EntityUpdateIDs[c.EntityUpdateCount] = c.LOCAL_PLAYER_INDEX
		c.EntityUpdateCount++
		return
	}
	var6 := 0
	var7 := 0
	if var5 == 1 {
		var6 = arg2.GBit(3)
		c.LocalPlayer.MoveCode(false, var6)
		var7 = arg2.GBit(1)
		if var7 == 1 {
			c.EntityUpdateIDs[c.EntityUpdateCount] = c.LOCAL_PLAYER_INDEX
			c.EntityUpdateCount++
		}
		return
	}
	var8 := 0
	switch var5 {
	case 2:
		var6 = arg2.GBit(3)
		c.LocalPlayer.MoveCode(true, var6)
		var7 = arg2.GBit(3)
		c.LocalPlayer.MoveCode(true, var7)
		var8 = arg2.GBit(1)
		if var8 == 1 {
			c.EntityUpdateIDs[c.EntityUpdateCount] = c.LOCAL_PLAYER_INDEX
			c.EntityUpdateCount++
		}
	case 3:
		c.CurrentLevel = arg2.GBit(2)
		var6 = arg2.GBit(7)
		var7 = arg2.GBit(7)
		var8 = arg2.GBit(1)
		c.LocalPlayer.Teleport(var8 == 1, var6, var7)
		var9 := arg2.GBit(1)
		if var9 == 1 {
			c.EntityUpdateIDs[c.EntityUpdateCount] = c.LOCAL_PLAYER_INDEX
			c.EntityUpdateCount++
		}
	}
}

func (c *Client) DrawChatback() {
	// Pixel repaint is gated on RedrawChatback (expensive: 100-message
	// scrollback walk + interface tree + font rendering). GPU upload
	// always runs — pre-fix, the whole function was wrapped in
	// `if RedrawChatback` at the call site, relying on Java/AWT's
	// retained back buffer.
	if !c.RedrawChatback {
		c.AreaChatback.Draw(17, 357)
		return
	}
	c.RedrawChatback = false
	c.AreaChatback.SetPixels()
	pix3d.LineOffset = c.AreaChatbackOffsets
	c.ImageChatback.PlotSprite(0, 0)
	if c.ShowSocialInput {
		c.B12.CentreString(40, 0, c.SocialMessage, 239)
		c.B12.CentreString(60, 128, c.SocialInput+"*", 239)
	} else if c.ChatbackInputOpen {
		c.B12.CentreString(40, 0, "Enter amount:", 239)
		c.B12.CentreString(60, 128, c.ChatbackInput+"*", 239)
	} else if c.ModalMessageSet { // Java: tutComMessage != null (Client.java:4968 @32f3062)
		c.B12.CentreString(40, 0, c.ModalMessage, 239)
		c.B12.CentreString(60, 128, "Click to continue", 239)
	} else if c.ChatComId != -1 {
		c.DrawInterface(0, 0, iftype.List[c.ChatComId], 0)
	} else if c.TutLayerID == -1 {
		var2 := c.P12
		var3 := 0
		pix2d.SetClipping(77, 0, 463, 0)
		// Java: drawChat message loop (Client.java:11834-11890, 244 form) —
		// strips a leading @cr1@/@cr2@ crown tag from the sender, plots the
		// mod/admin icon before the name, and folds types 1/2 (public) and
		// 3/7 (private) into shared branches.
		for i := range 100 {
			if c.MessageTextSet[i] { // Java: chatText[i] != null (Client.java:4978, 6197, 6458, 6762 @32f3062)
				var5 := c.MessageType[i]
				var6 := 70 - var3*14 + c.ChatScrollOffset
				var10 := c.MessageSender[i]
				var11 := 0 // Java: byte modicon
				// Java: Client.java:10692-10699 @2e62978 — two independent ifs
				// (245.2's if/else-if reverted; audit client-04-01).
				if strings.HasPrefix(var10, "@cr1@") {
					var10 = var10[5:]
					var11 = 1
				}
				if strings.HasPrefix(var10, "@cr2@") {
					var10 = var10[5:]
					var11 = 2
				}
				if var5 == 0 {
					if var6 > 0 && var6 < 110 {
						var2.DrawString(4, var6, 0, c.MessageText[i])
					}
					var3++
				} else if (var5 == 1 || var5 == 2) && (var5 == 1 || c.PublicChatSetting == 0 || c.PublicChatSetting == 1 && !c.MessageSenderNull[i] && c.IsFriend(var10)) {
					if var6 > 0 && var6 < 110 {
						var12 := 4
						if var11 == 1 {
							c.ImageModIcons[0].PlotSprite(var6-12, var12)
							var12 += 14
						} else if var11 == 2 {
							c.ImageModIcons[1].PlotSprite(var6-12, var12)
							var12 += 14
						}
						// Java: drawString(var7 + ":") draws "null:" for a
						// null username and stringWid(null) is 0, so the
						// text starts over it (Client.java:5006-5008,
						// PixFont.java:107 @32f3062).
						var2.DrawString(var12, var6, 0, var10+":")
						if !c.MessageSenderNull[i] {
							var12 += var2.StringWidthTag(var10)
						}
						var12 += 8
						var2.DrawString(var12, var6, 0xFF, c.MessageText[i])
					}
					var3++
				} else if (var5 == 3 || var5 == 7) && c.SplitPrivateChat == 0 && (var5 == 7 || c.PrivateChatSetting == 0 || c.PrivateChatSetting == 1 && c.IsFriend(var10)) {
					if var6 > 0 && var6 < 110 {
						var12 := 4
						var2.DrawString(var12, var6, 0, "From")
						var12 += var2.StringWidthTag("From ")
						if var11 == 1 {
							c.ImageModIcons[0].PlotSprite(var6-12, var12)
							var12 += 14
						} else if var11 == 2 {
							c.ImageModIcons[1].PlotSprite(var6-12, var12)
							var12 += 14
						}
						var2.DrawString(var12, var6, 0, var10+":")
						var12 += var2.StringWidthTag(var10) + 8
						var2.DrawString(var12, var6, 8388608, c.MessageText[i])
					}
					var3++
				} else if var5 == 4 && (c.TradeChatSetting == 0 || c.TradeChatSetting == 1 && c.IsFriend(var10)) {
					if var6 > 0 && var6 < 110 {
						var2.DrawString(4, var6, 8388736, var10+" "+c.MessageText[i])
					}
					var3++
				} else if var5 == 5 && c.SplitPrivateChat == 0 && c.PrivateChatSetting < 2 {
					if var6 > 0 && var6 < 110 {
						var2.DrawString(4, var6, 8388608, c.MessageText[i])
					}
					var3++
				} else if var5 == 6 && c.SplitPrivateChat == 0 && c.PrivateChatSetting < 2 {
					if var6 > 0 && var6 < 110 {
						var2.DrawString(4, var6, 0, "To "+var10+":")
						var2.DrawString(var2.StringWidthTag("To "+var10)+12, var6, 8388608, c.MessageText[i])
					}
					var3++
				} else if var5 == 8 && (c.TradeChatSetting == 0 || c.TradeChatSetting == 1 && c.IsFriend(var10)) {
					if var6 > 0 && var6 < 110 {
						// Java: 0x7e3200 (Client.java:11916) — duel/trade-accept brown.
						var2.DrawString(4, var6, 0x7e3200, var10+" "+c.MessageText[i])
					}
					var3++
				}
			}
		}
		pix2d.ResetClipping()
		c.ChatScrollHeight = var3*14 + 7
		c.ChatScrollHeight = max(c.ChatScrollHeight, 78)
		c.DrawScrollbar(463, 0, c.ChatScrollHeight-c.ChatScrollOffset-77, c.ChatScrollHeight, 77)
		// Java: Client.java:11933-11941 — prefer localPlayer.name for the
		// prompt, and measure the typed-text offset from the SAME string that
		// is drawn (the Go previously measured the raw Username).
		var13 := ""
		if c.LocalPlayer == nil || c.LocalPlayer.NameNull { // Java: localPlayer.name == null (Client.java:5067 @32f3062)
			var13 = jstring.FormatName(c.Username)
		} else {
			var13 = c.LocalPlayer.Name
		}
		var2.DrawString(4, 90, 0, var13+":")
		var2.DrawString(var2.StringWidthTag(var13+": ")+6, 90, 0xFF, c.ChatInput+"*")
		pix2d.HLine(0, 77, 479, 0)
	} else {
		c.DrawInterface(0, 0, iftype.List[c.TutLayerID], 0)
	}
	if c.MenuVisible && c.MenuArea == 2 {
		c.DrawMenu()
	}
	c.AreaViewport.SetPixels()
	pix3d.LineOffset = c.AreaViewportOffsets
	c.AreaChatback.Draw(17, 357)
}

func (c *Client) TcpIn() (ok bool) {
	if c.Stream == nil {
		return false
	}
	// Java: read() (client.java:9316-10384). Java wraps the whole body in
	//   try { ... } catch (IOException) { tryReconnect() }
	//                catch (Exception)  { reporterror("T2 ...") ; logout() }
	// The catch (IOException) path is handled inline below: every Available/
	// ReadFully error routes to LostCon()+return true. The deferred
	// recover here reproduces catch (Exception): a panic while parsing or
	// dispatching a packet (e.g. a malformed/hostile packet) emits the "T2"
	// diagnostic byte-dump and logs out gracefully instead of crashing the
	// client goroutine.
	defer func() {
		if r := recover(); r != nil {
			// Java: catch (Exception) (Client.java:8712-8721 @32f3062).
			// 274 drops 254's leading printStackTrace() — which this port
			// never carried — so the Go shape is now exact.
			var3 := fmt.Sprintf("T2 - %d,%d,%d - %d,%d,%d - ",
				c.PacketType, c.LastPacketType1, c.LastPacketType2, c.PacketSize,
				c.SceneBaseTileX+c.LocalPlayer.PathTileX[0],
				c.SceneBaseTileZ+c.LocalPlayer.PathTileZ[0])
			// Java concatenates the signed byte in.data[var4]; In.Data is []byte
			// (unsigned) here, so cast to int8 to reproduce Java's signed output.
			for var4 := 0; var4 < c.PacketSize && var4 < 50; var4++ {
				var3 += fmt.Sprintf("%d,", int8(c.In.Data[var4]))
			}
			signlink.ReportErrorFunc(var3)
			c.Logout()
			ok = true
		}
	}()
	var2, err := c.Stream.Available()
	if err != nil {
		c.LostCon()
		return true
	}
	if var2 == 0 {
		return false
	}
	if c.PacketType == -1 {
		if err := c.Stream.ReadFully(c.In.Data, 0, 1); err != nil {
			c.LostCon()
			return true
		}
		c.PacketType = int(c.In.Data[0]) & 0xFF
		if c.RandomIn != nil {
			// Parens preserve Java precedence: `a - b & 0xFF` is `(a-b) & 0xFF`
			// in Java, but `a - (b & 0xFF)` in Go.
			c.PacketType = (c.PacketType - int(c.RandomIn.TakeNextValue())) & 0xFF
		}
		c.PacketSize = io.SERVERPROT_SIZES[c.PacketType]
		var2--
	}
	if c.PacketSize == -1 {
		if var2 <= 0 {
			return false
		}
		if err := c.Stream.ReadFully(c.In.Data, 0, 1); err != nil {
			c.LostCon()
			return true
		}
		c.PacketSize = int(c.In.Data[0]) & 0xFF
		var2--
	}
	if c.PacketSize == -2 {
		if var2 <= 1 {
			return false
		}
		if err := c.Stream.ReadFully(c.In.Data, 0, 2); err != nil {
			c.LostCon()
			return true
		}
		c.In.Pos = 0
		c.PacketSize = c.In.G2()
		var2 -= 2
	}
	if var2 < c.PacketSize {
		return false
	}
	c.In.Pos = 0
	if err := c.Stream.ReadFully(c.In.Data, 0, c.PacketSize); err != nil {
		c.LostCon()
		return true
	}
	c.PacketCycle = 0
	c.LastPacketType2 = c.LastPacketType1
	c.LastPacketType1 = c.LastPacketType0
	c.LastPacketType0 = c.PacketType

	// Java: opcode 95 — general chat / trade-req / duel-req (Client.java:7895-7934)
	// strings.Index returns a byte offset; Java's indexOf returns a UTF-16
	// code-unit offset. Player names are ASCII-bound by the protocol, so for
	// valid inputs the substring split below is identical to Java's
	// substring(0, indexOf(":")). Fidelity-only divergence on non-ASCII names.
	if c.PacketType == SERVERPROT_MESSAGE_GAME {
		var3 := c.In.GStr()
		if strings.HasSuffix(var3, ":tradereq:") {
			var28 := var3[:strings.Index(var3, ":")]
			var30 := jstring.ToBase37(var28)
			var32 := false
			for i := range c.IgnoreCount {
				if c.IgnoreName37[i] == var30 {
					var32 = true
					break
				}
			}
			// Java: worldLocationState gate (Client.java:7346 @2e62978; was
			// overrideChat in 245.2).
			if !var32 && c.ChatDisabled == 0 {
				c.AddChat(4, "wishes to trade with you.", var28)
			}
		} else if strings.HasSuffix(var3, ":duelreq:") {
			var28 := var3[:strings.Index(var3, ":")]
			var30 := jstring.ToBase37(var28)
			var32 := false
			for i := range c.IgnoreCount {
				if c.IgnoreName37[i] == var30 {
					var32 = true
					break
				}
			}
			// Java: worldLocationState gate (Client.java:7359 @2e62978; was
			// overrideChat in 245.2).
			if !var32 && c.ChatDisabled == 0 {
				c.AddChat(8, "wishes to duel with you.", var28)
			}
		} else if strings.HasSuffix(var3, ":chalreq:") {
			// NEW in 289 (Client.java:7162-7177 @6834c72): a challenge with a
			// text of the server's, "name:text:chalreq:".
			sender := var3[:strings.Index(var3, ":")]
			text := var3[strings.Index(var3, ":")+1 : len(var3)-len(":chalreq:")]
			ignored := slices.Contains(c.IgnoreName37[:c.IgnoreCount], jstring.ToBase37(sender))
			if !ignored && c.ChatDisabled == 0 {
				c.AddChat(8, text, sender)
			}
		} else {
			c.AddChat(0, var3, "")
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 207 — private message inbound (Client.java:7257)
	if c.PacketType == SERVERPROT_MESSAGE_PRIVATE {
		var39 := c.In.G8()
		var5 := c.In.G4()
		var6 := c.In.G1()
		var32 := false
		for i := range 100 {
			if c.MessageIds[i] == var5 {
				var32 = true
				break
			}
		}
		if var6 <= 1 {
			for i := range c.IgnoreCount {
				if c.IgnoreName37[i] == var39 {
					var32 = true
					break
				}
			}
		}
		// Java: worldLocationState gate (Client.java:7063 @2e62978; was
		// overrideChat in 245.2).
		if !var32 && c.ChatDisabled == 0 {
			// Java: try { ... } catch (Exception) { signlink.reporterror("cde1"); }
			// (client.java:10054-10067) — a WordPack/WordFilter decode failure is
			// swallowed locally, logged as "cde1", and the read continues. The
			// closure-scoped recover keeps this from escalating to the outer T2
			// logout. The messageIds/privateMessageCount writes happen before the
			// decode (inside Java's try), so they persist even on failure.
			func() {
				defer func() {
					if recover() != nil {
						signlink.ReportErrorFunc("cde1")
					}
				}()
				c.MessageIds[c.PrivateMessageCount] = var5
				c.PrivateMessageCount = (c.PrivateMessageCount + 1) % 100
				var37 := wordpack.Unpack(c.In, c.PacketSize-13)
				var38 := wordfilter.Filter(var37)
				// Java: Client.java:8396-8404 — three staffModLevel branches:
				// 2/3 -> @cr2@ type 7, 1 -> @cr1@ type 7, else plain type 3.
				if var6 == 2 || var6 == 3 {
					c.AddChat(7, var38, "@cr2@"+jstring.FormatName(jstring.FromBase37(var39)))
				} else if var6 == 1 {
					c.AddChat(7, var38, "@cr1@"+jstring.FormatName(jstring.FromBase37(var39)))
				} else {
					c.AddChat(3, var38, jstring.FormatName(jstring.FromBase37(var39)))
				}
			}()
		}
		c.PacketType = -1
		return true
	}

	// Java: post-zone opcode dispatch (client.java:9697-10370). Unhandled
	// opcodes fall through to the catch-all at client.java:10371-10372.
	// Java: opcode 105 — NPC info (Client.java:7224)
	if c.PacketType == SERVERPROT_NPC_INFO {
		c.GetNpcPos(c.In, c.PacketSize)
		c.PacketType = -1
		return true
	}
	// Java: opcode 15 — player info: base coords + appended zone packets (Client.java:7230)
	if c.PacketType == SERVERPROT_UPDATE_ZONE_PARTIAL_ENCLOSED {
		c.BaseX = c.In.G1()
		c.BaseZ = c.In.G1()
		for c.In.Pos < c.PacketSize {
			var26 := c.In.G1()
			c.ZonePacket(c.In, var26)
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 161 — player info + scene build (Client.java:7387)
	if c.PacketType == SERVERPROT_PLAYER_INFO {
		// Java: PLAYER_INFO (Client.java:8003-8005) — getPlayerPos then clear the
		// awaiting-sync flag. The scene build trigger, low-mem rebuild, and minimap
		// re-create that the 225 handler inlined here now live in updateSceneState/
		// checkScene (WS2 Inc 5).
		c.GetPlayer(c.In, c.PacketSize)
		c.AwaitingSync = false
		c.PacketType = -1
		return true
	}
	// Java: zone-packet opcode group (Client.java:6647 @6834c72) — eleven opcodes,
	// each a thin pass-through to readZonePacket which dispatches internally.
	if c.PacketType == SERVERPROT_SOUND_AREA || c.PacketType == SERVERPROT_OBJ_COUNT || c.PacketType == SERVERPROT_LOC_MERGE || c.PacketType == SERVERPROT_OBJ_REVEAL || c.PacketType == SERVERPROT_MAP_ANIM || c.PacketType == SERVERPROT_MAP_PROJANIM || c.PacketType == SERVERPROT_OBJ_DEL || c.PacketType == SERVERPROT_OBJ_ADD || c.PacketType == SERVERPROT_LOC_ANIM || c.PacketType == SERVERPROT_LOC_DEL || c.PacketType == SERVERPROT_LOC_ADD_CHANGE {
		c.ZonePacket(c.In, c.PacketType)
		c.PacketType = -1
		return true
	}
	// Java: opcode 192 — varp set (byte) (Client.java:8095)
	if c.PacketType == SERVERPROT_VARP_SMALL {
		var26 := c.In.G2()
		var52 := c.In.G1B()
		c.VarCache[var26] = int(var52)
		if c.Varps[var26] != int(var52) {
			c.Varps[var26] = int(var52)
			c.UpdateVarp(var26)
			c.RedrawSidebar = true
			if c.TutLayerID != -1 {
				c.RedrawChatback = true
			}
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 109 — friend list add/update + bubble-sort (Client.java:7541)
	if c.PacketType == SERVERPROT_UPDATE_FRIENDLIST {
		var39 := c.In.G8()
		var5 := c.In.G1()
		var44 := jstring.FormatName(jstring.FromBase37(var39))
		matched := false
		for var7 := range c.FriendCount {
			if var39 == c.FriendName37[var7] {
				if c.FriendWorld[var7] != var5 {
					c.FriendWorld[var7] = var5
					c.RedrawSidebar = true
					if var5 > 0 {
						c.AddChat(5, var44+" has logged in.", "")
					}
					if var5 == 0 {
						c.AddChat(5, var44+" has logged out.", "")
					}
				}
				matched = true
				break
			}
		}
		if !matched && c.FriendCount < 200 { // Java: friendCount < 200 (Client.java:7407)
			c.FriendName37[c.FriendCount] = var39
			c.FriendName[c.FriendCount] = var44
			c.FriendWorld[c.FriendCount] = var5
			c.FriendCount++
			c.RedrawSidebar = true
		}
		var41 := false
		for !var41 {
			var41 = true
			for var9 := range c.FriendCount - 1 {
				if (c.FriendWorld[var9] != NodeID && c.FriendWorld[var9+1] == NodeID) || (c.FriendWorld[var9] == 0 && c.FriendWorld[var9+1] != 0) {
					var10 := c.FriendWorld[var9]
					c.FriendWorld[var9] = c.FriendWorld[var9+1]
					c.FriendWorld[var9+1] = var10
					var42 := c.FriendName[var9]
					c.FriendName[var9] = c.FriendName[var9+1]
					c.FriendName[var9+1] = var42
					var50 := c.FriendName37[var9]
					c.FriendName37[var9] = c.FriendName37[var9+1]
					c.FriendName37[var9+1] = var50
					c.RedrawSidebar = true
					var41 = false
				}
			}
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 26 — system update timer (Client.java:7521)
	if c.PacketType == SERVERPROT_UPDATE_REBOOT_TIMER {
		c.SystemUpdateTimer = c.In.G2() * 30
		c.PacketType = -1
		return true
	}
	// Java: opcode 165 — REBUILD_NORMAL: region-grid map-fetch + delta-shift
	// entities (Client.java:7704-7857). Replaces the 225 opcodes 80 (cache save)
	// and 237 (CRC cache-load / OnDemand-reply rebuild), which no longer exist
	// in 244. The 244 map-fetch uses the OnDemand region grid (request archive 3)
	// instead of the in-band CRC dance; updateOnDemand fills sceneMapLandData/
	// sceneMapLocData asynchronously and checkScene/updateSceneState drive the
	// build. The entity delta-shift below is lifted verbatim from the 225 opcode
	// 237 handler and verified line-by-line against Java 7772-7854 (with the
	// 244-only awaitingSync=true at Java 7805 added).
	if c.PacketType == SERVERPROT_REBUILD_NORMAL {
		zoneX := c.In.G2()
		zoneZ := c.In.G2()
		if c.SceneCenterZoneX == zoneX && c.SceneCenterZoneZ == zoneZ && c.SceneState == 2 {
			c.PacketType = -1
			return true
		}
		c.SceneCenterZoneX = zoneX
		c.SceneCenterZoneZ = zoneZ
		c.SceneBaseTileX = (c.SceneCenterZoneX - 6) * 8
		c.SceneBaseTileZ = (c.SceneCenterZoneZ - 6) * 8
		c.WithinTutorialIsland = false
		if (c.SceneCenterZoneX/8 == 48 || c.SceneCenterZoneX/8 == 49) && c.SceneCenterZoneZ/8 == 48 {
			c.WithinTutorialIsland = true
		} else if c.SceneCenterZoneX/8 == 48 && c.SceneCenterZoneZ/8 == 148 {
			c.WithinTutorialIsland = true
		}
		c.SceneState = 1
		c.SceneLoadStartTime = time.Now().UnixMilli()
		c.AreaViewport.SetPixels()
		c.P12.CentreString(151, 0, "Loading - please wait.", 257)
		c.P12.CentreString(150, 0xFFFFFF, "Loading - please wait.", 256)
		c.presentLoadingMessage()
		regions := 0
		for x := (c.SceneCenterZoneX - 6) / 8; x <= (c.SceneCenterZoneX+6)/8; x++ {
			for z := (c.SceneCenterZoneZ - 6) / 8; z <= (c.SceneCenterZoneZ+6)/8; z++ {
				regions++
			}
		}
		c.SceneMapLandData = make([][]byte, regions)
		c.SceneMapLocData = make([][]byte, regions)
		c.SceneMapIndex = make([]int, regions)
		c.SceneMapLandFile = make([]int, regions)
		c.SceneMapLocFile = make([]int, regions)
		mapCount := 0
		for x := (c.SceneCenterZoneX - 6) / 8; x <= (c.SceneCenterZoneX+6)/8; x++ {
			for z := (c.SceneCenterZoneZ - 6) / 8; z <= (c.SceneCenterZoneZ+6)/8; z++ {
				c.SceneMapIndex[mapCount] = (x << 8) + z
				if c.WithinTutorialIsland && (z == 49 || z == 149 || z == 147 || x == 50 || x == 49 && z == 47) {
					c.SceneMapLandFile[mapCount] = -1
					c.SceneMapLocFile[mapCount] = -1
					mapCount++
				} else {
					landFile := c.OnDemand.GetMapFile(z, x, 0)
					c.SceneMapLandFile[mapCount] = landFile
					if landFile != -1 {
						c.OnDemand.Request(3, landFile)
					}
					locFile := c.OnDemand.GetMapFile(z, x, 1)
					c.SceneMapLocFile[mapCount] = locFile
					if locFile != -1 {
						c.OnDemand.Request(3, locFile)
					}
					mapCount++
				}
			}
		}
		// Entity delta-shift (Java 7772-7854), lifted from the 225 opcode 237 handler.
		var8 := c.SceneBaseTileX - c.MapLastBaseX
		var9 := c.SceneBaseTileZ - c.MapLastBaseZ
		c.MapLastBaseX = c.SceneBaseTileX
		c.MapLastBaseZ = c.SceneBaseTileZ
		for var10 := range 16384 { // Java: Client.java:7456 @2e62978 (254 doubled from 8192)
			var40 := c.NPCs[var10]
			if var40 != nil {
				for var46 := range 10 {
					var40.PathTileX[var46] -= var8
					var40.PathTileZ[var46] -= var9
				}
				var40.X -= var8 * 128
				var40.Z -= var9 * 128
			}
		}
		for var11 := range c.MAX_PLAYER_COUNT {
			var48 := c.Players[var11]
			if var48 != nil {
				for var13 := range 10 {
					var48.PathTileX[var13] -= var8
					var48.PathTileZ[var13] -= var9
				}
				var48.X -= var8 * 128
				var48.Z -= var9 * 128
			}
		}
		c.AwaitingSync = true // Java: this.awaitingSync = true (Client.java:7805)
		// Java: byte var49/var45/var14 and var15/var16/var17 — step direction and bounds
		// for the four-layer object-stack shift. Stored as bytes in Java for compactness;
		// values are used as int loop control so we widen to int up front in Go.
		var49 := 0
		var45 := 104
		var14 := 1
		if var8 < 0 {
			var49 = 103
			var45 = -1
			var14 = -1
		}
		var15 := 0
		var16 := 104
		var17 := 1
		if var9 < 0 {
			var15 = 103
			var16 = -1
			var17 = -1
		}
		for var18 := var49; var18 != var45; var18 += var14 {
			for var19 := var15; var19 != var16; var19 += var17 {
				var20 := var18 + var8
				var21 := var19 + var9
				for var22 := range 4 {
					if var20 >= 0 && var21 >= 0 && var20 < 104 && var21 < 104 {
						c.LevelObjStacks[var22][var18][var19] = c.LevelObjStacks[var22][var20][var21]
					} else {
						c.LevelObjStacks[var22][var18][var19] = nil
					}
				}
			}
		}
		// Java: this.locChanges shift loop (Client.java:7840-7846).
		for var53 := c.LocChanges.Head(); var53 != nil; var53 = c.LocChanges.Next() {
			v := var53.Value
			v.X -= var8
			v.Z -= var9
			if v.X < 0 || v.Z < 0 || v.X >= 104 || v.Z >= 104 {
				var53.Unlink()
			}
		}
		if c.FlagSceneTileX != 0 {
			c.FlagSceneTileX -= var8
			c.FlagSceneTileZ -= var9
		}
		c.Cutscene = false
		c.PacketType = -1
		return true
	}
	// Java: opcode 83 — set component model to local player head (Client.java:8024)
	if c.PacketType == SERVERPROT_IF_SETPLAYERHEAD {
		var26 := c.In.G2()
		iftype.List[var26].ModelType = 3
		if c.LocalPlayer.Transmog != nil {
			// NEW in 289 (Client.java:7089 @6834c72): a model id of its own, so
			// that the head of the npc and the player's are not mixed up.
			iftype.List[var26].Model = int(c.LocalPlayer.Transmog.Index) + 305419896
			c.PacketType = -1
			return true
		}
		iftype.List[var26].Model = (c.LocalPlayer.Appearances[8] << 6) + (c.LocalPlayer.Appearances[0] << 12) + (c.LocalPlayer.Colors[0] << 24) + (c.LocalPlayer.Colors[4] << 18) + c.LocalPlayer.Appearances[11]
		c.PacketType = -1
		return true
	}
	// Java: opcode 243 — hint arrow / minimap marker (Client.java:7394)
	if c.PacketType == SERVERPROT_HINT_ARROW {
		c.HintType = c.In.G1()
		if c.HintType == 1 {
			c.HintNPC = c.In.G2()
		}
		if c.HintType >= 2 && c.HintType <= 6 {
			if c.HintType == 2 {
				c.HintOffsetX = 64
				c.HintOffsetZ = 64
			}
			if c.HintType == 3 {
				c.HintOffsetX = 0
				c.HintOffsetZ = 64
			}
			if c.HintType == 4 {
				c.HintOffsetX = 128
				c.HintOffsetZ = 64
			}
			if c.HintType == 5 {
				c.HintOffsetX = 64
				c.HintOffsetZ = 0
			}
			if c.HintType == 6 {
				c.HintOffsetX = 64
				c.HintOffsetZ = 128
			}
			c.HintType = 2
			c.HintTileX = c.In.G2()
			c.HintTileZ = c.In.G2()
			c.HintHeight = c.In.G1()
		}
		if c.HintType == 10 {
			c.HintPlayer = c.In.G2()
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 163 — MIDI song change via on-demand archive 2
	// (Client.java:7181-7195 @2e62978); the NextMusicDelay==0 gate defers
	// the swap while a jingle resume-delay is counting down (audit
	// client-08-03).
	if c.PacketType == SERVERPROT_MIDI_SONG {
		id := c.In.G2()
		if id == 65535 {
			id = -1
		}
		if c.NextMidiSong != id && c.MidiActive && !LowMemory && c.NextMusicDelay == 0 {
			c.MidiSong = id
			c.MidiFading = true
			c.OnDemand.Request(2, c.MidiSong)
		}
		c.NextMidiSong = id
		c.PacketType = -1
		return true
	}
	// Java: opcode 39 — MIDI jingle via on-demand archive 2 (Client.java:7489)
	if c.PacketType == SERVERPROT_MIDI_JINGLE {
		id := c.In.G2()
		delay := c.In.G2()
		if c.MidiActive && !LowMemory {
			c.MidiSong = id
			c.MidiFading = false
			c.OnDemand.Request(2, c.MidiSong)
			c.NextMusicDelay = delay
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 85 — open overlay interface in viewport (Client.java:7279-7288)
	if c.PacketType == SERVERPROT_IF_OPENOVERLAY {
		com := c.In.G2B()
		if com >= 0 {
			c.ResetInterfaceAnimation(com)
		}
		c.MainOverlayLayerID = com
		c.PacketType = -1
		return true
	}
	// Java: opcode 36 — server-initiated logout (Client.java:7601)
	if c.PacketType == SERVERPROT_LOGOUT {
		c.Logout()
		c.PacketType = -1
		return false
	}
	// Java: opcode 233 — clear move-flag tile (Client.java:8073)
	if c.PacketType == SERVERPROT_UNSET_MAP_FLAG {
		c.FlagSceneTileX = 0
		c.PacketType = -1
		return true
	}
	// Java: opcode 49 — local player id + members flag (Client.java:8088)
	if c.PacketType == SERVERPROT_UPDATE_PID {
		c.LocalPID = c.In.G2()
		c.MembersAccount = c.In.G1()
		c.PacketType = -1
		return true
	}
	// Java: opcode 229 — open viewport+sidebar interface (Client.java:7341)
	if c.PacketType == SERVERPROT_IF_OPENMAIN_SIDE {
		var26 := c.In.G2()
		var4 := c.In.G2()
		if c.ChatComId != -1 {
			c.ChatComId = -1
			c.RedrawChatback = true
		}
		if c.ChatbackInputOpen {
			c.ChatbackInputOpen = false
			c.RedrawChatback = true
		}
		c.MainLayerID = var26
		c.SideLayerID = var4
		c.RedrawSidebar = true
		c.RedrawSideIcons = true
		c.PressedContinueOption = false
		c.PacketType = -1
		return true
	}
	// Java: opcode 75 — varp set (g4) (Client.java:7733)
	if c.PacketType == SERVERPROT_VARP_LARGE {
		var26 := c.In.G2()
		// Java: g4 returns a signed 32-bit int, as Packet.G4 does — high-bit
		// varps store negative.
		var4 := c.In.G4()
		c.VarCache[var26] = var4
		if c.Varps[var26] != var4 {
			c.Varps[var26] = var4
			c.UpdateVarp(var26)
			c.RedrawSidebar = true
			if c.TutLayerID != -1 {
				c.RedrawChatback = true
			}
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 95 — component anim (Client.java:7007-7019)
	if c.PacketType == SERVERPROT_IF_SETANIM {
		var26 := c.In.G2()
		var4 := c.In.G2B()
		iftype.List[var26].Anim = var4
		if var4 == -1 {
			iftype.List[var26].SeqFrame = 0
			iftype.List[var26].SeqCycle = 0
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 29 — tab interface assign (Client.java:7633)
	if c.PacketType == SERVERPROT_IF_SETTAB {
		var26 := c.In.G2()
		var4 := c.In.G1()
		if var26 == 65535 {
			var26 = -1
		}
		c.TabInterfaceID[var4] = var26
		c.RedrawSidebar = true
		c.RedrawSideIcons = true
		c.PacketType = -1
		return true
	}
	// Java: opcode 156 — inventory slot full update (Client.java:7672)
	if c.PacketType == SERVERPROT_UPDATE_INV_FULL {
		c.RedrawSidebar = true
		var26 := c.In.G2()
		var27 := iftype.List[var26]
		var5 := c.In.G2() // Java: g2 (g1 up to 274)
		for var6 := range var5 {
			var27.InvSlotObjId[var6] = c.In.G2()
			var7 := c.In.G1()
			if var7 == 255 {
				var7 = c.In.G4() // Java: g4() signed int32 (audit client-08-02)
			}
			var27.InvSlotObjCount[var6] = var7
		}
		for var7 := var5; var7 < len(var27.InvSlotObjId); var7++ {
			var27.InvSlotObjId[var7] = 0
			var27.InvSlotObjCount[var7] = 0
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 56 — open chatback input prompt (Client.java:7443)
	if c.PacketType == SERVERPROT_P_COUNTDIALOG {
		c.ShowSocialInput = false
		c.ChatbackInputOpen = true
		c.ChatbackInput = ""
		c.RedrawChatback = true
		c.PacketType = -1
		return true
	}
	// Java: opcode 143 — clear inventory component (Client.java:7510)
	if c.PacketType == SERVERPROT_UPDATE_INV_STOP_TRANSMIT {
		var26 := c.In.G2()
		var27 := iftype.List[var26]
		for var5 := range len(var27.InvSlotObjId) {
			var27.InvSlotObjId[var5] = -1
			var27.InvSlotObjId[var5] = 0
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 238 — last-login info (Client.java:7361)
	if c.PacketType == SERVERPROT_LAST_LOGIN_INFO {
		c.LastAddress = c.In.G4() // Java: g4() signed int32 (audit client-08-01)
		c.DaysSinceLastLogin = c.In.G2()
		c.DaysSinceRecoveriesChanged = c.In.G1()
		c.UnreadMessages = c.In.G2()
		c.WarnMembersInNonMembers = c.In.G1() // Java: Client.java:7281 (5th field, new in 244)
		if c.LastAddress != 0 && c.MainLayerID == -1 {
			signlink.DNSLookup(jstring.FormatIPv4(int32(c.LastAddress)))
			c.CloseModal()
			var47 := 650 // Java: short var47
			if c.DaysSinceRecoveriesChanged != 201 || c.WarnMembersInNonMembers == 1 {
				var47 = 655
			}
			c.ReportAbuseInput = ""
			c.ReportAbuseMuteOption = false
			for var4 := range len(iftype.List) {
				if iftype.List[var4] != nil && iftype.List[var4].ClientCode == var47 {
					c.MainLayerID = iftype.List[var4].Layer
					break
				}
			}
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 132 — flashing tab (Client.java:7646)
	if c.PacketType == SERVERPROT_TUT_FLASH {
		c.FlashingTab = c.In.G1()
		if c.FlashingTab == c.SideTab {
			if c.FlashingTab == 3 {
				c.SideTab = 1
			} else {
				c.SideTab = 3
			}
			c.RedrawSidebar = true
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 35 — multizone flag (Client.java:8009)
	if c.PacketType == SERVERPROT_SET_MULTIWAY {
		c.InMultizone = c.In.G1()
		c.PacketType = -1
		return true
	}
	// Java: opcode 209 — queue wave sound (Client.java:7527)
	if c.PacketType == SERVERPROT_SYNTH_SOUND {
		var26 := c.In.G2()
		var4 := c.In.G1()
		var5 := c.In.G2()
		if c.WaveEnabled && !LowMemory && c.WaveCount < 50 {
			c.WaveIDs[c.WaveCount] = var26
			c.WaveLoops[c.WaveCount] = var4
			c.WaveDelay[c.WaveCount] = var5 + jagfx.Delay[var26]
			c.WaveCount++
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 76 — component model = npc head (Client.java:7724)
	if c.PacketType == SERVERPROT_IF_SETNPCHEAD {
		var26 := c.In.G2()
		var4 := c.In.G2()
		iftype.List[var26].ModelType = 2
		iftype.List[var26].Model = var4
		c.PacketType = -1
		return true
	}
	// Java: opcode 203 — scene base coords (Client.java:7145)
	if c.PacketType == SERVERPROT_UPDATE_ZONE_PARTIAL_FOLLOWS {
		c.BaseX = c.In.G1()
		c.BaseZ = c.In.G1()
		c.PacketType = -1
		return true
	}
	// Java: opcode 2 — privacy chat settings (Client.java:7591)
	if c.PacketType == SERVERPROT_CHAT_FILTER_SETTINGS {
		c.PublicChatSetting = c.In.G1()
		c.PrivateChatSetting = c.In.G1()
		c.TradeChatSetting = c.In.G1()
		c.RedrawPrivacySettings = true
		c.RedrawChatback = true
		c.PacketType = -1
		return true
	}
	// Java: opcode 236 — open sidebar interface only (Client.java:7160)
	if c.PacketType == SERVERPROT_IF_OPENSIDE {
		var26 := c.In.G2()
		c.ResetInterfaceAnimation(var26)
		if c.ChatComId != -1 {
			c.ChatComId = -1
			c.RedrawChatback = true
		}
		if c.ChatbackInputOpen {
			c.ChatbackInputOpen = false
			c.RedrawChatback = true
		}
		c.SideLayerID = var26
		c.RedrawSidebar = true
		c.RedrawSideIcons = true
		c.MainLayerID = -1
		c.PressedContinueOption = false
		c.PacketType = -1
		return true
	}
	// Java: opcode 7 — open chat interface only (Client.java:7452)
	if c.PacketType == SERVERPROT_IF_OPENCHAT {
		var26 := c.In.G2()
		c.ResetInterfaceAnimation(var26)
		if c.SideLayerID != -1 {
			c.SideLayerID = -1
			c.RedrawSidebar = true
			c.RedrawSideIcons = true
		}
		c.ChatComId = var26
		c.RedrawChatback = true
		c.MainLayerID = -1
		c.PressedContinueOption = false
		c.PacketType = -1
		return true
	}
	// Java: opcode 230 — component x/y position (Client.java:8062)
	if c.PacketType == SERVERPROT_IF_SETPOSITION {
		var26 := c.In.G2()
		var4 := c.In.G2B()
		var5 := c.In.G2B()
		var34 := iftype.List[var26]
		var34.X = var4
		var34.Y = var5
		c.PacketType = -1
		return true
	}
	// Java: opcode 86 — cutscene camera init (Client.java:8046)
	if c.PacketType == SERVERPROT_CAM_MOVETO {
		c.Cutscene = true
		c.CutsceneSrcLocalTileX = c.In.G1()
		c.CutsceneSrcLocalTileZ = c.In.G1()
		c.CutsceneSrcHeight = c.In.G2()
		c.CutsceneMoveSpeed = c.In.G1()
		c.CutsceneMoveAcceleration = c.In.G1()
		if c.CutsceneMoveAcceleration >= 100 {
			c.CameraX = c.CutsceneSrcLocalTileX*128 + 64
			c.CameraZ = c.CutsceneSrcLocalTileZ*128 + 64
			// Java: getHeightmapY(cameraZ, level, cameraX) — SCENE coords
			// (Client.java:8321), not the raw tile indices.
			c.CameraY = c.GetHeightMapY(c.CurrentLevel, c.CameraX, c.CameraZ) - c.CutsceneSrcHeight
		}
		c.PacketType = -1
		return true
	}
	// Java: UPDATE_ZONE_FULL_FOLLOWS (ptype 131) — clear obj-stacks then mark every
	// LocChange in the 8x8 region for immediate revert via endTime=0 (Client.java:8342-8363).
	if c.PacketType == SERVERPROT_UPDATE_ZONE_FULL_FOLLOWS {
		c.BaseX = c.In.G1()
		c.BaseZ = c.In.G1()
		for var26 := c.BaseX; var26 < c.BaseX+8; var26++ {
			for var4 := c.BaseZ; var4 < c.BaseZ+8; var4++ {
				if c.LevelObjStacks[c.CurrentLevel][var26][var4] != nil {
					c.LevelObjStacks[c.CurrentLevel][var26][var4] = nil
					c.SortObjStacks(var26, var4)
				}
			}
		}
		for var36 := c.LocChanges.Head(); var36 != nil; var36 = c.LocChanges.Next() {
			v := var36.Value
			if v.X >= c.BaseX && v.X < c.BaseX+8 && v.Z >= c.BaseZ && v.Z < c.BaseZ+8 && c.CurrentLevel == v.Level {
				v.EndTime = 0
			}
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 25 — flush varCache→varps (Client.java:7660)
	if c.PacketType == SERVERPROT_RESET_CLIENT_VARCACHE {
		for var26 := range len(c.Varps) {
			if c.Varps[var26] != c.VarCache[var26] {
				c.Varps[var26] = c.VarCache[var26]
				c.UpdateVarp(var26)
				c.RedrawSidebar = true
			}
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 60 — component model = new Model(id) (Client.java:7215)
	if c.PacketType == SERVERPROT_IF_SETMODEL {
		var26 := c.In.G2()
		var4 := c.In.G2()
		iftype.List[var26].ModelType = 1
		iftype.List[var26].Model = var4
		c.PacketType = -1
		return true
	}
	// Java: opcode 152 — sticky chat interface (Client.java:7249)
	if c.PacketType == SERVERPROT_TUT_OPEN {
		var26 := c.In.G2B()
		c.TutLayerID = var26
		c.RedrawChatback = true
		c.PacketType = -1
		return true
	}
	// Java: opcode 208 — energy update (Client.java:8079)
	if c.PacketType == SERVERPROT_UPDATE_RUNENERGY {
		if c.SideTab == 12 {
			c.RedrawSidebar = true
		}
		c.Energy = c.In.G1()
		c.PacketType = -1
		return true
	}
	// Java: opcode 123 — cutscene camera-target init (Client.java:7789)
	if c.PacketType == SERVERPROT_CAM_LOOKAT {
		c.Cutscene = true
		c.CutsceneDstLocalTileX = c.In.G1()
		c.CutsceneDstLocalTileZ = c.In.G1()
		c.CutsceneDstHeight = c.In.G2()
		c.CutsceneRotateSpeed = c.In.G1()
		c.CutsceneRotateAcceleration = c.In.G1()
		if c.CutsceneRotateAcceleration >= 100 {
			var26 := c.CutsceneDstLocalTileX*128 + 64
			var4 := c.CutsceneDstLocalTileZ*128 + 64
			// Java: getHeightmapY(sceneZ, level, sceneX) — SCENE coords
			// (Client.java:8132), not the raw tile indices.
			var5 := c.GetHeightMapY(c.CurrentLevel, var26, var4) - c.CutsceneDstHeight
			var6 := var26 - c.CameraX
			var7 := var5 - c.CameraY
			var8 := var4 - c.CameraZ
			var9 := int(math.Sqrt(float64(var6*var6 + var8*var8)))
			c.CameraPitch = int(math.Atan2(float64(var7), float64(var9))*325.949) & 0x7FF
			c.CameraYaw = int(math.Atan2(float64(var6), float64(var8))*-325.949) & 0x7FF
			if c.CameraPitch < 128 {
				c.CameraPitch = 128
			}
			if c.CameraPitch > 383 {
				c.CameraPitch = 383
			}
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 8 — selected sidebar tab (Client.java:7241)
	if c.PacketType == SERVERPROT_IF_SETTAB_ACTIVE {
		c.SideTab = c.In.G1()
		c.RedrawSidebar = true
		c.RedrawSideIcons = true
		c.PacketType = -1
		return true
	}
	// Java: ptype 185 — FRIENDLIST_LOADED (Client.java:8648-8653 @32f3062).
	// g1 friend-server status (0 none / 1 connecting / 2 loaded).
	if c.PacketType == SERVERPROT_FRIENDLIST_LOADED {
		c.FriendListStatus = c.In.G1()
		c.RedrawSidebar = true
		c.PacketType = -1
		return true
	}
	// Java: opcode 153 — component obj-icon model (Client.java:8032)
	if c.PacketType == SERVERPROT_IF_SETOBJECT {
		var26 := c.In.G2()
		var4 := c.In.G2()
		var5 := c.In.G2()
		if var4 == 0xFFFF {
			iftype.List[var26].ModelType = 0 // NEW in 289 (Client.java:7187 @6834c72): no model
			c.PacketType = -1
			return true
		}
		var31 := objtype.List(var4)
		iftype.List[var26].ModelType = 4
		iftype.List[var26].Model = var4
		iftype.List[var26].Xan = var31.Xan2D
		iftype.List[var26].Yan = var31.Yan2D
		iftype.List[var26].Zoom = var31.Zoom2D * 100 / var5
		c.PacketType = -1
		return true
	}
	// Java: opcode 177 — open viewport interface only (Client.java:7180)
	if c.PacketType == SERVERPROT_IF_OPENMAIN {
		var26 := c.In.G2()
		c.ResetInterfaceAnimation(var26)
		if c.SideLayerID != -1 {
			c.SideLayerID = -1
			c.RedrawSidebar = true
			c.RedrawSideIcons = true
		}
		if c.ChatComId != -1 {
			c.ChatComId = -1
			c.RedrawChatback = true
		}
		if c.ChatbackInputOpen {
			c.ChatbackInputOpen = false
			c.RedrawChatback = true
		}
		c.MainLayerID = var26
		c.PressedContinueOption = false
		c.PacketType = -1
		return true
	}
	// Java: opcode 135 — component RGB15→RGB24 colour (Client.java:7432)
	if c.PacketType == SERVERPROT_IF_SETCOLOUR {
		var26 := c.In.G2()
		var4 := c.In.G2()
		var5 := var4 >> 10 & 0x1F
		var6 := var4 >> 5 & 0x1F
		var7 := var4 & 0x1F
		iftype.List[var26].Colour = (var5 << 19) + (var6 << 11) + (var7 << 3)
		c.PacketType = -1
		return true
	}
	// Java: opcode 144 — clear all primarySeqIds (Client.java:7989)
	if c.PacketType == SERVERPROT_RESET_ANIMS {
		for var26 := range len(c.Players) {
			if c.Players[var26] != nil {
				c.Players[var26].PrimarySeqID = -1
			}
		}
		for var4 := range len(c.NPCs) {
			if c.NPCs[var4] != nil {
				c.NPCs[var4].PrimarySeqID = -1
			}
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 194 — set minimap state, NEW in 274 (Client.java:8227 @32f3062)
	if c.PacketType == SERVERPROT_SET_MINIMAP_STATE {
		c.MinimapState = c.In.G1()
		c.PacketType = -1
		return true
	}
	// Java: opcode 225 — component hide flag (Client.java:7502)
	if c.PacketType == SERVERPROT_IF_SETHIDE {
		var26 := c.In.G2()
		var29 := c.In.G1() == 1
		iftype.List[var26].Hide = var29
		c.PacketType = -1
		return true
	}
	// Java: opcode 181 — ignore list bulk update (Client.java:7332)
	if c.PacketType == SERVERPROT_UPDATE_IGNORELIST {
		c.IgnoreCount = c.PacketSize / 8
		for var26 := range c.IgnoreCount {
			c.IgnoreName37[var26] = c.In.G8()
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 134 — cutscene end / clear camera modifiers (Client.java:7749)
	if c.PacketType == SERVERPROT_CAM_RESET {
		c.Cutscene = false
		for var26 := range 5 {
			c.CameraModifierEnabled[var26] = false
		}
		c.PacketType = -1
		return true
	}
	// Java: ptype 204 — SET_PLAYER_OP, NEW in 254 (Client.java:6607-6621
	// @2e62978). g1 slot (1-5) + g1 pushdown flag + gstr option text;
	// "null" (case-insensitive) clears the slot.
	if c.PacketType == SERVERPROT_SET_PLAYER_OP {
		var6 := c.In.G1()   // Java: var6 — option slot
		var7 := c.In.G1()   // Java: var7 — 0 = pushdown below "Walk here"
		var8 := c.In.GStr() // Java: var8 — option text
		if var6 >= 1 && var6 <= 5 {
			// Java: `if (var117.equalsIgnoreCase("null")) var117 = null;`
			// (Client.java:8552-8555 @32f3062) — anything else, the empty
			// string included, is an option.
			set := !strings.EqualFold(var8, "null")
			if !set {
				var8 = ""
			}
			c.PlayerOptions[var6-1] = var8
			c.PlayerOptionsSet[var6-1] = set
			c.PlayerOptionsPushDown[var6-1] = var7 == 0
		}
		c.PacketType = -1
		return true
	}
	// Java: ptype 226 — IF_SETSCROLLPOS, NEW at 245.2 (Client.java:7758-7775
	// @176a85f). g2 comId + g2 pos; clamps pos into [0, scroll-height] for
	// type-0 (layer) components only. The floor-to-0 clamp runs first, so a
	// negative scroll-height cap wins — faithful to Java's clamp order.
	if c.PacketType == SERVERPROT_IF_SETSCROLLPOS {
		var85 := c.In.G2()          // Java: var85 — comId
		var86 := c.In.G2()          // Java: var86 — pos
		var87 := iftype.List[var85] // Java: var87
		if var87 != nil && var87.Type == 0 {
			if var86 < 0 {
				var86 = 0
			}
			if var86 > var87.Scroll-var87.Height {
				var86 = var87.Scroll - var87.Height
			}
			var87.ScrollPosition = var86
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 174 — close all interfaces (Client.java:7613)
	if c.PacketType == SERVERPROT_IF_CLOSE {
		if c.SideLayerID != -1 {
			c.SideLayerID = -1
			c.RedrawSidebar = true
			c.RedrawSideIcons = true
		}
		if c.ChatComId != -1 {
			c.ChatComId = -1
			c.RedrawChatback = true
		}
		if c.ChatbackInputOpen {
			c.ChatbackInputOpen = false
			c.RedrawChatback = true
		}
		c.MainLayerID = -1
		c.PressedContinueOption = false
		c.PacketType = -1
		return true
	}
	// Java: opcode 32 — component text (Client.java:7693)
	if c.PacketType == SERVERPROT_IF_SETTEXT {
		var26 := c.In.G2()
		var28 := c.In.GStr()
		iftype.List[var26].Text = var28
		if iftype.List[var26].Layer == c.TabInterfaceID[c.SideTab] {
			c.RedrawSidebar = true
		}
		c.PacketType = -1
		return true
	}
	// Java: ptype 105 — skill XP/level update (Client.java:8471-8486)
	if c.PacketType == SERVERPROT_UPDATE_STAT {
		c.RedrawSidebar = true
		var26 := c.In.G1()
		var4 := c.In.G4() // Java: g4() signed int32 (audit client-08b-B)
		var5 := c.In.G1()
		c.SkillExperience[var26] = var4
		c.SkillLevel[var26] = var5
		c.SkillBaseLevel[var26] = 1
		for var6 := range 98 {
			if var4 >= LevelExperience[var6] {
				c.SkillBaseLevel[var26] = var6 + 2
			}
		}
		c.PacketType = -1
		return true
	}
	// Java: opcode 70 — weight carried (Client.java:8015)
	if c.PacketType == SERVERPROT_UPDATE_RUNWEIGHT {
		if c.SideTab == 12 {
			c.RedrawSidebar = true
		}
		c.WeightCarried = c.In.G2B()
		c.PacketType = -1
		return true
	}
	// Java: opcode 103 — camera shake/wobble modifier (Client.java:7775)
	if c.PacketType == SERVERPROT_CAM_SHAKE {
		var26 := c.In.G1()
		var4 := c.In.G1()
		var5 := c.In.G1()
		var6 := c.In.G1()
		c.CameraModifierEnabled[var26] = true
		c.CameraModifierJitter[var26] = var4
		c.CameraModifierWobbleScale[var26] = var5
		c.CameraModifierWobbleSpeed[var26] = var6
		c.CameraModifierCycle[var26] = 0
		c.PacketType = -1
		return true
	}
	// Java: opcode 95 — inventory slot partial update (Client.java:7817)
	if c.PacketType == SERVERPROT_UPDATE_INV_PARTIAL {
		c.RedrawSidebar = true
		var26 := c.In.G2()
		var27 := iftype.List[var26]
		for c.In.Pos < c.PacketSize {
			var5 := c.In.GSmartS() // Java: gsmart (Client.java:7380 @6834c72; g1 up to 274)
			var6 := c.In.G2()
			var7 := c.In.G1()
			if var7 == 255 {
				var7 = c.In.G4() // Java: g4() signed int32 (audit client-08-02)
			}
			if var5 >= 0 && var5 < len(var27.InvSlotObjId) {
				var27.InvSlotObjId[var5] = var6
				var27.InvSlotObjCount[var5] = var7
			}
		}
		c.PacketType = -1
		return true
	}

	signlink.ReportErrorFunc(fmt.Sprintf("T1 - %d,%d - %d,%d", c.PacketType, c.PacketSize, c.LastPacketType1, c.LastPacketType2))
	c.Logout()
	return true
}

func (c *Client) DrawSidebar() {
	// Pixel repaint is gated on RedrawSidebar (expensive: interface
	// tree walk + pix3d/pix2d operations). The blit via PixMap.Draw
	// always runs. Pre-fix this whole function was wrapped in `if
	// RedrawSidebar` at the call site, relying on Java/AWT's retained
	// back buffer for the no-redraw frames; PixMap.Draw →
	// platform.Active.Blit must re-issue each frame.
	if c.RedrawSidebar {
		c.RedrawSidebar = false
		c.AreaSidebar.SetPixels()
		pix3d.LineOffset = c.AreaSidebarOffsets
		c.ImageInvback.PlotSprite(0, 0)
		if c.SideLayerID != -1 {
			c.DrawInterface(0, 0, iftype.List[c.SideLayerID], 0)
		} else if c.TabInterfaceID[c.SideTab] != -1 {
			c.DrawInterface(0, 0, iftype.List[c.TabInterfaceID[c.SideTab]], 0)
		}
		if c.MenuVisible && c.MenuArea == 1 {
			c.DrawMenu()
		}
		c.AreaViewport.SetPixels()
		pix3d.LineOffset = c.AreaViewportOffsets
	}
	c.AreaSidebar.Draw(553, 205)
}

// IsFriend is Java's isFriend for a non-null name (Client.java:1808-1819
// @32f3062). Its `if (arg1 == null) return false` belongs to the callers
// that can hold a null name (IsFriendPlayer, MessageSenderNull): an EMPTY
// name is compared like any other.
func (c *Client) IsFriend(arg1 string) bool {
	for i := range c.FriendCount {
		if strings.EqualFold(arg1, c.FriendName[i]) {
			return true
		}
	}
	// Java: arg1.equalsIgnoreCase(localPlayer.name) — false for a null name.
	if !c.LocalPlayer.NameNull && strings.EqualFold(arg1, c.LocalPlayer.Name) { //nolint:staticcheck // S1008: explicit if/return mirrors the Java method structure
		return true
	}
	return false
}

// IsFriendPlayer is isFriend(player.name): false while the player's name is
// still null (Client.java:1809-1811, 8917 @32f3062).
func (c *Client) IsFriendPlayer(p *playerentity.ClientPlayer) bool {
	return !p.NameNull && c.IsFriend(p.Name)
}

// MISSING: init() only used by java applets

func (c *Client) GetPlayerExtended2(arg1 int, arg2 int, arg3 *io.Packet, arg4 *playerentity.ClientPlayer) {
	var6 := 0
	if arg2&0x1 == 1 {
		var6 = arg3.G1()
		var7 := make([]byte, var6)
		var8 := io.NewPacket(var7)
		arg3.GData(var6, 0, var7)
		c.PlayerAppearanceBuffer[arg1] = var8
		arg4.SetAppearance(var8)
	}
	var15 := 0
	if arg2&0x2 == 2 {
		var6 = arg3.G2()
		if var6 == 0xFFFF {
			var6 = -1
		}
		if var6 == arg4.PrimarySeqID {
			arg4.PrimarySeqLoop = 0
		}
		var15 = arg3.G1()
		// Java: 244 ANIM form (Client.java:9159-9178) — duplicatebehavior
		// restart branch, >= priority test, preanimRouteLength capture.
		if var6 == arg4.PrimarySeqID && var6 != -1 {
			var18 := seqtype.List[var6].DuplicateBehavior
			if var18 == 1 {
				arg4.PrimarySeqFrame = 0
				arg4.PrimarySeqCycle = 0
				arg4.PrimarySeqDelay = var15
				arg4.PrimarySeqLoop = 0
			} else if var18 == 2 {
				arg4.PrimarySeqLoop = 0
			}
		} else if var6 == -1 || arg4.PrimarySeqID == -1 || seqtype.List[var6].Priority >= seqtype.List[arg4.PrimarySeqID].Priority {
			arg4.PrimarySeqID = var6
			arg4.PrimarySeqFrame = 0
			arg4.PrimarySeqCycle = 0
			arg4.PrimarySeqDelay = var15
			arg4.PrimarySeqLoop = 0
			arg4.PreanimRouteLength = arg4.PathLength
		}
	}
	if arg2&0x4 == 4 {
		arg4.TargetID = arg3.G2()
		if arg4.TargetID == 0xFFFF {
			arg4.TargetID = -1
		}
	}
	if arg2&0x8 == 8 {
		// NEW in 289 (Client.java:8104-8110 @6834c72): the chat box only gets
		// what the server marks for it with a '~', and what the player's own
		// character says. For an empty text Java's charAt(0) throws and the
		// client logs out; here it is a text without the mark.
		text, marked := strings.CutPrefix(arg3.GStr(), "~")
		arg4.Chat = text
		arg4.ChatSet = true
		if marked || arg4 == c.LocalPlayer {
			c.addChatSender(2, arg4.Chat, arg4.Name, arg4.NameNull) // Java: addChat(2, arg3.name, ...) — name may still be null (Client.java:7324 @32f3062)
		}
		arg4.ChatColor = 0
		arg4.ChatStyle = 0
		arg4.ChatTimer = 150
	}
	if arg2&0x10 == 16 {
		// Java: DAMAGE (Client.java:9203-9209) — 244 routes through the
		// 4-slot hit queue and uses combatCycle = loopCycle + 300.
		var10 := arg3.G1()
		var11 := arg3.G1()
		arg4.AddHitmark(clientextras.LoopCycle, var10, var11) // Java: addHitmark(loopCycle, value, type) @32f3062
		arg4.CombatCycle = clientextras.LoopCycle + 300
		arg4.Health = arg3.G1()
		arg4.TotalHealth = arg3.G1()
	}
	if arg2&0x20 == 32 {
		arg4.TargetTileX = arg3.G2()
		arg4.TargetTileZ = arg3.G2()
	}
	if arg2&0x40 == 64 {
		var6 = arg3.G2()
		var15 = arg3.G1()
		var16 := arg3.G1()
		var9 := arg3.Pos
		// Java: `if (player.name != null && player.visible)` (Client.java:9223)
		// — 244 also requires the player to be visible.
		if !arg4.NameNull && arg4.Visible {
			var10 := jstring.ToBase37(arg4.Name)
			var12 := false
			if var15 <= 1 {
				for i := range c.IgnoreCount {
					if c.IgnoreName37[i] == var10 {
						var12 = true
						break
					}
				}
			}
			// Java: worldLocationState gate (Client.java:8212 @2e62978; was
			// overrideChat in 245.2).
			if !var12 && c.ChatDisabled == 0 {
				// Java: try { ... } catch (Exception) { signlink.reporterror("cde2"); }
				// (client.java:10513-10528) — a WordPack/WordFilter decode failure
				// is swallowed locally, logged as "cde2", and processing continues.
				// The closure-scoped recover keeps this from escalating to the outer
				// T2 logout. Note arg3.Pos = var9 + var16 below is OUTSIDE Java's try
				// and must run on failure too, so it stays outside this closure.
				func() {
					defer func() {
						if recover() != nil {
							signlink.ReportErrorFunc("cde2")
						}
					}()
					var17 := wordpack.Unpack(arg3, var16)
					var18 := wordfilter.Filter(var17)
					arg4.Chat = var18
					arg4.ChatSet = true
					arg4.ChatColor = var6 >> 8
					arg4.ChatStyle = var6 & 0xFF
					arg4.ChatTimer = 150
					// Java: Client.java:9243-9249 — staff crowns prepended to the
					// sender; types 2/3 (mod/admin) and 1 (pmod) become type-1
					// messages, everyone else stays type 2.
					if var15 == 2 || var15 == 3 {
						c.AddChat(1, var18, "@cr2@"+arg4.Name)
					} else if var15 == 1 {
						c.AddChat(1, var18, "@cr1@"+arg4.Name)
					} else {
						c.AddChat(2, var18, arg4.Name)
					}
				}()
			}
		}
		arg3.Pos = var9 + var16
	}
	if arg2&0x100 == 256 {
		arg4.SpotanimID = arg3.G2()
		var6 = arg3.G4()
		// Java: g4() is signed int32 — >>16 sign-extends (audit client-09-01)
		arg4.SpotanimOffset = var6 >> 16
		arg4.SpotanimLastCycle = clientextras.LoopCycle + (var6 & 0xFFFF)
		arg4.SpotanimFrame = 0
		arg4.SpotanimCycle = 0
		if arg4.SpotanimLastCycle > clientextras.LoopCycle {
			arg4.SpotanimFrame = -1
		}
		if arg4.SpotanimID == 0xFFFF {
			arg4.SpotanimID = -1
		}
	}
	if arg2&0x200 == 512 {
		// Java: EXACTMOVE (Client.java:9280-9293) — 244 no longer has this as
		// the final block, so no early-return form.
		arg4.ForceMoveStartSceneTileX = arg3.G1()
		arg4.ForceMoveStartSceneTileZ = arg3.G1()
		arg4.ForceMoveEndSceneTileX = arg3.G1()
		arg4.ForceMoveEndSceneTileZ = arg3.G1()
		arg4.ForceMoveEndCycle = arg3.G2() + clientextras.LoopCycle
		arg4.ForceMoveStartCycle = arg3.G2() + clientextras.LoopCycle
		arg4.ForceMoveFaceDirection = arg3.G1()
		// Java: player.clearRoute() (Client.java:9290) — 244 dropped 225's
		// routeTileX/Z[0] writes here.
		arg4.AbortRoute()
	}
	if arg2&0x400 == 1024 {
		// Java: DAMAGE_STACK (Client.java:9296-9302, new in 244) — the second
		// simultaneous hitmark slot.
		var10 := arg3.G1()
		var11 := arg3.G1()
		arg4.AddHitmark(clientextras.LoopCycle, var10, var11) // Java: addHitmark(loopCycle, value, type) @32f3062
		arg4.CombatCycle = clientextras.LoopCycle + 300
		arg4.Health = arg3.G1()
		arg4.TotalHealth = arg3.G1()
	}
}

func (c *Client) MessageBox(message string, percent int) {
	c.LastProgressPercent = percent // Java: Client.java:2168-2169
	c.LastProgressMessage = message
	c.PrepareTitle()

	if c.Title == nil {
		c.MessageBoxGameShell(message, percent)
		return
	}

	// Out-of-band repaint during boot (called from RunShell's prologue and
	// GetJagFile's retry loop before the main loop takes over). Present
	// explicitly since we're not in the per-frame Draw call.
	c.present(func() {
		c.ImageTitle4.SetPixels()

		x := 360
		y := 200

		offsetY := 20
		c.B12.CentreString(y/2-26-offsetY, 0xFFFFFF, "RuneScape is loading - please wait...", x/2)

		midY := y/2 - 18 - offsetY
		pix2d.DrawRect(x/2-152, 0x8C1111, 34, midY, 304)
		pix2d.DrawRect(x/2-151, 0, 32, midY+1, 302)
		pix2d.FillRect(midY+2, x/2-150, 0x8C1111, percent*3, 30)
		pix2d.FillRect(midY+2, x/2-150+percent*3, 0, 300-percent*3, 30)
		c.B12.CentreString(y/2+5-offsetY, 0xFFFFFF, message, x/2)

		c.ImageTitle4.Draw(202, 171)
		// Always upload the static title tiles + flame tiles.
		//
		// TitleLeft / TitleRight are dual-purpose: they hold the
		// static title flame imagery when flames are inactive, and are
		// overwritten by DrawFlames with animated pixels when active.
		// Either way the buffer content is correct, so upload
		// unconditionally — the prior `if !c.FlameActive` skip relied on
		// DrawFlames also issuing the upload (which it no longer does
		// post-refactor) and produced white rectangles at (0,0) /
		// (637,0) during boot when FlameActive is true.
		c.RedrawFrame = false
		// flameMu: TitleLeft/TitleRight buffers are written by the RenderFlames goroutine.
		c.flameMu.Lock()
		c.TitleLeft.Draw(0, 0)
		c.TitleRight.Draw(637, 0)
		c.flameMu.Unlock()
		c.ImageTitle2.Draw(128, 0)
		c.ImageTitle3.Draw(202, 371)
		c.ImageTitle5.Draw(0, 265)
		c.ImageTitle6.Draw(562, 265)
		c.ImageTitle7.Draw(128, 171)
		c.ImageTitle8.Draw(562, 171)
	})
}

// ensureOverlay lazily allocates the fullscreen overlay PixMap used by
// DrawError and MessageBoxGameShell. Lazy because ScreenWidth/Height
// are set before RunShell runs (by the platform backend / caller), after
// NewClient returns; the overlay is allocated lazily on first use because
// NewClient runs before a backend or texture exists. If the screen size
// changed since the last allocation (currently unreachable but cheap to
// guard), reallocate.
func (c *Client) ensureOverlay() {
	if c.OverlayPixMap == nil ||
		c.OverlayPixMap.Width != c.ScreenWidth ||
		c.OverlayPixMap.Height != c.ScreenHeight {
		c.OverlayPixMap = pixmap.NewPixMap(c.ScreenWidth, c.ScreenHeight)
	}
}
