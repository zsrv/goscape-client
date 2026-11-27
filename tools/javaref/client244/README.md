# javaref/client244 — Java reference harnesses for the rev-244 client class

Small Java programs that print what the reference client computes
(LostCityRS/Client-Java, rev 244, commit `01f1608`). The Go tests named in
the table take their expected values from this output.

Two kinds:

- **class** harnesses (`*.java`) call the **unmodified** reference methods on
  a `jagex2.client.Client` allocated without its constructor
  (`sun.misc.Unsafe.allocateInstance` — `Client` is an applet);
- **lifted** harnesses (`*.java.in`) hold a `//@LIFT a-b` or `//@LIFTM name`
  marker where `lift.py` pastes the named lines / method of the reference
  source verbatim (`super.` becomes `this.`, `@ObfuscatedName` lines are
  dropped), for code that cannot be called on its own.

    tools/javaref/client244/run.sh <Client-Java checkout at 01f1608> <scratch dir>

compiles the reference, lifts, compiles and runs every harness and leaves
`<Name>.txt` in the scratch dir. Needs a JDK (25 was used) and python3.

| harness | kind | reference code run | Go test / fixture |
|---|---|---|---|
| `TitleKeys` | lifted | the login-form key loop of `titleScreenLoop` (`Client.java:2529-2576`) | `client.TestUpdateTitleKeysCountChars` |
| `ChatNull` | lifted | `handlePrivateChatInput`, `handleChatMouseInput`, `addMessage` (`3723-3779`, `3782-3863`, `12110-12129`) | `client.TestChatEmptyMessageIsNotNull` |
| `ShowObject` | lifted | the top-of-pile selection of `sortObjStacks` (`8896-8911`) | `client.TestSortObjStacksValueWrapsInt32` |
| `ProjNaN` | lifted | `ClientProj.updateVelocity` / `update` (`ClientProj.java:103-133`) and the `(int)` casts of `pushProjectiles` (`Client.java:6060`) | `client.TestPushProjectilesZeroLengthFlight`, `TestJavaD2I` |
| `ForceMove` | lifted | `updateForceMovement`, `startForceMovement` (`4942-4990`) | `client.TestForceMovement` |
| `ChatSlots` | lifted | the overhead-chat store of `draw2DEntityElements` (`6286-6305`) in its last slot | `client.TestDraw2DEntityElementsLastChatSlot` |
| `EmptyChat` | lifted | the overhead-chat collection and stacking of `draw2DEntityElements` (`6283-6306`, `6345-6360`) with an empty line | `client.TestDraw2DEntityElementsEmptyChatTakesASlot` |
| `NullStrings` | class | `addPlayerOptions`, `isFriend`, `addMessage`, `handleChatMouseInput`, `addFriend` with a null player name and a null chat sender | `client.TestPlayerNameIsNullUntilAppearance` |
| `CamShake` | lifted | the camera-shake line of `drawScene` (`5901`), boundary search; the level-experience loop (`1267-1273`); the flame offset line (`12399`) | `client.TestCamShakeOffset`, `TestLevelExperienceJavaRef` |
| `HeightMap` | class | `getHeightmapY` inside and outside the scene | `client.TestGetHeightMapYJavaRef`, `pkg/jagex2/client/testdata/javaref_heightmap.txt` |
| `MenuHover` | class | `drawMenu` with a one-pixel stub font: which row is drawn in the hover colour | `client.TestDrawMenuHoverJavaRef`, `testdata/javaref_menuhover.txt` |
| `TabInput` | class | `handleTabInput` for a click at every x along both tab rows | `client.TestHandleTabInputJavaRef`, `testdata/javaref_tabinput.txt` |
| `AutoScroll` | lifted | the drag-to-edge autoscroll of `drawInterface` (`10602-10628`) | `client.TestDrawInterfaceDragAutoscrollsParent` |
| `MenuSelect` | class | `useMenuOption` actions 188 (use obj) and 930 (select spell) | `client.TestUseMenuOptionSelectRedrawsSidebar` |
| `FollowUp` | class | `drawPrivateMessages` with a crowned "To" sender; `saveWave` / `SignLink.wavesave`; `updateOrbitCamera` made to throw | `client.TestDrawPrivateMessagesToLineUsesStrippedSender`, `TestSaveWaveRejectsOversizeWave`, `TestUpdateOrbitCameraRethrowsEek` |
| `Script` | class | `executeClientScript` over 400 hand-written and generated scripts | `client.TestExecuteClientscriptJavaRef`, `testdata/javaref_clientscript.txt` |

The four fixtures are the harness output below the `#` header lines of the
committed file.
