# Java-Parity Audit, November 2026: findings and fixes

The per-revision tables of the November 2026 audit, in which the Go code of
every revision branch was compared with the Java client it was translated from
by running both. What was compared, the method, the harnesses, the deliberate
differences that remain and what is still open are in
[`PORTING.md`](PORTING.md) §7; this file was its §7.4 until December 2026. The
last section records the runs of the audited clients against a live game
server.

A record, not a tracker: do not edit the rows; add a dated note when one turns
out wrong. Commits are cited by their 7-character number **on their revision
branch** together with their subject, and their messages hold the detail.

| Branch | Commits | io / net | config | graphics and scene | sound | client class | signlink / on-demand | tooling and notes |
|---|---|---|---|---|---|---|---|---|
| `rev-225` | 56 (35) | 5 (4) | 6 (4) | 16 (8) | 2 (1) | 19 (15) | 4 (3) | 4 |
| `rev-244` | 72 (51) | 5 (4) | 7 (3) | 20 (14) | 3 (1) | 29 (26) | 4 (3) | 4 |
| `rev-245.2` | 61 (39) | 6 (4) | 6 (3) | 16 (11) | 3 (1) | 18 (17) | 6 (3) | 6 |
| `rev-254` | 65 (41) | 6 (4) | 6 (3) | 17 (11) | 3 (1) | 23 (19) | 5 (3) | 5 |
| `rev-274` | 63 (43) | 7 (5) | 7 (5) | 17 (10) | 4 (3) | 20 (17) | 4 (3) | 4 |

Each cell is the number of commits, and in brackets how many of them are `fix`
or `feat`.

One row per commit of each branch's audit range, grouped by area, in commit
order. Reading the rows:

- a `fix` row says what the Java does and what the Go did instead;
- "No defect" rows are comparisons that found the two sides equal and keep
  the run as a test;
- "DEVIATION, not a port" rows make the Go *safer* than the Java on purpose
  (`PORTING.md` §7.5);
- "rev-274 had it before the audit" marks a fix that an earlier pass had put
  on rev-274 only and that the branch comparison found missing here;
- the same finding usually appears on several branches under the same
  subject — each was re-run against that revision's Java, and the counts in
  each commit message are that revision's own.

## rev-225 — 56 commits, Java `225-clean-GOSCAPE` `cc3781d`

**io / net**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `a6e08a1` | fix(io): g4 returns a signed int, so archive requests carry the signed CRC | `Packet.g4` returns a Java `int`; the Go `G4` returned 0..2^32-1, so an archive whose CRC has the top bit set was requested under the unsigned number and every caller that did not narrow read a positive value where Java reads a negative one. `G4` now narrows to `int32`. Here the request paths were `config2800368550` and `name_2800368550.mid`; 4 of the 8 archives and 534 of the 1058 map and midi files of the 225 cache have a top-bit CRC. |
| `400ba42` | fix(io): gBit wraps a 32-bit read like Java's int accumulator | `gBit` accumulates in an `int`, so a 32-bit read with the top bit set is negative; Go returned it positive. Latent: the client never reads that wide. |
| `6cf9351` | fix(io): pjstr writes two bytes for a character outside the BMP | `pjstr` writes the low byte of every UTF-16 char, so a character above U+FFFF takes two bytes; Go wrote one byte per rune and shifted the rest of the packet. Not reachable from the keyboard. |
| `8b02317` | test(io): pin Isaac, rsaenc and BZip2 to the Java reference | No defect. Vectors from the unmodified `Isaac`, `Packet`, `BZip2` classes (there is no `FileStream` at 225); also run over the eight archives, the 828 map files and the 230 midi files of the packed cache. |
| `e5b99ad` | fix(io): upper-case 'ß' to "SS" in Jagfile.Read's name hash | The archive name hash folds `name.toUpperCase()`, which turns 'ß' into "SS"; `strings.ToUpper` does not. Every name the client passes is ASCII, so no lookup changes. |

**config**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `3b19a98` | test(config): pin obj cost and component colours as signed g4 | No change of its own (the signed `G4` already fixed the five reads); regression tests with values from the reference decoders, which were also run field for field over every definition of the cache. |
| `a1e21ad` | fix(jstring): upper-case 'ß' to "SS" in HashCode, as Java does | `JString.hashCode` folds `toUpperCase()`, which maps 'ß' to "SS"; `strings.ToUpper` leaves it. The only Latin-1 character the two libraries disagree on; sprite names in the cache are ASCII. |
| `f465f79` | fix(config): an unset obj/loc/npc name concatenates as "null" | Java leaves an unset name `null` and the client concatenates it ("Examine @cya@null", "It's a null."); Go held "" and the text ended at the colour tag. The types now hold the text "null" plus a `NameNull` flag. |
| `8a0f835` | fix(config,io): one byte per char in a note's description; alloc's default size | `ObjType.toCertificate` builds the note text with `String.getBytes()` (one byte per char) where Go wrote UTF-8; `Packet.alloc` gives every type other than 0 and 1 a 30000-byte buffer where Go returned nil. Both already right on rev-274. |
| `f90e289` | test(datastruct): replay the Java LinkList, DoublyLinkList, HashTable, LruCache | No defect. 3000 generated operations through the reference classes; the map-based Go `LruCache` evicts in Java's order under the find-then-put contract. |
| `4b2c87f` | fix(loctype): the dynamic loc model cache holds 30 models, as Java's | Java's dynamic loc model cache is `new LruCache(30)`; Go had 256. At this revision the size only decides whether a model is taken from the cache or built again (nothing is unloaded after a scene build). |

**graphics and scene**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `571304e` | fix(pix3d): wrap triangle edge slopes and accumulators at 32 bits | The three triangle routines compute `(xB - xA << 16) / (yB - yA)` in `int`; once an edge spans 32768 px the shift overflows and the slope wraps. Go drew the triangle "correctly". 15 slope divisions and 72 raster call sites narrowed. |
| `f7ae3fe` | fix(world3d): overflow the ground click test like the 32-bit reference | The ground click test multiplies two edge functions in `int`; the product overflows once a tile triangle is a couple of hundred pixels across, and Java then usually answers "outside". Go's 64-bit test was simply correct, so a click on a near tile selected it where Java reports none. |
| `93c8af1` | test(collisionmap): replay the Java CollisionMap | No defect. `FuzzCollision`: every edit and reach test on non-square maps, positions on and over the edge, a hash of the whole flag grid after each edit. |
| `3aeb763` | fix(entity): keep the compiler from fusing ProjectileEntity's multiply-adds | `a*b + c` in `double`: Java rounds the product first, the Go compiler fuses it into one FMA on arm64 and with `GOAMD64=v3`. The products now carry explicit `float64` conversions. Bit-exact on plain amd64 before and after. The `Math.tan` DEVIATION note is folded into this commit. |
| `9cc1afc` | fix(pix3d): keep the compiler from fusing the colour table's multiply-adds | This revision's Java has the jitter order the Go already had (rev-274's differs); only the fusion barriers apply, in the jitter and in the colour table loop. |
| `2d12a31` | fix(model): wrap bounds, scaling, rotation and projection arithmetic at 32 bits | As on rev-274, plus fifteen sites rev-274 already had from an earlier pass (the rotation sums, the six lighting expressions): bounds, scaling, rotation and projection in Java `int`. 322 of 12000 extreme cases differed before. |
| `2b2e035` | fix(graphics): wrap the alpha blends and the fragment id at 32 bits | `Pix32.copyPixelsAlpha` and `PixFont.drawMaskAlpha` blend in `int` (top byte 0xFF when red reaches 0x80), and `WordFilter.firstFragmentId` folds with `* 38` past 2^31 (unreachable today). Already right on rev-274. |
| `02b392b` | fix(pixfont): draw the tooltip jitter from java.util.Random's sequence | `drawStringTooltip` reseeds a `java.util.Random` and takes the line's alpha and the per-glyph jitter from it; Go drew both from `math/rand`, an unrelated generator. All 21 such frames of the fixture differed. |
| `708392a` | test(graphics): replay the Java 2D routines, top-byte pixels included | No defect. `Fuzz2D`: every `Pix2D` primitive, `Pix8` / `Pix32` blits, `PixFont` and the texture set-up, with pixels whose top byte is set (negative Java ints), compared on all 32 bits. |
| `ef9d60e` | test(world3d): replay the Java scene graph, draw order and clicks | No defect in the normal camera range. `FuzzWorld` rewritten for the 225 scene code (a node holds a `Model`; the occlusion height is the resolved model's own). |
| `9f5658d` | fix(world3d): project the ground with 32-bit products, as Java does | The ground renderers rotate every tile corner with `int` products; a cutscene camera's height is an unsigned short from the server, and from 32768 units up `(height) * sin/cos` passes 2^31. Java then draws (and clicks) ground from the wrapped value; Go computed it exactly. |
| `b34197b` | test(world3d): replay the occluder set-up and test on a full-size scene | No defect. `FuzzWorldMath` `occ` lines on a 104-tile scene with the camera up to 65535 units up. A loc reaching past the draw range under a camera above about 58000 would wrap in Java and not in Go; no differing answer was produced and the Go expression is left. |
| `b8de6ec` | test(entity): replay the Java entity classes | No defect. `EntityRun`: route and hitmark state of the entity base class, the player appearance decoder (with values that overflow its 64-bit hash) and the map spot animation. |
| `e7963e1` | test(world): replay the Java map build over every map square of the cache | No defect. Whole-cache run (`MapRun`): every map square built the way the client builds a scene, in high and (every third) low memory, the whole scene graph hashed, three frames drawn, loc changes applied. |
| `a845eb5` | test(world3d): pin the visibility maps World3D.init builds | No defect. `FuzzWorldMath` `vis` line: the 8 x 32 visibility maps built with the client's own arguments. |
| `9897260` | test(world): draw the scenes built from the cache, as Java draws them | No defect. `MapRun` follows every build with three frames drawn by the unmodified `World3D.draw` (real textures, bridges, roofs, derived occluders). |

**sound**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `b00c87d` | fix(sound): do Tone.generate's sample arithmetic in 32 bits | `Tone.generate` computes every phase, amplitude and sample in `int` and several products pass 2^31 for ordinary sound definitions; its `(int)` casts of doubles saturate. Go used 64-bit ints and `int(float64)`, on the strength of a file comment asserting that no real input reaches 2^31: 11 of the 435 sound effects of the 225 cache came out different. |
| `fd82946` | test(sound): pin envelope start/end as signed | No change of its own (the signed `G4` already fixed the read); regression test with hashes from the reference classes. |

**client class**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `64f7c3a` | fix(client): a bad midi length ends the midi thread, not the client | With `G4` signed a negative midi length reaches `make`; in Java the exception ends only the midi thread. Go ran the loader on a goroutine with no recover; `RunMidi` now recovers, logs and returns. |
| `77546fc` | fix(client): count chars, not bytes, in the login form key loop | The login form edits its fields with `String.length()` / `substring()` (UTF-16 chars); Go used `len()` and byte slicing on UTF-8, so '£' — the one non-ASCII character of the charset — counted as two and a backspace left half of it. |
| `a2329af` | fix(client): an empty chat line is not an absent one | The chat history is `null` until filled and every consumer tests `!= null`; Go tested `!= ""`, so an empty game message was dropped and every older line moved up a row. |
| `65de6c4` | fix(client): wrap the ground-pile value at 32 bits in SortObjStacks | The obj drawn on top of a ground pile is chosen by `cost * (count + 1)` in `int`; the product overflows for a big pile of a costly stackable and the pile then ranks below a 1gp obj. Go never wrapped. |
| `47c18d5` | fix(client): swallow a failed scene build as buildScene's catch does | The scene build is wrapped in `try { ... } catch (Exception) { }`; Go had no handler. At this revision the packet reader's recover caught the panic, so the difference was "logged out" versus Java's "stays in game with a partly built scene". |
| `1db1c2a` | fix(client): cast projectile coordinates the way Java's (int) does | A projectile whose target is its own source divides 0 by 0; Java's `(int) NaN` is 0 and files the sprite under tile (0, 0). Go's `int(float64)` is implementation-defined for NaN (`math.MinInt64` on amd64): the sprite was filed nowhere. |
| `ed3daa9` | test(client): pin the force-movement pair; the dummy int is the reference's here | No change: at this revision the dummy `packetSize += arg` statements are the Java's own (eight methods, twelve call sites, all passing 0) and stay. |
| `e312627` | fix(client): do not index past the overhead-chat table on its last slot | DEVIATION, not a port: Java adjusts the overhead-chat slot after the one it just filled; for the 50th line that index is out of range and the game thread dies. Go reproduced the crash; the write with no slot to land in is now skipped. |
| `04d6bb1` | fix(client): a player's name is null until its appearance arrives | A player's name is `null` until its appearance block arrives and the client concatenates, null-tests and compares it ("null (level-0)"). Go held "". One DEVIATION: Java throws on a chat row with a null sender; Go adds no options for it. |
| `96ec57a` | fix(client): an empty overhead chat line is still a line | An entity's overhead chat is collected when it is `!= null`; an empty line takes a slot and lifts the lines stacked after it. Go tested `!= ""` and skipped it. |
| `9a36414` | fix(client): keep the compiler from fusing the client's multiply-adds | The camera shake, the flame offset and the level-experience table each add to a floating-point product and truncate; operand order was already this revision's, the products now carry fusion barriers. |
| `e4f3d2b` | fix(client): do the interface-script arithmetic in 32 bits | Interface scripts accumulate in `int` (the op-7 product `varp * 100 / 46875` wraps before the division); the result decides a component's text and active state. Go used 64 bits: a wrapped total printed "*" instead of a negative number. |
| `ede396e` | docs(client): say what a failed scene build did before 47c18d5 | Comments only: at this revision the scene build is called from the packet reader, whose recover caught the panic, so the difference removed was "logged out" versus "stays in game with a partly built scene", not a crash. |
| `ac455e2` | test(client): replay the Java path finder and its packets; keep the harnesses | No defect. `tryMove` (the breadth-first path finder and the three movement packets) over 400 requests on 50 collision maps; also commits `tools/javaref/client225/`. |
| `157759e` | fix(client): saveWave fails for a wave over 2,000,000 bytes | `signlink.wavesave` rejects a length over 2,000,000 and the client retries the wave once; Go played the buffer and returned true whatever its length. A generated wave cannot reach the limit. (The busy-slot reject stays unreproduced.) |
| `793434c` | fix(client): a failure in the flame loop stops the flames, not the client | The flame thread's loop sits in `try { ... } catch (Exception) { }`: an exception ends the thread quietly. Go ran it on a goroutine with no recover, where a panic ends the process. |
| `fcfdfd4` | fix(client): the boot progress bar's outline is 305 by 35 pixels | The pre-title loading bar is drawn with AWT `drawRect(x, y, 304, 34)`, which covers 305 by 35 pixels; Go's `DrawRect` covers exactly width by height, one pixel short on the right and at the bottom. |
| `0d0824e` | test(client): pin the signed spotanim word; G4 callers read against Java | No change: every `G4` caller listed against its Java line; the spotanim word's `>> 16` height pinned with values from the reference methods. |
| `53358b5` | fix(client): the position-packet checks throw "eek", not their report | Six checks of the npc and player position packets report a line and then `throw new RuntimeException("eek")`; Go panicked with the report text as the value. Nothing reads the value, so no behaviour changes. |

**signlink / on-demand**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `bc7b876` | fix(signlink): reporterror sends no request, as in the standalone Java | In the standalone Java `reporterror`'s URL request throws on the null applet and is swallowed: nothing is ever sent. Go's port issued a real HTTP GET for every reported error and the game loop waited for it. |
| `7edceb9` | test(signlink): keep the cache-dir tests out of the worktree | No production change: the tests no longer create `.file_store_32` in the tree. |
| `bb1c53b` | fix(signlink): dns reads "null" until the first lookup | `signlink.dns` is `null` until the first lookup and its only reader concatenates it ("... from: null"); Go started at "". The commit also records the sweep of the other nullable strings. |
| `dfab3a5` | fix(signlink): getuid's result is a signed int | `getuid` returns `readInt() + 1`, a Java `int`; Go added 1 to the unsigned value. Nothing observable (the uid is only sent with `p4`). Already right on rev-274. |

**tooling and notes**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `cae8ebb` | build: Go 1.27.4 devcontainer, dependency and CI action refresh | Not part of the comparison: toolchain and dependency refresh. |
| `9f22d7b` | chore(iconref): default the reference paths relative to the checkout | Not part of the comparison: tool defaults no longer name a path on one machine. |
| `48fb1ed` | docs: mark two kept differences as DEVIATION; correct GetIcon's comment | Comments only: the kept differences get a `DEVIATION` marker with their reason (see `PORTING.md` §7.5); a wrong comment about `unlink()` corrected. |
| `181521c` | docs(javaref): index the follow-up harnesses | `tools/javaref/followup/README.md` for this branch's harnesses. |

## rev-244 — 72 commits, Java `244-GOSCAPE` `01f1608`

**io / net**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `da64159` | fix(io): g4 returns a signed int, so cached files with a top-bit CRC validate | `Packet.g4` returns a Java `int`; the Go `G4` returned 0..2^32-1, so an archive whose CRC has the top bit set was requested under the unsigned number and every caller that did not narrow read a positive value where Java reads a negative one. `G4` now narrows to `int32`. Here `ondemand.Unpack` also kept the unsigned table word, so no cached on-demand file with a top-bit CRC ever validated: 2406 of the 4856 listed files of the 244 cache were fetched again. |
| `6bf8670` | fix(io): gBit wraps a 32-bit read like Java's int accumulator | `gBit` accumulates in an `int`, so a 32-bit read with the top bit set is negative; Go returned it positive. Latent: the client never reads that wide. |
| `1d411f4` | fix(io): pjstr writes two bytes for a character outside the BMP | `pjstr` writes the low byte of every UTF-16 char, so a character above U+FFFF takes two bytes; Go wrote one byte per rune and shifted the rest of the packet. Not reachable from the keyboard. |
| `e785002` | test(io): pin Isaac, rsaenc, FileStream and BZip2 to the Java reference | No defect. Vectors from the unmodified `Isaac`, `Packet`, `FileStream`, `BZip2` classes; the same classes were also run over the whole cache (every file of the five indexes, the boot archives, every on-demand file) and agreed. |
| `50a71c0` | fix(io): upper-case 'ß' to "SS" in Jagfile.Read's name hash | The archive name hash folds `name.toUpperCase()`, which turns 'ß' into "SS"; `strings.ToUpper` does not. Every name the client passes is ASCII, so no lookup changes. |

**config**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `0a4ad33` | test(config): pin obj cost and component colours as signed g4 | No change of its own (the signed `G4` already fixed the five reads); regression tests with values from the reference decoders, which were also run field for field over every definition of the cache. |
| `8362ae6` | fix(jstring): upper-case 'ß' to "SS" in HashCode, as Java does | `JString.hashCode` folds `toUpperCase()`, which maps 'ß' to "SS"; `strings.ToUpper` leaves it. The only Latin-1 character the two libraries disagree on; sprite names in the cache are ASCII. |
| `f9127d3` | fix(config): an unset obj/loc/npc name concatenates as "null" | Java leaves an unset name `null` and the client concatenates it ("Examine @cya@null", "It's a null."); Go held "" and the text ended at the colour tag. The types now hold the text "null" plus a `NameNull` flag. |
| `c563cf9` | test(datastruct): replay the Java LinkList, DoublyLinkList, HashTable, LruCache | No defect. 3000 generated operations through the reference classes; the map-based Go `LruCache` evicts in Java's order under the find-then-put contract. |
| `5d9ca85` | test(config): compare every icon and built model of the cache with Java | Whole-cache run (`CacheModels`): every obj icon and every model the config classes build, hashed and compared. No further defect; it is the run that shows the `minY` default (see "a model's minY is 1000" under graphics). |
| `0fc420d` | docs(loctype): say why the 256-entry dynamic model cache builds what Java's 30 does | Comment only: why 256 built the same models as 30, and the one case that depends on the capacity (low memory with a disk cache). Superseded on this branch by the fix to 30. |
| `c6ddf7e` | fix(loctype): the dynamic loc model cache holds 30 models, as Java's | Java's dynamic loc model cache is `new LruCache(30)`; Go had 256, kept until now as a deviation for allocation churn. The earlier DEVIATION note is gone. |

**graphics and scene**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `94177df` | fix(pix3d): wrap triangle edge slopes and accumulators at 32 bits | The three triangle routines compute `(xB - xA << 16) / (yB - yA)` in `int`; once an edge spans 32768 px the shift overflows and the slope wraps. Go drew the triangle "correctly". 15 slope divisions and 72 raster call sites narrowed. |
| `085468a` | fix(model): keep the pick flag on the shared temp model | Java builds every animated player and npc into one static temp model; `set()` never assigns the bounding-box pick flag and nothing clears it, so after the first player every npc is picked by its screen box. Go's per-entity model was zeroed on every build. |
| `21cb4b7` | fix(model): wrap the rotation products of applyTransform and rotateX at 32 bits | The rotation sums `y * sin + x * cos >> 16` of the label transform and of the whole-model X rotation are Java `int`; this branch computed the eight expressions in 64 bits (rev-274 had them narrowed before the audit). Found by `FuzzModel` in `extreme` mode. |
| `97b937f` | fix(model): wrap bounds, scaling and projection arithmetic at 32 bits | `Model` squares coordinates for its bounds (a sum that wraps negative gives `(int) NaN` = 0), scales with `coord * factor / 128`, and rotates and projects with `a*sin + b*cos >> 16`, all in `int`; Go did it in 64 bits. Reached with ordinary models when the camera is inside one (no near-plane guard). |
| `a333b3e` | fix(world3d): overflow the ground click test like the 32-bit reference | The ground click test multiplies two edge functions in `int`; the product overflows once a tile triangle is a couple of hundred pixels across, and Java then usually answers "outside". Go's 64-bit test was simply correct, so a click on a near tile selected it where Java reports none. |
| `7b49457` | fix(model): the temp model's pick flag is set eagerly, by npcs and players | The flag was only picked up when the model was next drawn, merged or re-set; Java's write lands at once. The setter now records it immediately at the four Java write sites. |
| `306d3d8` | fix(entity): keep the compiler from fusing ClientProj's multiply-adds | `a*b + c` in `double`: Java rounds the product first, the Go compiler fuses it into one FMA on arm64 and with `GOAMD64=v3`. The products now carry explicit `float64` conversions. Bit-exact on plain amd64 before and after. |
| `3896c6b` | docs(entity): mark the projectile's Math.tan as not bit-reproducible | Comment only: a DEVIATION note at the launch arithmetic (`math.Tan` is 1 ulp from JDK 25's `Math.tan` for 78 of the 256 launch angles on plain amd64). |
| `e1c12b4` | fix(pix3d): unfused brightness jitter and colour table | This revision's Java has the jitter order the Go already had (rev-274's differs); only the fusion barriers apply, in the jitter and in the colour table loop. |
| `5c24ccf` | fix(world3d): project the ground with 32-bit products, as Java does | The ground renderers rotate every tile corner with `int` products; a cutscene camera's height is an unsigned short from the server, and from 32768 units up `(height) * sin/cos` passes 2^31. Java then draws (and clicks) ground from the wrapped value; Go computed it exactly. |
| `3ecab10` | fix(world3d): keep ModelSource.minY on the source, not on the scene node | `ModelSource.minY` (default 1000) lives on the source and keeps the height its previous draw left; the scene reads it for the occlusion test. Go cached it on the per-frame scene node, so entities were always tested at 1000 and never occlusion-culled: drawn and pickable behind walls. |
| `241593b` | test(world3d): replay the Java scene graph, draw order, occlusion and clicks | No defect. `FuzzWorld` for the 244 scene code; it is the run-based check the `minY` and ground-projection fixes on this branch did not have (each confirmed by undoing it). |
| `328814e` | test(world): replay the Java map build over every map square of the cache | No defect. Whole-cache run (`MapRun`): every map square built the way the client builds a scene, in high and (every third) low memory, the whole scene graph hashed, three frames drawn, loc changes applied. |
| `57cd470` | fix(pix32): sign-extend the alpha blend of transPlot like Java's int | The alpha blend sum is an `int` shifted right arithmetically, so a blended red of 0x80 or more stores 0xFFrrggbb; Go stored 0x00rrggbb. Only the (undisplayed) top byte differs. Found by `Fuzz2D` (1,251 lines of a 3000-case run). |
| `7aa4f01` | fix(pixfont): sign-extend and wrap the alpha blend of plotLetterTransInner | The same blend, twice, and the stored sum of the two wrap at 32 bits in Java; Go kept 64-bit values. Top byte only. Found by `Fuzz2D` (490 lines of a 3000-case run). |
| `820b82b` | test(graphics): replay the Java 2D routines and the rev-244 PixFont | The harness behind the two blend fixes above it; with them nothing else differs. Also answers that the anti-macro jitter draws from `java.util.Random`'s sequence; the four real fonts are cache-gated. |
| `424dd61` | fix(model): a model's minY is 1000 until its bounds are computed | `ModelSource.minY = 1000` is inherited by `Model`, so a model has 1000 until its bounds are computed; Go started at 0. Found by the whole-cache model comparison on rev-254. |
| `b830e4c` | test(collisionmap): replay the Java CollisionMap | No defect. `FuzzCollision`: every edit and reach test on non-square maps, positions on and over the edge, a hash of the whole flag grid after each edit. |
| `7bd6e76` | test(entity): replay the Java entity classes | No defect. `EntityRun`: route and hitmark state of the entity base class, the player appearance decoder (with values that overflow its 64-bit hash) and the map spot animation. |
| `f6cdb5e` | fix(model): do applyLighting's and mulColourLightness's arithmetic in 32 bits | The lighting dot product, its divisor, the sum and the lightness product are `int` (a divisor that wraps to 0 throws); Go used 64 bits. Latent for the cache's models; the one renderer wrap this branch had not received. |

**sound**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `fcc5f1a` | fix(sound): do Tone.generate's sample arithmetic in 32 bits | `Tone.generate` computes every phase, amplitude and sample in `int` and several products pass 2^31 for ordinary sound definitions; its `(int)` casts of doubles saturate. Go used 64-bit ints and `int(float64)`, on the strength of a file comment asserting that no real input reaches 2^31: 15 of the 533 sound effects of the 244 cache came out different. |
| `20fc5a2` | test(sound): pin the signed envelope start/end against the Java classes | No change of its own (the signed `G4` already fixed the read); regression test with hashes from the reference classes. |
| `904c7a7` | style(sound): drop a needless int32 add and its wrong comment in Tone | No behaviour change; follow-up to the `Tone.generate` fix. |

**client class**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `f8131e3` | fix(client): count chars, not bytes, in the login form key loop | The login form edits its fields with `String.length()` / `substring()` (UTF-16 chars); Go used `len()` and byte slicing on UTF-8, so '£' — the one non-ASCII character of the charset — counted as two and a backspace left half of it. |
| `df72d03` | fix(client): an empty chat line is not an absent one | The chat history is `null` until filled and every consumer tests `!= null`; Go tested `!= ""`, so an empty game message was dropped and every older line moved up a row. |
| `2abd7ef` | fix(client): wrap the ground-pile value at 32 bits in SortObjStacks | The obj drawn on top of a ground pile is chosen by `cost * (count + 1)` in `int`; the product overflows for a big pile of a costly stackable and the pile then ranks below a 1gp obj. Go never wrapped. |
| `77654a2` | fix(client): swallow a failed scene build as buildScene's catch does | The scene build is wrapped in `try { ... } catch (Exception) { }` and its tail runs unconditionally; the catch is load-bearing (map data indexes fixed arrays). Go had no handler and a panic ended the process. The recover logs the swallowed panic; Java is silent. |
| `2d98444` | fix(client): cast projectile coordinates the way Java's (int) does | A projectile whose target is its own source divides 0 by 0; Java's `(int) NaN` is 0 and files the sprite under tile (0, 0). Go's `int(float64)` is implementation-defined for NaN (`math.MinInt64` on amd64): the sprite was filed nowhere. |
| `1606c73` | refactor(client): drop the six dummy ints that fed PacketSize | No behaviour change: six functions carried over from the rev-225 port added a dummy parameter (always 0) to the packet-size field; this revision's Java has none of them. |
| `5f79d3d` | fix(client): do not index past the overhead-chat table on its last slot | DEVIATION, not a port: Java adjusts the overhead-chat slot after the one it just filled; for the 50th line that index is out of range and the game thread dies. Go reproduced the crash; the write with no slot to land in is now skipped. |
| `b2ec8a0` | fix(client): a player's name is null until its appearance arrives | A player's name is `null` until its appearance block arrives and the client concatenates, null-tests and compares it ("null (level-0)"). Go held "". One DEVIATION: Java throws on a chat row with a null sender; Go adds no options for it. |
| `b133a32` | fix(client): an empty overhead chat line is still a line | An entity's overhead chat is collected when it is `!= null`; an empty line takes a slot and lifts the lines stacked after it. Go tested `!= ""` and skipped it. |
| `2a2124e` | fix(client): keep the compiler from fusing the camera-shake multiply-adds | This revision's Java has the operand order the Go already had (rev-274's differs); only the fusion barriers apply. Without them the test fails on `GOAMD64=v3`. |
| `f6e9b46` | fix(client): round products before adding in the level table and flames | The level-experience table and the title flame offset add to floating-point products; fused on arm64 and `GOAMD64=v3`. For the 99 table entries fusion changes no truncated value, so the conversion is a guard. |
| `c7fdf10` | fix(client): a point outside the scene has height 0, as in the 244 Java | `getHeightmapY` returns 0 for a tile outside the 104x104 scene (new at 244); the Go function came from the rev-225 port without the guard and panicked for an entity that had left the scene. rev-245.2 and later had it. |
| `e9d2891` | fix(client): hover-highlight menu rows at the 244 frame origins | `drawMenu` still subtracted rev-225's frame origins, so the hover row was drawn 4 to 18 pixels from the pointer and was not the row a click chose. rev-245.2 and later had the 244 values. |
| `80b8459` | fix(client): the first matching side tab wins, as in the 244 Java | The fourteen tab hit boxes overlap and 244 tests them in one `if / else if` chain (first match wins); Go kept rev-225's fourteen separate `if`s (last match wins). |
| `a7a996d` | fix(client): dragging an item to the edge scrolls the parent layer | The drag-to-edge autoscroll (new at 244) reads and writes the parent layer; Go used the inventory child, whose scroll range is empty, so nothing scrolled. rev-245.2 and later use the parent. |
| `394a379` | fix(client): selecting an obj or a spell redraws the sidebar | `useMenuOption` sets `redrawSidebar` when an obj or a spell is selected (new at 244); Go came from rev-225 without either assignment. rev-245.2 and later had both. |
| `016b87b` | fix(client): unload stops and drops the on-demand loader | `unload` stops and nulls the on-demand loader (new at 244); Go never touched it. One DEVIATION: Java throws if unload runs before load created the loader; Go tests for nil. |
| `8f6854b` | fix(client): do the interface-script arithmetic in 32 bits | Interface scripts accumulate in `int` (the op-7 product `varp * 100 / 46875` wraps before the division); the result decides a component's text and active state. Go used 64 bits: a wrapped total printed "*" instead of a negative number. |
| `6500150` | fix(client): re-validate a downloaded archive and retry on a bad CRC | After a download `getJagFile` stores the archive, checks its CRC and retries on a mismatch (from the third on: "Game updated - please reload page"); Go accepted the first body whatever its CRC. rev-245.2 and later had the check. |
| `072d927` | fix(client): load in the 244 order, with the 244 progress bar | `Load` was the rev-225 sequence with the on-demand block grafted in: other captions and bar positions, the version list fifth, a bar that went backwards. Now the 244 sequence. Verified by reading only; no test. |
| `eda0aef` | fix(client): draw the "To" private-message line with the stripped sender | The private "To" line was drawn from the raw sender instead of the crown-stripped local. Not reachable with senders this client produces. |
| `2b3e20a` | fix(client): refuse a wave over 2,000,000 bytes, as SignLink.wavesave does | `SignLink.wavesave` rejects a length over 2,000,000 and the client retries the wave once; Go always returned true (and sliced past the buffer for the oversize case). (The busy-slot reject stays unreproduced.) |
| `cc9eaae` | fix(client): updateOrbitCamera reports and rethrows "eek", as the Java does | The camera update's whole body is one `try` whose catch reports `glfc_ex ...` and throws "eek"; Go had no handler. rev-245.2 and later had the recover. |
| `6f5650f` | refactor(client): drop the int32 wrapper around the VARP_LARGE g4 read | No behaviour change: the one no-op wrapper on this branch. |
| `b3b933a` | fix(client): the boot progress bar's outline is 305 by 35 pixels | The pre-title loading bar is drawn with AWT `drawRect(x, y, 304, 34)`, which covers 305 by 35 pixels; Go's `DrawRect` covers exactly width by height, one pixel short on the right and at the bottom. |
| `1230da2` | fix(client): a failure in the flame loop stops the flames, not the client | The flame thread's loop sits in `try { ... } catch (Exception) { }`: an exception ends the thread quietly. Go ran it on a goroutine with no recover, where a panic ends the process. |
| `83202cb` | test(client): pin the chat crown-tag strip at its four sites | No defect at this point: at this pin three sites strip `@cr1@` / `@cr2@` with two independent `if`s and `drawChat` chains them with `else if`; the Go has the same shape at each. |
| `080135a` | feat(client): port the ::lag console dump | The staff `::lag` command, `lag()`, `ClientStream.debug`, the shell's debug dump and the counters behind them (`flameCycle`, `drawCycle`, the on-demand pass counter, `fps`) had been left out as a documented omission; now ported. |
| `095693a` | fix(client): the position-packet checks throw "eek", not their report | Six checks of the npc and player position packets report a line and then `throw new RuntimeException("eek")`; Go panicked with the report text as the value. Nothing reads the value, so no behaviour changes. |

**signlink / on-demand**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `fb8352d` | fix(signlink): reporterror sends no request, as in the standalone Java | In the standalone Java `reporterror`'s URL request throws on the null applet and is swallowed: nothing is ever sent. Go's port issued a real HTTP GET for every reported error and the game loop waited for it. |
| `50bafb6` | test(signlink): keep the cache-dir tests out of the worktree | No production change: the tests no longer create `.file_store_32` in the tree. |
| `780e02a` | fix(signlink): dns reads "null" until the first lookup | `signlink.dns` is `null` until the first lookup and its only reader concatenates it ("... from: null"); Go started at "". The commit also records the sweep of the other nullable strings. |
| `25a8850` | fix(ondemand): clear the status line when nothing is pending; signed priorities | The worker clears its status message when the pending list is empty; Go kept "Loading extra files - 100%" for ever. `priorities` becomes `int8` (Java `byte[][]`). (rev-274 had both before the audit.) |

**tooling and notes**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `669b437` | build: Go 1.27.4 devcontainer, dependency and CI action refresh | Not part of the comparison: toolchain and dependency refresh. |
| `0959a60` | chore(iconref): default the reference paths relative to the checkout | Not part of the comparison: tool defaults no longer name a path on one machine. |
| `e3bd2ba` | test(javaref): keep the rev-244 client-class harnesses in the tree | `tools/javaref/client244/` with `run.sh` and `lift.py`. |
| `6d9db58` | docs: mark the kept differences as DEVIATION; index the follow-up harnesses | Comments, a README and `callargs.py` for the 244 signatures (351 Java draw calls, each with a Go call carrying the same literals, bar the by-design ones). |

## rev-245.2 — 61 commits, Java `245.2-GOSCAPE` `176a85f`

**io / net**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `a43f4e2` | fix(io): g4 returns a signed int, so archive requests carry the signed CRC | `Packet.g4` returns a Java `int`; the Go `G4` returned 0..2^32-1, so an archive whose CRC has the top bit set was requested under the unsigned number and every caller that did not narrow read a positive value where Java reads a negative one. `G4` now narrows to `int32`. |
| `138afd3` | fix(io): gBit wraps a 32-bit read like Java's int accumulator | `gBit` accumulates in an `int`, so a 32-bit read with the top bit set is negative; Go returned it positive. Latent: the client never reads that wide. |
| `19671fb` | fix(io): pjstr writes two bytes for a character outside the BMP | `pjstr` writes the low byte of every UTF-16 char, so a character above U+FFFF takes two bytes; Go wrote one byte per rune and shifted the rest of the packet. Not reachable from the keyboard. |
| `039e918` | test(io): pin Isaac, rsaenc, FileStream and BZip2 to the Java reference | No defect. Vectors from the unmodified `Isaac`, `Packet`, `FileStream`, `BZip2` classes; the same classes were also run over the whole cache (every file of the five indexes, the boot archives, every on-demand file) and agreed. |
| `480d874` | refactor: drop int32 wrappers around Packet.G4, which is signed now | No behaviour change: the `int(int32(...G4()))` wrappers written while `G4` was unsigned are no-ops and their comments were wrong; every raw `G4` caller was re-read against its Java. |
| `ec871c4` | fix(io): upper-case 'ß' to "SS" in Jagfile.Read's name hash | The archive name hash folds `name.toUpperCase()`, which turns 'ß' into "SS"; `strings.ToUpper` does not. Every name the client passes is ASCII, so no lookup changes. |

**config**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `aa011d2` | test(config): pin obj cost and component colours as signed g4 | No change of its own (the signed `G4` already fixed the five reads); regression tests with values from the reference decoders, which were also run field for field over every definition of the cache. |
| `c649d3d` | fix(jstring): upper-case 'ß' to "SS" in HashCode, as Java does | `JString.hashCode` folds `toUpperCase()`, which maps 'ß' to "SS"; `strings.ToUpper` leaves it. The only Latin-1 character the two libraries disagree on; sprite names in the cache are ASCII. |
| `613627e` | fix(config): an unset obj/loc/npc name concatenates as "null" | Java leaves an unset name `null` and the client concatenates it ("Examine @cya@null", "It's a null."); Go held "" and the text ended at the colour tag. The types now hold the text "null" plus a `NameNull` flag. |
| `69cc493` | test(datastruct): replay the Java LinkList, DoublyLinkList, HashTable, LruCache | No defect. 3000 generated operations through the reference classes; the map-based Go `LruCache` evicts in Java's order under the find-then-put contract. |
| `2007363` | test(config): compare every icon and built model of the cache with Java | Whole-cache run (`CacheModels`): every obj icon and every model the config classes build, hashed and compared. No further defect; it is the run that shows the `minY` default (see "a model's minY is 1000" under graphics). |
| `fff8ab2` | fix(loctype): the dynamic loc model cache holds 30 models, as Java's | Java's dynamic loc model cache is `new LruCache(30)`; Go had 256, kept until now as a deviation for allocation churn. The earlier DEVIATION note is gone. |

**graphics and scene**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `5dacd2a` | fix(pix3d): wrap triangle edge slopes and accumulators at 32 bits | The three triangle routines compute `(xB - xA << 16) / (yB - yA)` in `int`; once an edge spans 32768 px the shift overflows and the slope wraps. Go drew the triangle "correctly". 15 slope divisions and 72 raster call sites narrowed. |
| `d8db9a7` | fix(model): keep the pick flag on the shared temp model | Java builds every animated player and npc into one static temp model; `set()` never assigns the bounding-box pick flag and nothing clears it, so after the first player every npc is picked by its screen box. Go's per-entity model was zeroed on every build. |
| `c36188a` | fix(model): wrap the rotation products of applyTransform and rotateX at 32 bits | The rotation sums `y * sin + x * cos >> 16` of the label transform and of the whole-model X rotation are Java `int`; this branch computed the eight expressions in 64 bits (rev-274 had them narrowed before the audit). Found by `FuzzModel` in `extreme` mode. |
| `3010db7` | fix(model): wrap bounds, scaling and projection arithmetic at 32 bits | `Model` squares coordinates for its bounds (a sum that wraps negative gives `(int) NaN` = 0), scales with `coord * factor / 128`, and rotates and projects with `a*sin + b*cos >> 16`, all in `int`; Go did it in 64 bits. Reached with ordinary models when the camera is inside one (no near-plane guard). |
| `a271b2a` | fix(world3d): overflow the ground click test like the 32-bit reference | The ground click test multiplies two edge functions in `int`; the product overflows once a tile triangle is a couple of hundred pixels across, and Java then usually answers "outside". Go's 64-bit test was simply correct, so a click on a near tile selected it where Java reports none. |
| `158fc7d` | fix(world3d): keep ModelSource.minY on the source, not on the scene node | `ModelSource.minY` (default 1000) lives on the source and keeps the height its previous draw left; the scene reads it for the occlusion test. Go cached it on the per-frame scene node, so entities were always tested at 1000 and never occlusion-culled: drawn and pickable behind walls. |
| `dfba785` | test(collisionmap): replay the Java CollisionMap | No defect. `FuzzCollision`: every edit and reach test on non-square maps, positions on and over the edge, a hash of the whole flag grid after each edit. |
| `7cfb630` | test(graphics): replay the Java 2D routines, top-byte pixels included | No defect. `Fuzz2D`: every `Pix2D` primitive, `Pix8` / `Pix32` blits, `PixFont` and the texture set-up, with pixels whose top byte is set (negative Java ints), compared on all 32 bits. |
| `202fff3` | fix(model): the temp model's pick flag is set eagerly, by npcs and players | The flag was only picked up when the model was next drawn, merged or re-set; Java's write lands at once. The setter now records it immediately at the four Java write sites. |
| `0ffb104` | fix(entity): keep the compiler from fusing ClientProj's multiply-adds | `a*b + c` in `double`: Java rounds the product first, the Go compiler fuses it into one FMA on arm64 and with `GOAMD64=v3`. The products now carry explicit `float64` conversions. Bit-exact on plain amd64 before and after. |
| `8abcbd9` | docs(entity): mark the projectile's Math.tan as not bit-reproducible | Comment only: a DEVIATION note at the launch arithmetic (`math.Tan` is 1 ulp from JDK 25's `Math.tan` for 78 of the 256 launch angles on plain amd64). |
| `75bc347` | fix(pix3d): keep the compiler from fusing the colour table's multiply-adds | This revision's Java has the jitter order the Go already had (rev-274's differs); only the fusion barriers apply, in the jitter and in the colour table loop. |
| `5e33424` | test(entity): replay the Java entity classes | No defect. `EntityRun`: route and hitmark state of the entity base class, the player appearance decoder (with values that overflow its 64-bit hash) and the map spot animation. |
| `40a2bbf` | fix(model): a model's minY is 1000 until its bounds are computed | `ModelSource.minY = 1000` is inherited by `Model`, so a model has 1000 until its bounds are computed; Go started at 0. Found by the whole-cache model comparison on rev-254. |
| `648351c` | fix(world3d): project the ground with 32-bit products, as Java does | The ground renderers rotate every tile corner with `int` products; a cutscene camera's height is an unsigned short from the server, and from 32768 units up `(height) * sin/cos` passes 2^31. Java then draws (and clicks) ground from the wrapped value; Go computed it exactly. |
| `16b7eee` | test(world): replay the Java map build over every map square of the cache | No defect. Whole-cache run (`MapRun`): every map square built the way the client builds a scene, in high and (every third) low memory, the whole scene graph hashed, three frames drawn, loc changes applied. |

**sound**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `d5b7c74` | fix(sound): do Tone.generate's sample arithmetic in 32 bits | `Tone.generate` computes every phase, amplitude and sample in `int` and several products pass 2^31 for ordinary sound definitions; its `(int)` casts of doubles saturate. Go used 64-bit ints and `int(float64)`, on the strength of a file comment asserting that no real input reaches 2^31: 23 of the 579 sound effects of the packed 245.2 cache came out different. |
| `d4678c9` | test(sound): pin the signed envelope start/end against the Java classes | No change of its own (the signed `G4` already fixed the read); regression test with hashes from the reference classes. |
| `896c02d` | style(sound): drop a needless int32 add and its wrong comment in Tone | No behaviour change; follow-up to the `Tone.generate` fix. |

**client class**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `082b6e3` | fix(client): the boot progress bar's outline is 305 by 35 pixels | The pre-title loading bar is drawn with AWT `drawRect(x, y, 304, 34)`, which covers 305 by 35 pixels; Go's `DrawRect` covers exactly width by height, one pixel short on the right and at the bottom. |
| `9e5126d` | fix(client): a failure in the flame loop stops the flames, not the client | The flame thread's loop sits in `try { ... } catch (Exception) { }`: an exception ends the thread quietly. Go ran it on a goroutine with no recover, where a panic ends the process. |
| `35ab899` | fix(client): count chars, not bytes, in the login form key loop | The login form edits its fields with `String.length()` / `substring()` (UTF-16 chars); Go used `len()` and byte slicing on UTF-8, so '£' — the one non-ASCII character of the charset — counted as two and a backspace left half of it. |
| `2724a6a` | fix(client): an empty chat line is not an absent one | The chat history is `null` until filled and every consumer tests `!= null`; Go tested `!= ""`, so an empty game message was dropped and every older line moved up a row. |
| `b99e6f0` | fix(client): wrap the ground-pile value at 32 bits in SortObjStacks | The obj drawn on top of a ground pile is chosen by `cost * (count + 1)` in `int`; the product overflows for a big pile of a costly stackable and the pile then ranks below a 1gp obj. Go never wrapped. |
| `5f6f9bb` | fix(client): swallow a failed scene build as buildScene's catch does | The scene build is wrapped in `try { ... } catch (Exception) { }` and its tail runs unconditionally; the catch is load-bearing (map data indexes fixed arrays). Go had no handler and a panic ended the process. The recover logs the swallowed panic; Java is silent. |
| `6b886d5` | fix(client): cast projectile coordinates the way Java's (int) does | A projectile whose target is its own source divides 0 by 0; Java's `(int) NaN` is 0 and files the sprite under tile (0, 0). Go's `int(float64)` is implementation-defined for NaN (`math.MinInt64` on amd64): the sprite was filed nowhere. |
| `0b29930` | refactor(client): drop the dummy int that fed PacketSize from three functions | No behaviour change: three functions carried a dummy parameter and added it (always 0) to the packet-size field; this revision's Java has none of them. |
| `9fcfb74` | fix(client): do not index past the overhead-chat table on its last slot | DEVIATION, not a port: Java adjusts the overhead-chat slot after the one it just filled; for the 50th line that index is out of range and the game thread dies. Go reproduced the crash; the write with no slot to land in is now skipped. |
| `ef93500` | fix(client): a player's name is null until its appearance arrives | A player's name is `null` until its appearance block arrives and the client concatenates, null-tests and compares it ("null (level-0)"). Go held "". One DEVIATION: Java throws on a chat row with a null sender; Go adds no options for it. |
| `fb3949c` | fix(client): an empty overhead chat line is still a line | An entity's overhead chat is collected when it is `!= null`; an empty line takes a slot and lifts the lines stacked after it. Go tested `!= ""` and skipped it. |
| `c1ef151` | fix(client): keep the compiler from fusing the camera-shake multiply-adds | This revision's Java has the operand order the Go already had (rev-274's differs); only the fusion barriers apply. Without them the test fails on `GOAMD64=v3`. |
| `b65c2ed` | fix(client): round products before adding in the level table and flames | The level-experience table and the title flame offset add to floating-point products; fused on arm64 and `GOAMD64=v3`. For the 99 table entries fusion changes no truncated value, so the conversion is a guard. |
| `0a73a18` | fix(client): do the interface-script arithmetic in 32 bits | Interface scripts accumulate in `int` (the op-7 product `varp * 100 / 46875` wraps before the division); the result decides a component's text and active state. Go used 64 bits: a wrapped total printed "*" instead of a negative number. |
| `024d523` | fix(client): strip the chat crown tags where and how the Java does | The private "To" line was drawn with the raw sender instead of the crown-stripped one, and one draw site chained the two strips with `else if`, keeping the second tag. Not reachable with senders this client produces. |
| `05a518e` | fix(client): saveWave fails for a wave over 2,000,000 bytes | `signlink.wavesave` rejects a length over 2,000,000 and the client retries the wave once; Go played the buffer and returned true whatever its length. A generated wave cannot reach the limit. (The busy-slot reject stays unreproduced.) |
| `7e3b875` | feat(client): port the ::lag console dump | The staff `::lag` command, `lag()`, `ClientStream.debug`, the shell's debug dump and the counters behind them (`flameCycle`, `drawCycle`, the on-demand pass counter, `fps`) had been left out as a documented omission; now ported. |
| `030011e` | fix(client): the position-packet checks throw "eek", not their report | Six checks of the npc and player position packets report a line and then `throw new RuntimeException("eek")`; Go panicked with the report text as the value. Nothing reads the value, so no behaviour changes. |

**signlink / on-demand**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `83c21d7` | fix(signlink): reporterror sends no request, as in the standalone Java | In the standalone Java `reporterror`'s URL request throws on the null applet and is swallowed: nothing is ever sent. Go's port issued a real HTTP GET for every reported error and the game loop waited for it. |
| `35f8cf5` | test(signlink): keep the cache-dir tests out of the worktree | No production change: the tests no longer create `.file_store_32` in the tree. |
| `63c9941` | fix(ondemand): clear the status line when nothing is pending | The worker clears its status message when the pending list is empty; Go kept "Loading extra files - N%" on screen for ever after the first prefetch. (rev-274 had it before the audit.) |
| `b613682` | refactor(ondemand): priorities are int8, like Java's byte[][] | No observable change (values 0-10): the type follows the port's `byte` → `int8` rule. |
| `c081370` | fix(signlink): dns reads "null" until the first lookup | `signlink.dns` is `null` until the first lookup and its only reader concatenates it ("... from: null"); Go started at "". The commit also records the sweep of the other nullable strings. |
| `2c1758c` | test(ondemand): a cached file whose CRC has the top bit set validates | No change on this branch (the table word was already narrowed); pins what rev-244 had wrong. |

**tooling and notes**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `c08bbb5` | build: Go 1.27.4 devcontainer, dependency and CI action refresh | Not part of the comparison: toolchain and dependency refresh. |
| `6ddfccf` | chore(iconref): default the reference paths relative to the checkout | Not part of the comparison: tool defaults no longer name a path on one machine. |
| `a3e0d53` | docs: mark the kept differences as DEVIATION; correct GetIcon's comment | Comments only: the kept differences get a `DEVIATION` marker with their reason (see `PORTING.md` §7.5); a wrong comment about `unlink()` corrected. |
| `9bccd67` | docs(javaref): index the follow-up harnesses; add the draw-call checker | `tools/javaref/followup/README.md` and `callargs.py`, which compares the literal arguments of the client's draw calls between Java and Go by role. |
| `1dceffe` | docs(javaref): index the rev-245.2 client harnesses | `tools/javaref/client245/README.md`. |
| `99fac39` | docs(javaref): keep the chat-prefix harness; note the pin's else-if chains | No Go change: at this pin the chat colour and effect prefixes are tested in `else if` chains where the other four revisions and the Go use consecutive `if`s. Left open (see `PORTING.md` §7.6). **2026-12-16:** the chains come from a clean-up of the reference project; Go kept, flagged for later review. |

## rev-254 — 65 commits, Java `254-GOSCAPE` `2e62978`

**io / net**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `77e26f7` | fix(io): g4 returns a signed int, so archive requests carry the signed CRC | `Packet.g4` returns a Java `int`; the Go `G4` returned 0..2^32-1, so an archive whose CRC has the top bit set was requested under the unsigned number and every caller that did not narrow read a positive value where Java reads a negative one. `G4` now narrows to `int32`. |
| `e090dd5` | fix(io): gBit wraps a 32-bit read like Java's int accumulator | `gBit` accumulates in an `int`, so a 32-bit read with the top bit set is negative; Go returned it positive. Latent: the client never reads that wide. |
| `0cb4766` | fix(io): pjstr writes two bytes for a character outside the BMP | `pjstr` writes the low byte of every UTF-16 char, so a character above U+FFFF takes two bytes; Go wrote one byte per rune and shifted the rest of the packet. Not reachable from the keyboard. |
| `2934fad` | test(io): pin Isaac, rsaenc, FileStream and BZip2 to the Java reference | No defect. Vectors from the unmodified `Isaac`, `Packet`, `FileStream`, `BZip2` classes; the same classes were also run over the whole cache (every file of the five indexes, the boot archives, every on-demand file) and agreed. |
| `8825291` | test(client): a cached archive whose CRC has the top bit set validates | No defect; pins the two signed CRC comparisons of `GetJagFile` (cached copy accepted, request path `name` + signed checksum), which the `G4` change left untested. |
| `cf3e010` | fix(io): upper-case 'ß' to "SS" in JagFile.Read's name hash | The archive name hash folds `name.toUpperCase()`, which turns 'ß' into "SS"; `strings.ToUpper` does not. Every name the client passes is ASCII, so no lookup changes. |

**config**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `0671052` | test(config): pin obj cost and component colours as signed g4 | No change of its own (the signed `G4` already fixed the five reads); regression tests with values from the reference decoders, which were also run field for field over every definition of the cache. |
| `689b504` | fix(jstring): upper-case 'ß' to "SS" in HashCode, as Java does | `JString.hashCode` folds `toUpperCase()`, which maps 'ß' to "SS"; `strings.ToUpper` leaves it. The only Latin-1 character the two libraries disagree on; sprite names in the cache are ASCII. |
| `0d28abd` | fix(config): an unset obj/loc/npc name concatenates as "null" | Java leaves an unset name `null` and the client concatenates it ("Examine @cya@null", "It's a null."); Go held "" and the text ended at the colour tag. The types now hold the text "null" plus a `NameNull` flag. |
| `62c62f8` | test(datastruct): replay the Java LinkList, DoublyLinkList, HashTable, LruCache | No defect. 3000 generated operations through the reference classes; the map-based Go `LruCache` evicts in Java's order under the find-then-put contract. |
| `65684f1` | test(config): compare every icon and built model of the cache with Java | Whole-cache run (`CacheModels`): every obj icon and every model the config classes build, hashed and compared. No further defect; it is the run that shows the `minY` default (see "a model's minY is 1000" under graphics). |
| `eb4e27f` | fix(loctype): the dynamic loc model cache holds 30 models, as Java's | Java's dynamic loc model cache is `new LruCache(30)`; Go had 256, kept until now as a deviation for allocation churn. The earlier DEVIATION note is gone. |

**graphics and scene**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `d89c0c2` | fix(pix3d): wrap triangle edge slopes and accumulators at 32 bits | The three triangle routines compute `(xB - xA << 16) / (yB - yA)` in `int`; once an edge spans 32768 px the shift overflows and the slope wraps. Go drew the triangle "correctly". 15 slope divisions and 72 raster call sites narrowed. |
| `59bbc83` | fix(model): keep useAABBMouseCheck on the shared temp model | Java builds every animated player and npc into one static temp model; `set()` never assigns the bounding-box pick flag and nothing clears it, so after the first player every npc is picked by its screen box. Go's per-entity model was zeroed on every build. |
| `482c377` | fix(model): wrap the rotation products of animate2 and rotateXAxis at 32 bits | The rotation sums `y * sin + x * cos >> 16` of the label transform and of the whole-model X rotation are Java `int`; this branch computed the eight expressions in 64 bits (rev-274 had them narrowed before the audit). Found by `FuzzModel` in `extreme` mode. |
| `ea09240` | fix(model): wrap bounds, scaling and projection arithmetic at 32 bits | `Model` squares coordinates for its bounds (a sum that wraps negative gives `(int) NaN` = 0), scales with `coord * factor / 128`, and rotates and projects with `a*sin + b*cos >> 16`, all in `int`; Go did it in 64 bits. Reached with ordinary models when the camera is inside one (no near-plane guard). |
| `b93bd2b` | fix(world): overflow the ground click test like the 32-bit reference | The ground click test multiplies two edge functions in `int`; the product overflows once a tile triangle is a couple of hundred pixels across, and Java then usually answers "outside". Go's 64-bit test was simply correct, so a click on a near tile selected it where Java reports none. |
| `dc133db` | fix(world): keep ModelSource.minY on the source, not on the scene node | `ModelSource.minY` (default 1000) lives on the source and keeps the height its previous draw left; the scene reads it for the occlusion test. Go cached it on the per-frame scene node, so entities were always tested at 1000 and never occlusion-culled: drawn and pickable behind walls. |
| `a46de90` | test(world): replay World with the camera far above the scene | `FuzzWorld` gains an `extreme` camera. This run (30 scenes, camera up to 40000 units) found nothing: it stopped below the height where the wrap starts (see "project the ground with 32-bit products"). |
| `cc1ce15` | fix(model): the temp model's pick flag is set eagerly, by npcs and players | The flag was only picked up when the model was next drawn, merged or re-set; Java's write lands at once. The setter now records it immediately at the four Java write sites. |
| `4ab9dba` | fix(entity): keep the compiler from fusing ClientProj's multiply-adds | `a*b + c` in `double`: Java rounds the product first, the Go compiler fuses it into one FMA on arm64 and with `GOAMD64=v3`. The products now carry explicit `float64` conversions. Bit-exact on plain amd64 before and after. |
| `8749bc3` | docs(entity): mark the projectile's Math.tan as not bit-reproducible | Comment only: a DEVIATION note at the launch arithmetic (`math.Tan` is 1 ulp from JDK 25's `Math.tan` for 78 of the 256 launch angles on plain amd64). |
| `f6017b2` | fix(pix3d): unfused brightness jitter and colour table | This revision's Java has the jitter order the Go already had (rev-274's differs); only the fusion barriers apply, in the jitter and in the colour table loop. |
| `a6efd1e` | test(collisionmap): replay the Java CollisionMap | No defect. `FuzzCollision`: every edit and reach test on non-square maps, positions on and over the edge, a hash of the whole flag grid after each edit. |
| `1a13f08` | test(entity): replay the Java entity classes | No defect. `EntityRun`: route and hitmark state of the entity base class, the player appearance decoder (with values that overflow its 64-bit hash) and the map spot animation. |
| `b568650` | test(graphics): replay the Java 2D routines and the rev-254 PixFont | No defect. `Fuzz2D` with this revision's `PixFont` (94 glyphs, `CHAR_LOOKUP`), plus the four real fonts of the cache (`Fuzz2D font`, cache-gated). |
| `e23a354` | fix(model): a model's minY is 1000 until its bounds are computed | `ModelSource.minY = 1000` is inherited by `Model`, so a model has 1000 until its bounds are computed; Go started at 0. Found by the whole-cache model comparison on rev-254. |
| `254f001` | fix(world): project the ground with 32-bit products, as Java does | The ground renderers rotate every tile corner with `int` products; a cutscene camera's height is an unsigned short from the server, and from 32768 units up `(height) * sin/cos` passes 2^31. Java then draws (and clicks) ground from the wrapped value; Go computed it exactly. |
| `a83a891` | test(world): replay the Java map build over every map square of the cache | No defect. Whole-cache run (`MapRun`): every map square built the way the client builds a scene, in high and (every third) low memory, the whole scene graph hashed, three frames drawn, loc changes applied. |

**sound**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `8dee149` | fix(sound): do Tone.generate's sample arithmetic in 32 bits | `Tone.generate` computes every phase, amplitude and sample in `int` and several products pass 2^31 for ordinary sound definitions; its `(int)` casts of doubles saturate. Go used 64-bit ints and `int(float64)`, on the strength of a file comment asserting that no real input reaches 2^31: 27 of the 696 sound effects of the 254 cache came out different. |
| `aa8cc5a` | test(sound): pin the signed envelope start/end against the Java classes | No change of its own (the signed `G4` already fixed the read); regression test with hashes from the reference classes. |
| `ffb4efd` | style(sound): drop a needless int32 add and its wrong comment in Tone | No behaviour change; follow-up to the `Tone.generate` fix. |

**client class**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `2071da1` | fix(client): count chars, not bytes, in the login form key loop | The login form edits its fields with `String.length()` / `substring()` (UTF-16 chars); Go used `len()` and byte slicing on UTF-8, so '£' — the one non-ASCII character of the charset — counted as two and a backspace left half of it. |
| `5d2fc37` | fix(client): an empty chat line is not an absent one | The chat history is `null` until filled and every consumer tests `!= null`; Go tested `!= ""`, so an empty game message was dropped and every older line moved up a row. |
| `05149f9` | fix(client): wrap the ground-pile value at 32 bits in SortObjStacks | The obj drawn on top of a ground pile is chosen by `cost * (count + 1)` in `int`; the product overflows for a big pile of a costly stackable and the pile then ranks below a 1gp obj. Go never wrapped. |
| `4abaafd` | fix(client): swallow a failed scene build as mapBuild's catch does | The scene build is wrapped in `try { ... } catch (Exception) { }` and its tail runs unconditionally; the catch is load-bearing (map data indexes fixed arrays). Go had no handler and a panic ended the process. The recover logs the swallowed panic; Java is silent. |
| `6f9ef04` | fix(client): cast projectile coordinates the way Java's (int) does | A projectile whose target is its own source divides 0 by 0; Java's `(int) NaN` is 0 and files the sprite under tile (0, 0). Go's `int(float64)` is implementation-defined for NaN (`math.MinInt64` on amd64): the sprite was filed nowhere. |
| `de176cd` | refactor(client): drop the dummy int that fed PacketSize from two movers | No behaviour change: two functions still carried an older deob's dummy parameter and added it (always 0) to the packet-size field; this revision's Java has neither. |
| `71c07ce` | fix(client): do not index past the overhead-chat table on its last slot | DEVIATION, not a port: Java adjusts the overhead-chat slot after the one it just filled; for the 50th line that index is out of range and the game thread dies. Go reproduced the crash; the write with no slot to land in is now skipped. |
| `d198d44` | fix(client): a player option set to the empty string is a menu entry | A player option is `null` only for the text "null"; an option the server set to "" is a menu entry. Go used "" for null and dropped it. |
| `8b070be` | fix(client): a player's name is null until its appearance arrives | A player's name is `null` until its appearance block arrives and the client concatenates, null-tests and compares it ("null (level-0)"). Go held "". One DEVIATION: Java throws on a chat row with a null sender; Go adds no options for it. |
| `164a80b` | fix(client): an empty overhead chat line is still a line | An entity's overhead chat is collected when it is `!= null`; an empty line takes a slot and lifts the lines stacked after it. Go tested `!= ""` and skipped it. |
| `59a92cd` | fix(client): cut the mouse-tracking packet where its length byte would wrap | DEVIATION, not a port: the mouse-tracking flush writes every queued sample and its one-byte length wraps past 255, corrupting the outgoing stream. Go stops before the sample that would pass 255; well-formed flushes are byte-identical to Java's. |
| `ddec717` | fix(client): keep the compiler from fusing the camera-shake multiply-adds | This revision's Java has the operand order the Go already had (rev-274's differs); only the fusion barriers apply. Without them the test fails on `GOAMD64=v3`. |
| `fc8ab1f` | fix(client): round products before adding in the level table and flames | The level-experience table and the title flame offset add to floating-point products; fused on arm64 and `GOAMD64=v3`. For the 99 table entries fusion changes no truncated value, so the conversion is a guard. |
| `8c8ba1f` | fix(client): do the interface-script arithmetic in 32 bits | Interface scripts accumulate in `int` (the op-7 product `varp * 100 / 46875` wraps before the division); the result decides a component's text and active state. Go used 64 bits: a wrapped total printed "*" instead of a negative number. |
| `5699061` | fix(client): FRIENDLIST_LOADED repaints the sidebar | The handler stores the friend-server status and sets `redrawSidebar`; Go stored the status only, so the friends tab kept its previous state until something else repainted it. (rev-274 had it before the audit.) |
| `69e37c0` | fix(client): a nil wave buffer reports success before the size reject | `saveWave` returns true for a null buffer whatever the length; Go tested the length first. Latent. (rev-274 had Java's order before the audit.) |
| `eff9529` | refactor(client): drop int32 wrappers around Packet.G4, which is signed now | No behaviour change: four no-op `int(int32(...))` wrappers around `G4` reads in `client.go`. |
| `a4be4fa` | fix(client): the boot progress bar's outline is 305 by 35 pixels | The pre-title loading bar is drawn with AWT `drawRect(x, y, 304, 34)`, which covers 305 by 35 pixels; Go's `DrawRect` covers exactly width by height, one pixel short on the right and at the bottom. |
| `2271ebe` | test(client): pin the chat crown-tag strip at its four sites | No defect on this branch at this point: pins how each of the four sites strips the `@cr1@` / `@cr2@` crown tags, and that the private "To" line uses the stripped name. |
| `0f8c934` | fix(client): a failure in the flame loop stops the flames, not the client | The flame thread's loop sits in `try { ... } catch (Exception) { }`: an exception ends the thread quietly. Go ran it on a goroutine with no recover, where a panic ends the process. |
| `1ad25ca` | refactor(client): the last no-op narrowings and a stale comment at G4 callers | No behaviour change; adds a test that the spotanim word's `>> 16` height is signed, with values from the reference methods. |
| `b4ac0ff` | feat(client): port the ::lag console dump | The staff `::lag` command, `lag()`, `ClientStream.debug`, the shell's debug dump and the counters behind them (`flameCycle`, `drawCycle`, the on-demand pass counter, `fps`) had been left out as a documented omission; now ported. |
| `8238727` | fix(client): the position-packet checks throw "eek", not their report | Six checks of the npc and player position packets report a line and then `throw new RuntimeException("eek")`; Go panicked with the report text as the value. Nothing reads the value, so no behaviour changes. |

**signlink / on-demand**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `88bd6c7` | test(signlink): keep the cache-dir tests out of the worktree | No production change: the tests no longer create `.file_store_32` in the tree. |
| `ba40fd5` | fix(ondemand): clear the status line when nothing is pending; signed priorities | The worker clears its status message when the pending list is empty; Go kept "Loading extra files - 100%" for ever. `priorities` becomes `int8` (Java `byte[][]`). (rev-274 had both before the audit.) |
| `7f51c38` | refactor(ondemand): drop the int32 wrapper around Packet.G4, which is signed now | No behaviour change: the CRC table words are read bare now that `G4` is signed. |
| `6cac77f` | fix(signlink): reporterror sends no request, as in the standalone Java | In the standalone Java `reporterror`'s URL request throws on the null applet and is swallowed: nothing is ever sent. Go's port issued a real HTTP GET for every reported error and the game loop waited for it. |
| `76d8b6f` | fix(signlink): dns reads "null" until the first lookup | `signlink.dns` is `null` until the first lookup and its only reader concatenates it ("... from: null"); Go started at "". The commit also records the sweep of the other nullable strings. |

**tooling and notes**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `2b2501a` | build: Go 1.27.4 devcontainer, dependency and CI action refresh | Not part of the comparison: toolchain and dependency refresh. |
| `d478022` | chore(iconref): default the reference paths relative to the checkout | Not part of the comparison: tool defaults no longer name a path on one machine. |
| `f5e1eb9` | docs(javaref): index the follow-up harnesses; add the draw-call checker | `tools/javaref/followup/README.md` and `callargs.py`, which compares the literal arguments of the client's draw calls between Java and Go by role. |
| `3021c24` | docs: mark the kept differences as DEVIATION; correct GetSprite's comment | Comments only: the kept differences get a `DEVIATION` marker with their reason (see `PORTING.md` §7.5); a wrong comment about `unlink()` corrected. |
| `ed26c97` | tools(javaref): callargs.py for the rev-254 signatures, more methods | `callargs.py` re-keyed to the 254 signatures and extended: 345 Java calls, each with a Go call carrying the same literals in the same roles, bar the by-design ones. |

## rev-274 — 63 commits, Java `274-GOSCAPE` `32f3062`

**io / net**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `decd46a` | fix(io): g4 returns a signed int, so archive requests carry the signed CRC | `Packet.g4` returns a Java `int`; the Go `G4` returned 0..2^32-1, so an archive whose CRC has the top bit set was requested under the unsigned number and every caller that did not narrow read a positive value where Java reads a negative one. `G4` now narrows to `int32`. Here: `title3280594747` requested for `title-1014372549`; four of the eight boot archives of the 274 cache have a top-bit CRC. |
| `c20de73` | fix(io): gBit wraps a 32-bit read like Java's int accumulator | `gBit` accumulates in an `int`, so a 32-bit read with the top bit set is negative; Go returned it positive. Latent: the client never reads that wide. |
| `cd10f3e` | fix(io): pjstr writes two bytes for a character outside the BMP | `pjstr` writes the low byte of every UTF-16 char, so a character above U+FFFF takes two bytes; Go wrote one byte per rune and shifted the rest of the packet. Not reachable from the keyboard. |
| `6a2f8a9` | fix(client): JAGGRAB read timeout bounds each read, not the transfer | `setSoTimeout(10000)` bounds each blocking read; Go put one 10 s deadline on the request and the whole response, so a boot archive that took longer failed with "Connection error". |
| `3b38e7b` | test(io): pin Isaac, rsaenc, FileStream and BZip2 to the Java reference | No defect. Vectors from the unmodified `Isaac`, `Packet`, `FileStream`, `BZip2` classes; the same classes were also run over the whole cache (every file of the five indexes, the boot archives, every on-demand file) and agreed. |
| `6b5764e` | refactor: drop int32 wrappers around Packet.G4, which is signed now | No behaviour change: the `int(int32(...G4()))` wrappers written while `G4` was unsigned are no-ops and their comments were wrong; every raw `G4` caller was re-read against its Java. |
| `743c496` | fix(io): upper-case 'ß' to "SS" in JagFile.Read's name hash | The archive name hash folds `name.toUpperCase()`, which turns 'ß' into "SS"; `strings.ToUpper` does not. Every name the client passes is ASCII, so no lookup changes. |

**config**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `bb86bb6` | fix(config): decode obj cost and component colours as signed g4 | `ObjType` cost and the interface component colours are `g4()` stored in `int` fields; five sites kept the unsigned value (FF FF FF FF decoded as 4294967295, Java -1). The cache holds no such value: found on generated opcode streams. |
| `43332df` | fix(npctype): keep the temp model's bounding-box pick flag sticky | Java builds every npc into one static temp model whose bounding-box pick flag is never cleared, so once a size-1 npc was built every later npc is picked by its screen box; Go cleared the flag on every build. (Reworked by "one carrier for the temp model's pick flag" under graphics.) |
| `8ea4f80` | fix(jstring): upper-case 'ß' to "SS" in HashCode, as Java does | `JString.hashCode` folds `toUpperCase()`, which maps 'ß' to "SS"; `strings.ToUpper` leaves it. The only Latin-1 character the two libraries disagree on; sprite names in the cache are ASCII. |
| `74338d2` | fix(config): an unset obj/loc/npc name concatenates as "null" | Java leaves an unset name `null` and the client concatenates it ("Examine @cya@null", "It's a null."); Go held "" and the text ended at the colour tag. The types now hold the text "null" plus a `NameNull` flag. |
| `5d63cb4` | test(datastruct): replay the Java LinkList, LinkList2, HashTable, LruCache | No defect. 3000 generated operations through the reference classes; the map-based Go `LruCache` evicts in Java's order under the find-then-put contract. |
| `088164a` | test(config): compare every icon and built model of the cache with Java | Whole-cache run (`CacheModels`): every obj icon and every model the config classes build, hashed and compared. No further defect; it is the run that shows the `minY` default (see "a model's minY is 1000" under graphics). |
| `afce8f4` | fix(loctype): the dynamic loc model cache holds 30 models, as Java's | Java's dynamic loc model cache is `new LruCache(30)`; Go had 256, kept until now as a deviation for allocation churn. The earlier DEVIATION note is gone. |

**graphics and scene**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `0966332` | fix(pix3d): wrap triangle edge slopes and accumulators at 32 bits | The three triangle routines compute `(xB - xA << 16) / (yB - yA)` in `int`; once an edge spans 32768 px the shift overflows and the slope wraps. Go drew the triangle "correctly". 15 slope divisions and 72 raster call sites narrowed. |
| `c872b21` | fix(model): keep useAABBMouseCheck on the shared temp model | Java builds every animated player and npc into one static temp model; `set()` never assigns the bounding-box pick flag and nothing clears it, so after the first player every npc is picked by its screen box. Go's per-entity model was zeroed on every build. |
| `cd7f4df` | fix(model): wrap bounds, scaling and projection arithmetic at 32 bits | `Model` squares coordinates for its bounds (a sum that wraps negative gives `(int) NaN` = 0), scales with `coord * factor / 128`, and rotates and projects with `a*sin + b*cos >> 16`, all in `int`; Go did it in 64 bits. Reached with ordinary models when the camera is inside one (no near-plane guard). |
| `2e7dbf2` | fix(world): overflow the ground click test like the 32-bit reference | The ground click test multiplies two edge functions in `int`; the product overflows once a tile triangle is a couple of hundred pixels across, and Java then usually answers "outside". Go's 64-bit test was simply correct, so a click on a near tile selected it where Java reports none. |
| `7e14288` | fix(world): keep ModelSource.minY on the source, not on the scene node | `ModelSource.minY` (default 1000) lives on the source and keeps the height its previous draw left; the scene reads it for the occlusion test. Go cached it on the per-frame scene node, so entities were always tested at 1000 and never occlusion-culled: drawn and pickable behind walls. |
| `acea0d3` | test(graphics): replay the Java 2D routines, top-byte pixels included | No defect. `Fuzz2D`: every `Pix2D` primitive, `Pix8` / `Pix32` blits, `PixFont` and the texture set-up, with pixels whose top byte is set (negative Java ints), compared on all 32 bits. |
| `3c4a051` | test(collisionmap): replay the Java CollisionMap | No defect. `FuzzCollision`: every edit and reach test on non-square maps, positions on and over the edge, a hash of the whole flag grid after each edit. |
| `f9433c4` | fix(model): one carrier for the temp model's pick flag, set eagerly | Two independent ports of the temp-model flag (model package and `npctype`) are merged: `SetUseAABBMouseCheck` records the write at once, at the four Java write sites, drawn or not. |
| `ddad4c5` | fix(entity): keep the compiler from fusing ClientProj's multiply-adds | `a*b + c` in `double`: Java rounds the product first, the Go compiler fuses it into one FMA on arm64 and with `GOAMD64=v3`. The products now carry explicit `float64` conversions. Bit-exact on plain amd64 before and after. |
| `d537a75` | fix(pix3d): brightness jitter in Java's order; unfused colour table | The brightness jitter is `(arg1 + r*0.03) - 0.015`; Go added `arg1 + (r*0.03 - 0.015)`, one ulp off for about one draw in three. The colour table loop gets fusion barriers. |
| `28a05e7` | test(entity): replay the Java entity classes | No defect. `EntityRun`: route and hitmark state of the entity base class, the player appearance decoder (with values that overflow its 64-bit hash) and the map spot animation. |
| `e1dfd0b` | test(world): replay World with the camera far above the scene | `FuzzWorld` gains an `extreme` camera. This run (30 scenes, camera up to 40000 units) found nothing: it stopped below the height where the wrap starts (see "project the ground with 32-bit products"). |
| `3f0a457` | docs(entity): mark the projectile's Math.tan as not bit-reproducible | Comment only: a DEVIATION note at the launch arithmetic (`math.Tan` is 1 ulp from JDK 25's `Math.tan` for 78 of the 256 launch angles on plain amd64). |
| `0a1e6e0` | fix(world): project the ground with 32-bit products, as Java does | The ground renderers rotate every tile corner with `int` products; a cutscene camera's height is an unsigned short from the server, and from 32768 units up `(height) * sin/cos` passes 2^31. Java then draws (and clicks) ground from the wrapped value; Go computed it exactly. |
| `d4d9749` | test(world): replay the occluder set-up and test on a full-size scene | No defect. `FuzzWorldMath` `occ` lines on a 104-tile scene with the camera up to 65535 units up. One product does wrap in Java beyond anything the client tests; the Go expression is left in 64 bits. |
| `3a5da09` | test(world): replay the Java map build over every map square of the cache | No defect. Whole-cache run (`MapRun`): every map square built the way the client builds a scene, in high and (every third) low memory, the whole scene graph hashed, three frames drawn, loc changes applied. |
| `6decd83` | fix(model): a model's minY is 1000 until its bounds are computed | `ModelSource.minY = 1000` is inherited by `Model`, so a model has 1000 until its bounds are computed; Go started at 0. No reader of the uncomputed value was found in the 274 Java, so no frame changes. Found on rev-254 by its whole-cache model comparison. |

**sound**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `81716af` | fix(sound): do Tone.generate's sample arithmetic in 32 bits | `Tone.generate` computes every phase, amplitude and sample in `int` and several products pass 2^31 for ordinary sound definitions; its `(int)` casts of doubles saturate. Go used 64-bit ints and `int(float64)`, on the strength of a file comment asserting that no real input reaches 2^31: 40 of the 912 sound effects of the 274 cache came out different. |
| `4b39a14` | fix(sound): read envelope start/end as signed | `Envelope` start and end are signed `g4()` values fed to double math and the release gate; Go stored the unsigned value (-3000 read as 4294964296). The cache holds no negative bound. |
| `ef5898d` | fix(sound): stop the compiler fusing Filter's float multiply-adds | `Filter` is `float` arithmetic of the form `a + b * c`, each product rounded first; Go fused it on arm64 and with `GOAMD64=v3`, a coefficient differed in its last place and the filtered samples followed. |
| `05c26d1` | style(sound): drop a needless int32 add and its wrong comment in Tone | No behaviour change; follow-up to the `Tone.generate` fix. |

**client class**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `8f4aeef` | fix(client): count chars, not bytes, in the login form key loop | The login form edits its fields with `String.length()` / `substring()` (UTF-16 chars); Go used `len()` and byte slicing on UTF-8, so '£' — the one non-ASCII character of the charset — counted as two and a backspace left half of it. |
| `0ab9e29` | fix(client): an empty chat line is not an absent one | The chat history is `null` until filled and every consumer tests `!= null`; Go tested `!= ""`, so an empty game message was dropped and every older line moved up a row. |
| `1648333` | fix(client): wrap the ground-pile value at 32 bits in SortObjStacks | The obj drawn on top of a ground pile is chosen by `cost * (count + 1)` in `int`; the product overflows for a big pile of a costly stackable and the pile then ranks below a 1gp obj. Go never wrapped. |
| `3923feb` | fix(client): swallow a failed scene build as mapBuild's catch does | The scene build is wrapped in `try { ... } catch (Exception) { }` and its tail runs unconditionally; the catch is load-bearing (map data indexes fixed arrays). Go had no handler and a panic ended the process. The recover logs the swallowed panic; Java is silent. |
| `c7c1971` | fix(client): cast projectile coordinates the way Java's (int) does | A projectile whose target is its own source divides 0 by 0; Java's `(int) NaN` is 0 and files the sprite under tile (0, 0). Go's `int(float64)` is implementation-defined for NaN (`math.MinInt64` on amd64): the sprite was filed nowhere. |
| `676d922` | refactor(client): drop the dummy int that fed PacketSize from two movers | No behaviour change: two functions still carried an older deob's dummy parameter and added it (always 0) to the packet-size field; this revision's Java has neither. |
| `4855f2b` | fix(client): do not index past the overhead-chat table on its last slot | DEVIATION, not a port: Java adjusts the overhead-chat slot after the one it just filled; for the 50th line that index is out of range and the game thread dies. Go reproduced the crash; the write with no slot to land in is now skipped. |
| `968b814` | fix(client): a player option set to the empty string is a menu entry | A player option is `null` only for the text "null"; an option the server set to "" is a menu entry. Go used "" for null and dropped it. |
| `1c4167b` | fix(client): a player's name is null until its appearance arrives | A player's name is `null` until its appearance block arrives and the client concatenates, null-tests and compares it ("null (level-0)"). Go held "". One DEVIATION: Java throws on a chat row with a null sender; Go adds no options for it. |
| `e9b0485` | fix(client): an empty overhead chat line is still a line | An entity's overhead chat is collected when it is `!= null`; an empty line takes a slot and lifts the lines stacked after it. Go tested `!= ""` and skipped it. |
| `b601ae9` | fix(client): cap the mouse-tracking packet so its length byte cannot wrap | DEVIATION, not a port: the mouse-tracking flush tests a condition that is always true and writes every queued sample, so after a stall the one-byte length wraps and the server decodes the rest as opcodes. First form of the fix (a 240-byte cap). |
| `11b90d4` | fix(client): add the camera-shake terms in Java's order, unfused | The camera shake is `(random*A + sin*ran) - axis`; Go computed `(random*A - axis) + sin*ran` and, on FMA builds, fused it. Either moves the truncated displacement by one on a rounding boundary. |
| `7252313` | fix(client): round products before adding in the level table and flames | The level-experience table and the title flame offset add to floating-point products; fused on arm64 and `GOAMD64=v3`. For the 99 table entries fusion changes no truncated value, so the conversion is a guard. |
| `3cd0df8` | fix(client): cut the mouse-tracking packet only where Java's length wraps | Narrows the deviation above: the loop test is Java's again and the flush stops only before the sample that would take the payload past 255, so every flush Java sends well-formed is byte-identical. |
| `43a9bd7` | fix(client): a failure in the flame loop stops the flames, not the client | The flame thread's loop sits in `try { ... } catch (Exception) { }`: an exception ends the thread quietly. Go ran it on a goroutine with no recover, where a panic ends the process. |
| `a1c2829` | test(client): pin the chat crown-tag strip at its four sites | No defect on this branch: two independent `@cr1@` / `@cr2@` strips at all four sites and the stripped name on the private "To" line, checked because rev-245.2 reported both wrong there. |
| `176b5a7` | test(client): pin followCamera's catch and getAvH outside the scene | No defect on this branch: the camera's `glfc_ex` report with the rethrown "eek", and height 0 for a point outside the scene; both were missing on rev-244. |
| `d51be17` | fix(client): the boot progress bar's outline is 305 by 35 pixels | The pre-title loading bar is drawn with AWT `drawRect(x, y, 304, 34)`, which covers 305 by 35 pixels; Go's `DrawRect` covers exactly width by height, one pixel short on the right and at the bottom. |
| `8a59920` | feat(client): port the ::lag console dump | The staff `::lag` command, `lag()`, `ClientStream.debug`, the shell's debug dump and the counters behind them (`flameCycle`, `drawCycle`, the on-demand pass counter, `fps`) had been left out as a documented omission; now ported. |
| `6c4b908` | fix(client): the position-packet checks throw "eek", not their report | Six checks of the npc and player position packets report a line and then `throw new RuntimeException("eek")`; Go panicked with the report text as the value. Nothing reads the value, so no behaviour changes. |

**signlink / on-demand**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `7a8a01e` | fix(signlink): reporterror sends no request, as in the standalone Java | In the standalone Java `reporterror`'s URL request throws on the null applet and is swallowed: nothing is ever sent. Go's port issued a real HTTP GET for every reported error and the game loop waited for it. |
| `7997814` | test(signlink): keep the cache-dir tests out of the worktree | No production change: the tests no longer create `.file_store_32` in the tree. |
| `e639a24` | fix(ondemand): pass every 50 ms, not every frame, while the cache is idle | The on-demand worker sleeps 50 ms before a pass when no priority is pending and a cache is open, 20 ms otherwise, and counts resend and teardown in passes; Go ran one pass per 20 ms frame in both states, so both fired 2.5 times sooner. |
| `592a86e` | fix(signlink): dns reads "null" until the first lookup | `signlink.dns` is `null` until the first lookup and its only reader concatenates it ("... from: null"); Go started at "". The commit also records the sweep of the other nullable strings. |

**tooling and notes**

| Commit | Subject | What the Java does / what the Go did |
|---|---|---|
| `467ab36` | build: Go 1.27.4 devcontainer, dependency and CI action refresh | Not part of the comparison: toolchain and dependency refresh. |
| `99b8a1f` | chore(iconref): default the reference paths relative to the checkout | Not part of the comparison: tool defaults no longer name a path on one machine. |
| `9d47be0` | docs: mark the kept differences as DEVIATION; correct GetSprite's comment | Comments only: the kept differences get a `DEVIATION` marker with their reason (see `PORTING.md` §7.5); a wrong comment about `unlink()` corrected. |
| `e23edc0` | docs(javaref): index the follow-up harnesses; add the draw-call checker | `tools/javaref/followup/README.md` and `callargs.py`, which compares the literal arguments of the client's draw calls between Java and Go by role. |

## Runs against a live server, December 2026

The audit itself compared classes and whole caches; no run of the fixed
clients against a game server was recorded. On 2026-12-16 every revision's
client was run against the goscape server of the same revision, without a
window, with `cmd/smoke` (on each branch: "feat(smoke): play a scripted
session against a live server, without a window"; how to run it is in
[`PORTING-LESSONS.md`](PORTING-LESSONS.md) §5).

- **Client**: the unmodified client code behind a windowless
  `platform.Backend`: same `Load`, loop, socket and software renderer as
  `cmd/client`, input as mouse and key events, frames composed from the
  client's own blits. Not exercised: the GLFW / OpenGL backend, the WebAssembly
  build, and audio output (the machine had no sound device).
- **Server**: the branch tip of the server repository as of its November 2026
  ledger commit, in debug mode, on the reference server's own packed content,
  prepared as `tools/serverdiff/setup.sh` there does, plus the on-demand HTTP
  module to serve the cache. On 244, 245.2 and 254 that module also needs the
  reference's `data/pack/ondemand.zip` in its working directory.
- **Three runs per revision**: two identical ones in high-memory mode and one
  with `-low-mem`; each starts with an empty disk cache and a new account.

| Step | Checked by |
|---|---|
| Boot from an empty cache | title screen reached; every HTTP request answered 200 |
| Log in as a new character | scene built; the design interface opens, Accept closes it |
| Leave the tutorial (`::setvar`, `::tele` typed into the chat box) | the player's tile; the server's log of both cheats |
| Log out, log in again | title screen; back on the same tile |
| Open all 13 side tabs that are set | the client's tab and interface; a frame of each |
| Walk by a click in the 3D view and one on the minimap | arrival on the clicked tile; the server's move clicks |
| Say a line in public chat | the line in the chat box |
| Talk to the shopkeeper | four pages, each with its text, to the end |
| The shop his answer opens, then the assistant's Trade | main and side interface open; Close closes both |
| Drop an obj and take it | inventory and the obj stack on the player's tile; the server's two wealth events |
| Kill a rat | combat experience rises; the npc the player faces leaves the view |
| Log out, log in again | refused within ten seconds of combat with the server's message (14 of the 15 runs; in one the fight was over long enough), then title screen; the saved obj is in the inventory |

Result: **all steps passed in all 15 runs**: no panic, decode error, hang,
disconnect or reconnect. Every run had three logins and three logouts and saved
32 frames; 15 of them (the title box, the 13 side tabs, one dialogue page) are
byte-identical between the two high-memory runs on every revision. The others
show wandering npcs or the camera where the script happened to turn it.

Found on the way:

- **rev-244, rev-245.2, rev-254 — fixed**: while `/ondemand.zip` could not be
  fetched, the booting client asked for it again without a pause (582,594
  requests in one minute on rev-254, with nothing printed); Client-TS waits a
  second. "fix(ondemand): wait a second between attempts to fetch
  /ondemand.zip" on the three branches; the same run then sent 19 requests in
  20 seconds and logged each failure.
- **Not a defect**: a click on a wandering npc sometimes had no effect within
  ten seconds (7 of the 52 npc clicks; the script clicks again). In three of
  the seven the npc had moved and the click was a "Walk here". The other four
  reached the server. Repeated with a trace of both sides on rev-274, such
  clicks had the right npc, the right route and an accepted op; then the npc
  walked on, and the server's chase, which goes in a straight line without
  looking for a way round, stood at the shop counter or a wall with its step
  still pending, so that "I can't reach that!" was not said either. RUN on both
  servers with the server repository's `tools/serverdiff` at the 274 pin, the
  same 60 clicks: one of them stands still for 14 ticks on both, and all 4,029
  packets are identical.
- **Server log only, rev-274**: each logout and each idle on-demand connection
  closed after 30 seconds is logged at error level ("connection read error")
  although nothing is wrong. Reported to the server side, not changed.
- **All revisions — fixed**: fields shared between goroutines without
  synchronization, found by running the same sessions under the race detector;
  the list is in `PORTING.md` §7.6. "fix(client): no unsynchronized fields
  between the client's goroutines" on every branch; the sessions report nothing
  since, and the 15 frames are the same bytes as before.
