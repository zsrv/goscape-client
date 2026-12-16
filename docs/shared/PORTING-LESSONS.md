# Porting Lessons (Java → Go, RuneScape client)

Cross-revision knowledge for porting a RuneScape Java client revision to Go.
This is the durable, repo-owned distillation of what makes these ports correct
and what bites if you translate naively. Read it before starting a new revision.

Companion files: `REFERENCES.md` (pinned upstream commits per revision),
and each revision branch's own `README.md` / `PORTING.md` (revision-specific
conventions and roadmap).

---

## 1. Philosophy

**Faithful 1:1 translation is the default.** Preserve Java function names,
parameter order, control flow, and even oddities (`var7`-style locals). Any Java
line should map to a small, identifiable region of Go so behaviour bugs can be
diff-checked against the reference. Adapt to Go's type system rigorously, but do
**not** refactor opportunistically — no renaming, no extracting helpers, no
"idiomatic" rewrites that would obscure the Java mapping. Idiomatic-Go *style*
lints are deliberately not enforced for this reason.

---

## 2. Porting workflow for a new revision

The Go port of revision N is (Go port of revision N-1) + (the translated Java
delta). That makes it a branch operation:

1. **Branch** `rev-N` from the nearest prior Go revision branch (e.g. `rev-225`).
2. **Diff the primary Java reference across the gap.** Look up the prior
   revision's pinned commit in `REFERENCES.md`, then
   `git -C Client-Java diff <prev-commit>..<new-commit>`. That diff is your work
   list.
3. **Translate each Java change** into the corresponding Go region, applying the
   gotcha rules in §3. The Go branch diff (`git diff rev-(N-1) rev-N`) should
   correspond change-for-change to the Java diff — this is your audit.
4. **Record** the new reference commits in `REFERENCES.md` under `## rev-N`.
5. Each revision branch is self-contained (its own code, tooling, CI). Do **not**
   share code packages across revisions — independent faithful translations.

### When deob lineages diverge (the diff is *not* a clean work list)

Step 2 assumes the two reference commits share a deobfuscation lineage. The
LostCityRS `Client-Java` repo keeps **one branch per game revision** (`225`,
`225-clean`, `244`, `254`, `274`, …), and these are *independent deob efforts*,
not a linear history. When the new revision's branch was deobfuscated by a
different hand (or to a different stage), a raw `prev..new` diff is dominated by
non-behavioural churn and is **useless as a literal work list**. First observed
porting **rev-244** (`225-clean` → `244`): ~42 000 changed lines, of which the
real game-logic delta was a minority. The churn breaks down as:

- **Reassigned `@ObfuscatedName` keys** — the obfuscator hands every class new
  short names per build (`NpcType` `bc`→`gc`). Mechanical, behaviourless.
- **Divergent human deob names + package moves** — `PathingEntity`→`ClientEntity`,
  `Wall`→`Sprite`, `Location`→`QuickGround`, `graphics/Model`→`dash3d/Model`,
  the `dash3d/entity/` and `dash3d/type/` sub-packages flattened.
- **Name *reuse* traps** — 244 renamed `type/Wall`→`Sprite` **and** added a *new,
  unrelated* class also called `Wall`. "244 `Wall`" ≠ "225 `Wall`". Never pair
  classes by name alone across a divergent lineage.

Workflow when this happens:

1. **Recover the real delta** with rename detection and obfuscation filtering:
   `git -C Client-Java diff -M20% -w <prev>..<new>` and ignore `@ObfuscatedName`-only
   hunks. Treat git's low-% rename pairings (and the ADD/DELETE lists) as *hints*
   to verify by reading both trees + the TS client — not as truth.
2. **Pick a naming policy and record it in `REFERENCES.md`.** The rev-244 choice
   was to **adopt the new revision's names/structure** in the Go branch: do a
   mechanical rename/restructure pass *first* (Go realigns to match the new
   primary reference), *then* apply the game-logic delta on top. This keeps the
   Go↔Java mapping 1:1 going forward at the cost of one large up-front rename.
   The alternative (keep the prior names and maintain a mapping table) trades
   rename churn for a permanently skewed Go↔Java diff.

### Same lineage, fresh deob (the diff is *still* not a clean work list)

The benign-looking middle case, first observed porting **rev-245.2**
(`244` → `245.2`): the new branch adopts the *same naming convention* (no
rename/restructure pass needed) but is a **fresh deob with a cleanup pass**,
so the raw diff (~27k lines for 244→245.2) is still ~99% churn. What hides in
it:

- **Method reordering** — 245.2's `Client.java` was wholesale reordered,
  defeating raw line diffing. Pair methods **by name** (verify the name sets
  match 1:1 first; 144 ↔ 144 for 245.2) and compare bodies per pair.
- **Local/param renames *and reorders*** (`move(boolean,int,int)` →
  `move(int x, int z, boolean jump)`) — re-derive argument semantics from
  callee bodies, never from names or positions alone.
- **Wholesale wire-opcode renumbering** — every outbound/inbound/zone opcode
  literal renumbers per build, and new values *collide* with old values of
  *different* messages, so a partial carry-forward mis-routes silently.
  Re-derive **all** opcode tables from the new reference; verify by full
  enumeration, never by diff.
- Compensated pairs (a ctor's parameter semantics swap + its call sites
  swapping to match) are net-neutral but wrong if half-ported — land both
  halves in one commit. The pair can span *distant files*: a menu-action
  renumbering is a producer↔consumer pair (the menu-entry *pusher* writes
  `paramB`/`paramC` that the action *dispatcher* reads), and the rev-254
  port landed one dispatcher-only — inventory Examine crashed until the
  parity audit caught it. When one end of any protocol-like pair changes,
  grep for the other end before committing. The Go port also carries
  *standing* compensated argument-order pairs (`AddChat(int, text, sender)`
  ≡ Java `addChat(sender, int, text)`; `ZonePacket(Packet, int)` ≡ Java
  `zonePacket(int, Packet)`) — net-neutral, but they look like arg-scramble
  bugs to an auditor, so keep them documented.
- **Deltas are not monotonic — a revision can *revert* the prior revision's
  change.** 245.2 made the `@cr1@`/`@cr2@` crown-tag strip mutually
  exclusive (`else if`); 254 reverted it to two independent `if`s. The Go
  port carried the faithful 245.2 shape *with comments citing 245.2's
  `else if`*, which made it read as verified while being wrong for 254.
  Treat undo-hunks as real delta, never as noise, and re-cite per-site
  `// Java:` comments whenever the new revision moves the ground under them.

Distill the real delta into a scope document first (the rev-245.2 method was
a method-paired multi-agent comparison with adversarial verification of every
claimed delta), then execute it as workstreams. Treat the scope doc's claims
as strong hints, not gospel — one of its claims was refuted during execution.

### Seams expire across revisions (re-validate the *other* side)

A documented seam — a transport/storage shim borrowed from a secondary
reference instead of the Java primary — carries a hidden dependency on the
*other side of its contract*, and that side moves with the revision. First
observed at **rev-274**: the OnDemand "modernized" `/ondemand.zip` HTTP shim
(a Client-TS-era convention, served by Engine-TS ≤254) was carried forward
through three ports — and Engine-TS 274 retired the route *and* its packer
for the genuine Java socket protocol. The seam passed every static gate and
the full parity audit (audits verify Go↔Java *within* the seam's declared
boundary; the seam itself is an axiom to them) and died at the first 274
host smoke. Two rules:

- **At each revision bump, re-validate every seam's far side** (engine
  routes, packer outputs, server listeners) against the new engine branch —
  a one-line grep per seam, before the port starts.
- **The host smoke is the only gate that checks cross-system contracts.**
  Budget for at least one smoke→fix→re-smoke loop on transport-adjacent
  revisions.

The mismatch also runs the other way: the **engine may lag the client's own
revision**. Engine-TS 274 `close()`s any ondemand frame with priority > 2 —
which includes the genuine Java 274 keepalive `[0,0,0,10]` that the 274
Client-TS worker also sends. Upstream never noticed because their client
runs a browser file cache that suppresses both the keepalive gate and most
in-game fetches. A faithful client can be *punished* by an unfaithful
server; diagnose with the engine source before "fixing" the client.

---

## 3. Java → Go translation gotchas

Each is a real bug class hit during the rev-225 port. Symbol-first; verify
against the Java source before "fixing" anything a linter flags.

Entries marked **(2026-11 audit)** come from the November 2026 Java-parity
audit of every revision (`PORTING.md` §7; fix tables in
`PARITY-AUDIT-2026-11.md`), which ran the Java instead of
reading it. Each cites one commit as its example: the 7-character number on
the named revision branch, and the subject. The same fix is on the other
branches under the same or a near-identical subject.

### Numeric types & sign
- **`byte` fields → `int8`, not `byte`.** Java `byte` is signed; `int(field)`
  sign-extends. Go `byte` (uint8) zero-extends, silently changing values. Declare
  byte-typed fields as `int8` so promotion matches Java.
- **Type map:** `byte`→`int8`, `short`→`int16`, `int`→`int32`, `long`→`int64`,
  `char`→`uint16` (see the per-revision README translation table).
- **int64-vs-int32 truncation is the dominant latent class — four audits in a
  row** (225, 244, 245.2, 254). Java `int` arithmetic wraps at 32 bits; Go locals
  typed `int` don't. Wrap with `int(int32(expr))` at multiply/accumulate/shift
  sites that can exceed 2^31, or type a cluster of locals `int32` when wraps
  chain through accumulators (Go `int32` arithmetic wraps mod 2^32 exactly like
  Java `int`; sign-extend back with `int(...)` at the hand-off).
- **Where the 32-bit wrap is observable (2026-11 audit).** Four reading
  audits called this class "latent"; run against the Java it changes what is
  drawn, clicked, heard and printed, with ordinary inputs:
    - *projection* — the ground is rotated into view with `int` products, and
      a cutscene camera's height is an unsigned short from the server: from
      32768 units up Java draws and clicks ground from the wrapped value
      (rev-274 `0a1e6e0`, "fix(world): project the ground with 32-bit
      products, as Java does"). The ground click test overflows much sooner —
      a tile a couple of hundred pixels across — and Java then answers
      "outside" for a point that is inside (rev-274 `2e7dbf2`, "fix(world):
      overflow the ground click test like the 32-bit reference");
    - *rotation and bounds* — `Model` squares coordinates and rotates with
      `a*sin + b*cos >> 16`; a sum that wraps negative makes `Math.sqrt` NaN
      and `(int) NaN` is 0. Reached with ordinary models when the camera is
      inside one (rev-274 `cd7f4df`, "fix(model): wrap bounds, scaling and
      projection arithmetic at 32 bits");
    - *slopes* — `(xB - xA << 16) / (yB - yA)` overflows once a triangle edge
      spans 32768 px, and Java draws other spans (rev-274 `0966332`,
      "fix(pix3d): wrap triangle edge slopes and accumulators at 32 bits");
    - *sound samples* — amplitude times modulation passes 2^31 for real
      sound definitions: 40 of the 912 effects of the 274 cache came out
      different (rev-274 `81716af`, "fix(sound): do Tone.generate's sample
      arithmetic in 32 bits");
    - *interface scripts* — `varp * 100 / 46875` wraps before the division
      and totals wrap mod 2^32; Java prints a negative number where Go
      printed "*" (rev-254 `8c8ba1f`, "fix(client): do the interface-script
      arithmetic in 32 bits");
    - *blend sums* — `(rb & 0xFF00FF00) + (g & 0xFF0000) >> 8` is an `int`
      shifted arithmetically, so a blended red of 0x80 or more stores
      0xFFrrggbb. Only the top byte differs and the screen drops it, but it
      is the value the next blend or comparison sees (rev-244 `57cd470`,
      "fix(pix32): sign-extend the alpha blend of transPlot like Java's
      int").
  A multiply of two game quantities is the thing to look for — a count times
  a price (rev-274 `1648333`, "fix(client): wrap the ground-pile value at 32
  bits in SortObjStacks") as much as a coordinate times a sine. Narrow where
  a division, shift, comparison or square root *consumes* the value; the
  sums in between are identical modulo 2^32.
- **`Packet.g4` is signed (2026-11 audit).** Java's `g4()` returns an `int`;
  the Go `G4` returned 0..2^32-1 on every branch until the audit, and
  callers narrowed case by case — or did not. Cache CRCs are where it bites,
  because a CRC with the top bit set is ordinary: 2406 of the 4856 on-demand
  files listed in the 244 cache have one. On rev-244 none of those ever
  validated from the cache — each was fetched again — and a boot archive was
  requested as `title3310658013` where Java asks for `title-984309283`
  (rev-244 `da64159`, "fix(io): g4 returns a signed int, so cached files
  with a top-bit CRC validate"). `G4` itself now narrows to `int32`; do not
  wrap its callers again.
- **`(int)` of a `double` saturates, and NaN becomes 0 (2026-11 audit).** Go's
  `int(float64)` is implementation-defined for NaN and out-of-range values
  (`math.MinInt64` on amd64, 0 on arm64 and wasm). A projectile launched at
  its own tile divides 0 by 0; Java files its sprite under tile (0, 0), Go
  filed it nowhere (rev-274 `c7c1971`, "fix(client): cast projectile
  coordinates the way Java's (int) does"). Use a helper that follows JLS
  5.1.3 wherever the operand can be NaN or huge.

### Operators & precedence
- **Operator precedence differs.** Java vs Go disagree on shift-vs-`&` and
  additive-vs-bitwise grouping. Bare-translating `a & b << c` or `a + b | c` can
  silently misgroup. Add explicit parens to match Java's evaluation order.
- **Shift-count masking.** Java implicitly masks shift counts (& 31 / & 63); Go
  panics on negative or oversized counts. Port `y >> (x >> N)` patterns by adding
  `& 0x1F` to the inner shift. (Caused a live `TextureRaster` crash.)
- **Boolean `|=` / `&=` are bitwise (unconditional) in Java.** Go has no boolean
  `|=`. Naively writing `x = x || rhs()` short-circuits and drops `rhs()`'s side
  effects. Port as `if rhs() { x = true }`, evaluating `rhs()` unconditionally.

### null / nil & casts
- **`== null` ↔ `== nil`: keep the polarity.** Flipping to `!= nil` compiles
  cleanly and is a silent logic inversion. (Caused the DrawInterface blank bug.)
- **Java's `null` is not `""` (2026-11 audit).** A Go string cannot be null,
  and the port used "" for it. Two things break. *Concatenation:* Java turns
  a null operand into the text "null", so an obj, loc or npc without a name
  reads "Examine @cya@null" and "It's a null." in the Java client and ended
  at the colour tag in Go — 1812 locs and 11 objs of the 274 cache have a
  null name (rev-274 `74338d2`, "fix(config): an unset obj/loc/npc name
  concatenates as "null""). *Presence tests:* `x != null` is true for an
  empty string, so an empty chat line is a line and an empty player option
  is a menu entry. Hold the text "null" (so every concatenation is right
  untouched) plus a `…Null` / `…Set` flag for the tests; a sweep of every
  `String` field the client null-tests or concatenates is worth doing once
  per revision.
- **Hoisted subtype casts.** Java's parent-typed reference with inline child
  casts must NOT become a hoisted `v.(*Child)` at the top; scope the type
  assertion to the branch where the concrete type is actually known.

### Strings & chars
- **`s + (char) i` → `s + string(rune(i))`**, never `strconv.Itoa(i)` (which
  yields `"97"` not `"a"`).
- **`String.length`/`charAt`/`substring` are UTF-16 code-unit based; Go
  `len(s)`/`s[i]` are byte-based.** Identical for ASCII; diverges on non-ASCII.
  Most parsed strings here are ASCII (filenames, config codes) so byte indexing
  is safe — but verify per site. **(2026-11 audit)** "Mostly ASCII" was the
  miss: the login screen's charset admits '£', and with `len()` and byte
  slicing a backspace after it left a lone 0xC2 byte in the field (rev-274
  `8f4aeef`, "fix(client): count chars, not bytes, in the login form key
  loop"). The same applies outward: `pjstr` and `String.getBytes()` write one
  byte per *char*, not UTF-8.
- **`String.toUpperCase` has special cases (2026-11 audit).** Java applies
  the full Unicode case mapping: 'ß' becomes the two characters "SS".
  `strings.ToUpper` maps rune to rune and leaves it, so a name hash that
  folds `toUpperCase()` differs — `hashCode("ß")` was 191 instead of 3162.
  Of every BMP character 109 upper- or lower-case differently in the two
  libraries; 'ß' is the only one below U+0100, which is all a packet string
  can hold (rev-274 `8ea4f80`, "fix(jstring): upper-case 'ß' to "SS" in
  HashCode, as Java does").

### Control flow & loops
- **Java for-loops that mutate the index** (`for (i=…; …; …) { … i += k; }`) must
  port to a C-style Go `for`, never `for i := range n` — the range form silently
  drops the mutation.
- **In-line increment side effects** (`a[i++]` inside a larger expression)
  evaluate differently; split them out explicitly.

### Concurrency
- **`synchronized` is a real hazard, not boilerplate.** Audit each against the
  actual goroutine layout. Many were defensive and need no lock here; some guard
  genuine cross-goroutine state (e.g. the MIDI loader handoff → `sync.Mutex`).
- **`Thread.start` + flag-based `Runnable.run` dispatch races in Go.** `go x.Run()`
  is async, so dispatch flags can mutate between the `go` and the goroutine
  actually starting. Call the target method directly. (Caused a boot crash.)
- **`InputStream.available()` ≠ `bufio.Reader.Buffered()`.** Java reports
  OS-buffered bytes; `bufio` is lazy and returns 0 until a read fills it. A naive
  port reads 0 forever. (The `clientstream` package's eager reader goroutine +
  ring buffer is the established solution — reuse it for any socket that needs
  Java `available()` semantics.)
- **Worker-thread cycle counters encode wall-clock.** A Java worker loop's
  thresholds (rev-274 OnDemand: resend > 50, keepalive > 500, teardown > 750
  cycles) mean seconds only via the worker's `Thread.sleep(20)`. When the
  worker is merged into a frame-driven Go loop, the in-game tick supplies the
  cadence — but every *busy-wait* loop that Java merely polled (boot wait
  loops with `sleep(100)`) becomes load-bearing pacing: a bare Go loop spins
  the 750-cycle teardown in microseconds and churns connections forever. Port
  the worker's sleep into the merged loop. **(2026-11 audit)** "The in-game
  tick supplies the cadence" holds only while the worker's own sleep equals
  the frame: the 274 worker sleeps 50 ms, not 20, when no priority is
  pending and a cache is open, so with one pass per frame the resend and the
  teardown fired 2.5 times sooner than in Java (rev-274 `e639a24`,
  "fix(ondemand): pass every 50 ms, not every frame, while the cache is
  idle"). Read which sleep each state of the loop takes, and run the real
  worker thread against a silent server to get the timings.
- **Java unchecked exceptions are thread-scoped; Go panics are
  process-scoped.** A malformed server response that throws AIOOBE out of a
  Java worker thread kills only that thread (it escapes the worker's
  IOException catch); the equivalent Go slice-bounds overflow kills the whole
  client. At sites where Java can throw past its own catch, add an explicit
  bounds guard that routes to the IOException-equivalent failure path
  (rev-274: a part-size mismatch became a connection teardown instead of a
  crash). Same family as the shift-count masking entry in §3 Operators —
  review ports by asking "where does Go *panic* where Java merely corrupts
  or loses a thread?"
- **An empty `catch (Exception) {}` around a thread's loop is load-bearing
  (2026-11 audit).** The first port deleted these as vestigial ("Go panics
  propagate"). In Java the exception ends that thread, or that build, and
  the client carries on; a goroutine without a `recover` ends the process.
  The title-screen flame loop is one: with its buffers missing Java prints
  nothing and leaves `flameThread=false`, Go died with "index out of range"
  (rev-274 `43a9bd7`, "fix(client): a failure in the flame loop stops the
  flames, not the client"). The scene build is another, and there the catch
  is how the client survives bad map data. Split the Go function at the
  Java `try` boundary, `recover` in the inner half, and log what was
  swallowed — Java is silent, but a port bug must stay visible.

### Floating point and library behaviour (2026-11 audit)
- **Fused multiply-add changes results.** Java rounds every product before
  it is added. The Go spec lets the compiler fuse `x*y + z` into one FMA,
  and it does on arm64 and on amd64 built with `GOAMD64=v3` (not on plain
  amd64 or wasm) — so a build flag changes game output. In the sound
  filter a fused coefficient differed in its last place and 14 of the 912
  effects of the 274 cache got other WAV bytes (rev-274 `ef5898d`,
  "fix(sound): stop the compiler fusing Filter's float multiply-adds"). Keep
  the multiply and the add apart with an explicit conversion,
  `float64(x*y) + z`, which the spec defines as a fusion barrier; check
  with `go build -gcflags=-S` that no `FMADD` / `VFMADD` is left (products by
  a power of two are exact and may stay), and run the float tests under
  `GOAMD64=v3` as well as the default.
- **Operand order is part of the translation.** Floating-point addition is
  not associative: `(r*A + s) - axis` and `(r*A - axis) + s` truncate to
  different ints on a rounding boundary. The same expression is written in
  different orders at different revisions, so check it per pin (rev-274
  `11b90d4`, "fix(client): add the camera-shake terms in Java's order,
  unfused").
- **`Math.tan` and the other libm functions are not bit-reproducible.**
  `Math.tan` is specified to 1 ulp; Go's `math.Tan` is another
  implementation and differs by one ulp from JDK 25 for 78 of the 256
  possible projectile launch angles (Java's own `StrictMath.tan` differs
  from `Math.tan` for 7). No conversion fixes that; mark the site
  `DEVIATION` and have the test skip the affected inputs rather than pin
  one library's bits (rev-274 `3f0a457`, "docs(entity): mark the
  projectile's Math.tan as not bit-reproducible").
- **`java.util.Random` is a specified sequence.** Where the client *seeds* a
  generator the output is deterministic and visible: the tooltip text takes
  its alpha and per-glyph jitter from a `java.util.Random` reseeded on every
  call. `math/rand` with the same seed is an unrelated sequence; port the
  48-bit LCG (rev-225 `02b392b`, "fix(pixfont): draw the tooltip jitter from
  java.util.Random's sequence"). Where the Java draws from unseeded
  `Math.random()` there is no sequence to match; the harnesses lift such
  code without the random term, or pin it.
- **AWT `drawRect(x, y, w, h)` covers w+1 by h+1 pixels.** The right and
  bottom edges are drawn at `x + w` and `y + h`. The client's own
  `Pix2D.drawRect` covers exactly w by h, so a call that goes to
  `java.awt.Graphics` in Java cannot be ported as the same numbers to the
  port's rasteriser: the boot progress bar's outline was one pixel short on
  two sides (rev-274 `d51be17`, "fix(client): the boot progress bar's
  outline is 305 by 35 pixels").

### Static shared objects (2026-11 audit)
Java statics and field initialisers carry state from one use to the next;
a port that gives each user a fresh zeroed object loses it.
- **The temp model's pick flag.** Every animated npc and player is built
  into one static `Model`; `set()` copies the geometry but never assigns the
  bounding-box pick flag, and nothing clears it. So after the first player
  is built, every npc of any size is clicked by its screen box instead of by
  triangle. It is a reference bug, and it decides where a large npc can be
  clicked; the port's per-entity models had the flag false (rev-274
  `c872b21`, "fix(model): keep useAABBMouseCheck on the shared temp model").
- **A field initialiser is a default.** `ModelSource.minY = 1000` is
  inherited by every `Model` until its bounds are computed, and survives on
  an entity from one frame's draw to the next frame's occlusion test. The
  Go zero value is 0, and a value cached on a per-frame scene node starts
  over every frame: entities were never occlusion-culled (rev-274
  `7e14288`, "fix(world): keep ModelSource.minY on the source, not on the
  scene node").

### Rendering (host-shell / `platform` seam specifics)
The renderer is toolkit-neutral behind the `platform.Backend` seam (GLFW+go-gl
native, syscall/js+WebGL browser) — there is **no Gio** and no retained op list;
drawing is immediate-mode (one textured-quad `Blit` per `PixMap`, mirroring Java
`Graphics.drawImage` / TS `putImageData`). The earlier "Gio" framing of these
lessons is obsolete, but the invariants survived the rewrite:
- **Don't gate the blit on the AWT retained-back-buffer flag.** Java
  `if (redraw) { …; pixmap.draw() }` gates *both* repaint and blit. Here the
  `Blit` must re-issue **every** frame; only the CPU pixel repaint **and** its
  GPU upload (`UploadTexture`) are gated — by a content hash (`hashPixels`), not
  the Java redraw flag. See `pixmap.PixMap.Draw`.
- **Re-upload in place; never re-create the texture per frame.** The texture is
  allocated once (`NewTexture`) and refreshed via `glTexSubImage2D` /
  `texSubImage2D` (`UploadTexture`). Re-creating it each upload leaks GPU memory
  in the browser — this was the wasm leak fix. For pixmaps that change almost
  every frame (the 3D viewport) set `AlwaysUpload` to skip the whole-buffer hash;
  in-place upload means unconditional upload is safe.
- **Stage into a reusable `*image.RGBA`.** Pack `0x00RRGGBB` Java pixels into one
  caller-owned RGBA buffer (one wide big-endian store per pixel) to avoid a
  per-frame allocation. Java's `DirectColorModel` has no alpha mask, so every
  pixel is opaque and premultiplied RGBA equals straight NRGBA byte-for-byte.
- **Scene insertion: check WHO Java passes — entity or baked Model.** Java
  inserts some scene nodes as *entities* (`ModelSource` — the model is
  re-resolved every frame via `getTempModel`, tolerant of on-demand asset
  latency: rev-274 `showObject` passes the `ClientObj`s themselves) and others
  as eagerly-baked `Model`s (static locs in `World.addLoc`). Porting an
  entity-passing site as an eager bake freezes whatever the resolver returned
  at insert time — nil for a not-yet-faulted model — and nothing re-renders
  when the asset arrives (rev-274: NPC drops showed on the minimap but not on
  the ground until relog). The bug class is *masked* under bulk/boot-loaded
  asset regimes and only manifests once assets gain real arrival latency.
  Mind Go's typed-nil interface trap when passing possibly-nil entity
  pointers (`ObjSourceOf`/`ModelSourceOf` normalize to a genuine nil).

### Things intentionally NOT ported
- **Deobfuscation artifacts** — empty placeholder classes, dead-write fields —
  are intentionally skipped. Mark the site `// Java: … Intentionally not ported`.
- **Applet API / `signlink.mainapp` checks** — the Go client is always
  standalone; these collapse to the non-applet branch.
- **The signlink *consumer* half** (MIDI/Wave readers) lived in the signed-applet
  wrapper process and was never in the LostCityRS Java repo. It was supplied
  Go-native (see the `audio` package). Cross-check the TS client to tell a
  "wrapper-side gap" from a genuine dead field.

---

## 4. Comment & reference conventions

- **Reference the Java by symbol, optionally with line numbers as a hint:**
  `// Java: Client.drawProgress (deob/client.java:6256)`. The **symbol** is the
  durable anchor; **line numbers are ephemeral** — they drift from unrelated
  edits within a file (observed: a one-line import addition shifted a reference
  by one) and are near-useless across revisions. Fix the line number when you
  touch the code; don't invest in keeping them precise.
- **No per-comment revision tags.** The branch *is* the revision context, and
  `REFERENCES.md` pins the exact Java commit — together they make every bare
  `// Java:` comment unambiguous without tagging hundreds of sites.
- **Cite-integrity across a rename gap (rev-274 "CITE-INTEGRITY"):** a
  `// Java:` comment cites names *as they exist at the cited pin*. Where the
  Java symbol was renamed between the prior and current revision, use a
  dual-form header at the declaration (`Java 274 loop(); was cycle() in
  ≤254`) so the comment stays greppable from both references; never let a
  comment pair the *new* name with the *old* pin or vice versa (one such
  mismatch survived to review in the 274 port).
- **Renaming:** local vars and nondescript Java function names *may* be renamed,
  but every rename needs a `// Java: <original-name> (file:lines)` comment.

---

## 5. Verification

- **Check the Java source before "fixing" a gopls/staticcheck diagnostic.**
  Bug-for-bug fidelity is the stance; many diagnostics flag intentional fidelity.
- **Formatting:** plain `gofmt` (not `gofmt -s`) — `-s` simplifications rewrite
  constructs that mirror Java. British spellings in faithful `System.out.println`
  ports (`"unrecognised"`, `"RANDOMISED"`) are intentional; don't let a spell
  linter "fix" them.
- **Gates:** `go build ./...`, `go vet ./...`, `go test -race ./...`, and
  `golangci-lint` (the `standard` set). The race detector matters — the
  AWT-EDT/game-thread split ports to goroutines. Lint policy: fix findings in
  *new* code, but a faithful port that trips a lint keeps a per-line
  `//nolint:<linter>` with a `// Java:` reference rather than being rewritten.
- The GLFW window needs a display, the rest of the client does not: the smoke
  test against a live server runs headless with `cmd/smoke` (below).
- **(2026-11 audit)** Floating-point code needs a second build: run its
  tests with `GOAMD64=v3` as well as the default. The fused-multiply tests
  pass on plain amd64 with or without the fix and fail only there (§3
  "Floating point and library behaviour").

### Run the reference, don't only read it (2026-11 audit)

Every revision had passed the full reading audit described below. In
November 2026 the Java was *run* beside the Go on every branch (`PORTING.md`
§7, `PARITY-AUDIT-2026-11.md`; harnesses under `tools/javaref/` on each
revision branch) and each branch took 35 to 51 further `fix` / `feat` commits.
What that taught:

- **A harness that runs the unmodified Java class finds what reading does
  not.** Compile the reference classes untouched, drive them from a small
  Java program, and make the Go test take its expected values from that
  output. From the commit messages on rev-274:
    - *sound* — a comment in the Go file asserted that no real input reaches
      2^31. Run over the cache, 40 of its 912 sound effects (49 tones) came
      out different, and 1287 of 7906 result lines of 900 generated tracks
      (`81716af`, "fix(sound): do Tone.generate's sample arithmetic in 32
      bits");
    - *triangles* — 2.2 million generated triangles in six coordinate tiers:
      the three tiers below 32768 px matched, 19–27 % of the three above
      differed (`0966332`, "fix(pix3d): wrap triangle edge slopes and
      accumulators at 32 bits");
    - *models* — 315 of 12000 generated pipelines differed: 235 first in the
      bounds, 53 in scaling, 27 in the render (`cd7f4df`, "fix(model): wrap
      bounds, scaling and projection arithmetic at 32 bits");
    - *scenes* — 40 of 859 rendered frames differed because entities were
      never occlusion-culled (`7e14288`, "fix(world): keep ModelSource.minY
      on the source, not on the scene node"), and 4 of 859 reported another
      clicked tile.
- **Generated inputs and the real cache find different things; use both.**
  The whole cache found the sound wrap (above) and a wrong default: with a
  model's `minY` starting at 0 instead of Java's 1000, 5,083 of the 23,244
  lines of the icon-and-model dump differ (rev-274 `088164a`, "test(config):
  compare every icon and built model of the cache with Java"). But the cache
  cannot show what it does not contain: all 28,380 definitions of the 274
  cache decoded field for field equal, while 36,000 generated opcode streams
  and 4,000 generated components showed the unsigned read in 140 objs and
  1,173 components (rev-274 `bb86bb6`, "fix(config): decode obj cost and
  component colours as signed g4"). A whole-cache run that agrees is still
  worth keeping: every map square built and drawn (644 builds, 1932 frames
  at 274) is the strongest statement the audit makes about the scene code.
- **An "extreme input" run must reach the range where the wrap starts.**
  The first far-camera run on rev-274 put the camera up to 40000 units above
  30 scenes and found nothing (`e1dfd0b`, "test(world): replay World with
  the camera far above the scene") — its predecessor had *argued*, without
  running, that the arithmetic could not overflow. The product wraps from
  32768 units up and most frames that high are blank. With the camera drawn
  from 1400–65535 and 3000 scenes, 44 frames differed, at heights from
  34,891 to 64,779 (`0a1e6e0`, "fix(world): project the ground with 32-bit
  products, as Java does"). Derive the range from the type of the input (an
  unsigned short from the server), not from what play usually sends, and
  count how many cases actually land in it.
- **Prove the comparison can fail.** Break the Go side on purpose and count
  what then differs: on the map-build harness a wrong hue clamp made 490
  lines differ and a tile-projection shift 1388 frames (rev-274 `3a5da09`,
  "test(world): replay the Java map build over every map square of the
  cache"). The mutations that change nothing show what the generated inputs
  do not reach — on rev-225 three of them, since covered by reading only
  (`ef9d60e`, "test(world3d): replay the Java scene graph, draw order and
  clicks").
- **Make the run deterministic and pin what the client randomises.** The
  harnesses draw from one small xorshift generator that the Go tests
  re-implement, and the map run recomputes each floor colour without its
  jitter and puts every animated loc back on frame 0, so that the values
  those feed are still compared.
- **Say RUN or READ for every claim.** The commit messages do, and the
  remaining READ-only items are listed in `PORTING.md` §7.6. A comment that
  says "equivalent", "cannot overflow" or "by design" is a claim of the
  second kind until someone has run it.
- **Carry a finding to every revision, and diff the branches.** Most
  findings held on all five branches. Comparing the branches' narrowing
  sites also showed fixes that an earlier pass had put on rev-274 alone:
  the rotation products of the model, for one, were still 64-bit on the
  four older branches (rev-254 `482c377`, "fix(model): wrap the rotation
  products of animate2 and rotateXAxis at 32 bits").

### The smoke test, without a window (2026-12)

`cmd/smoke` on every revision branch plays a whole session with the real
client — new account, tabs, walking, a dialogue, a shop, chat, drop / take, a
fight, log out and in — behind a `platform.Backend` that has no window. Run it
after every fix series; it takes about 80 seconds.

    go build -o smoke ./cmd/smoke
    mkdir run && cd run            # empty: the disk cache is created here
    ../smoke -user <new account> -out frames/ \
        -world-host 127.0.0.1 -world-port 43594 \
        -ondemand-server http://127.0.0.1:8080

- **The server** is goscape of the same revision with `target: all`,
  `world.node_debug: true` (the script uses `::` cheats to leave the tutorial
  and to move), `login.auto_register: true` and the `ondemand` module on. The
  quickest valid cache for it is the one `tools/serverdiff/setup.sh` of the
  server repository builds (`gocache/`). On 244, 245.2 and 254 put the
  reference's `data/pack/ondemand.zip` under the server's working directory as
  well: the client waits at the boot screen for as long as it is missing.
  `ondemand.public_dir` should hold the sound font.
- **The disk cache** goes to the first writable candidate of `FindCacheDir`,
  which is `/tmp/.file_store_32` before the working directory. Remove it, or
  the client does not load everything from the server.
- **The result** is the exit status (0: every step passed and nothing
  unexpected happened; 3: the client's loop stopped) and the `SMOKE` lines;
  read the server's log for the same minutes too. A sandbox that gives each
  command its own network needs server and client in one command.
- **What can be compared**: two runs give byte-identical frames of the title
  box and the side tabs. The 3D view differs with the wandering npcs, so look
  at those frames.
- **Run it once with `-low-mem`**, which takes other paths through `Load` and
  the scene build.
- **Run it once built with `-race`** (`go build -race`, and `-stall 400s`:
  loading counts as a stall and is slow when instrumented). It must report
  nothing. "Java shares this field without `volatile`" is no reason to keep a
  race: Java defines what such a program does, Go does not. Use an atomic for a
  flag; for a value the draw code reads everywhere, let its one writer publish
  an atomic copy for the other goroutine (`SharedLoopCycle`). One session finds
  only the races it happens to hit, so then read what else those goroutines
  touch.
- **What it does not cover**: the GLFW and WebGL backends and audible sound. A
  human still has to look at a window before a release.
- It found what neither audit could: a client asking for a missing file ten
  thousand times a second at boot (rev-254, "fix(ondemand): wait a second
  between attempts to fetch /ondemand.zip"). Class harnesses do not show how
  loops and servers interact.

### The full parity audit (one per revision port — a standard phase, not an extra)

All five completed ports ended with an exhaustive line-by-line audit of the Go
branch against the pinned Java reference (rev-225: `PARITY-AUDIT-2026-05-28.md`,
rev-244: `PARITY-AUDIT-2026-06-03.md`, rev-245.2: `PARITY-AUDIT-2026-06-04.md`,
rev-254: `PARITY-AUDIT-2026-06-05.md`, rev-274: `PARITY-AUDIT-2026-06-06.md`,
each at its rev branch root), and every
one found real bugs that had survived every gate **and** (where one had run)
smoke testing — 14 bugs (225) vs 11 blockers + 62 bugs (244) vs 1 blocker +
6 bugs + 22 latent (245.2) vs 2 blockers + 3 bugs + 13 latent (254) vs
0 blockers + 1 bug + 7 latent (274). The 4–5×
jump at 244 is the divergent deob lineage (§2): rename churn multiplies the
miss rate, so the dirtier the diff, the more the audit pays. The 245.2 numbers
show the floor is NOT zero even for a clean same-lineage delta port whose base
was audited the day before: its one blocker (a dropped bounds guard, panic
reachable only via server-driven cutscene coords) could not have been caught
by any smoke test — only full coverage finds the crash that needs unusual
server input. Most 245.2 bugs were in code the delta *touched or sat adjacent
to* (stale rev-225 constants, an if/else-if chain flattened during an earlier
translation), i.e. full-coverage re-walks also catch what earlier audits
missed. 254's two blockers were both *delta-execution* slips rather than
Java→Go semantics: a renumbering applied to the action dispatcher but not the
menu-entry pusher (§2 compensated pairs), and an opcode payload read left
unsigned (`g2`) where 254 changed it to signed (`g2b`) with a new `== -1`
reset branch — the audit catches half-applied workstreams, not just
translation gotchas.

**When.** After the logic delta has fully landed; ideally after the first host
smoke test passes (245.2 and 254 ran audit-then-smoke instead, with the single
smoke run validating both the port and the fix pass — workable, but order
fixes before smoke either way). The smoke test proves the happy path boots;
the audit catches the mistranslations that don't crash the login path.

**Method** (copy the structure of the prior audit docs):

1. **Forward coverage — every Java file, no sampling.** One audit unit per Java
   file at the pinned reference commit; chunk big files by declaration-line
   windows (244: `Client.java` ×13, `Pix3D`/`World3D`/`Model` ×3, the rest
   singly or bundled). Walk every method statement by statement against its Go
   counterpart.
2. **Per-statement checklist** — the recurring miss classes: packet read
   widths; operator grouping (Java vs Go precedence, §3); branch polarity
   (`== null`/`!= nil` flips); loop bounds and direction; argument semantics
   traced through *callee bodies* (deob parameter names lie — the "arg
   scramble"); 32-bit wrap, sign-extension, and shift-mask semantics;
   side-effect ordering. Do not trust comments — re-verify every "equivalent
   because…" claim against the cited code.
3. **Adversarial verification.** Route every blocker/bug/latent finding to an
   independent skeptic primed with the known false-positive classes: deob arg
   scramble, cross-lineage name *inversions* (Java-244 `Model.minY` ≡ Go
   `Model.MaxY`), restructured-but-equivalent control flow,
   behaviour-lives-elsewhere, and documented seams. In the 244 run this killed
   4 of 136 findings before they could burn fix time.
4. **Reverse coverage.** Classify every Go file: each must be either the port
   of a Java file or a seam-justified Go original (platform / transport /
   storage / audio backend / profiling / build tooling). Zero unexplained
   files.
5. **Severity triage**, one bucket per finding: **Blocker** (crash, protocol or
   cache-format desync) → **Bug** (wrong behaviour or rendering) → **Latent**
   (edge-value / not-yet-reachable) → Cosmetic → Deferred (explicitly
   unimplemented; consolidate into a ledger) → Intentional (documented
   deviations). Fix in that order — any blocker can desync the session.

**Fix pass.** Group the confirmed findings; one gate-green commit per group
(build / vet / `test -race` / gofmt / golangci-lint). Then **re-run the host
smoke test** — the fix pass is itself a port change (244: 16 commits
`7b2d63e`..`7e9b28e`, post-fix smoke green same day).

**The audit doc is a snapshot, not a tracker.** Commit it as
`PARITY-AUDIT-<date>.md` at the rev branch root and don't edit findings
afterwards; the fix pass lands *on top of it*, so its deferred ledger goes
stale immediately. Keep live status in resume notes / a fix tracker, and never
re-fix from the audit doc without checking HEAD first — the 244 close-out
caught a ledger item still marked "deferred" that had in fact already landed.

**Scale honestly.** The 244 audit ran as a single multi-agent workflow
(50 units / 683 Java methods walked / every finding adversarially verified);
245.2's was 54 units / 674 methods / 89 agents, 254's was 50 units /
805 methods / 72 agents, and 274's was 53 units / ~967 methods / 65 agents,
all the same shape.
The *method* — full coverage, per-statement checks, skeptic pass, reverse
coverage — is the requirement; the tooling that delivers it is not.

**Multi-agent audit ops lessons (274).** Two failure modes the method itself
can't catch:
- **Schema-valid-but-degenerate agent output exists.** One 274 audit agent
  returned a well-formed result whose findings were vacuous, and another
  silently read its work assignment 1-based (`chunks[7]`), duplicating a
  neighbour's unit while reporting its own as covered. Completeness
  checklists pass both. The countermeasures: spot-read every unit's actual
  findings (counts lie), and cross-check per-unit method counts against an
  independently derived ground-truth table; assign corrective re-runs by
  explicit line ranges, never by index.
- **Rate-limited agent waves: resume with the UNCHANGED script first.** A
  wave that dies to API rate limiting re-runs cleanly from the journal if
  the script is byte-identical; editing it first invalidates the cache and
  re-runs everything. Retry-unchanged, then edit.
