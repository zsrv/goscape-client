package client

// 289 server→client opcodes: the 70 values tcpIn and zonePacket dispatch on
// in Client.java @6834c72, by the messages they carry. 274's messages under
// new numbers, and SOUND_AREA.
// Zone opcodes (LOC_*/OBJ_*/MAP_*/SOUND_AREA) share this number space: the
// server sends them standalone or batched inside UPDATE_ZONE_PARTIAL_ENCLOSED.
const (
	SERVERPROT_IF_OPENCHAT              = 81
	SERVERPROT_IF_OPENMAIN_SIDE         = 55
	SERVERPROT_IF_CLOSE                 = 23
	SERVERPROT_IF_SETTAB                = 63
	SERVERPROT_IF_OPENMAIN              = 119
	SERVERPROT_IF_OPENSIDE              = 252
	SERVERPROT_IF_OPENOVERLAY           = 127
	SERVERPROT_IF_SETTAB_ACTIVE         = 189
	SERVERPROT_IF_SETCOLOUR             = 160
	SERVERPROT_IF_SETHIDE               = 138
	SERVERPROT_IF_SETOBJECT             = 18
	SERVERPROT_IF_SETMODEL              = 222
	SERVERPROT_IF_SETANIM               = 211
	SERVERPROT_IF_SETPLAYERHEAD         = 30
	SERVERPROT_IF_SETTEXT               = 59
	SERVERPROT_IF_SETNPCHEAD            = 244
	SERVERPROT_IF_SETPOSITION           = 79
	SERVERPROT_IF_SETSCROLLPOS          = 184
	SERVERPROT_TUT_FLASH                = 181
	SERVERPROT_TUT_OPEN                 = 12
	SERVERPROT_UPDATE_INV_STOP_TRANSMIT = 28
	SERVERPROT_UPDATE_INV_FULL          = 107
	SERVERPROT_UPDATE_INV_PARTIAL       = 76
	SERVERPROT_CAM_LOOKAT               = 82
	SERVERPROT_CAM_SHAKE                = 208
	SERVERPROT_CAM_MOVETO               = 73
	SERVERPROT_CAM_RESET                = 133
	SERVERPROT_NPC_INFO                 = 65
	SERVERPROT_PLAYER_INFO              = 188
	SERVERPROT_MESSAGE_GAME             = 196
	SERVERPROT_UPDATE_IGNORELIST        = 47
	SERVERPROT_CHAT_FILTER_SETTINGS     = 13
	SERVERPROT_MESSAGE_PRIVATE          = 243
	// NEW in 254: server-driven player right-click options (Client.java:8547
	// @32f3062). Writes playerOptions/playerOptionsPushDown.
	SERVERPROT_SET_PLAYER_OP = 21
	// NEW in 254: friend-server connection status (Client.java:8648 @32f3062).
	// Writes friendListStatus (0 none / 1 connecting / 2 loaded).
	SERVERPROT_FRIENDLIST_LOADED = 235
	// NEW in 274: minimap state machine (Client.java:8227 @32f3062) —
	// minimapState = g1 (0 normal / 2 blackout draw / click-to-walk gated
	// unless 0). Handler lands with WS5.
	SERVERPROT_SET_MINIMAP_STATE            = 136
	SERVERPROT_UPDATE_FRIENDLIST            = 168
	SERVERPROT_UNSET_MAP_FLAG               = 164
	SERVERPROT_UPDATE_RUNWEIGHT             = 46
	SERVERPROT_HINT_ARROW                   = 115
	SERVERPROT_UPDATE_REBOOT_TIMER          = 204
	SERVERPROT_UPDATE_STAT                  = 154
	SERVERPROT_UPDATE_RUNENERGY             = 195
	SERVERPROT_RESET_ANIMS                  = 201
	SERVERPROT_UPDATE_PID                   = 120
	SERVERPROT_LAST_LOGIN_INFO              = 253
	SERVERPROT_LOGOUT                       = 121
	SERVERPROT_P_COUNTDIALOG                = 35
	SERVERPROT_SET_MULTIWAY                 = 247
	SERVERPROT_REBUILD_NORMAL               = 219
	SERVERPROT_VARP_SMALL                   = 75
	SERVERPROT_VARP_LARGE                   = 97
	SERVERPROT_RESET_CLIENT_VARCACHE        = 172
	SERVERPROT_SYNTH_SOUND                  = 177
	SERVERPROT_MIDI_SONG                    = 187
	SERVERPROT_MIDI_JINGLE                  = 29
	SERVERPROT_UPDATE_ZONE_PARTIAL_FOLLOWS  = 155
	SERVERPROT_UPDATE_ZONE_FULL_FOLLOWS     = 144
	SERVERPROT_UPDATE_ZONE_PARTIAL_ENCLOSED = 112
	SERVERPROT_LOC_MERGE                    = 83
	SERVERPROT_LOC_ANIM                     = 106
	SERVERPROT_OBJ_DEL                      = 71
	SERVERPROT_OBJ_REVEAL                   = 176
	SERVERPROT_LOC_ADD_CHANGE               = 90
	SERVERPROT_MAP_PROJANIM                 = 87
	SERVERPROT_LOC_DEL                      = 194
	SERVERPROT_OBJ_COUNT                    = 117
	SERVERPROT_MAP_ANIM                     = 233
	SERVERPROT_OBJ_ADD                      = 60
	// NEW in 289 (Client.java:7694 @6834c72): a sound with a place, heard within
	// a radius of it.
	SERVERPROT_SOUND_AREA = 91
)
