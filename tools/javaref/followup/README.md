# javaref/followup — Java reference harnesses of the audit follow-ups

Small Java programs that run the **unmodified** reference client classes
(LostCityRS/Client-Java, branch `289`, commit `6834c72`), or a method
body lifted verbatim out of `Client.java` where the method cannot be called on
its own, and print what they compute. The Go tests named in the table take
their expected values from this output.

Compile the reference sources once, then a harness against them:

    javac -nowarn -d <classes> $(find <Client-Java>/src/main/java -name '*.java')
    javac -nowarn -cp <classes> -d <classes> tools/javaref/followup/<Name>.java
    java -cp <classes> <Name> [arguments]

Harnesses that take `<cache dir>` read a rev-289 `main_file_cache.dat` /
`.idx0-4`. Several allocate a `Client` without running its constructor
(`sun.misc.Unsafe.allocateInstance`), since `Client` is an applet. Harnesses
that write temporary files use `java.io.tmpdir`.

Line numbers marked `@32f3062`, here and in the harnesses, are those of the 274
source, where a statement was first lifted or run; the lifted statements read
the same in 289 (apart from names), and every harness that calls the client
runs against the 289 classes. Two things of the 289 source are the
deobfuscation's and not the client's: `LruCache` takes its capacity from a
constant (50000) instead of from its constructor, so `StructRun` and `LocCache`
set the room by hand; and `ClientLocAnim.getTempModel` reads the frame of an
animation it has just ended (a null one), where the TypeScript client, and this
port, draw the loc without a frame as in 274.

| harness | reference code run | Go test / fixture |
|---|---|---|
| `TempModelFlag <cache dir> high\|low\|lowmog\|highmog` | `NpcType.getTempModel`, `ClientNpc` / `ClientPlayer.getTempModel`: `Model.tempModel.useAABBMouseCheck` across builds | `playerentity.TestPlayerSetsTempModelMouseCheck` |
| `ReportError` | `signlink.reporterror` beside a counting HTTP server | `signlink.TestReportErrorSendsNothing` |
| `OdCadence <cache dir> cache\|nocache <seconds>` | the `OnDemand` worker thread against a server that never answers: passes per second, resend interval, teardown time | `ondemand.TestRun_PassCadence`, `TestRun_IdleCacheResendAndTeardownTiming` |
| `NullStrings` | `Client.addPlayerOptions`, `isFriend`, `addChat`, `addChatOptions` with null names, a null chat username, an empty player option | `client.TestPlayerNameIsNullUntilAppearance`, `TestEmptyPlayerOptionIsAnOption` |
| `EmptyOps <cache dir>` | `ObjType` / `LocType` / `NpcType` decoders: non-null empty `op` / `iop` entries in the cache | (count only: none) |
| `MouseFlush` | the mouse-tracking flush of the game loop, lifted (`Client.java:3230-3291`) | `client.TestMouseTrackingFlush` |
| `CamShake` | the camera-shake expression (`Client.java:2710`), boundary search | `client.TestCamShakeOffset` |
| `JagHash` | `JagFile.read`'s name hash, lifted | `io.TestJagFileReadNameHash` |
| `FloatTables` | the level-experience loop (`Client.java:1293-1299`); the brightness jitter (`Pix3D.java:272`) | `client.TestLevelExperienceJavaRef`, `pix3d.TestJitterBrightness` |
| `ColourTable` | `Pix3D.initColourTable`'s loop and `gammaCorrect`, lifted without the random jitter | `pix3d.TestColourTableJavaRef` |
| `ProjRun <flights> [full]` | `ClientProj` constructor, `setTarget`, `move`; `Math.tan` of the 256 launch angles | `entity.TestClientProjJavaRef`, `entity/testdata/javaref_proj.txt` (`ProjRun 60`) |
| `EntityRun <rounds>` | `ClientEntity.teleport` / `moveCode` / `addHitmark` / `abortRoute`, `ClientPlayer.setAppearance`, `MapSpotAnim` | `playerentity.TestEntityJavaRef`, `playerentity/testdata/javaref_entity.txt` (`EntityRun 25`) |
| `StructRun <ops>` | `LinkList`, `LinkList2`, `HashTable`, `LruCache` | `datastruct.TestStructJavaRef`, `hashtable.TestHashTableJavaRef`, `datastruct/testdata/javaref_struct.txt` (`StructRun 3000`) |
| `CrownStrip` | the two statements that strip `@cr1@` / `@cr2@` from a chat sender (`Client.java:4983-4990`, `6201-6208`, `6461-6466`, `6769-6774`), lifted | `client.TestCrownTagStrip` |
| `OrbitHeight [<out>]` | `Client.getAvH` over a formula-filled height map, points inside and outside the scene; `Client.followCamera` made to throw inside its try block (the `glfc_ex` report and the rethrown "eek") | `client.TestGetHeightMapYJavaRef`, `client/testdata/javaref_heightmap.txt`; `client.TestUpdateOrbitCameraRethrowsEek` |
| `MinYDefault` | `ModelSource.minY` of a `Model` fresh out of each constructor and after `set` | `model.TestMinYBeforeBounds` |
| `ProgressBar <width> <height> <percent>...` | the rectangles of `GameShell.messageBox` (`GameShell.java:575-580`), lifted onto an off-screen `java.awt.Graphics` | `client.TestMessageBoxGameShell_BarGeometry` |
| `FlameCatch` | `Client.renderFlames` with the loop condition set and no flame buffers: the catch-all around the flame thread's loop, and `flameCycle` after it | `client.TestRenderFlamesSwallowsLoopFailure` |
| `LocCache <cache dir>` | the 30-entry `LocType.mc2` in the low-memory scene-build tail: an animated loc's frame asked for again after n other loc models were built, the static cache cleared and its files unloaded | `config.TestLocDynamicCacheLowMemoryJavaRef` (`TestCacheCapacitiesJavaRef` has the capacities the 274 classes had; 289 passes the same numbers) |
| `EekSites` | the six protocol checks of `Client.getNpcPos` / `getNpcPosOldVis` / `getPlayerPos` / `getPlayerPosOldVis` made to fail: the line each reports and the `RuntimeException("eek")` it throws | `client.TestPosPacketChecksThrowEek` |
| `LagDump` | the "::lag" console dump: `Client.lag` (bare, and with an `OnDemand` and a stream), `ClientStream.debug` in four states over a loopback socket, `Client.handleInputKey` with "::lag" entered at staffmodlevel 2 and 0, `OnDemand.cycle` around the worker's passes, `drawCycle` across `Client.maindraw`, and the dump of the real `GameShell.run` loop driven by a counting subclass | `client.TestLagJavaRef`, `TestLagCommandJavaRef`, `TestShellDebugJavaRef`, `TestDrawCycleJavaRef`, `clientstream.TestDebugJavaRef`, `ondemand.TestCycleCountJavaRef`; `client/testdata/javaref_lag.txt` (`LagDump`, standard output) |
| `CacheModels <cache dir> <out> [blocks]` | over the whole cache: `ObjType.getSprite` (every obj, each stack count, cached, outlined, cert-link), `ObjType.getModelLit` / `getModelUnlit` / `getWearModelNoCheck` / `getHeadModelNoCheck`, `NpcType.getTempModel` (plain, animated, walk merge) / `getHead`, `IdkType`, `SpotType.getTempModel2`, `LocType.getModel` (every shape and rotation, hill skew, animated), `IfType.getTempModel` (cache components, and model types 1-5 over every npc and obj) | `config.TestCacheModelsJavaRef`, `pkg/jagex2/config/testdata/javaref_cachemodels.txt` (`CacheModels <cache> <fixture> blocks`) |
| `Rev289` | what is new in 289: the chat prefixes and `Client.addChat`'s sanitised text, `SOUND_AREA`, teams (worn objs, attack option), the ignore list, `:chalreq:`, `IF_SETOBJECT` 65535, the wider inventory packets, the head of a transformed player, a player's `~` say, the menu of a loc that shows as another | `client.TestRev289JavaRef`, `client/testdata/javaref_rev289.txt` |

`callargs.py <Client.java> <client.go>` is not a harness: it lists the call
sites of sixteen `Pix2D` / `PixFont` / `Pix8` / `Pix32` drawing methods on both
sides, puts each call's arguments in a common order (x, y, width, height,
colour, text, ...; the two signatures order them differently) and compares the
literal arguments as multisets. It reports a Java call with no Go call carrying
the same literals in the same roles. Non-literal arguments are not compared.
