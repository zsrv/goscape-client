# javaref/gfx — Java reference harnesses for `graphics` and `dash3d`

Small Java programs that call the **unmodified** reference client classes
(LostCityRS/Client-Java, revision 244, commit `01f1608`) with generated
inputs and print what they compute. The Go tests named `*JavaRef*` replay the
recorded inputs and compare against the recorded output, so their expected
values come from running the Java, not from reading it.

## Regenerating

    tools/javaref/gfx/run.sh <path to the Client-Java checkout> <scratch dir> [<cache dir>]

needs a JDK (`javac`, `java`) on `PATH`. It compiles the reference sources and
the harnesses into `<scratch dir>/classes`, runs every harness and rewrites the
fixtures listed below. The run is deterministic: every harness draws its inputs
from `Fz`, a 32-bit xorshift generator that the Go tests re-implement
(`refRand`), so nothing depends on `java.util.Random` or on the clock.

The fixtures made from the real cache are only rewritten when `<cache dir>` —
a directory with a rev-244 `main_file_cache.dat` and `.idx0`-`.idx4` — is
given; their Go tests need it too (`ICONDUMP_TEST_CACHE`) and skip without it.

## Harnesses

| harness | reference code exercised | fixture |
|---|---|---|
| `FuzzPix3D` | `Pix3D.gouraudTriangle` / `flatTriangle` / `textureTriangle` and the three span rasterisers, on a 96x64 frame | `pkg/jagex2/graphics/pix3d/testdata/javaref_triangles.txt` |
| `FuzzModel` | `Model` (decode, both merges, the copy constructors, `set`, the transforms, `createLabelReferences` / `applyTransform` / `applyTransforms`, `calculateNormals` / `applyLighting`, the bounds, `draw` / `drawSimple` with mouse picking) and `AnimFrame.unpack` / `AnimBase` | `pkg/jagex2/dash3d/model/testdata/javaref_model.txt`, `javaref_model_extreme.txt` |
| `FuzzWorldMath` | `World3D.pointInsideTriangle` (which tile a ground click lands on), `World3D.mulLightness` | `pkg/jagex2/dash3d/world3d/testdata/javaref_worldmath.txt` |
| `FuzzWorld` | `World3D` (every add / remove / query method, `buildModels` with its three normal merges, `setBridge`, `drawMinimapTile`, `updateActiveOccluders` and the occlusion tests, `draw` with mouse picking and ground clicks) and `Ground` | `pkg/jagex2/dash3d/world3d/testdata/javaref_world.txt`, `javaref_world_extreme.txt` |
| `FuzzGround` | `World3D.drawTileUnderlay` / `drawTileOverlay`, called directly the way `drawTile` calls them, on a 512x334 frame with the click test on | `pkg/jagex2/dash3d/world3d/testdata/javaref_ground.txt`, `javaref_ground_extreme.txt` |
| `MapRun` | `World` (the map loader: `loadGround`, `spreadHeight`, `loadLocations`, `build`, the static `addLoc`), `World3D`, `LocType`, `FloType`, `Model`, `CollisionMap`, `ClientLocAnim` over every map square of the cache | `pkg/jagex2/dash3d/world3d/testdata/javaref_maps.txt` |

### `FuzzPix3D`

One line per triangle: tier, case number, routine (`fn0` gouraud, `fn1` flat,
`fn2` texture), the `jagged` (`ld=`) / `lowMem` / `trans` / `hclip` statics, the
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
`translate` is x y z (Java 244 `translate(y, x, z)`), `resize` is z x y
(`scale(y, z, x)`), `copy5` is copyColours copyY (`new Model(copyColours,
copyY, src)`), `copy4` is shareColour shareAlpha sharePoints (`new Model(src,
shareColour, sharePoints, shareAlpha)`), `maskanimate` is
`applyTransforms(f1, f2, mask)`, `set` is `Model.empty.set(shareAlpha, src)`,
and `aabb=` prints the `picking` flag.

### `FuzzGround`

One line per call, `u` for an underlay (`QuickGround`) and `o` for an overlay
(`Ground`): the eye position, pitch and yaw (table indexes), `World3D.lowMem`,
the mouse position, the tile, then the tile's own data — for an underlay the
four corner heights, the four corner colours, the texture id and the flat
flag; for an overlay the flat flag, the vertices and the triangles (vertex
indexes, colours, texture id or `~` when the Ground has no texture array).
After `=>`: the frame hash, the clicked tile and the exception class. The
overlay's `Ground` is allocated without its constructor and its arrays filled
in, so the Go replay needs no knowledge of the constructor's argument order.

`FuzzGround <cases> <out> [seed] [extreme]`: `extreme` puts the eye 1400-65535
units from the tile (a cutscene camera's height is an unsigned short), where
the `int` products of the rotation wrap. `FuzzWorld` reaches the same two
routines through `draw`; `FuzzGround` calls them with inputs of its own.

### `FuzzWorld`

Same script form as `FuzzModel`. A case builds a 20x20-tile, four-level scene
in the unmodified `World3D`: heights from a formula (`world` line; every other
scene is level), six models (`model`: three free-form, three whose vertices
lie on a lattice that repeats from tile to tile, so that `mergeNormals` finds
shared vertices and hides faces), six non-Model sources (`src`, a
`ModelSource` subclass standing in for the client's entities and animated
locs), the ground from a seed (`grounds`; the Go interpreter runs the same
generator), then walls, wall decoration, ground decoration, locs of up to 3x3
tiles, obj stacks, occluders in `World.build`'s three shapes, draw levels,
`buildmodels`, bridges. Pieces of a kind are placed in runs of neighbouring
tiles; one static piece in eight is a non-Model source. `wdump` hashes the
whole scene graph. Three frames follow: `cleartemp`, a few edits (the five
removals and `setDecorOffset`), temporary locs through both `addTemporary`
forms (`temp`, `temp2`), `render`. Two frames in three the mouse is put on a
face of a temporary loc in view. A `render` line reports the 512x334 frame
hash, the picked typecodes, the clicked tile, `takingInput`, `tilesRemaining`,
the number of active occluders, a hash of the flags the draw leaves on every
tile, loc and occlusion-cache entry (`st=`), and the `minY` of each source
afterwards.

Script arguments have an order of their own (the comment on each call in the
harness and on each `case` of the Go interpreter gives it), so a parameter
transposed on either side shows. `buildmodels` is given a light direction
with x and z different for the same reason (the client passes -50 -10 -50).

`FuzzWorld <cases> <out> <seed> [extreme]`; the seed also fills the colour
table and the texel buffers, so the Go test has to be given the same one.
Scenes are independent of each other. `extreme` puts the camera 1400 to 65535
units above the scene, mostly looking steeply down — the range a server-driven
cutscene camera can reach (its height is an unsigned short). From 32768 units
up the eye-relative heights times a 16.16 sine no longer fit an `int`, and
`drawTileUnderlay` / `drawTileOverlay` project the ground from the wrapped
products. `javaref_world_extreme.txt` is the 17 scenes named in
`world_extreme_cases.txt` out of a 1000-scene run: the first four and the
fourteen whose frame a Go `World3D` without that wrapping gets wrong.

### `MapRun`

`MapRun <cache dir> <out> [mx_mz ...]` builds every square of the cache's map
index (431 at `01f1608`'s cache) the way `Client.buildScene` builds a scene
(`Client.java:3293-3375`): the 104x104 area whose middle is the square, with
the up to eight squares around it — `loadGround`, `spreadHeight` where a
square is missing, `loadLocations`, `build` — in high memory, and for every
third square again in low memory on one of the four levels: 574 builds. After
each it prints hashes of the shade and occlusion maps, the height map, the
tile flags, the four collision maps and the whole scene graph (`FuzzWorld`'s
`wdump` at full size, with the contents of every model — vertices, faces,
colours, bounds — and the fields of every animated loc in place of the
script's model slots). Then three `frame` lines: the scene drawn by
`World3D.draw` from a generated camera position over the middle square, with
a click and the hover test at a generated mouse position (frame hash, picked
typecodes, clicked tile, `tilesRemaining`, active occluders, free texel
buffers), the client's cycle counter moved on between them. Then, on each
high-memory scene, forty calls of the static `World.addLoc` (what a loc packet
does) with generated arguments, and the hashes again (`dyn`). The floor types
are listed first.

What is random in the client is pinned so that the values it feeds are still
compared: the colour table is an index-revealing fill (the minimap colours of
every tile show which entry was read); each floor's hsl is recomputed without
`FloType`'s jitter; `World.randomHueOffset` / `randomLightnessOffset` start
far outside their clamp, so `build`'s random drift ends on one of its four
corners; and every animated loc (`ClientLocAnim` starts on a random frame) is
put back on frame 0 at cycle 0 after the build. The textures' palettes are
used as stored.

The Go test (`TestMapBuildJavaRef`, in package `world3d_test` so that it can
import the map loader, package `world`) prints the same lines and needs the
cache (`ICONDUMP_TEST_CACHE`); `MAPRUN_DUMP=<file>` keeps its output.
