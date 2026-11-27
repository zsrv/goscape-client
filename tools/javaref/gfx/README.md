# javaref/gfx — Java reference harnesses for `graphics` and `dash3d`

Small Java programs that call the **unmodified** reference client classes
(LostCityRS/Client-Java, revision 254, commit `2e62978`) with generated
inputs and print what they compute. The Go tests named `*JavaRef*` replay the
recorded inputs and compare against the recorded output, so their expected
values come from running the Java, not from reading it.

## Regenerating

    tools/javaref/gfx/run.sh <path to the Client-Java checkout> <scratch dir> [<cache dir>]

needs a JDK (`javac`, `java`) on `PATH`. It compiles the reference sources and
the harnesses into `<scratch dir>/classes`, runs every harness and rewrites the
fixtures listed below. `<cache dir>` is a directory with a rev-254
`main_file_cache.dat` / `.idx0-4`; only `javaref_font.txt` and
`javaref_maps.txt` need it and are left alone without it. The run is deterministic: every harness draws its inputs
from `Fz`, a 32-bit xorshift generator that the Go tests re-implement
(`refRand`), so nothing depends on `java.util.Random` or on the clock.

## Harnesses

| harness | reference code exercised | fixture |
|---|---|---|
| `FuzzPix3D` | `Pix3D.gouraudTriangle` / `flatTriangle` / `textureTriangle` and the three span rasterisers, on a 96x64 frame | `pkg/jagex2/graphics/pix3d/testdata/javaref_triangles.txt` |
| `FuzzCollision` | `CollisionMap` (every edit and reach test) | `pkg/jagex2/dash3d/testdata/javaref_collision.txt` |
| `Fuzz2D` | every `Pix2D` primitive; `Pix8` and `Pix32` constructors, transforms and blits; `PixFont` (constructor, `stringWid`, the six string routines); `Pix3D.unpackTextures` / `getTexels` / `getAverageTextureRgb` / the texel pool | `pkg/jagex2/graphics/pix32/testdata/javaref_2d.txt` |
| `Fuzz2D font` | `PixFont` built from the cache's `p11`, `p12`, `b12`, `q8` | `pkg/jagex2/graphics/pix32/testdata/javaref_font.txt` |
| `MapRun` | `ClientBuild` (`loadGround`, `fadeAdjacent`, `loadLocations`, `finishBuild`, the static `changeLocUnchecked`), with `World`, `LocType`, `FloType`, `Model`, `CollisionMap`, `ClientLocAnim`, over every map square of the cache; `World.renderAll` on the built scenes | `pkg/jagex2/dash3d/world/testdata/javaref_maps.txt` |
| `FuzzModel` | `Model` (decode, both merges, the copy constructors, `set`, the transforms, `prepareAnim` / `animate` / `maskAnimate` / `animate2`, `calculateNormals` / `light`, the bounds, `worldRender` / `objRender` with mouse picking) and `AnimFrame.unpack` / `AnimBase` | `pkg/jagex2/dash3d/model/testdata/javaref_model.txt`, `javaref_model_extreme.txt` |
| `FuzzWorld` | `World` (every add / remove / query method, `shareLight`, `pushDown`, `render2DGround`, `calcOcclude` and the occlusion tests, `renderAll` with mouse picking and ground clicks) and `Ground` | `pkg/jagex2/dash3d/world/testdata/javaref_world.txt`, `javaref_world_extreme.txt` |
| `FuzzWorldMath` | `World.insideTriangle` (which tile a ground click lands on), `World.mulLightness` | `pkg/jagex2/dash3d/world/testdata/javaref_worldmath.txt` |

### `FuzzPix3D`

One line per triangle: tier, case number, routine (`fn0` gouraud, `fn1` flat,
`fn2` texture), the `lowDetail` / `lowMem` / `trans` / `hclip` statics, the
three y and x coordinates, the remaining arguments in declaration order, then
`h=` the frame hash (`h = h*31 + pixel` over the buffer, 32-bit) and `e=` the
exception class (`IDX` for an array index / null pointer, `DIV` for a division
by zero, empty for none). The frame is refilled with a fixed pattern before
every triangle so that the translucent paths, which read the destination, are
covered. The colour table and four texel buffers are filled from `Fz` — the
real palette is not needed to compare arithmetic.

Coordinate tiers: 0 on or just off the frame; 1 within ±600; 2 x within
±16000 with y up to ±100000; 3 everything within ±200000; 4 everything within
±2^30; 5 x within ±40000 with y within ±300. In tiers 3-5 the horizontal extent
of an edge reaches 32768 px, where `(xB - xA) << 16` overflows a Java `int`.

### `FuzzModel`

Emits a script, one operation per line:

    <case> <operation> <arguments...> => <result>

The harness generates the model and animation files itself (`model` and `anim`
lines carry them in hex), applies a pipeline shaped like the client's own
(loc, entity and spotanim paths), and prints after every step a dump of the
model it touched: per-array `h*31+v` hashes, `-` for a null array, the bounds
once Java has computed them. With the `compact` argument the dump is reduced
to its `String.hashCode` in hex. `world` / `obj` lines render on the 96x64
frame and report the frame hash and the picked typecodes; an operation that
throws reports `EXC:IDX` / `EXC:DIV` and ends its case. The Go side
(`refInterp` in `model/javaref_test.go`) is an interpreter for the script, so
it needs no generator of its own.

`FuzzModel <cases> <out> <seed> sane|extreme [compact]`: `sane` keeps model
coordinates within a few hundred units; `extreme` adds models thousands of
units across and transform arguments up to ±20000, where Java's 32-bit
arithmetic overflows.

All cases of a `sane` run share Java's static `Model.empty` (the temp model),
so that script must be replayed from its first line. An `extreme` run starts
every case with a `reset` operation (temp-model flag and the static animation
origin back to their initial values), which makes its cases independent:
`javaref_model_extreme.txt` is the 48 cases named in `model_extreme_cases.txt`
out of a 12000-case run.

The script keeps the argument order of the rev-274 harness it was taken from,
so that the fixtures of the two revisions can be compared line by line:
`translate` is x y z (Java 254 `translate(x, z, y)`), `copy5` is copyColours
copyY (`new Model(copyY, src, copyColours)`), `copy4` is shareColour shareAlpha
sharePoints (`new Model(shareAlpha, sharePoints, shareColour, src)`), `set` is
`Model.empty.set(shareAlpha, src)`.

### `FuzzWorld`

Same script form as `FuzzModel`. A case builds a 20x20-tile, four-level scene:
heights from a formula (`world` line), the ground from a seed (`grounds`; the
Go interpreter runs the same generator), six small models, six non-Model
sources (`src`, a `ModelSource` subclass standing in for the client's
entities), then walls, decor, ground decor, scenery, obj stacks, occluders,
draw levels, `sharelight`, bridges. `wdump` hashes the whole scene graph.
Three frames follow: `removesprites`, a few edits, `dyn` (entities re-added
through `addDynamic`), `render`. A `render` line reports the 512x334 frame
hash, the picked typecodes, the clicked tile, `fillLeft`, the number of active
occluders and the `minY` of each source afterwards.

`FuzzWorld <cases> <out> <seed> [extreme]`; the seed also fills the colour
table and the texel buffers, so the Go test has to be given the same one.
`extreme` puts the camera 1400 to 65535 units above the scene, looking steeply
down — the range a server-driven cutscene camera can reach (its height is an
unsigned short). From 32768 units up the eye-relative heights times a 16.16
sine no longer fit an `int`, and `renderQuickGround` / `renderGround` project
the ground from the wrapped products. `javaref_world_extreme.txt` is the 17
scenes named in `world_extreme_cases.txt` out of a 1000-scene run: the first
four and the thirteen whose frame a Go `World` without that wrapping gets
wrong (scenes are independent of each other).

The `FuzzWorld` script, too, keeps the rev-274 argument order on every line;
the harness reorders the arguments for the 254 signatures (`World(maxTileX,
maxTileZ, heights, levels)`, `setTile`, `setDecorOffset`, `typecode2`, ...).

### `Fuzz2D`

Same script form. A case creates a frame (`target w h seed`: the pixels come
from a formula both sides share — 24 bits of colour, one pixel in eight with
the top byte set, i.e. a negative Java int, one in eight with only the top
byte), a sprite group (`sprites`, hex of the `.dat` and `index.dat`; the
archive object is filled in through `JagFile`'s public fields, so nothing is
compressed), `pix8` / `pix32` sprites read from it, a `pix32gen` sprite with
top-byte pixels and a 94-glyph `font` generated from a seed, then about thirty
random operations. Drawing operations report the frame hash on all 32 bits; the
others a dump of the object. `p32scan` and `p8halve` usually throw on the
generated sizes and are run last. One case in eight ends with `textures`
(three textures generated from a seed; `initColourTable` is skipped because it
jitters the gamma with `Math.random`, the palettes are used as stored).

Everything but the `PixFont` part is the rev-274 harness with the argument
orders of the 254 signatures; it draws from the generator in the same order, and
the script keeps the rev-274 argument order on every line (x y [w] [h] colour
[alpha] for `Pix2D`), so those lines can be compared with a rev-274 run in
which the font operations are left out (9000 cases over three seeds: equal).

The rev-254 `PixFont` is a different class from rev-274's: `PixFont(String,
JagFile)`, 94 glyphs, a `CHAR_LOOKUP` table from Latin-1 to glyph and a
256-entry `drawWidth`. Its operations follow the others in each case, drawn
from a generator of their own (seeded from the font's seed), fourteen to
twenty-six of: `fwid` (`stringWid`), `fstr` (`drawString`, which also reports
the width), `fcentre` (`centreString`), `ftag` / `fcentretag` (`drawStringTag`
/ `centreStringTag`; they report `strikeout` too), `fwave`
(`centreStringWave`), `fanti` (`drawStringAntiMacro`, with its
`java.util.Random` seed), and `clip` / `reclip`. Their arguments are x y
colour, then shadow, then seed or phase, then the string as `x` + hex of its
chars. The strings hold any char below 256 (control characters and 127-255
included), colour tags known and unknown, `@str@`, lone and doubled `@`, and a
tag or half a tag in the last five characters, where the look-ahead of the tag
test reaches the end of the string. Chars from 256 up are not generated: Java
indexes `CHAR_LOOKUP` / `drawWidth` with the char and throws; the client only
ever holds Latin-1 text.

`Fuzz2D font <cache dir> <out>` builds the four fonts the client loads from the
title archive (file 1 of cache index 0) and runs, for each: the width of all
256 chars in one string, every char drawn alone, the 256 chars through
`drawStringTag` with a shadow in eight rows, and 120 generated operations as
above, on a 420x130 frame. The Go test of this fixture
(`TestRealFontsJavaRef`) needs the cache too (`ICONDUMP_TEST_CACHE`).

### `MapRun`

`MapRun <cache dir> <out> [mx_mz ...]` builds every square of the cache's map
index (457 at `2e62978`'s cache) the way `Client.mapBuild` builds a scene
(`Client.java:3126-3190`): the 104x104 area whose middle is the square, with
the up to eight squares around it — `loadGround`, `fadeAdjacent` where a
square is missing, `loadLocations`, `finishBuild` — in high memory, and for
every third square again in low memory on one of the four levels: 609 builds.
After each it prints hashes of the shade and occlusion maps, the height map,
the tile flags, the four collision maps and the whole scene graph (`FuzzWorld`'s
`wdump` at full size, with the contents of every model — vertices, faces,
colours, bounds — and the fields of every animated loc in place of the
script's model slots). Then three `frame` lines: the scene drawn by
`World.renderAll` from a generated camera position over the middle square,
with a click and the hover test at a generated mouse position (frame hash,
picked typecodes, clicked tile, `fillLeft`, active occluders, free texel
buffers), the client's cycle counter moved on between them. Then, on each
high-memory scene, forty calls of the static `ClientBuild.changeLocUnchecked`
(what a loc packet does) with generated arguments, and the hashes again
(`dyn`). The floor types are listed first.

What is random in the client is pinned so that the values it feeds are still
compared: the colour table is an index-revealing fill (the minimap colours of
every tile show which entry was read); each floor's hsl is recomputed without
`FloType`'s jitter; `ClientBuild.hueOff` / `ligOff` start far outside their
clamp, so `finishBuild`'s random drift ends on one of its four corners; and
every animated loc (`ClientLocAnim` starts on a random frame) is put back on
frame 0 at cycle 0 after the build. The textures' palettes are used as stored.

The Go test (`world.TestMapBuildJavaRef`, in package `world_test` so that it
can import `clientbuild`) prints the same lines and needs the cache
(`ICONDUMP_TEST_CACHE`); `MAPRUN_DUMP=<file>` keeps its output.

### `FuzzCollision`

One map per case (`new sizeZ sizeX`, never square, so a transposed argument
shows), then 30-80 operations with their arguments in the rev-274 Java
methods' order (the harness reorders them for the 254 signatures). Edits print the size and a hash of the whole flag grid; the three
`test*` methods print their boolean. About one position in twenty is on or
over the map edge, where both sides must throw.
