# PORTING.md

A living roadmap for the Java → Go port of the RuneScape 2 (rev #225) client.

This document tracks **what is incomplete** in the port and the **order in
which the remaining work should be tackled**. It is updated as work lands.
Cross-reference with `README.md` (translation conventions) and `CLAUDE.md`
(architecture overview). §7 is a record rather than a roadmap: the November
2026 audit that compared every revision's Go with its Java by running both.

## 1. References

`$HOME/...` paths below are local checkout locations; the public upstreams (with
per-revision branch/commit pins) are listed in [`REFERENCES.md`](REFERENCES.md).

| Repo | Upstream · local checkout | Role |
|---|---|---|
| Java client | <https://github.com/LostCityRS/Client-Java> · `$HOME/Code/github.com/LostCityRS/Client-Java` (branch `225-clean`) | **Authoritative source** for translation. Every Go change should map to a Java function. |
| TypeScript client | <https://github.com/LostCityRS/Client-TS> · `$HOME/Code/github.com/LostCityRS/Client-TS` | Secondary cross-check for ambiguous Java → Go translations. |
| Go server | <https://github.com/zsrv/goscape> · `$HOME/Code/github.com/zsrv/goscape` | **Reference only**, no code reuse. Useful as a third source of truth for the wire protocol (it is the server side of `ClientStream`). |

## 2. Porting Philosophy

These rules govern how to decide between "faithful translation" and "idiomatic
Go" when they conflict:

1. **Faithful 1:1 translation is the default.** Preserve Java function names,
   parameter order, control flow, and even apparent oddities (e.g. `var7` style
   locals translated to `var7` in Go). The goal is that any Java line should
   map to a small, identifiable region of Go code so behavior bugs can be
   diff-checked against the reference.
2. **Adapt to Go's type system rigorously.** Apply the conversions documented
   in `README.md` and `CLAUDE.md` (`byte → int8`, etc.). Use parentheses where
   Java/Go operator precedence differs.
3. **Replace Java idioms with Go equivalents only when there is no other
   option:**
    - `synchronized` blocks → `sync.Mutex` only where state is actually shared
      across goroutines. Many `synchronized` methods in Java existed for
      defensive reasons that don't apply here. Annotate the choice with a
      comment referencing the Java source.
    - `Thread.start` / `Runnable` → `go func()` goroutine. Where Java does
      `shell.startThread(this, 2)` the Go side calls the equivalent run-loop
      method in a goroutine directly.
    - `try/catch` → idiomatic Go error handling, but only at boundaries where
      the Java code actually relies on the exception flow. Many translated
      `// TODO: try/catch` markers are vestigial and can be deleted with a
      one-line comment explaining why.
    - `Applet` API and `signlink.mainapp` checks → no-op, since the Go client
      is always a standalone binary.
4. **Don't refactor opportunistically.** No renaming, no extracting helpers,
   no replacing `Packet` with a more idiomatic buffer, no folding global
   `var` blocks into structs. Faithful structure is more valuable than
   incremental cleanliness while the port is still in progress.
5. **No code reuse from `goscape` (server).** Read it for protocol cross-checks,
   but do not import or copy. The server is a clean-sheet rewrite with a
   different architecture; mixing them now would obscure the Java mapping and
   couple two repositories that should evolve independently.

When in doubt, write the literal translation and leave a `// TODO: verify`
comment.

## 3. Build & Test

Per `CLAUDE.local.md`, all Go commands run with explicit temp dirs:

```bash
TMPDIR=/tmp/claude-1000 GOCACHE=/tmp/claude-1000/go-cache go build ./...
TMPDIR=/tmp/claude-1000 GOCACHE=/tmp/claude-1000/go-cache go test ./...
```

Git commits use `git commit --no-gpg-sign` (per global `CLAUDE.md`), and
because the GPG agent is sandboxed read-only, commits often have to be made
from a terminal outside Claude Code.

## 4. Gap Inventory

Severity legend:
- **🔴 blocker** — prevents a core gameplay flow (connecting, logging in,
  rendering the world).
- **🟡 important** — degrades a feature or correctness but the game can still
  reach a playable state without it.
- **⚪ cosmetic** — applet-only code, dead code, error-reporting niceties, or
  pure verification-style TODOs left over from the translation pass.

> **Architecture note (updated 2026-06-02) — two refactors postdate most of the
> completed (struck-through) items in §4 and §5.** Those items faithfully record
> *how the work was done at the time*; they are kept as an audit trail, but the
> mechanisms they describe have since been replaced. Current reality:
>
> 1. **Windowing/rendering — Gio removed (commit `56d8b31`, 2026-05-25).** The
>    client no longer uses Gio. Every reference below to `gioui.org/app`,
>    `app.Window`, `app.Main()`, `FrameEvent`, the `Ops` op-list, `c.Ops`,
>    `OpsMu`/`DrawMu`, `event.Op`, or `e.Source.Event(...)` is **historical**.
>    Rendering now goes through the `platform` seam (see `CLAUDE.md`): native =
>    GLFW + go-gl, browser = syscall/js + WebGL. `pixmap.PixMap.Draw(x, y)` blits
>    via the active `platform` backend's texture upload, on the loop goroutine;
>    out-of-band repaints go through `Client.present(draw func())`
>    (`gameshell.go`). `OpsMu` is gone — the only surviving lock from that area is
>    `Client.flameMu` (`client.go:154`), which guards the `ImageTitle0/1`
>    title-flame buffers between the `RunFlames` writer goroutine and the
>    render-loop readers. So §4.4 and Phase 2's input/pixmap descriptions reflect
>    a since-deleted backend; the *behavior* they ported (event draining,
>    per-frame blit, flame-buffer locking) survives, only the Gio plumbing changed.
> 2. **Client invocation — positional args → named flags (merged to `rev-225` at
>    `339d3ab`, 2026-06-01).** Any "optional Nth positional arg" wording below —
>    notably the `host` arg in Phase 1 step 8 — is superseded by five named flags:
>    `-node-id`, `-mem`, `-world-type`, `-world-server [tcp|ws|wss]://host:port`,
>    and `-ondemand-server [http|https]://host:port`. `clientextras.Host` still
>    exists, now alongside `clientextras.WorldPort`, `OndemandBaseURL`, `WSPath`,
>    and `Transport`. `parseHostArg`/`hostarg.go` were deleted in favour of
>    `parseWorldServer`/`parseOndemandServer`. Design:
>    `docs/superpowers/specs/2026-06-01-cli-flags-design.md`.

### 4.1 Whole files / packages missing

| Java source | Expected Go location | Severity | Notes |
|---|---|---|---|
| ~~`jagex2/io/ClientStream.java` (182 lines)~~ | ~~`pkg/jagex2/io/clientstream/clientstream.go`~~ | ~~🔴~~ | ~~TCP socket wrapper with buffered writer goroutine. Required by login and every in-game packet. See §5.1.~~ **Ported 2026-05-21.** |
| ~~`jagex2/datastruct/HashTable.java` (47 lines)~~ | ~~`pkg/jagex2/datastruct/hashtable/hashtable.go`~~ | ~~🟡~~ | ~~Hash bucket used by several config/entity systems. Currently unported; absence may be masked by callers that haven't been ported either.~~ **Ported 2026-05-21** in `e616bf8`. Faithful port + `Linkable` struct + 7 tests. Caller audit: the only Java call site is `LruCache.java:15`; the Go `LruCache` already uses the built-in `map[int64]T`, so the new package is currently unused — kept for completeness and any future literal-port callers. |
| ~~`sign/signlink.java` `opensocket` (lines 279–291)~~ | ~~`pkg/sign/signlink/signlink.go` (in `Run()` loop + new `OpenSocket` func)~~ | ~~🔴~~ | ~~Function entirely stubbed (line 215 `// TODO: OpenSocket`). See §5.2.~~ **Ported 2026-05-21.** Direct `net.DialTimeout` (skipped the polling pattern); `SocketReq` global and `Run()` branch removed. |
| ~~`jagex2/client/ViewBox.java`~~ | ~~`pkg/jagex2/client/viewbox.go` (14 lines, empty)~~ | ~~🟡~~ | ~~Stub struct only. AWT-derived; may be replaceable by a tiny Gio adapter rather than a literal port.~~ **Decided 2026-05-21** in `4ef21b6`: skip literal port. Java `ViewBox extends java.awt.Frame` exists only for AWT window-chrome plumbing — all three responsibilities (window creation, `(4, 24)` chrome translation, paint forwarding) are already handled inline by Gio's `app.Window` in `gameshell.go`. Stub retained only as a non-nil sentinel for the `Client.Frame != nil` check at `client.go:2235` (gates the `::clientdrop` debug command). Future cleanup TODO documented in-file. |

Note: `deob/client.java` (10,643 lines) and `deob/ObfuscatedName.java` are
**not missing** — the deobfuscated client moved into `pkg/jagex2/client/client.go`
during the merge documented in commit `e136d42`, and `ObfuscatedName` is a Java
annotation with no runtime equivalent in Go.

### 4.2 Networking gaps in `pkg/jagex2/client/client.go`

All blockers in this section depend on §5.1 (ClientStream port) and §5.2
(`signlink.OpenSocket`) landing first.

| Line | Function | Gap | Severity |
|---|---|---|---|
| ~~483~~ | ~~`Client` struct~~ | ~~`//Stream ClientStream // TODO` — field commented out.~~ **Ported 2026-05-21.** | ~~🔴~~ |
| 4865 | `GetHost` | Returns hardcoded `"127.0.0.1"`. Should resolve from codebase / args. | 🔴 |
| ~~6178~~ | ~~`LoginFunc`~~ | ~~`// TODO: clientstream` — `c.stream = new ClientStream(...)` not wired.~~ **Ported 2026-05-21.** | ~~🔴~~ |
| ~~6214~~ | ~~`LoginFunc`~~ | ~~`// TODO: stream.write` — login handshake bytes never sent.~~ **Ported 2026-05-21.** | ~~🔴~~ |
| ~~6215~~ | ~~`LoginFunc`~~ | ~~`var7 := 0 // TODO: placeholder - var7 stream.read` — login response not read.~~ **Ported 2026-05-21.** | ~~🔴~~ |
| ~~6497~~ | ~~`Unload`~~ | ~~`// TODO: stream.close` — leaks the socket on shutdown.~~ **Ported 2026-05-21.** | ~~🟡~~ |
| ~~6615~~ | ~~(commented)~~ | ~~`//func (c *Client) OpenSocket(arg0 int)` — function not written.~~ **Ported 2026-05-21.** | ~~🔴~~ |
| ~~6938~~ | ~~(heartbeat write)~~ | ~~`// TODO: stream write` — periodic write not connected.~~ **Ported 2026-05-21.** | ~~🔴~~ |
| ~~7761~~ | ~~`TryReconnect`~~ | ~~`// TODO: c.stream` — local `var2 = this.stream` save before reconnect.~~ **Ported 2026-05-21.** | ~~🟡~~ |
| ~~7767~~ | ~~`TryReconnect`~~ | ~~`// TODO: c.stream.close()` — close pre-existing stream before retry.~~ **Ported 2026-05-21.** | ~~🟡~~ |
| ~~8623~~ | ~~`Read`~~ | ~~Entire function is `return false // TODO: stub - c.stream`. This is the main inbound packet dispatcher (~100 lines in Java).~~ **Ported 2026-05-21** in steps 7a-7f. | ~~🔴~~ |
| ~~3362–3363~~ | ~~`Logout`~~ | ~~`// TODO: c.Stream.Close()`, `// TODO: c.Stream = nil`.~~ **Ported 2026-05-21.** | ~~🟡~~ |

### 4.3 Other client.go gaps

| Line | Function | Gap | Severity |
|---|---|---|---|
| ~~595~~ | ~~`Client` struct~~ | ~~`//MidiSync: // TODO` — field still commented.~~ **Ported 2026-05-21**: replaced `MidiSync any` with `MidiSyncMu sync.Mutex`, mirroring Java's `midiSync = new Object()` dedicated lock object. | ~~🟡~~ |
| ~~656~~ | ~~`SetMidi`~~ | ~~`// TODO: synchronized` — likely needs a small `sync.Mutex` for the MIDI-loader handoff (single producer / consumer, so a channel may be cleaner).~~ **Ported 2026-05-21**: locks `MidiSyncMu` around the name/CRC/length triplet assignment, matching Java `synchronized (midiSync)`. | ~~🟡~~ |
| ~~1533~~ | ~~(MIDI run loop)~~ | ~~`// TODO: synchronized` — same handoff.~~ **Ported 2026-05-21**: locks `MidiSyncMu` around the read-and-clear of the triplet, slow work (CacheLoad/OpenURL/bzip2) intentionally outside the lock per Java. | ~~🟡~~ |
| ~~1544~~ | ~~(MIDI download)~~ | ~~`int(crc32.ChecksumIEEE(...)) // TODO: verify conversion` — verify against Java `CRC32.getValue()`.~~ **Verified 2026-05-21**. Re-audited: marker already removed in an earlier session; Java `(int)CRC32.getValue()` and Go `int(crc32.ChecksumIEEE(...))` truncate identically because the comparand at the adjacent site is also int-cast. **Corrected 2026-11** (§7.4): the comparison did agree, but both sides were unsigned where Java's are signed, so the request path printed the unsigned number — rev-225 `a6e08a1`, "fix(io): g4 returns a signed int, so archive requests carry the signed CRC". | ~~⚪~~ |
| ~~1558~~ | ~~(MIDI download)~~ | ~~`var15.ReadAt(...)` semantics differ from Java `RandomAccessFile.read`; verify.~~ **Ported 2026-05-21** in `dd305fa`: switched to `var15.Read(var14[i:var4])`, matching Java `DataInputStream.read(buf, off, len)`. Title music download + decompress verified end-to-end. | ~~🟡~~ |
| ~~1617, 1643, 1650, 1652, 1669~~ | ~~`DrawFlames`~~ | ~~Pixel buffer copy/draw operations marked `// TODO: verify`. Visible flicker is the symptom if wrong.~~ **Verified** in `2f853c2` — buffer index math, stride, mix formula all match Java's `drawFlames()`. | ~~🟡~~ |
| ~~2450~~ | ~~`GetJagFile`~~ | ~~CRC32 conversion `// TODO: verify`.~~ **Verified 2026-05-21**. Same `int(crc32.ChecksumIEEE(...))` equivalence as line 1544; comparand is also int-cast. **Corrected 2026-11**: see line 1544. | ~~⚪~~ |
| ~~2451~~ | ~~`GetJagFile`~~ | ~~`// TODO: anything missing here?` — sanity check vs. Java needed.~~ **Verified 2026-05-21**. Loading-error path handled by `loadingError()` per `66260c1`; surrounding code is complete vs. Java. | ~~🟡~~ |
| ~~2460~~ | ~~`GetJagFile`~~ | ~~`// TODO: try/except` — IO error from HTTP download.~~ **Ported 2026-05-21** in `66260c1`. Chunk-read error path now calls `loadingError()` (which sets `c.LoadError = true` and retries with exponential backoff: 5/10/20/40/60s), matching Java's outer `IOException` retry loop. Prior code returned `nil` and silently dropped the retry semantics. | ~~🟡~~ |
| ~~2741~~ | ~~(minimap related)~~ | ~~`// TODO: GetBaseComponent()` — helper unported.~~ **Decided 2026-05-21** in `78f3d32`: intentional non-port. Java's `getBaseComponent()` returns the AWT applet root used (a) as the first arg to PixMap's AWT constructor (Go's `pixmap.NewPixMap(w,h)` needs no Component) and (b) as a target for `drawError`/`drawProgress` AWT blits (Go routes everything through one `pixmap.PixMap` uploaded by Gio). Decision block in code mirrors `viewbox.go`'s precedent. | ~~🟡~~ |
| ~~3000~~ | ~~(background loader)~~ | ~~`// TODO: startThread` — single goroutine spawn, low risk.~~ **Decided 2026-05-21** in `66451eb`: intentional non-port. Java's `startThread(Runnable, int)` dispatches to `Applet.startThread` or `signlink.startthread`; all Go call sites (`client.go ~3093` flames, `~5338` MIDI, `clientstream.NewClientStream`) already use `go method()` directly. Priority arg has no Go equivalent and is intentionally dropped. | ~~🟡~~ |
| ~~3283, 3288~~ | ~~`DrawTitleScreen`~~ | ~~`// TODO: verify` — title rendering parity.~~ **Verified** in `2f853c2`. Alpha/blit operations match Java's `drawTitleScreen()`. | ~~⚪~~ |
| ~~5310–5311~~ | ~~`Load`~~ | ~~`//c.startthread(this, 2)` / `go c.Run()` — MIDI run-loop thread launch idiom.~~ **Verified + tightened** in `e9d348c`. Conversion was already present; comment updated to cite `deob/client.java:5952`, confirm via `Client.Run`'s dispatch (`StartMidiThread=true`/`FlamesThread=false`) that this goroutine reaches `RunMidi`, and call out that `MidiSyncMu` preserves Java's `synchronized (midiSync)` contract. | ~~⚪~~ |
| ~~5354–5355~~ | ~~`Load`~~ | ~~`// TODO: try/except - recover panic?` and `retry := 5 // TODO`.~~ **Ported 2026-05-21** in `7292254`. Java's outer `catch (Exception) { errorLoading = true; }` ported as a deferred `recover()` that sets `c.ErrorLoading = true`. | ~~🟡~~ |
| ~~6049~~ | ~~`OpenURL`~~ | ~~`// TODO: signlink.openurl for applets not included` — Go isn't an applet; remove the TODO.~~ **Done** in `fbe31bf`. One-line `// Java:` reference comment present at the current site. | ~~⚪~~ |
| ~~6101~~ | ~~`RunFlames`~~ | ~~`// TODO: try/catch` — flame anim error handling.~~ **Ported 2026-05-21** in `a237414`. Java's empty `catch (Exception) {}` deleted; Go panics propagate (the right idiom for "unrecoverable", not a swallowing log). One-line `// Java:` comment retained for archaeology. **Reversed 2026-11** (§7.4): the catch is load-bearing — the loop runs on its own goroutine, where a panic ends the process, while Java's exception ends only the flame thread; rev-225 `793434c`, "fix(client): a failure in the flame loop stops the flames, not the client". | ~~⚪~~ |
| ~~6172~~ | ~~`LoginFunc`~~ | ~~`// TODO: try/catch` — wrap login in a recover/log.~~ **Ported 2026-05-21** — handled inline at each I/O site (4 checks → `"Error connecting to server."`), matching Java's single outer `catch (IOException)` semantics. | ~~🟡~~ |
| ~~6976~~ | ~~`GetCodeBase`~~ | ~~`// TODO: getcodebase signlink - signlink.mainapp` — replace with config-driven host.~~ **Done 2026-05-21** (pre-existing). Returns `http://<clientextras.Host>:<port>/`, used by `OpenURL`. Same shape as `GetHost`. | ~~🟡~~ |
| ~~7224~~ | ~~`UpdateInterfaceAnimation`~~ | ~~`// TODO: verify or` — operator precedence check.~~ **Fixed** in `41017f0`: Java's `var4 \|= recurse(...)` is a *bitwise-OR-assign on boolean* that does NOT short-circuit. Naive port to `var4 = var4 \|\| recurse(...)` short-circuits and silently drops `recurse()`'s side effects. Now ported as `if recurse {var4=true}`, evaluating `recurse()` unconditionally. **New gotcha class** — saved as porting memory. | ~~⚪~~ |
| ~~7747~~ | ~~(commented)~~ | ~~`//func (c *Client) GetParameter(...)` — applet HTML parameters; not applicable to Go. Delete with a one-line comment.~~ **Done** in `fbe31bf`. One-line `// GetParameter ... intentionally not ported` comment present. | ~~⚪~~ |
| ~~7863~~ | ~~`BuildScene`~~ | ~~`// TODO: try/catch` — IO error from cache read.~~ **Ported 2026-05-21** in `a237414`. Java's empty `catch (Exception) {}` deleted; tail cleanup runs unconditionally as in Java's `finally`-equivalent control flow. **Reversed 2026-11** (§7.4): the catch is load-bearing (map data indexes fixed arrays) and is back as a recover; rev-225 `47c18d5`, "fix(client): swallow a failed scene build as buildScene's catch does". | ~~⚪~~ |
| ~~7986~~ | ~~`ExecuteClientscript1`~~ | ~~`// TODO: try/catch`.~~ **Ported 2026-05-21** in `7292254`. Java's `catch (Exception) { return -1; }` ported as named return `result int` + deferred `recover()` setting `result = -1`. | ~~⚪~~ |
| ~~8079~~ | ~~`DrawError`~~ | ~~Entire function is `// TODO: stub`. Needed if connection/login fails visibly.~~ **Ported 2026-05-21** in `978e471`. State-changing parts (`SetFrameRate(1)`, three `FlameActive = false` assignments) and the early-return ordering across `ErrorLoading`/`ErrorHost`/`ErrorStarted` match Java exactly. Text rasterization left as inline `// Java:` comments because Go has no `getBaseComponent().getGraphics()` equivalent yet (same gap as `DrawProgressGameShell`); follow-up when that helper is ported. | ~~🟡~~ |
| ~~8731~~ | ~~`GetPlayerExtended2`~~ | ~~`// TODO: try/catch`.~~ **Ported 2026-05-21** in `a237414`. Java's `catch (Exception) { signlink.reporterror("cde2"); }` applet-diagnostic deleted; Go panics propagate. Also bonus-deleted the parallel marker in `Read`'s opcode-4 case (`signlink.reporterror("cde1")`). | ~~⚪~~ |

### 4.4 GameShell / input / pixmap gaps

> ⚠️ Gio/`OpsMu`/`app.Window`/`FrameEvent` mentions in this section are
> **historical** — see the Architecture note at the top of §4 (Gio was removed
> 2026-05-25; rendering is now the `platform` seam, the surviving lock is
> `Client.flameMu`).

| File:Line | Function | Gap | Severity |
|---|---|---|---|
| ~~`client/gameshell.go:22–24`~~ | ~~`InitApplication`~~ | ~~`DrawArea` link to window component; window open timing.~~ **Documented 2026-05-21** in `8d1d4cc`. Replaced TODO/commented sites with a single `// Java:` block explaining the AWT Frame/Graphics auto-paint loop has no Gio equivalent; the port does an explicit per-FrameEvent PixMap blit (mirrors `viewbox.go`'s precedent). | ~~🟡~~ |
| ~~`client/gameshell.go:38`~~ | ~~`InitApplication`~~ | ~~`go app.Main() // TODO: go?` — pattern for the Gio main goroutine.~~ **Documented 2026-05-21** in `8d1d4cc`. Investigated via Gio docs (`gioui.org/app`): `app.Main()` should run on the OS main thread (required on macOS, looser on Linux/X11). Per `cmd/client/main.go`, `InitApplication` is itself launched from a goroutine, so `app.Main()` is already off the OS main thread regardless of the `go` prefix. Linux-only assumption documented inline; macOS portability fix would require reshaping `cmd/client/main.go` — tracked as a follow-up below. | ~~🟡~~ |
| ~~`client/gameshell.go:86`~~ | ~~(event loop)~~ | ~~`// TODO: listeners` — keyboard/mouse event listeners not attached.~~ **Ported 2026-05-21** (Phase 2 step 1). Gio events drained per-frame inside `draw()`'s FrameEvent via `event.Op` + `source.Event(c.inputFilters...)`. | ~~🔴~~ |
| ~~`client/gameshell.go:168`~~ | ~~`PollKey`~~ | ~~`return 0 // TODO: stub` — never returns a real key.~~ **Ported 2026-05-21**. Ring-buffer pop matching `GameShell.java:459-466`, returning -1 when empty. | ~~🔴~~ |
| ~~`client/gameshell.go:172`~~ | ~~`DrawProgress`~~ | ~~`// TODO: stub` — progress UI during cache load.~~ **Documented 2026-05-21** in `8d1d4cc`. Java's `drawProgress` paints a 304×34 progress bar via the base AWT Component; no Java-visible state mutations to preserve. Function body left empty with a `// Java:` reference comment recording the full Java drawing sequence (mirrors `DrawError`'s `978e471` pattern), awaiting a canvas decision. | ~~🟡~~ |
| ~~`client/inputtracking/inputtracking.go:20`~~ | ~~(package)~~ | ~~`// TODO: all funcs synchronized` — concurrent access from event goroutine and game loop.~~ **Ported 2026-05-21** (Phase 2 step 3 folded into step 1). Package-level `sync.Mutex` wraps every public function; internal helpers (`ensureCapacity`, `setDisabledLocked`) document the non-locking contract. | ~~🟡~~ |
| ~~`client/viewbox.go:10–14`~~ | ~~`ViewBox`~~ | ~~Whole struct is a stub.~~ **Decided** (intentional non-port). File-header comment lays out the architectural decision: Gio's `app.Window` subsumes every responsibility of Java's `ViewBox` (subclass of `java.awt.Frame`). Stub retained as a `c.Frame != nil` sentinel; cleaner long-term shape (`*app.Window` field directly) noted as a follow-up. | ~~🟡~~ |
| ~~`graphics/pixmap/pixmap.go:18`~~ | ~~(file)~~ | ~~`// TODO` — pipeline orientation comment, may be vestigial.~~ **Resolved 2026-05-21** (Phase 2 step 4). Vestigial — deleted. | ~~⚪~~ |
| ~~`graphics/pixmap/pixmap.go:45`~~ | ~~`NewPixMap`~~ | ~~`image.NewRGBA(...) // TODO: unused` — may be dead allocation now that `convertPixmapPixels` uses NRGBA (commit f1eca00).~~ **Resolved 2026-05-21** (Phase 2 step 4). Confirmed unread anywhere in `pkg/` or `cmd/`; `Image` field and its allocation deleted. | ~~⚪~~ |
| ~~`graphics/pixmap/pixmap.go:62–63`~~ | ~~`Draw`~~ | ~~Concurrent `ops.Ops` access concern. The `DrawMu` mutex was added later (`CLAUDE.md`) — verify these TODOs are now stale.~~ **Resolved 2026-05-21** (Phase 2 step 4). `DrawMu` renamed `OpsMu` and extended to cover the FrameEvent block (`event.Op` + drain + `e.Frame`), so every `c.Ops` access is serialized. | ~~🟡~~ |

### 4.5 Lower-priority verification TODOs

**All items resolved 2026-05-21.** Sweep across prior commits
(`4888742`, `d027e39`, `3a64d06`) plus this session's parallel-track audit
(`3853e8c`, `9cb798f`, `979ed72`, `0a84002`). Per-item verdicts retained for
posterity.

- ~~`pkg/jagex2/datastruct/lrucache.go:14` — `HashTable: make(map[int64]T, 0x400) // TODO: not limited to 0x400`~~ **Verified** in `d027e39`. Go's `make` size is a hint and the map grows freely — exactly matches Java's chained-bucket `HashTable(1024)` semantics. Marker replaced with `// Java: HashTable(1024) bucket count — Go map auto-grows beyond hint`.
- ~~`pkg/jagex2/datastruct/jstring/jstring.go:51` — return of fixed-size builder slice~~ **Verified** in `d027e39`. Fixed size 12 is correct: `toBase37` caps at 12 chars. `Builder[12-length:12-length+length]` is byte-equivalent to Java's `new String(builder, 12-var3, var3)`.
- ~~`pkg/jagex2/io/bzip2/bzip2.go` lines 15, 141, 384, 418, 515, 549, 578 — several `byte ↔ int` conversion markers~~ **Verified** in `4888742`; round-trip tests added in `3853e8c` (`bzip2_test.go` with hello-world and repeated-runs payloads to exercise BZ_GET_FAST_C). Re-audit confirmed every site: gPos stays in [0..50] so sign-extension cannot fire on shifts; tPos byte storage convention is internally consistent; redundant `& 0xFF` on `byte` (Go's `uint8`) is harmless.
- ~~`pkg/jagex2/graphics/pix32/pix32.go:37–72` — five markers, mostly applet `MediaTracker` / `PixelGrabber` and pixel type~~ **Fixed + verified** in `9cb798f`. One real bug: nil-deref on JPEG decode error — now returns `&Pix32{}` matching Java's zero-fields-on-exception. Four others (`MediaTracker`/`PixelGrabber` applet APIs replaced by `image.Decode`, `[]int` pixel type, ARGB packing) verified deviation-acceptable and annotated.
- ~~`pkg/jagex2/graphics/pix3d/pix3d.go:280` — color packing arithmetic~~ **Verified**. No marker present in file; Java had explicit parens around each shifted term and Go matches structurally.
- ~~`pkg/jagex2/graphics/model/model.go:259,264` — possibly-nil return where Java would return an empty Model~~ **Verified**. Java's `Model(int)` constructor returns the partially-constructed object on null inputs; Go's `return &m` matches. All callers cache the pointer without nil-checking, so an empty Model is correct.
- ~~`pkg/jagex2/wordenc/wordpack/wordpack.go:59,64` — slice bounds and `80` truncation~~ **Verified** + tested in `0a84002`. `TestPackTruncatesAt80` exercises 80-char and 100-char paths; rune-based truncation matches Java's UTF-16-code-unit `substring(0, 80)` for the ASCII chat inputs the encoder accepts.
- ~~`pkg/jagex2/config/component/component.go:182,224,233` — string parsing in `Unpack`~~ **Verified** in `3a64d06`. Parsed strings are ASCII sprite filenames (`"name,index"`); Java UTF-16 indexing and Go byte indexing are identical here.
- ~~`pkg/jagex2/dash3d/world/world.go:289,598` — coord swap and bit shift conversion~~ **Verified** + annotated in `979ed72`. Line 289: `addLoc` arg/index mapping cross-checked against `World.java:274-285`. Line 598: shademap `>>` on `[][]byte` is unsigned in Go but Java stores non-negative values ≤ 50, so observationally identical.
- ~~`pkg/jagex2/dash3d/entity/pathingentity.go:153` — virtual-dispatch pattern (interface vs. embedded method)~~ **Verified**. Existing `PathableEntity` interface + embedded base implements the polymorphism correctly (`NpcEntity.isVisible` and `PlayerEntity.isVisible` overrides preserved).
- ~~`pkg/jagex2/sound/wave/wave.go:138` — signed-byte bitwise AND~~ **Verified**. Java's signed `-128` and Go's unsigned `0x80` are the same byte; existing comment already explains.
- ~~`pkg/jagex2/config/loctype/loctype.go:213`, `pkg/jagex2/config/npctype/npctype.go:35` — `*string` vs `string` for optional ops~~ **Verified** in `3a64d06`. Go uses `Op[i] = ""` as the hidden-op sentinel; all readers check `!= ""`, semantically equivalent to Java's `null`. No `*string` migration needed. **Qualified 2026-11** (§7.5): Java keeps an *empty* option as a non-null entry, so the two are equivalent only because no cache has one (0 of the 225 cache's options; counted in rev-225 `bb1c53b`, "fix(signlink): dns reads "null" until the first lookup"). The *names* of the same types were not equivalent: rev-225 `f465f79`, "fix(config): an unset obj/loc/npc name concatenates as "null"".

### 4.6 Signlink-specific notes

Verified state of `pkg/sign/signlink/signlink.go` (the Go side is started in a
goroutine from `cmd/client/main.go`, so `Run()` doesn't deadlock the caller —
that was a false alarm):

- ✅ `DNSLookup` matches Java semantics (sets `dns` to the request before the
  background goroutine resolves it). *2026-11:* before the first lookup `dns`
  is Java's `null`, which its one reader concatenates as "null"; Go started
  at "" (rev-225 `bb1c53b`, "fix(signlink): dns reads "null" until the first
  lookup").
- ✅ `CacheLoad`, `CacheSave`, `WaveSave`, `MidiSave` all match the Java
  polling protocol.
- ~~🔴 `OpenSocket` (Java `opensocket`) is completely absent; `Run()` clears
  `SocketReq` without ever creating a connection (lines 71–74).~~ **Ported
  2026-05-21** — `OpenSocket(port int) (net.Conn, error)` dials
  `clientextras.Host:port` directly (10s timeout); `SocketReq` and the
  `Run()` branch are gone.
- 🟡 `OpenURL` returns `[]byte` instead of a streaming reader. Acceptable as a
  simplification, but callers in `client.go` may need adjusting if any stream
  the bytes lazily.
- ~~🟡 Spin-waits in `CacheLoad`, `CacheSave`, `OpenURL` (`for X != "" { time.Sleep(...) }`)
  are functionally correct under the single-polling-goroutine model but
  unprotected by any memory-barrier primitive. A small `sync.Mutex` or
  channel-based request/response pattern would be more correct; this is
  worth doing once but doesn't block any single feature.~~ **Done 2026-05-21**
  in `031341b`. Replaced with `sync.Cond` (line-by-line closer to Java's
  `synchronized` + `notify` than channels) plus an outer `slotMu` to
  serialize callers per slot (needed because Go's `sync.Cond.Wait` drops the
  underlying mutex, unlike Java's monitor which retains it across `wait()`).
  Concurrent stress test (`signlink_stress_test.go`, 7 goroutines × 100 iters)
  added in `15d4678`. `go test -race ./...` clean.
- ~~⚪ `// TODO: synchronized` markers correspond to Java's `synchronized`
  methods. Most are redundant because the polling goroutine is the only
  writer; document this and remove the markers where applicable.~~ **No-op
  2026-05-21**: zero `// TODO: synchronized` markers exist in `signlink.go`
  (Track 4 agent grepped to verify).

## 5. Execution Plan

Phases run in dependency order. Each phase ends with `go build ./...` and
`go test ./...` clean, and a commit per logical step.

### Phase 1 — Networking transport (unblocks login)

**Goal:** A logged-in client can exchange packets with a local server.

1. ~~Port `jagex2/io/ClientStream.java` → `pkg/jagex2/io/clientstream/clientstream.go`.~~
   - ~~Wrap `net.Conn` with `bufio.Reader` for `read()`, `read(buf, off, len)`,
     `available()`. Use a 5000-byte ring buffer + writer goroutine for
     `write()`, mirroring Java's `buf/bufPos/bufLen` exactly.~~
   - ~~Provide `Close()` that cancels the writer goroutine via a context or
     channel and closes the conn. Avoid Java's `synchronized` + `notify()`
     pattern — use a buffered channel or `sync.Cond`.~~
   - ~~Tests: round-trip bytes via `net.Pipe()`.~~
   - **Done 2026-05-21.** Used `sync.Cond` (closer line-by-line to Java than
     a channel). `atomic.Bool` for `closed` so lockless reads in `Read` /
     `Available` don't race with `Close`. Tests cover round-trip, offset/length
     argument order, EOF semantics, `Close` unblocking a blocked reader,
     `Close` idempotency, write-after-close, and multi-write drain. `go test
     -race` clean.
2. ~~Implement `signlink.OpenSocket(port int) (net.Conn, error)`.~~
   - ~~Since Go isn't sandboxed like a signed applet, skip the request/response
     polling pattern entirely: dial directly and return the conn. Document the
     deviation from the Java protocol in a comment.~~
   - **Done 2026-05-21.** `net.DialTimeout("tcp", host:port, 10s)` against
     `clientextras.Host` (new field, defaults `"127.0.0.1"`). Removed
     `SocketReq` global, the `if SocketReq != 0` branch in `Run()`, and the
     `//Socket // TODO` placeholder. Tests cover round-trip + connect-refused.
3. ~~Add `Client.OpenSocket(port int) (net.Conn, error)` matching Java's
   `client.openSocket(int)` — currently always uses the signlink path since
   `signlink.mainapp` is always nil in Go.~~
   - **Done 2026-05-21.** Body delegates to `signlink.OpenSocket(port)`; the
     Java `signlink.mainapp == null` ternary collapses since Go is always
     standalone. No current Go callers (all `// TODO: clientstream` in
     `LoginFunc`/`TryReconnect`); wiring deferred to steps 4-7.
4. ~~Add `Stream *clientstream.ClientStream` field to `Client`. Uncomment
   `//Stream ClientStream // TODO` at `client.go:483`.~~ **Done 2026-05-21.**
   Field declared as `Stream *clientstream.ClientStream` (pointer — type
   carries goroutine + `sync.Cond`, must not be copied). `NewClient`
   unchanged; nil-pointer zero value matches Java's default-null reference.
5. ~~Wire `LoginFunc` (client.go:6170+) end-to-end: create the stream, write
   login bytes, read the response byte, dispatch the switch. Drop the
   placeholder `var7 := 0`.~~ **Done 2026-05-21.** Verified byte order on the
   wire matches Java `client.java:6786-6820` exactly: openSocket → new
   ClientStream → ReadFully(in.Data, 0, 8) → unpack serverSeed → build out +
   login buffers → Stream.Write(login.Data, login.Pos, 0) → Stream.Read()
   into `var7`. Java rev 225 does *not* send a leading username-hash byte
   (the resume prompt's caveat doesn't apply to this rev). Errors at any of
   the four I/O sites set `LoginMessage0=""` / `LoginMessage1="Error
   connecting to server."` and return, matching Java's outer
   `catch (IOException)`. The `// TODO: try/catch` marker at 6172 collapses
   into that inline handling and is gone.
6. ~~Wire `Logout`, `Unload`, `TryReconnect`, and the heartbeat write
   (client.go:6938) to actually call `c.Stream.Write` / `Close`.~~
   **Done 2026-05-21.** All four sites ported faithfully from Java
   `client.java`: `logout()` 3955-3977 (close + nil), `unload()` 7114-7122
   (close + nil — Java does nil it, contra the resume prompt's note),
   heartbeat block 7566-7580 (`p1isaac(108)` separate from the
   conditional `stream != null && out.pos > 0` write; success path resets
   `out.pos`/`heartbeatTimer`, error path calls `TryReconnect`), and
   `tryReconnect()` 8409-8431 (`var2 := c.Stream` snapshot, then close
   after `LoginFunc`; Go must nil-check `var2` since `var2.Close()` on a
   nil pointer panics, whereas Java's catch swallows the NPE). Java's
   two-branch catch (`IOException → tryReconnect`, `Exception → logout`)
   collapses in Go because `ClientStream.Write` returns a single untyped
   error.
7. ~~Port the inbound packet dispatcher in `Read()` (client.go:8623). This is
   the largest single function still stubbed (~100 lines in Java); break it
   into one PR per opcode group if it gets unwieldy.~~ **Done 2026-05-21**
   across commits `e6b9dff` (7a — framing + dispatcher skeleton), `304edd7`
   (7b — chat/PM), `a8aa26f` (7c — NPC/player updates), `d883e57` (7d — zone
   packet group), `7bbf0ab` (7e — pre-zone span), and 7f-i..7f-iv (post-zone
   span). All Java opcodes in `client.java:8810-10348` now have a Go case.
8. ~~Replace the `GetHost` stub at client.go:4865 with a config-driven host
   (CLI arg → `clientextras.Host`, falling back to `127.0.0.1`).~~
   **Done 2026-05-21.** `GetHost()` now returns `strings.ToLower(clientextras.Host)`,
   matching Java's `.toLowerCase()` in both branches of `getHost()`
   (client.java:5510, 5512). The companion `GetCodeBase()` was also
   threaded through `clientextras.Host` so the HTTP cache fetch (via
   `OpenURL`) hits the same server as the game socket — its prior
   hardcoded `127.0.0.1` would have diverged from any non-localhost
   `--host` override. CLI usage extended to an optional 5th arg `host`;
   omitting it keeps the existing `127.0.0.1` default from
   `clientextras.go:13`. **Phase 1 (networking transport) complete.**

### Phase 2 — Input wiring (unblocks playable UI)

> ⚠️ The Gio specifics below (`event.Op`, `e.Source.Event`, `pointer.Filter`,
> `key.Filter`, `OpsMu`) are **historical** — Gio was removed 2026-05-25. The
> ported *behavior* (per-frame event draining into `inputtracking`, `PollKey`
> ring buffer) is current; the backend is now the `platform` seam. See the
> Architecture note at the top of §4.

1. ~~Port `gameshell.go:86` event listeners — Gio key/mouse events → the existing
   `inputtracking` package.~~ **Done 2026-05-21.** Gio's modern (post-2024-02)
   pull-per-frame API: `event.Op(&c.Ops, c)` registers the Client pointer as a
   tag inside the `FrameEvent` case, then a loop drains `e.Source.Event(...)`
   against `c.inputFilters` (one `pointer.Filter` plus a `key.Filter` per
   named/letter/digit key, all with `Optional: ModShift|ModCtrl|ModAlt|ModSuper|ModCommand`
   so events fire regardless of modifier state). Java's separate `mousePressed/
   mouseReleased/mouseMoved/mouseDragged/mouseEntered/mouseExited/keyPressed/
   keyReleased` methods collapse into `handlePointer` and `handleKey` switching
   on `pointer.Kind` / `key.State`. The Java→Go key translation lives in
   `keyNameToAwt` (Gio `key.Name` → AWT keyCode for the 25 codes Java's
   override sequence checks) and `keyCharFor` (synthesizes Java's keyChar from
   `key.Event.Name` + `Modifiers`, since Gio reports only uppercase letter
   names and a modifier bitset). Java's `mouseMoved(y, x)` argument swap is
   preserved.
2. ~~Implement `PollKey` (`gameshell.go:168`) returning the next queued key.~~
   **Done 2026-05-21.** Ring-buffer pop, `-1` when empty, mirroring
   `GameShell.java:459-466`.
3. ~~Add a small `sync.Mutex` to `inputtracking` to remove the `// TODO: synchronized`.~~
   **Done 2026-05-21.** Folded into step 1 — single package-level `mu sync.Mutex`
   wraps every public function. Internal helpers (`EnsureCapacity`,
   `setDisabledLocked`) document their non-locking contract so the
   non-reentrant `sync.Mutex` doesn't deadlock when `Stop` → `setDisabledLocked`
   under the same lock.
4. ~~Resolve the pixmap concurrency TODOs (`pixmap.go:62–63`) — confirm `DrawMu`
   coverage and delete stale markers.~~ **Done 2026-05-21.** `DrawMu` renamed to
   `OpsMu` (it now guards more than `PixMap.Draw`) and its critical section
   extended in `gameshell.go`'s `FrameEvent` case to cover `event.Op(&c.Ops, c)`,
   the `e.Source.Event(...)` drain, and `e.Frame(&c.Ops)`. The dead
   `PixMap.Image *image.RGBA` field and its allocation were also removed.
   Verification: `go build ./...` clean; `go test ./... -race` passes
   (no pixmap tests exercise the path; runtime smoke-test of the title
   screen deferred — sandbox has no display server).

   Note: Client-side input fields (`MouseX/Y`, `MouseButton`, `MouseClick*`,
   `ActionKey`, `KeyQueue`, `KeyQueueReadPos/WritePos`, `IdleCycles`) are
   written from the Gio goroutine and read unsynchronized from the game loop —
   matching Java's AWT-EDT/game-thread split. `go test -race` is clean because
   no test exercises that code path; runtime smoke-test will need its own pass
   (sandbox lacks a display server).

### Phase 3 — Audio handoff

1. ~~Replace MIDI-sync TODOs (`client.go:656`, `client.go:1533`, and field at
   `client.go:595`) with a single-element buffered channel between the
   loader and the playback goroutine. Document this as the Go equivalent of
   the Java `synchronized` / `wait` / `notify` pattern.~~ **Done 2026-05-21**
   — see the three struck-through §4.3 entries at lines 595, 656, 1533.
   Implementation diverged from the plan: a `sync.Mutex` (`MidiSyncMu`) was
   chosen over a buffered channel because Java's `synchronized (midiSync)`
   holds the monitor across the assignment of *three* fields
   (name/CRC/length) — a channel would have coupled producer/consumer too
   tightly for that triplet handoff, while a mutex preserves Java's
   "atomic read-and-clear of the triplet" semantics line-for-line. Slow
   work (`CacheLoad`/`OpenURL`/`bzip2`) is intentionally outside the lock
   per Java. **Phase 3 complete.**

### Phase 4 — Missing utility types

1. ~~Port `jagex2/datastruct/HashTable.java` → `pkg/jagex2/datastruct/hashtable/`.
   Audit callers in `client.go` and config types; some may currently use the
   Go built-in `map` where Java used `HashTable` and need updating.~~
   **Done 2026-05-21** in `e616bf8` + `223b68c`. Faithful port + `Linkable`
   struct + 7 tests. Caller audit: only Java call site is `LruCache.java:15`;
   Go `LruCache` already uses built-in `map`, so the new package has no
   production callers yet. Future literal-port callers can import it.
2. ~~Decide whether `ViewBox` is worth a literal port or whether it can be
   replaced by a Gio-native equivalent (the Java version is AWT-derived).
   Document the decision inline.~~ **Decided 2026-05-21** in `4ef21b6`:
   Gio-native (skip literal port). Inline rationale documented in
   `viewbox.go`. Stub retained as a non-nil sentinel for one debug-command
   gate. **Phase 4 complete.**

### Phase 5 — Error reporting & cleanup

1. ~~Implement `DrawError` (`client.go:8079`).~~ **Done 2026-05-21** in
   `978e471`. State-changing parts ported; text rasterization deferred until
   `GetBaseComponent` is ported (same gap as `DrawProgressGameShell`). See
   §4.3 entry for details.
2. ~~Sweep `// TODO: try/catch` markers: convert to idiomatic Go errors at
   boundaries, delete the rest with a one-line comment per Java site.~~
   **Done 2026-05-21** across `66260c1` (`GetJagFile` retry semantics fix),
   `7292254` (`Load` recover + `ExecuteClientscript1` named-return), and
   `a237414` (vestigial deletes at `RunFlames`, `BuildScene`,
   `GetPlayerExtended2`, and `Read` opcode 4). All `// TODO: try/catch` and
   `// TODO: try/except` markers in `client.go` are gone. *2026-11:* two of
   the deletes called vestigial here were not — see the `RunFlames` and
   `BuildScene` rows of §4.3.
3. ~~Strip applet-only TODOs (`signlink.openurl for applets`, `GetParameter`,
   `signlink.mainapp` checks) and document in code comments why they don't
   apply.~~ **Done 2026-05-21** in `fbe31bf`. Three sites in `client.go`
   (OpenURL applet-branch comment, Load goroutine launch, commented-out
   `GetParameter`). Other applet-only sites (`GetHost`, `OpenSocket`,
   `GetCodeBase`) already had clean documentation from Phase 1.
4. ~~Work through §4.5 verification TODOs in batches by package.~~ **Done
   2026-05-21**. See §4.5 — all 12 items resolved across prior commits
   (`4888742`, `d027e39`, `3a64d06`) and this session's parallel-track audit
   (`3853e8c`, `9cb798f`, `979ed72`, `0a84002`). One real bug fixed
   (`pix32.go` nil-deref on JPEG decode error); rest verified-correct with
   inline Java reference annotations.

### Phase 6 — Hardening

1. ~~Spin-wait → channel/mutex conversion in `signlink`.~~ **Done 2026-05-21**
   in `031341b` — `sync.Cond` + `slotMu`. See §4.6 for details.
2. ~~Race-detector run: `go test -race ./...`.~~ **Done 2026-05-21** — clean
   across all packages including the new `signlink_stress_test.go` (7
   goroutines × 100 iters).
3. ~~Optional: add Java-side cross-check tests for any complex algorithm
   (model rendering, bzip2, ISAAC) that already has TODOs flagged.~~
   **Partially done 2026-05-21** — `bzip2_test.go` (`3853e8c`) covers
   round-trip decompression of two real bzip2 payloads including the
   BZ_GET_FAST_C run-length path. Model rendering and ISAAC cross-checks
   not done; both can be added on demand. **Phase 6 complete.**
   **Done 2026-11** (§7.3) on every revision branch: Isaac, `rsaenc` and
   BZip2 vectors from the reference classes (rev-225 `8b02317`, "test(io):
   pin Isaac, rsaenc and BZip2 to the Java reference") and the model
   renderer through `FuzzModel` (rev-225 `2d12a31`, "fix(model): wrap
   bounds, scaling, rotation and projection arithmetic at 32 bits").

## 6. Conventions for Updating This File

- Mark items 🔴 / 🟡 / ⚪ as you go; strike them through (`~~text~~`) when
  landed, then prune in a periodic cleanup.
- When a new gap is discovered that doesn't fit an existing bucket, add it
  to §4 with a file:line reference and a one-line description.
- When the phase plan in §5 changes (e.g. a step turns out to depend on
  something not anticipated), revise the order rather than leaving stale
  steps in place.
- Commit message convention: prefix porting work with `port:` (e.g.
  `port: ClientStream + signlink.OpenSocket`), separate from `Bug fixes` /
  `Renaming` style commits already in the log.
- An audit that spans revisions gets its own numbered section after this one
  (§7 is the first). Cite a commit by its 7-character number on its revision
  branch **and** its subject; keep the detail in the commit message. When an
  audit contradicts a struck-through entry above, annotate that entry
  (`**Corrected 2026-11**` …) instead of rewriting it.

## 7. Java-Parity Audit, November 2026 (every revision)

A record, not a roadmap: in November 2026 the Go code of **every** revision
branch was compared with the Java client it was translated from, and each
confirmed difference was fixed on that branch with a test. Unlike the
line-by-line reading audits of May–June 2026 (`docs/rev-*/PARITY-AUDIT-*.md`),
this one **ran** the Java: the unmodified reference classes were compiled and
driven with generated inputs and with the whole real cache, and the Go was made
to produce the same output. The cross-revision lessons are in
`PORTING-LESSONS.md` (§3 and §5, the entries marked "2026-11 audit").

Commits are cited by their 7-character number **on their revision branch**
together with their subject. The commit messages hold the detail this section
leaves out: the Java file:line at the pin, what the Go did, the counts, and
for every claim whether both sides were executed (**RUN**) or compared by
reading (**READ**).

### 7.1 What was compared

| Go branch | Java reference (Client-Java) | Pinned commit | Commits in the audit range | of which `fix` / `feat` |
|---|---|---|---|---|
| `rev-225` | `225-clean-GOSCAPE` | `cc3781d` | 56 | 35 |
| `rev-244` | `244-GOSCAPE` | `01f1608` | 72 | 51 |
| `rev-245.2` | `245.2-GOSCAPE` | `176a85f` | 61 | 39 |
| `rev-254` | `254-GOSCAPE` | `2e62978` | 65 | 41 |
| `rev-274` | `274-GOSCAPE` | `32f3062` | 63 | 43 |

The pinned commits are the ones `REFERENCES.md` records for each revision
under the upstream branch names (`225-clean`, `244`, …); the `-GOSCAPE`
branches are the working branches the reference was read from. The audit
range of a branch is `git log origin/rev-<R>..rev-<R>` as of 2026-11-28. Each
range starts with two commits that are not part of the comparison (a toolchain
refresh and a tool default); they are listed under "tooling and notes" in 7.4.

Scope: the translated game logic — what the Java client computes, draws, reads
from and writes to the network. The applet / launcher / window shell that the
port replaces on purpose (`getHost`, `getCodeBase`, `init`, `main`, `ViewBox`)
was not compared (rev-274 `e23edc0`, "docs(javaref): index the follow-up
harnesses; add the draw-call checker").

### 7.2 Method

1. **Area by area, Java beside Go.** Six areas per revision: io / net, config,
   graphics and scene, sound, the client class, signlink / on-demand. A
   difference counts only when it is confirmed on both sides.
2. **Run the reference where it can be run.** The reference classes are
   compiled unmodified (JDK 25 was used) and called by a small harness; the Go
   test replays the same inputs and takes its expected values from the
   harness's output. Three shapes of harness:
    - *generated inputs* — a harness draws operations from `Fz`, a 32-bit
      xorshift generator that the Go tests re-implement (`refRand`), and prints
      a script, one operation per line with its result; the Go side is an
      interpreter for the script. A subset of the cases is committed as a
      fixture, the large runs (thousands of cases) are quoted in the commit
      message;
    - *class* harnesses — the unmodified method is called on a `Client`
      allocated without its constructor (`sun.misc.Unsafe.allocateInstance`;
      `Client` is an applet), or on the config / entity classes directly;
    - *lifted* harnesses — a method body or fragment copied verbatim out of the
      reference source where the code cannot be called on its own (rev-244
      does the copying mechanically: `lift.py` fills `//@LIFT` markers).
3. **Run the whole cache.** Where the input space is the game data, the
   reference is run over all of it: every map square, every obj icon and
   config-built model, every sound effect, every definition, every cached
   file.
4. **Check that the comparison can fail.** Several harnesses were validated by
   breaking the Go side on purpose and counting what then differs (for
   example rev-274 `3a5da09`, "test(world): replay the Java map build over
   every map square of the cache": a wrong hue clamp made 490 lines differ, a
   tile-projection shift 1388 frames).
5. **Match the Java, bugs included.** A confirmed difference is fixed by
   porting the Java's behaviour, with a test and a comment citing the Java
   line at the pin. The exceptions are a reference bug that would crash or
   freeze the client or corrupt the packet stream: the safe behaviour is kept
   and the site is marked `DEVIATION` with the reason (7.5).
6. **Carry each finding to the other revisions.** A finding on one branch was
   re-checked against every other revision's Java and backported where it
   applies ("Backported from rev-274 …" in the messages), with the harness
   re-run on that revision's classes. Diffing the branches against each other
   also turned up fixes rev-274 had received before the audit and the older
   branches never had (7.4, the rows that say so).

### 7.3 Harnesses (`tools/javaref/` on each revision branch)

Each directory has a `README.md` with the line formats and the Go test fed by
every harness; this is the index.

**`tools/javaref/gfx/`** — generated-input harnesses for `graphics` and
`dash3d`, on all five branches. Regenerate every fixture with

    tools/javaref/gfx/run.sh <Client-Java checkout at the pin> <scratch dir> [<cache dir>]

(needs `javac` / `java` on `PATH`; the run is deterministic and rewrites the
committed fixtures byte for byte; the cache-made fixtures are only rewritten
when the third argument is given).

| Harness | Reference code run, and what is compared | Branches |
|---|---|---|
| `FuzzPix3D` | The gouraud / flat / texture triangle routines and their span rasterisers on a 96x64 frame, in six coordinate tiers up to ±2^30: frame hash and exception class per triangle. | all |
| `Fuzz2D` | Every `Pix2D` primitive, the `Pix8` / `Pix32` constructors, transforms and blits, `PixFont` (widths and every string routine), the `Pix3D` texture set-up; frames compared on all 32 bits, top-byte pixels included. `Fuzz2D font <cache dir>` adds the four real fonts of the title archive. | all; `font` on rev-244, rev-254 |
| `FuzzCollision` | `CollisionMap`: every edit and reach test on non-square maps, a hash of the whole flag grid after each edit. | all |
| `FuzzModel <cases> <out> <seed> sane\|extreme` | `Model`: decode, merges, copy constructors, transforms, animation, normals and lighting, bounds, both render paths with mouse picking; a dump of the model after every step. `extreme` adds models thousands of units across and transform arguments up to ±20000. | all |
| `FuzzWorld <cases> <out> <seed> [extreme]` | The scene graph (`World` at 254 / 274, `World3D` before): every add / remove / query, the shared-light merges, occluders, three rendered frames per scene with picking and ground clicks; scene-graph hash, frame hash, picks, clicked tile, the `minY` of each source. `extreme` puts the camera 1400–65535 units above the scene. | all |
| `FuzzWorldMath` | The ground click test and the lightness table; one occluder on a 104-tile scene (`occ` lines: rev-225, rev-274); the visibility maps (`vis` line: rev-225). | all |
| `FuzzGround` | The two ground-tile renderers called directly, with the click test on. | rev-244 |
| `MapRun <cache dir> <out>` | **Whole cache.** The map loader over every map square, built the way the client builds a scene (high memory, and every third square again in low memory): hashes of the height, shade and occlusion maps, tile flags, collision maps and the whole scene graph with model contents; then drawn frames with a click and the hover test, and generated loc changes. | all |

**`tools/javaref/followup/`** and **`tools/javaref/client225/`**,
**`client244/`**, **`client245/`** — class and lifted harnesses. Compile the
reference once, then a harness against it:

    javac -nowarn -d <classes> $(find <Client-Java>/src/main/java -name '*.java')
    javac -nowarn -cp <classes> -d <classes> tools/javaref/followup/<Name>.java
    java -cp <classes> <Name> [arguments]

(`client244/run.sh <Client-Java checkout> <scratch dir>` does all of it for
that directory; `client245` needs `-Djava.awt.headless=false`; on rev-225
`followup/CertDesc` needs `-Dfile.encoding=ISO-8859-1`.)

| Harness | Reference code run, and what is compared | Branches |
|---|---|---|
| `CacheModels <cache dir> <out> [blocks]` | **Whole cache.** Every obj icon (each stack count, outlines, cert link) and every model the config classes build — obj, npc (plain, head, animated, walk merge), idk, spotanim, loc (every shape and rotation, hill skew, animated), interface components: a 64-bit hash of every pixel and every model array. | 244, 245.2, 254, 274 |
| `LocCache <cache dir>` | The capacity of every config model / sprite cache, read from the running classes; the dynamic loc cache in the low-memory scene-build tail. | all (`client225/` on rev-225) |
| `EmptyOps <cache dir>` | The obj / loc / npc decoders over the cache: non-null empty `op` / `iop` entries (count only: none on any branch). | all |
| `TempModelFlag <cache dir> ...` | The temp model's pick flag across npc and player builds, in high and low memory. | 244, 245.2, 254, 274 |
| `StructRun`, `EntityRun`, `ProjRun` | `LinkList` / doubly linked list / `HashTable` / `LruCache`; the entity classes (routes, hitmarks, the appearance decoder, spot animations); the projectile's flight, bit for bit. | all |
| `JagHash`, `FloatTables`, `ColourTable`, `CamShake` | The archive name hash; the level-experience table and the brightness jitter; the colour table loop; the camera-shake expression searched on rounding boundaries. | all (`CamShake` in `client<R>/` before 254) |
| `ReportError`, `ProgressBar`, `FlameCatch`, `EekSites` | `reporterror` beside a counting HTTP server; the boot progress bar on an off-screen AWT image; the catch-all around the flame loop; the six position-packet checks made to fail. | all (the last three in `client225/` on rev-225) |
| `MinYDefault`, `LagDump`, `CrownStrip` | `minY` out of each `Model` constructor; the `::lag` dump in every state; the chat crown-tag strip. | 244, 245.2, 254, 274 (`CrownStrip` in `client245/`) |
| `NullStrings` | Player options, `isFriend`, the chat functions with a null player name and a null chat sender. | all (`client<R>/` before 254) |
| `TitleKeys`, `ChatNull`, `ShowObject`, `ProjNaN`, `ForceMove`, `ChatSlots`, `EmptyChat` | The client-class findings of 7.4 one by one: the login key loop, empty chat lines, the ground-pile value, the NaN projectile, force movement, the last overhead-chat slot, an empty overhead line. | 225, 244, 245.2 (`client<R>/`; on 254 / 274 the same code was run but the harness is not in the tree) |
| `Script` | The interface-script evaluator on scripts whose arithmetic wraps. | 225, 244, 245.2, 254 |
| `MouseFlush` | The mouse-tracking flush, lifted, on sample runs built to end on each boundary. | 254, 274 |
| `SpotanimWord` | The spotanim word of the player / npc info on both sides of the sign bit. | 225, 254 |
| `OdCadence`, `OrbitHeight` | The on-demand worker thread against a server that never answers (passes per second, resend, teardown); the height map outside the scene and the camera's catch. | 274 |
| `OdValidate`, `BuildFail`, `ChatPrefix` | The on-demand CRC table word and `validate`; the scene build's try / catch and tail; a chat line with stacked colour / effect prefixes. | 245.2 |
| `HeightMap`, `MenuHover`, `TabInput`, `AutoScroll`, `MenuSelect`, `FollowUp`, `BlendWrap`, `LightWrap` | The rev-244-only findings of 7.4. | 244 |
| `TryMove`, `SaveWave`, `BlendRun`, `CertDesc` | The path finder and its three movement packets; `saveWave`; the alpha blends and the fragment id; a note's description. | 225 |
| `callargs.py <java files> <go files>` | Not a harness: lists the client's draw calls on both sides, puts each call's arguments in a common role order and compares the literal ones (176 Java calls at 274, 345 at 254, 351 at 244). Non-literal arguments are not compared. | 244, 245.2, 254, 274 |

**Cache-gated Go tests.** The game cache is not in the repository, so the
tests that need it skip unless an environment variable names it:

| Branch | Variable | Points at | Tests it gates |
|---|---|---|---|
| `rev-225` | `ICONDUMP_TEST_JAGDIR` | the packed 225 client cache directory (the `config`, `models`, `textures` archives and `maps/`) | `world.TestMapBuildJavaRef`, `config.TestLocDynamicCacheEvictionJavaRef` |
| `rev-244` | `ICONDUMP_TEST_CACHE` | a directory with a rev-244 `main_file_cache.dat` / `.idx0-4` | `world3d.TestMapBuildJavaRef`, `config.TestCacheModelsJavaRef`, `config.TestLocDynamicCacheLowMemoryJavaRef`, `pix32.TestRealFontsJavaRef` |
| `rev-245.2` | `ICONDUMP_TEST_CACHE` | the same, rev-245.2 | `world3d.TestMapBuildJavaRef`, `config.TestCacheModelsJavaRef`, `config.TestLocDynamicCacheLowMemoryJavaRef` |
| `rev-254` | `ICONDUMP_TEST_CACHE` | the same, rev-254 | `world.TestMapBuildJavaRef`, `config.TestCacheModelsJavaRef`, `config.TestLocDynamicCacheLowMemoryJavaRef`, `pix32.TestRealFontsJavaRef` |
| `rev-274` | `ICONDUMP_TEST_CACHE` | the same, rev-274 | `world.TestMapBuildJavaRef`, `config.TestCacheModelsJavaRef`, `config.TestLocDynamicCacheLowMemoryJavaRef` |

It is the variable the older icon and triangle goldens already use on each
branch. `MAPRUN_DUMP=<file>` and `CACHEMODELS_DUMP=<file>` (rev-244 and later)
keep the Go side's full lines for a diff against the harness's output; the
committed `CacheModels` fixture is one hash per 64 lines (`blocks`).

Not everything that was run left a harness in the tree. The first-pass io,
sound and config comparisons — `Packet` / `Isaac` / `FileStream` / `BZip2`
vectors, every sound effect of the cache through `Tone` / `JagFX`, every
definition through the config decoders — kept their output as test vectors
(`packet_java_test.go`, the `*JavaRef*` / `*MatchesJava` tests); their
whole-cache results are quoted in the commit messages only, because the data
is the game cache.

### 7.4 Findings and fixes, per revision

One row per commit of each branch's audit range, grouped by area, in commit
order. Reading the rows:

- a `fix` row says what the Java does and what the Go did instead;
- "No defect" rows are comparisons that found the two sides equal and keep
  the run as a test;
- "DEVIATION, not a port" rows make the Go *safer* than the Java on purpose
  (7.5);
- "rev-274 had it before the audit" marks a fix that an earlier pass had put
  on rev-274 only and that the branch comparison found missing here;
- the same finding usually appears on several branches under the same
  subject — each was re-run against that revision's Java, and the counts in
  each commit message are that revision's own.

#### rev-225 — 56 commits, Java `225-clean-GOSCAPE` `cc3781d`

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
| `48fb1ed` | docs: mark two kept differences as DEVIATION; correct GetIcon's comment | Comments only: the kept differences get a `DEVIATION` marker with their reason (see 7.5); a wrong comment about `unlink()` corrected. |
| `181521c` | docs(javaref): index the follow-up harnesses | `tools/javaref/followup/README.md` for this branch's harnesses. |

#### rev-244 — 72 commits, Java `244-GOSCAPE` `01f1608`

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

#### rev-245.2 — 61 commits, Java `245.2-GOSCAPE` `176a85f`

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
| `a3e0d53` | docs: mark the kept differences as DEVIATION; correct GetIcon's comment | Comments only: the kept differences get a `DEVIATION` marker with their reason (see 7.5); a wrong comment about `unlink()` corrected. |
| `9bccd67` | docs(javaref): index the follow-up harnesses; add the draw-call checker | `tools/javaref/followup/README.md` and `callargs.py`, which compares the literal arguments of the client's draw calls between Java and Go by role. |
| `1dceffe` | docs(javaref): index the rev-245.2 client harnesses | `tools/javaref/client245/README.md`. |
| `99fac39` | docs(javaref): keep the chat-prefix harness; note the pin's else-if chains | No Go change: at this pin the chat colour and effect prefixes are tested in `else if` chains where the other four revisions and the Go use consecutive `if`s. Left open (see 7.6). |

#### rev-254 — 65 commits, Java `254-GOSCAPE` `2e62978`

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
| `3021c24` | docs: mark the kept differences as DEVIATION; correct GetSprite's comment | Comments only: the kept differences get a `DEVIATION` marker with their reason (see 7.5); a wrong comment about `unlink()` corrected. |
| `ed26c97` | tools(javaref): callargs.py for the rev-254 signatures, more methods | `callargs.py` re-keyed to the 254 signatures and extended: 345 Java calls, each with a Go call carrying the same literals in the same roles, bar the by-design ones. |

#### rev-274 — 63 commits, Java `274-GOSCAPE` `32f3062`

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
| `9d47be0` | docs: mark the kept differences as DEVIATION; correct GetSprite's comment | Comments only: the kept differences get a `DEVIATION` marker with their reason (see 7.5); a wrong comment about `unlink()` corrected. |
| `e23edc0` | docs(javaref): index the follow-up harnesses; add the draw-call checker | `tools/javaref/followup/README.md` and `callargs.py`, which compares the literal arguments of the client's draw calls between Java and Go by role. |

### 7.5 Deliberate differences that remain

Collected from the `DEVIATION` comments in each branch's Go code and from the
commit messages. "Marked" means the site carries a `DEVIATION` comment
(`grep -rn DEVIATION pkg` on the branch); the others are recorded in a commit
message or a doc comment only. Do not "fix" these back without reading the
reason.

| Difference | Reason | Branches |
|---|---|---|
| The overhead-chat adjustment that Java writes one slot past the line it just stored is skipped for the last slot (marked, `client.go`). | For the 50th line on screen the index is out of range and Java throws out of the draw: the game thread dies and the client freezes. Lines 1..49 are unchanged. | all |
| A chat row whose sender is `null` gets no menu options (marked, `client.go`). | Java calls `equals` on the null sender and throws a `NullPointerException` out of the game loop whenever the mouse is over that row. | all |
| The mouse-tracking flush stops before the sample that would take the payload past 255 bytes and leaves the rest for the next flush (marked, `client.go`). | Java writes every queued sample; past 255 bytes the one-byte length wraps and the server decodes the rest as opcodes — the outgoing packet stream is corrupt. A flush Java sends well-formed is byte-identical. | 254, 274 |
| `Unload` tests the on-demand loader for nil (marked, `client.go`). | Java throws a `NullPointerException` out of `GameShell.shutdown` when unload runs before load created the loader. | 244 |
| JAGGRAB `OpenURL` reads to end-of-stream and closes the socket at once (marked, `client.go`). | Keeps `OpenURL`'s `*bytes.Reader` contract; Java hands back a stream and closes it on the next call. A server that answered without closing the connection would satisfy Java and time out here. | 274 |
| The label transform of a model without vertex labels is a no-op (marked, `model.go`). | Java throws a `NullPointerException` out of the draw call on the game thread for a two-animation blend of such a model. The cache has such npcs (47 at 274; 34 at 244, 245.2 and 254). | all |
| A note whose linked obj has a null name is described as "a null" (marked, `objtype.go`). | Java throws a `NullPointerException` at `name.charAt(0)`. | all |
| `LruCache.Delete` (the obj icon cache's stale-sprite path) frees the slot at once (marked, `lrucache.go`, `objtype.go`); a `Put` under a key already present likewise differs. | Java's `unlink()` takes the node out of the hash bucket only and its slot is not given back until the list evicts it. A standing decision: it changes when icons are evicted and re-rendered, never which pixels they have. | all |
| `OnDemand.Cycle` has no 65000-byte inflate cap and hands a corrupt entry on with nil data (marked, `ondemand.go`). | Java throws `RuntimeException("buffer overflow!")` / `("error unzipping")`, uncaught on the game thread. | 244, 245.2, 254, 274 |
| The on-demand socket is dialled on a goroutine; an unwritten request is retried on the next pass instead of having its cycle reset (marked twice, `ondemand.go`). | Java dials and handshakes synchronously on its worker thread and always writes. | 274 |
| The on-demand pump does a pass every frame; the socket resend / teardown / heartbeat tail is absent (package doc, the "WS1" deviation). | These branches replace the socket transport with the `/ondemand.zip` bundle; Java's worker sleeps 50 ms before a pass while its cache is idle, so `Od-cycle` in the `::lag` dump can advance faster here. | 244, 245.2, 254 |
| `ReportErrorFunc` returns at once; the `!active` early return is not ported (marked, `signlink.go`). | Java holds the caller for one 50 ms signlink poll while its doomed request is picked up. Nothing is sent on either side. | all |
| `CacheLoad` / `CacheSave` key the store by the plain name, not by `gethash` (marked, `signlink.go`; predates the audit). | Readable cache keys matching the browser client. | all |
| The sound-effect volume slider works (marked, `audio/wave_native.go`, `wave_js.go`; predates the audit). | `wavevol` is dead in Java 244 and its consumer is gone from 245.2; the Go audio seam applies the published volume. | 244, 245.2, 254, 274 |
| The projectile's launch arithmetic is not bit-reproducible (marked, `clientproj.go` / `projectileentity.go`). | `Math.tan` is specified to 1 ulp and `math.Tan` is another implementation: 78 of the 256 launch angles differ by one ulp from JDK 25 on plain amd64, 76 with `GOAMD64=v3`. Visible only when a truncated coordinate sits on an integer boundary. Marked "needs a decision". | all |
| `saveWave`'s second reject, a busy request slot, is not reproduced (documented at the site). | The in-memory audio seam has no request slot to be busy. | 225, 244, 245.2 |
| The `::lag` dump always prints `intex` as 0. | It counts the `InterruptedException`s of the run loop's `Thread.sleep`; `time.Sleep` cannot be interrupted, and nothing in the Java client interrupts that thread either. | 244, 245.2, 254, 274 |
| The recovers that port the scene build's and the flame loop's empty `catch` log the swallowed panic. | Java is silent; the log line keeps a failure caused by a porting error visible. | all |
| The boot progress bar's text is drawn in the port's boot font. | Java draws it in Helvetica bold 13 through AWT; there are no AWT fonts here. The bar's geometry is Java's. | all |
| A config `op` / `iop` entry decoded as the empty string is held as "" like an absent one. | Java keeps an empty option as a non-null entry (only "hidden" becomes null). `EmptyOps` finds 0 empty entries in every revision's cache, so the two cannot be told apart for these caches and the convention is left alone. | all |
| `toSentenceCase` and `WordPack.pack` lower-case with `strings.ToLower`. | Differs from Java's `toLowerCase` for 'İ' (U+0130) and a word-final 'Σ' only; their input is typed chat, which the client limits to ASCII. | all |
| Each entity animates into its own model instead of Java's one static temp model; the temp model's pick flag is carried separately, and its bounds start at zero where Java's `set()` leaves the previous user's. | The port's standing design; every caller of `set()` recomputes the bounds before use. | 244, 245.2, 254, 274 |
| A `PixFont` char from 256 up is drawn as glyph 74 with the width of char 0. | Java indexes its lookup tables with the char and throws; the client holds Latin-1 text only. | 254 |
| `BZip2State.len` is unsigned. | Java's is a signed byte; they differ only for a code length above 127, which no valid stream has (every bzip2 stream of the 225 cache decodes identically). | 225 |
| One product of the occlusion test is left in 64 bits. | In Java it can pass 2^31 under a cutscene camera above about 55000 units, for points at or beyond the edge of what the client tests; no run produced a differing answer. | 225, 274 |

Closed by the audit, so no longer a difference: the dynamic loc model cache
(256 entries, was marked `DEVIATION`; now Java's 30 on every branch — the
last commit of each range, "fix(loctype): the dynamic loc model cache holds
30 models, as Java's") and the unported `::lag` dump ("feat(client): port
the ::lag console dump", every branch but rev-225).

### 7.6 Open, or not compared

**Waiting for a decision**

- `Math.tan` in the projectile launch (7.5): left as it is and marked "needs
  a decision" on every branch.
- rev-245.2: at the pin the chat colour and effect prefixes are tested in
  `else if` chains ("red:green:hello" is a red "Green:hello"); the 225, 244,
  254 and 274 sources and the Go on rev-245.2 use consecutive `if`s. Which
  side is right about the real 245.2 client is undecided, and no test pins
  either (`99fac39`, "docs(javaref): keep the chat-prefix harness; note the
  pin's else-if chains"). The same question applies to the drag-area test of
  `handleMouseInput` (`tools/javaref/client245/README.md`).

**Not executed**

- **arm64.** No arm64 machine or emulator was available: on that target the
  fusion fixes are checked by the absence of fused instructions in the
  generated assembly only, and `client.go` could not even be cross-compiled
  (cgo) — its floating-point expressions were enumerated from the Java
  source. `GOAMD64=v3` was executed.
- **A game server.** No commit message of the five ranges records a run of
  the client against a server after the fixes; the evidence is harness and
  test runs. rev-244's reordered `Load` (`072d927`, "fix(client): load in the
  244 order, with the 244 progress bar") says so explicitly: verified by
  reading, no test, never run against a file server. By the rule in
  `PORTING-LESSONS.md` §5 (re-run the host smoke test after a fix pass) that
  run is still to be done on every branch.
- The standard library's `math.Sin` / `Cos` / `Tan` / `Atan2` / `Pow` are not
  bit-identical to the JDK's on any target (nor are Java's `Math` and
  `StrictMath` to each other). No difference survived the `(int)` casts in
  the sound runs; elsewhere it is unmeasured.

**Compared by reading only** (the messages mark each as READ)

- rev-274: the Go side of the "null" name concatenations in `client.go`; the
  tutorial-message consumers, the `drawChat` "null:" branch and the overhead
  chat predicate; the 34 `centreStringTag` draw calls; `Client.unload`,
  `drawError`, `showLoadError`; that the flame pixels only reach
  `PixMap.Draw` and masked blends; `ClientLocAnim` and the `getTempModel`
  methods of the entity classes. Java nulls `fileStreams[0]` when writing a
  downloaded archive fails, which would switch the on-demand worker back to
  20 ms passes; the Go cache handle is fixed at construction (not changed).
- rev-254: the server-side half of the mouse-tracking finding (how the engine
  reads the packet) was not re-checked for a 254 server.
- rev-245.2: the reading comparisons listed in rev-274's entity commit were
  not repeated there.
- rev-244: the reload-banner branch of `getJagFile` (it never returns);
  `World3D.reset` / `unload`; `ObjType.getModel`'s scale call (no obj of the
  cache has a resize other than 128).
- rev-225: the lighting products of `Model` (the generated arguments do not
  overflow them); `World3D.reset` / `unload`; three scene-graph mutations the
  generated scenes did not detect (the `+ 2` in `locVisible`'s z, `>=`
  against `>` in the back decoration test, the second-level pass of
  `mergeLocNormals`).

**Not covered by a harness**

- `MapRun` stops at the map loader: the client class's part of the scene
  build (the ground-obj pass, the post-build loc corrections) and the
  low-memory model unload of its tail are outside it.
- `callargs.py` compares literal arguments only.
- rev-225 has no whole-cache icon / model comparison (`CacheModels` exists
  from rev-244 on) and no `::lag` port.
- The whole-cache io, sound and config-decoder runs are not repeatable from
  the tree (7.3): their drivers were not committed.
