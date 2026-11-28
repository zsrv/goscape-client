# javaref/followup — Java reference harnesses of the audit follow-ups

Small Java programs that run the **unmodified** reference client classes
(LostCityRS/Client-Java, revision 254, commit `2e62978`), or a method
body lifted verbatim out of `Client.java` where the method cannot be called on
its own, and print what they compute. The Go tests named in the table take
their expected values from this output.

Compile the reference sources once, then a harness against them:

    javac -nowarn -d <classes> $(find <Client-Java>/src/main/java -name '*.java')
    javac -nowarn -cp <classes> -d <classes> tools/javaref/followup/<Name>.java
    java -cp <classes> <Name> [arguments]

Harnesses that take `<cache dir>` read a rev-254 `main_file_cache.dat` /
`.idx0-4`. Some allocate a config object without running its constructor
(`sun.misc.Unsafe.allocateInstance`), since `Client` is an applet. Harnesses
that write temporary files use `java.io.tmpdir`.

| harness | reference code run | Go test / fixture |
|---|---|---|
| `TempModelFlag <cache dir> high\|low\|lowmog\|highmog` | `NpcType.getTempModel`, `ClientNpc` / `ClientPlayer.getTempModel`: `Model.empty.useAABBMouseCheck` across builds | `playerentity.TestPlayerSetsTempModelMouseCheck` |
| `ReportError` | `signlink.reporterror` beside a counting HTTP server | `signlink.TestReportErrorSendsNothing` |
| `EmptyOps <cache dir>` | `ObjType` / `LocType` / `NpcType` decoders: non-null empty `op` / `iop` entries in the cache | (count only: none) |
| `JagHash` | `JagFile.read`'s name hash, lifted | `io.TestJagFileReadNameHash` |
| `FloatTables` | the level-experience loop (`Client.java:1285-1291`); the brightness jitter (`Pix3D.java:252`) | `pix3d.TestJitterBrightness` (the level table is for the client-class test) |
| `ColourTable` | `Pix3D.initColourTable`'s loop and `gammaCorrect`, lifted without the random jitter | `pix3d.TestColourTableJavaRef` |
| `ProjRun <flights> [full]` | `ClientProj` constructor, `setTarget`, `move`; `Math.tan` of the 256 launch angles | `entity.TestClientProjJavaRef`, `entity/testdata/javaref_proj.txt` (`ProjRun 60`) |
| `EntityRun <rounds>` | `ClientEntity.teleport` / `moveCode` / `addHitmark` / `abortRoute`, `ClientPlayer.setAppearance`, `MapSpotAnim` | `playerentity.TestEntityJavaRef`, `playerentity/testdata/javaref_entity.txt` (`EntityRun 25`) |
| `StructRun <ops>` | `LinkList`, `DoublyLinkList`, `HashTable`, `LruCache` | `datastruct.TestStructJavaRef`, `hashtable.TestHashTableJavaRef`, `datastruct/testdata/javaref_struct.txt` (`StructRun 3000`) |
| `CrownStrip` | the two statements that strip `@cr1@` / `@cr2@` from a chat sender (`Client.java:3490-3497`, `3546-3553`, `6005-6012`, `10692-10699`), lifted | `client.TestCrownTagStrip` |
| `ProgressBar <width> <height> <percent>...` | the rectangles of `GameShell.drawProgress` (`GameShell.java:583-593`), lifted onto an off-screen `java.awt.Graphics` | `client.TestDrawProgressGameShell_BarGeometry` |
| `MinYDefault` | `ModelSource.minY` of a `Model` fresh out of each constructor and after `set` | `model.TestMinYBeforeBounds` |
| `FlameCatch` | `Client.renderFlames` with the loop condition set and no flame buffers: the catch-all around the flame thread's loop, and `flameCycle` after it | `client.TestRenderFlamesSwallowsLoopFailure` |
| `LocCache <cache dir>` | the capacity of each config model / sprite cache, from the running classes; the 30-entry `LocType.mc2` in the low-memory scene-build tail: an animated loc's frame asked for again after n other loc models were built, the static cache cleared and its files unloaded | `config.TestCacheCapacitiesJavaRef`, `config.TestLocDynamicCacheLowMemoryJavaRef` |
| `EekSites` | the six protocol checks of `Client.getNpcPos` / `getNpcPosOldVis` / `getPlayerPos` / `getPlayerOldVis` made to fail: the line each reports and the `RuntimeException("eek")` it throws | `client.TestPosPacketChecksThrowEek` |
| `LagDump` | the "::lag" console dump: `Client.lag` (bare, and with an `OnDemand` and a stream), `ClientStream.debug` in four states over a loopback socket, `Client.handleInputKey` with "::lag" entered at staffmodlevel 2 and 0, `OnDemand.cycle` around the worker's passes, `drawCycle` across `Client.draw`, and the dump of the real `GameShell.run` loop driven by a counting subclass | `client.TestLagJavaRef`, `TestLagCommandJavaRef`, `TestShellDebugJavaRef`, `TestDrawCycleJavaRef`, `clientstream.TestDebugJavaRef`, `ondemand.TestCycleCountJavaRef`; `client/testdata/javaref_lag.txt` (`LagDump`, standard output) |
| `SpotanimWord` | `Client.getPlayerExtendedInfo` / `getNpcPosExtended` with a spotanim word on both sides of the sign bit | `client.TestSpotanimWordIsSigned` |
| `CacheModels <cache dir> <out> [blocks]` | over the whole cache: `ObjType.getSprite` (every obj, each stack count, cached, outlined, cert-link), `ObjType.getModel` / `getInvModel` / `getWearModelNoCheck` / `getHeadModelNoCheck`, `NpcType.getTempModel` (plain, animated, walk merge) / `getHead`, `IdkType`, `SpotAnimType.getTempModel`, `LocType.getModel` (every shape and rotation, hill skew, animated), `IfType.getTempModel` (cache components, and model types 1-5 over every npc and obj) | `config.TestCacheModelsJavaRef`, `pkg/jagex2/config/testdata/javaref_cachemodels.txt` (`CacheModels <cache> <fixture> blocks`) |

The harnesses of the rev-274 audit that drive the client class itself
(`OdCadence`, `NullStrings`, `MouseFlush`, `CamShake`) are not on this list:
they belong to the client-class backport.

`CacheModels` prints one line per obj / npc / loc / ... with a 64-bit hash of
every pixel of each icon and of every array of each model (25 MB for the
rev-254 cache); with `blocks` it prints one `String.hashCode` per 64 lines of a
kind instead, which is the committed fixture. The Go test prints the same
lines (`CACHEMODELS_DUMP=<file>` keeps them, to diff against the harness's full
output) and needs the cache (`ICONDUMP_TEST_CACHE`). `initColourTable` is
copied into the harness without its `Math.random()` term.

`callargs.py <java files> <go files>` (comma-separated lists) is not a harness:
it lists the call sites of the `Pix2D` / `PixFont` / `Pix8` / `Pix32` drawing
methods, of `Pix2D.setClipping`, `Pix3D.initWH`, `Model.objRender`,
`PixMap.draw` and of the `PixMap` / `Pix32` / `Pix8` / `PixFont` constructors
on both sides, puts each call's arguments in a common role order (x, y, width,
height, colour, text, ...; the rev-254 Java signatures and the Go ones order
them differently) and compares the literal arguments as multisets. It reports
a Java call with no Go call carrying the same literals in the same roles
(`J`), and a Go call with no Java call (`G`). Non-literal arguments are not
compared.

    python3 tools/javaref/followup/callargs.py \
        <Client-Java>/src/main/java/jagex2/client/Client.java,<...>/client/GameShell.java,<...>/config/ObjType.java,<...>/config/IfType.java \
        pkg/jagex2/client/client.go,pkg/jagex2/client/gameshell.go,pkg/jagex2/config/objtype/objtype.go,pkg/jagex2/config/iftype/iftype.go

At `2e62978` every one of the 345 Java calls has its Go call except, by
design: three of the five `areaViewport.draw(4, 4)` (the Go presents the
retained screen through `presentLoadingMessage` instead), and the
`new PixMap` / `new Pix32(byte[], Component)` forms that have no Go
counterpart with the same arity (`GameShell.drawArea`, the JPEG constructor).
The Go-only calls it lists are the window backend's (the overlay PixMap, the
per-frame re-blits of the title and chat areas) and
`DrawProgressGameShell`, whose Java draws on a `java.awt.Graphics`.
