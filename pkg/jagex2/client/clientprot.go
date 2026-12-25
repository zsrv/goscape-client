package client

// 289 client→server opcodes: the numbers of every p1enc and interactWithLoc
// call in Client.java @6834c72, 82 messages, by the names of Client-TS 289's
// ClientProt. The messages are 274's; every number is new but
// MAP_BUILD_COMPLETE's. Numbers move between revisions, so a value found in
// another revision's client means nothing here: always go by message.
// Written RAW through Packet.P1Isaac (Java p1enc: opcode + ISAAC keystream).
// Java's CLIENTPROT_SCRAMBLED table is a deobfuscation artifact, never read,
// and not ported.
const (
	CLIENTPROT_NO_TIMEOUT            = 181
	CLIENTPROT_IDLE_TIMER            = 145
	CLIENTPROT_ANTICHEAT_OPLOGIC1    = 195
	CLIENTPROT_ANTICHEAT_OPLOGIC2    = 81
	CLIENTPROT_ANTICHEAT_OPLOGIC3    = 122
	CLIENTPROT_ANTICHEAT_OPLOGIC4    = 49
	CLIENTPROT_ANTICHEAT_OPLOGIC5    = 46
	CLIENTPROT_ANTICHEAT_OPLOGIC6    = 73
	CLIENTPROT_ANTICHEAT_OPLOGIC7    = 133
	CLIENTPROT_ANTICHEAT_OPLOGIC8    = 168
	CLIENTPROT_ANTICHEAT_OPLOGIC9    = 88
	CLIENTPROT_ANTICHEAT_CYCLELOGIC1 = 130
	CLIENTPROT_ANTICHEAT_CYCLELOGIC2 = 154
	CLIENTPROT_ANTICHEAT_CYCLELOGIC3 = 125
	CLIENTPROT_ANTICHEAT_CYCLELOGIC4 = 137
	CLIENTPROT_ANTICHEAT_CYCLELOGIC5 = 85
	CLIENTPROT_ANTICHEAT_CYCLELOGIC6 = 255
	// NEW in 254: sent from gameLoop when cyclelogic7 overflows its threshold
	// (Client.java:9553 @32f3062).
	CLIENTPROT_ANTICHEAT_CYCLELOGIC7 = 232
	CLIENTPROT_OPOBJ1                = 97
	CLIENTPROT_OPOBJ2                = 4
	CLIENTPROT_OPOBJ3                = 110
	CLIENTPROT_OPOBJ4                = 147
	CLIENTPROT_OPOBJ5                = 22
	CLIENTPROT_OPOBJT                = 241
	CLIENTPROT_OPOBJU                = 55
	CLIENTPROT_OPNPC1                = 252
	CLIENTPROT_OPNPC2                = 21
	CLIENTPROT_OPNPC3                = 178
	CLIENTPROT_OPNPC4                = 30
	CLIENTPROT_OPNPC5                = 247
	CLIENTPROT_OPNPCT                = 108
	CLIENTPROT_OPNPCU                = 160
	CLIENTPROT_OPLOC1                = 10
	CLIENTPROT_OPLOC2                = 45
	CLIENTPROT_OPLOC3                = 196
	CLIENTPROT_OPLOC4                = 53
	CLIENTPROT_OPLOC5                = 126
	CLIENTPROT_OPLOCT                = 218
	CLIENTPROT_OPLOCU                = 184
	CLIENTPROT_OPPLAYER1             = 220
	CLIENTPROT_OPPLAYER2             = 51
	CLIENTPROT_OPPLAYER3             = 13
	CLIENTPROT_OPPLAYER4             = 189
	// NEW in 254: fifth player op slot, paired with the server-driven
	// SET_PLAYER_OP options (Client.java:4412 @32f3062).
	CLIENTPROT_OPPLAYER5            = 69
	CLIENTPROT_OPPLAYERT            = 138
	CLIENTPROT_OPPLAYERU            = 16
	CLIENTPROT_OPHELD1              = 76
	CLIENTPROT_OPHELD2              = 177
	CLIENTPROT_OPHELD3              = 40
	CLIENTPROT_OPHELD4              = 191
	CLIENTPROT_OPHELD5              = 79
	CLIENTPROT_OPHELDT              = 112
	CLIENTPROT_OPHELDU              = 200
	CLIENTPROT_INV_BUTTON1          = 44
	CLIENTPROT_INV_BUTTON2          = 111
	CLIENTPROT_INV_BUTTON3          = 124
	CLIENTPROT_INV_BUTTON4          = 248
	CLIENTPROT_INV_BUTTON5          = 227
	CLIENTPROT_IF_BUTTON            = 86
	CLIENTPROT_RESUME_PAUSEBUTTON   = 166
	CLIENTPROT_CLOSE_MODAL          = 93
	CLIENTPROT_RESUME_P_COUNTDIALOG = 180
	CLIENTPROT_TUTORIAL_CLICKSIDE   = 146
	CLIENTPROT_MOVE_OPCLICK         = 67
	CLIENTPROT_REPORT_ABUSE         = 94
	CLIENTPROT_MOVE_MINIMAPCLICK    = 236
	CLIENTPROT_INV_BUTTOND          = 253
	CLIENTPROT_IGNORELIST_DEL       = 251
	CLIENTPROT_IGNORELIST_ADD       = 192
	CLIENTPROT_IF_PLAYERDESIGN      = 27
	CLIENTPROT_CHAT_SETMODE         = 161
	CLIENTPROT_MESSAGE_PRIVATE      = 107
	CLIENTPROT_FRIENDLIST_DEL       = 203
	CLIENTPROT_FRIENDLIST_ADD       = 235
	CLIENTPROT_CLIENT_CHEAT         = 34
	CLIENTPROT_MESSAGE_PUBLIC       = 156
	CLIENTPROT_MOVE_GAMECLICK       = 234
	// NEW in 254: outbound telemetry set, emitted by gameLoop (274 sites).
	// EVENT_MOUSE_MOVE: packed mouse deltas (Client.java:9352 @32f3062);
	// EVENT_MOUSE_CLICK: time/button/position word (:9433);
	// EVENT_CAMERA_POSITION: camera state on a 20-cycle gate (:9445);
	// EVENT_APPLET_FOCUS: focus gained/lost p1(1/0) (:9451,9456).
	CLIENTPROT_EVENT_MOUSE_MOVE      = 229
	CLIENTPROT_EVENT_MOUSE_CLICK     = 224
	CLIENTPROT_EVENT_CAMERA_POSITION = 193
	CLIENTPROT_EVENT_APPLET_FOCUS    = 149
	// NEW in 254: zero-length notification sent by checkScene immediately
	// after mapBuild() (Client.java:3283 @32f3062).
	CLIENTPROT_MAP_BUILD_COMPLETE = 214
)
