# javaref/gfx — Java reference harnesses for `graphics` and `dash3d`

Small Java programs that call the **unmodified** reference client classes
(LostCityRS/Client-Java, branch `289`, commit `6834c72`) with generated
inputs and print what they compute. The Go tests named `*JavaRef*` replay the
recorded inputs and compare against the recorded output, so their expected
values come from running the Java, not from reading it.

## Regenerating

    tools/javaref/gfx/run.sh <path to the Client-Java checkout> <scratch dir> [<cache dir>]

needs a JDK (`javac`, `java`) on `PATH`. It compiles the reference sources and
the harnesses into `<scratch dir>/classes`, runs every harness and rewrites the
fixtures listed below. `<cache dir>` is a directory with a rev-289
`main_file_cache.dat` / `.idx0-4`; only `javaref_maps.txt` needs it and is
left alone without it. The run is deterministic: every harness draws its inputs
from `Fz`, a 32-bit xorshift generator that the Go tests re-implement
(`refRand`), so nothing depends on `java.util.Random` or on the clock.

The 289 source is a new deobfuscation, "dirty" by its own commit message:
parameters are in another order than in 274, many members are named `fieldN` /
`methodN`, and a parameter that only ever had one value is a constant. The
harnesses pass the arguments in that order; the scripts they print keep the
order the Go interpreters always had. What 289 fixed is no longer varied:
`World` and `CollisionMap` are 104x104, `objRender`'s first angle is 0,
`rotatePlotSprite` and `transPlotSprite` have one size and one alpha, the texel
pool has 20 buffers, `render2DGround` draws into a 512-wide image.

## Harnesses

| harness | reference code exercised | fixture |
|---|---|---|
| `FuzzPix3D` | `Pix3D.gouraudTriangle` / `flatTriangle` / `textureTriangle` and the three span rasterisers, on a 96x64 frame | `pkg/jagex2/graphics/pix3d/testdata/javaref_triangles.txt` |
| `Fuzz2D` | every `Pix2D` primitive; `Pix8` and `Pix32` constructors, transforms and blits; `PixFont` (constructor, widths, all string routines); `Pix3D.unpackTextures` / `getTexels` / `getTextureAverage` / the texel pool | `pkg/jagex2/graphics/pix32/testdata/javaref_2d.txt` |
| `FuzzCollision` | `CollisionMap` (every edit and reach test) | `pkg/jagex2/dash3d/testdata/javaref_collision.txt` |
| `FuzzModel` | `Model` (decode, both merges, the copy constructors, `set`, the transforms, `prepareAnim` / `animate` / `maskAnimate` / `animate2`, `calculateNormals` / `light`, the bounds, `worldRender` / `objRender` with mouse picking) and `AnimFrame.unpack` / `AnimBase` | `pkg/jagex2/dash3d/model/testdata/javaref_model.txt`, `javaref_model_extreme.txt` |
| `FuzzWorld` | `World` (every add / remove / query method, `shareLight`, `pushDown`, `render2DGround`, `calcOcclude` and the occlusion tests, `renderAll` with mouse picking and ground clicks) and `Ground` | `pkg/jagex2/dash3d/world/testdata/javaref_world.txt`, `javaref_world_extreme.txt`, `javaref_world_throws.txt` |
| `FuzzWorldMath` | `World.insideTriangle` (which tile a ground click lands on), `World.getTable`, `World.calcOcclude` / `occluded` for one occluder on a 104-tile scene (camera up to 65535 units up) | `pkg/jagex2/dash3d/world/testdata/javaref_worldmath.txt` |
| `MapRun` | `ClientBuild` (`checkLocations`, `loadGround`, `fadeAdjacent`, `loadLocations`, `finishBuild`, the static `addLoc`, 274's `changeLocUnchecked`), with `World`, `LocType`, `FloType`, `Model`, `CollisionMap`, `ClientLocAnim`, over every map square of the cache; `World.renderAll` on the built scenes | `pkg/jagex2/dash3d/world/testdata/javaref_maps.txt` |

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

All cases of a `sane` run share Java's static `Model.tempModel`, so that
script must be replayed from its first line. An `extreme` run starts every
case with a `reset` operation (temp-model flag and the static animation origin
back to their initial values), which makes its cases independent:
`javaref_model_extreme.txt` is the 48 cases named in `model_extreme_cases.txt`
out of a 12000-case run.

### `FuzzWorld`

Same script form as `FuzzModel`. A case fills a 20x20-tile corner of the four-level scene:
heights from a formula (`world` line), the ground from a seed (`grounds`; the
Go interpreter runs the same generator), six small models, six non-Model
sources (`src`, a `ModelSource` subclass standing in for the client's
entities), then walls, decor, ground decor, scenery, obj stacks, occluders,
draw levels, `sharelight`, bridges. `wdump` hashes the whole scene graph.
Three frames follow: `removesprites`, a few edits, `dyn` (entities re-added
through `addDynamic`), `render`. A `render` line reports the 512x334 frame
hash, the picked typecodes, the clicked tile, `fillLeft`, the number of active
occluders and the `minY` of each source afterwards.

`FuzzWorld <cases> <out> <seed> [extreme|throws]`; the seed also fills the colour
table and the texel buffers, so the Go test has to be given the same one.
`extreme` puts the camera 1400 to 65535 units above the scene, mostly looking
steeply down — the range a server-driven cutscene camera can reach (its height
is an unsigned short) — where, from 32768 units up, the eye-relative heights
times a 16.16 sine no longer fit an `int`: `javaref_world_extreme.txt` is the
17 cases named in `world_extreme_cases.txt` out of a 1000-case run (most of
its frames are blank because the scene leaves the view, 17 of 51 are not).
`throws` adds two entities whose `getTempModel` throws, which since 289 costs
their tile its remaining locs and not the frame.
Every case builds its scene from nothing, so a subset replays on its own.

### `MapRun`

`MapRun <cache dir> <out> [mx_mz ...]` builds every square of the cache's map
index (534 in the cache used) the way the client builds a scene (the square
list the REBUILD packet makes, `Client.java:8281-8325 @32f3062`, which leaves some squares out around the
tutorial island, then `Client.mapBuild`, `Client.java:5895 @6834c72`): the 104x104
area whose middle is the square, with the up to eight squares around it —
`checkLocations`, `loadGround`, `fadeAdjacent` where a square is missing,
`loadLocations`, `finishBuild` — in high memory, and for every third square
again in low memory (`World`, `ClientBuild` and `Pix3D`) on one of the four
levels: 712 builds. After each it prints hashes of the shade and occlusion
maps, the height map, the tile flags, the four collision maps and the whole
scene graph (`FuzzWorld`'s `wdump` at full size, with the contents of every
model — vertices, faces, colours, labels, bounds — and the fields of every
animated loc in place of the script's model slots; a multiloc asks a `Client`
whose variable i is `i * 0x9E3779B1`). Then three `frame` lines:
the scene drawn by `World.renderAll` from a generated camera position over the
middle square, with a click and the hover test at a generated mouse position
(frame hash, picked typecodes, clicked tile, `fillLeft`, active occluders,
free texel buffers, and the frame every animated loc has reached), the
client's cycle counter moved on between them. Then, on each high-memory
scene, forty calls of the static `ClientBuild.addLoc` (what a loc
packet does) with generated arguments, and the hashes again (`dyn`). The
floor types are listed first.

What is random in the client is pinned so that the values it feeds are still
compared: the colour table is an index-revealing fill (the minimap colours of
every tile show which entry was read); each floor's hsl is recomputed without
`FloType`'s jitter; `ClientBuild.hueOff` / `ligOff` start far outside their
clamp, so `finishBuild`'s random drift ends on one of its four corners; and
every animated loc (`ClientLocAnim` starts on a random frame) is put back on
frame 0 at cycle 0 after the build. The textures' palettes are used as stored.

The Go test (`world.TestMapBuildJavaRef`, in package `world_test` so that it
can import `clientbuild`; `export_test.go` lends it the interpreter's scene
and model hashes) prints the same lines and needs the cache
(`ICONDUMP_TEST_CACHE`, the variable the icon goldens use); `MAPRUN_DUMP=<file>`
keeps its output.

### `Fuzz2D`

Same script form. A case creates a frame (`target w h seed`: the pixels come
from a formula both sides share — 24 bits of colour, one pixel in eight with
the top byte set, i.e. a negative Java int, one in eight with only the top
byte), a sprite group (`sprites`, hex of the `.dat` and `index.dat`; the
archive object is filled in through `JagFile`'s public fields, so nothing is
compressed), `pix8` / `pix32` sprites read from it, a `pix32gen` sprite with
top-byte pixels and a `font` generated from a seed, then about forty random
operations. Drawing operations report the frame hash on all 32 bits; the
others a dump of the object. `p32scan` and `p8halve` usually throw on the
generated sizes and are run last. One case in eight ends with `textures`
(three textures generated from a seed; `initColourTable` is skipped because it
jitters the gamma with `Math.random`, the palettes are used as stored).

### `FuzzCollision`

One map per case (`new sizeZ sizeX`, never square, so a transposed argument
shows), then 30-80 operations with their arguments in the Java methods' own
order. Edits print the size and a hash of the whole flag grid; the three
`test*` methods print their boolean. About one position in twenty is on or
over the map edge, where both sides must throw.
