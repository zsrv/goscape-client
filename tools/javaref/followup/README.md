# javaref/followup — Java reference harnesses of the audit follow-ups

Small Java programs that run the **unmodified** reference client classes
(LostCityRS/Client-Java, the 245.2 tree at commit `176a85f`), or a method body
lifted verbatim out of the source where the method cannot be called on its
own, and print what they compute. The Go tests named in the table take their
expected values from this output.

Compile the reference sources once, then a harness against them:

    javac -nowarn -d <classes> $(find <Client-Java>/src/main/java -name '*.java')
    javac -nowarn -cp <classes> -d <classes> tools/javaref/followup/<Name>.java
    java -Djava.awt.headless=true -cp <classes> <Name> [arguments]

Harnesses that take `<cache dir>` read a rev-245.2 `main_file_cache.dat` /
`.idx0-4`. Some allocate a class without running its constructor
(`sun.misc.Unsafe.allocateInstance`), since `Client` is an applet.
`ReportError` starts the signlink thread, which creates `.file_store_32` in
the working directory when no other cache root exists: run it from a scratch
directory.

| harness | reference code run | Go test / fixture |
|---|---|---|
| `TempModelFlag <cache dir> npc\|high\|low <size-2 npc> <size-5 npc> <size-1 npc>` | `NpcType.getModel`, `ClientNpc` / `ClientPlayer.getModel`: `Model.empty.picking` across builds | `npctype.TestGetModelPickingFlagIsSticky`, `playerentity.TestPlayerSetsTempModelPicking` (`... 49 50 0`) |
| `MinYDefault` | `ModelSource.minY` of a `Model` out of each constructor and after `set` | `model.TestMinYBeforeBounds` |
| `ReportError` | `signlink.reporterror` beside a counting HTTP server | `signlink.TestReportErrorSendsNothing` |
| `EmptyOps <cache dir>` | `ObjType` / `LocType` / `NpcType` decoders: non-null empty `op` / `iop` entries in the cache | (count only: none) |
| `OdValidate` | `Packet.g4` of a CRC table word and `OnDemand.validate` for payloads with and without a top-bit CRC | `ondemand.TestCachedFileWithTopBitCRCValidates` |
| `JagHash` | `Jagfile.read`'s name hash, lifted and checked against the class | `io.TestJagfileReadNameHash` |
| `FloatTables` | the brightness jitter (`Pix3D.java:253`): draws where the other addition order, or a fused multiply-subtract, rounds differently | `pix3d.TestJitterBrightness` |
| `ColourTable` | `Pix3D.initColourTable`'s loop and `gammaCorrect`, lifted without the random jitter | `pix3d.TestColourTableJavaRef` |
| `ProjRun <flights> [full]` | `ClientProj` constructor, `updateVelocity`, `update`; `Math.tan` of the 256 launch angles | `entity.TestClientProjJavaRef`, `entity/testdata/javaref_proj.txt` (`ProjRun 60`) |
| `EntityRun <rounds>` | `ClientEntity.move` / `step` / `hit` / `clearRoute`, `ClientPlayer.read`, `MapSpotAnim` | `playerentity.TestEntityJavaRef`, `playerentity/testdata/javaref_entity.txt` (`EntityRun 25`) |
| `StructRun <ops>` | `LinkList`, `DoublyLinkList`, `HashTable`, `LruCache` | `datastruct.TestStructJavaRef`, `hashtable.TestHashTableJavaRef`, `datastruct/testdata/javaref_struct.txt` (`StructRun 3000`) |
| `CacheModels <cache dir> <out> [blocks]` | `ObjType.getIcon` for every obj (stack counts, outlines, cert link) and every model the config classes build: `ObjType` (lit / inventory / worn / head), `NpcType` (plain, head, animated, walk-merged), `IdkType`, `SpotAnimType`, `LocType` (shapes x rotations, hill-skewed, animated), `Component` (plain, animated, npc head / obj / player head model types) | `config_test.TestCacheModelsJavaRef`, `config/testdata/javaref_cachemodels.txt` (`CacheModels <cache> <out> blocks`; needs `ICONDUMP_TEST_CACHE`) |
| `ProgressBar <width> <height> <percent>...` | the rectangles of `GameShell.drawProgress` on an off-screen AWT image | `client.TestDrawProgressGameShell_BarGeometry` (`ProgressBar 789 532 0 25 100`) |
| `FlameCatch` | `Client.runFlames` with no flame buffers: the catch-all around the flame loop, and `flameCycle` after it | `client.TestRunFlamesSwallowsLoopFailure` |
| `LocCache <cache dir>` | the capacity of each config model / sprite cache, from the running classes; the 30-entry `LocType.modelCacheDynamic` in the low-memory scene-build tail: an animated loc's frame asked for again after n other loc models were built, the static cache cleared and its files unloaded | `config.TestCacheCapacitiesJavaRef`, `config.TestLocDynamicCacheLowMemoryJavaRef` |
| `EekSites` | the six protocol checks of `Client.getNpcPos` / `getNpcPosOldVis` / `getPlayerPos` / `getPlayerOldVis` made to fail: the line each reports and the `RuntimeException("eek")` it throws | `client.TestPosPacketChecksThrowEek` |
| `LagDump` | the "::lag" console dump: `Client.lag` (bare, and with an `OnDemand` and a stream), `ClientStream.debug` in four states over a loopback socket, `Client.handleInputKey` with "::lag" entered at staffmodlevel 2 and 0, `OnDemand.cycle` around the worker's passes, `drawCycle` across `Client.draw`, and the dump of the real `GameShell.run` loop driven by a counting subclass | `client.TestLagJavaRef`, `TestLagCommandJavaRef`, `TestShellDebugJavaRef`, `TestDrawCycleJavaRef`, `clientstream.TestDebugJavaRef`, `ondemand.TestCycleCountJavaRef`; `client/testdata/javaref_lag.txt` (`LagDump`, standard output) |

`callargs.py <Client.java> <client.go>` is not a harness: it lists the call
sites of seventeen `Pix2D` / `PixFont` / `Pix8` / `Pix32` drawing methods on
both sides, puts each call's arguments in a common order (x, y, width, height,
colour, text, ...; the two signatures order them differently) and compares the
literal arguments as multisets. It reports a Java call with no Go call carrying
the same literals in the same roles. Non-literal arguments are not compared.
