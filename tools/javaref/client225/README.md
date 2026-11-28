# javaref/client225 — Java reference harnesses for the rev-225 client class

Small Java programs that print what the reference client computes
(LostCityRS/Client-Java, branch `225-clean`, commit `cc3781d`). The Go tests
named in the table take their expected values from this output.

Two kinds:

- **class** harnesses call the **unmodified** reference methods on a
  `deob.client` allocated without its constructor
  (`sun.misc.Unsafe.allocateInstance` — `client` is an applet);
- **lifted** harnesses hold a method body or fragment copied verbatim out of
  the reference source (`this.` / `super.` removed), where the method cannot
  be called on its own. The header comment of each names the file and lines.

Compile the reference sources once, then a harness against them:

    javac -nowarn -encoding UTF-8 -d <classes> $(find <Client-Java>/src/main/java -name '*.java')
    javac -nowarn -encoding UTF-8 -cp <classes> -d <classes> tools/javaref/client225/<Name>.java
    java -cp <classes> <Name> [arguments]

| harness | kind | reference code run | Go test / fixture |
|---|---|---|---|
| `TitleKeys` | lifted | the login-form key loop of `updateTitle` (`client.java:3000-3033`) | `client.TestUpdateTitleKeysCountChars` |
| `ChatNull` | lifted | `addMessage`, `handleChatMouseInput`, `handlePrivateChatInput` (`7909-7925`, `2525-2591`, `5552-5591`) | `client.TestChatEmptyMessageIsNotNull` |
| `ShowObject` | lifted | the top-of-pile selection of `sortObjStacks` (`8477-8490`) | `client.TestSortObjStacksValueWrapsInt32` |
| `ProjNaN` | lifted | `ProjectileEntity.updateVelocity` / `update` (`ProjectileEntity.java:98-126`) and the `(int)` casts of `pushProjectiles` (`client.java:6449`) | `client.TestPushProjectilesZeroLengthFlight`, `TestJavaD2I` |
| `ForceMove` | lifted | `updateForceMovement`, `startForceMovement` (`4378-4426`) | `client.TestForceMovement` |
| `ChatSlots` | lifted | the overhead-chat store of `draw2DEntityElements` (`1307-1323`) in its last slot | `client.TestDraw2DEntityElementsLastChatSlot` |
| `NullStrings` | class | `addPlayerOptions`, `isFriend`, `addMessage`, `handleChatMouseInput`, `addFriend` with a null player name and a null chat sender | `client.TestPlayerNameIsNullUntilAppearance` |
| `EmptyChat` | class | `draw2DEntityElements`, `updateEntityChats` with an empty overhead chat line | `client.TestDraw2DEntityElementsEmptyChatTakesASlot` |
| `CamShake` | lifted | the camera-shake expression of `drawScene` (`2075`), boundary search; the level-experience loop (`10629-10635`) | `client.TestCamShakeOffset`, `TestLevelExperienceJavaRef` |
| `Script` | class | `executeClientscript1`, `getIntString`, `executeInterfaceScript` on scripts whose arithmetic wraps | `client.TestExecuteClientscript1JavaRef` |
| `SaveWave` | class | `saveWave` with `signlink.wavesave` behind it: a null buffer, lengths on both sides of the 2,000,000-byte limit, a busy request slot | `client.TestSaveWaveRejectsOversizeLikeJava` |
| `FlameCatch` | class | `runFlames` with the loop condition set and no flame buffers: the catch-all around the flame thread's loop (`6697-6722`) | `client.TestRunFlamesSwallowsLoopFailure` |
| `ProgressBar <width> <height> <percent>...` | lifted | the rectangles of `GameShell.drawProgress` (`GameShell.java:550-556`), onto an off-screen `java.awt.Graphics` | `client.TestDrawProgressGameShell_BarGeometry` |
| `SpotanimWord` | class | `getPlayerExtended` / `getNpcPosExtended` with a spotanim word on both sides of the sign bit (`10532-10545`, `1598-1611`) | `client.TestSpotanimWordIsSigned` |
| `TryMove <cases>` | class | `tryMove`: the path finder and the three movement packets it writes | `client.TestTryMoveJavaRef`, `pkg/jagex2/client/testdata/javaref_trymove.txt` (`TryMove 400`, below the three `#` header lines) |
| `EekSites` | class | the six protocol checks of `getNpcPos` / `getNpcPosOldVis` / `getPlayer` / `getPlayerOldVis` made to fail: the line each reports and the `RuntimeException("eek")` it throws (`client.java:3599-3608`, `3697-3700`, `7859-7868`, `8355-8358`) | `client.TestPosPacketChecksThrowEek` |
| `LocCache <packed client dir>` | class | the capacity of each config model / sprite cache, from the running classes; the 30-entry `LocType.modelCacheDynamic` (`LocType.java:88`): an animated loc's frame asked for again after n other loc models were built — the cached object or a rebuilt one | `config.TestCacheCapacitiesJavaRef`, `config.TestLocDynamicCacheEvictionJavaRef` |
