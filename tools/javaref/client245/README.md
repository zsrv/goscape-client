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
| `ChatPrefix` | class | `handleInputKey` sending a chat line with stacked colour / effect prefixes | `client.TestStackedChatPrefixes` pins the Go side, which differs on purpose; see below |

## The `else if` chains of this pin

At commit `176a85f` the cleaned-up 245.2 source tests the chat colour
prefixes ("yellow:", "red:", ... "glow3:") and the effect prefixes ("wave:",
"scroll:") in `else if` chains (`Client.java:4714-4759`). The 225, 244, 254
and 274 sources test them with consecutive `if`s, so that "red:green:hello"
is a green "Hello" there and a red "Green:hello" at this pin (`ChatPrefix`
prints the packet bytes). The Go port on this branch has the consecutive
`if`s.

The chains came with commit be64b75 of the Java reference ("chore: 50%
check-in cleaning up Client local variables"); its parent has separate `if`s.
They are a side effect of that clean-up, not original behaviour. The Go side
was kept by the owner's decision of 2026-12-16 and is flagged for review
(`REVIEW (245.2 chat prefixes)` in `client.go`). The same commit chained
two more runs whose conditions can overlap and which Go keeps as separate
`if`s: the drag area in `handleMouseInput` (`Client.java:4090-4094`) and
`drawError` (`Client.java:2250`, `2258`). It also chained the tab rectangles
of `handleTabInput`, which overlap by a few pixels (`Client.java:4228` on);
there Go follows the pin, first match wins.
