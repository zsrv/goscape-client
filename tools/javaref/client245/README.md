# javaref/client245 — Java reference harnesses for the rev-245.2 client class

Small Java programs that print what the reference client computes
(LostCityRS/Client-Java, branch `245.2`, commit `176a85f`). The Go tests
named in the table take their expected values from this output.

Two kinds:

- **class** harnesses call the **unmodified** reference methods on a real
  `jagex2.client.Client` (`new Client()` works without a display when the
  JVM is started with `-Djava.awt.headless=false`: the applet constructor
  only checks the headless flag);
- **lifted** harnesses hold a fragment copied verbatim out of the reference
  source, where the code cannot be called on its own. The header comment of
  each names the file and lines.

Compile the reference sources once, then a harness against them:

    javac -nowarn -encoding UTF-8 -d <classes> $(find <Client-Java>/src/main/java -name '*.java')
    javac -nowarn -encoding UTF-8 -cp <classes> -d <classes> tools/javaref/client245/<Name>.java
    java -Djava.awt.headless=false -cp <classes> <Name>

| harness | kind | reference code run | Go test |
|---|---|---|---|
| `TitleKeys` | lifted | the login-form key loop of `updateTitle` (`Client.java:2537-2577`) | `client.TestUpdateTitleKeysCountChars` |
| `ChatNull` | class | `addMessage`, `handleChatMouseInput`, `handlePrivateChatInput` with an empty chat line | `client.TestChatEmptyMessageIsNotNull` |
| `ShowObject` | class | `sortObjStacks` on ground piles whose value wraps | `client.TestSortObjStacksValueWrapsInt32` |
| `BuildFail` | class | `buildScene` on a client with no scene: the try/catch and the tail | `client.TestBuildSceneSwallowsBuildFailure` |
| `ProjNaN` | class | `pushProjectiles` with a zero-length flight (NaN coordinates), and Java's `(int)` cast of doubles | `client.TestPushProjectilesZeroLengthFlight`, `TestJavaD2I` |
| `ForceMove` | class | `updateForceMovement`, `startForceMovement` | `client.TestForceMovement` |
| `ChatSlots` | class | `draw2DEntityElements` with a line in the last overhead-chat slot | `client.TestDraw2DEntityElementsLastChatSlot` |
| `NullStrings` | class | `addPlayerOptions`, `isFriend`, `addMessage`, `handleChatMouseInput`, `addFriend` with a null player name and a null chat sender | `client.TestPlayerNameIsNullUntilAppearance` |
| `EmptyChat` | class | `draw2DEntityElements`, `updateEntityChats` with an empty overhead chat line | `client.TestDraw2DEntityElementsEmptyChatTakesASlot` |
| `CamShake` | lifted + class | the camera-shake expression of `drawScene` (`Client.java:5867`), boundary search; the static `levelExperience` table | `client.TestCamShakeOffset`, `TestLevelExperienceJavaRef` |
| `Script` | class | `executeClientScript`, `getIntString`, `executeInterfaceScript` on scripts whose arithmetic wraps | `client.TestExecuteClientscript1JavaRef` |
| `CrownStrip` | class | `drawPrivateMessages`, `drawChat` with crown-tagged senders (one-glyph font, pixels counted); `saveWave` | `client.TestChatCrownTagsAreStrippedLikeJava`, `TestSaveWaveRejectsOversizeLikeJava` |
