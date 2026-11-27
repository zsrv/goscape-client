# javaref/gfx — Java reference harnesses for `graphics` and `dash3d`

Small Java programs that call the **unmodified** reference client classes
(LostCityRS/Client-Java, branch `225-clean`, commit `cc3781d`) with generated
inputs and print what they compute. The Go tests named `*JavaRef*` replay the
recorded inputs and compare against the recorded output, so their expected
values come from running the Java, not from reading it.

## Regenerating

    tools/javaref/gfx/run.sh <path to the Client-Java checkout> <scratch dir> [<packed cache dir>]

needs a JDK (`javac`, `java`) on `PATH`. It compiles the reference sources and
the harnesses into `<scratch dir>/classes`, runs every harness and rewrites the
fixtures listed below. The run is deterministic: every harness draws its inputs
from `Fz`, a 32-bit xorshift generator that the Go tests re-implement
(`refRand`), so nothing depends on `java.util.Random` or on the clock.

## Harnesses

| harness | reference code exercised | fixture |
|---|---|---|
| `FuzzPix3D` | `Pix3D.gouraudTriangle` / `flatTriangle` / `textureTriangle` and the three span rasterisers, on a 96x64 frame | `pkg/jagex2/graphics/pix3d/testdata/javaref_triangles.txt` |
| `Fuzz2D` | every `Pix2D` primitive; `Pix8` and `Pix32` constructors, transforms and blits; `PixFont` (constructor, widths, all six string routines); `Pix3D.unpackTextures` / `getTexels` / `getAverageTextureRGB` / the texel pool | `pkg/jagex2/graphics/pix32/testdata/javaref_2d.txt` |
| `FuzzCollision` | `CollisionMap` (every edit and reach test) | `pkg/jagex2/dash3d/testdata/javaref_collision.txt` |
| `FuzzModel` | `Model` (both merges, the copy constructors, the transforms, `createLabelReferences` / `applyTransform` / `applyTransforms`, `calculateNormals` / `applyLighting`, the bounds, `draw` / `drawSimple` with mouse picking) | `pkg/jagex2/graphics/model/testdata/javaref_model.txt`, `javaref_model_extreme.txt` |
| `FuzzWorld` | `World3D` (every add / remove / set / query method, `buildModels` with `mergeLocNormals` / `mergeGroundDecorationNormals` / `mergeNormals`, `setBridge`, `drawMinimapTile`, `updateActiveOccluders` and the occlusion tests, `draw` / `drawTile` / `drawTileUnderlay` / `drawTileOverlay` with mouse picking and ground clicks) and the scene types | `pkg/jagex2/dash3d/world3d/testdata/javaref_world.txt`, `javaref_world_extreme.txt` |
| `MapRun` | `World` (`loadGround`, `clearLandscape`, `loadLocations`, both `addLoc`s, `build`) with `World3D`, `LocType`, `FloType`, `Model` and `CollisionMap` behind it, over every map square of the packed cache | `pkg/jagex2/dash3d/world/testdata/javaref_maps.txt` (only with the third argument) |
| `FuzzWorldMath` | `World3D.pointInsideTriangle` (which tile a ground click lands on), `World3D.mulLightness`, `World3D.updateActiveOccluders` / `occluded` for one occluder on a full-size scene, the visibility maps of `World3D.init` | `pkg/jagex2/dash3d/world3d/testdata/javaref_worldmath.txt` |

### `FuzzPix3D`

One line per triangle: tier, case number, routine (`fn0` gouraud, `fn1` flat,
`fn2` texture), the `ld` / `lm` / `trans` / `hclip` statics (`ld` is Java's
`Pix3D.jagged`, Go `LowDetail`; `lm` is Java's `Pix3D.lowDetail`, Go `LowMem`), the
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

The harness generates the models and animation frames itself. They are not
decoded from an archive: `new Model(0)` with no metadata loaded leaves an empty
object, and a `model` line carries the arrays that go into its public fields
(`-` a null array, `.` an empty one); `frames` sets up one `AnimBase` and six
`AnimFrame`s the same way. A pipeline shaped like the client's own (loc, entity
and spotanim paths) follows, and after every step a dump of the model it
touched is printed: per-array `h*31+v` hashes, `-` for a null array, the
`pickable` flag, the bounds once Java has computed them (Java's `maxY` first —
the port calls it `MinY`). With the `compact` argument the dump is reduced to
its `String.hashCode` in hex. `world` / `obj` lines render with `draw` /
`drawSimple` on the 96x64 frame and report the frame hash and the picked
bitsets; an operation that throws reports `EXC:IDX` / `EXC:DIV` and ends its
case. The Go side (`refInterp` in `model/javaref_test.go`) is an interpreter
for the script, so it needs no generator of its own. Its `copy6` operation
(Java `new Model(Model, boolean)`) builds into one reused target through
`ResetFromModel6`, the way the port's entity code does.

`applyTransforms` on a model without label references throws a
NullPointerException in Java and is a no-op in the port (a nil slice); the
harness prints `skip` for it.

`FuzzModel <cases> <out> <seed> sane|extreme [compact]`: `sane` keeps model
coordinates within a few hundred units; `extreme` adds models thousands of
units across and transform arguments up to ±20000, where Java's 32-bit
arithmetic overflows. Every case resets the static transform origin first, so
cases are independent: `javaref_model_extreme.txt` is the 48 cases named in
`model_extreme_cases.txt` out of a 12000-case run.

### `FuzzWorld`

Same script form as `FuzzModel`, whose `model` lines and dumps it reuses. A
case builds a 20x20-tile, four-level scene: heights from a formula (`world`
line; every other scene is level), six models — three free-form ones from
`FuzzModel.genModel` and three whose vertices lie on a lattice that repeats
from tile to tile, so that neighbouring pieces share vertices the way wall
sections do — each lit at once or left for `buildModels` (`light`), six
entities (`src`, an `Entity` subclass standing in for the client's players
and npcs), the ground from a seed (`grounds`; the Go interpreter runs the same
generator), then walls, wall decoration, ground decoration, locs, obj stacks,
occluders, draw levels, `buildmodels`, bridges. Walls, ground decoration and
locs are placed in runs of neighbouring tiles. `wdump` hashes the whole scene
graph. Three frames follow: `cleartemp`, a few edits (removals, model
replacements, the decoration offset), temporary locs through both
`addTemporary` forms (`temp`, `temp2`), `render`. Two frames in three the
mouse is put on a face of a temporary loc that is in view. A `render` line
reports the 512x334 frame hash, the picked bitsets, the clicked tile,
`takingInput`, `tilesRemaining`, the number of active occluders and `st`, a
hash of the flags the draw left on every tile, loc and occlusion-cache entry.
Script arguments are in an order of their own; harness and interpreter each
put them where the 225 method takes them.

`FuzzWorld <cases> <out> <seed> [extreme]`; the seed also fills the colour
table and the texel buffers, so the Go test has to be given the same one.
Every case resets the static click state and draw queue, so cases are
independent. `extreme` puts the camera 1400 to 65535 units above the scene,
mostly looking steeply down — the range a server-driven cutscene camera can
reach (its height is an unsigned short) — where the eye-relative heights times
a 16.16 sine no longer fit an `int`: `javaref_world_extreme.txt` is the 15
cases named in `world_extreme_cases.txt` out of a 1000-case run.

### `MapRun`

`MapRun <packed client cache dir> <out> [detail] [mx_mz ...]` needs the packed
225 cache (the directory with the `config`, `models` and `textures` archives
and `maps/`), which is not in the repository; `run.sh` runs it only when given
that directory, and the Go test (`world.TestMapBuildJavaRef`) skips unless
`ICONDUMP_TEST_JAGDIR` points at it. For every map square it does what
`client.buildScene` does — the 104x104 scene whose middle is the square, with
the up to eight squares around it and water where one is missing: `loadGround`
/ `clearLandscape`, `loadLocations`, `build` — in high memory, and for every
third square again in low memory on one of the four levels. Each build is
followed by hashes of the height map, the tile flags, the shade and occlusion
maps, the collision maps, the animated-loc list and the whole scene graph
(`FuzzWorld.wdump` with the contents of every model), by three `frame` lines
— the built scene drawn from generated camera positions over the middle
square, textures through `getTexels` and its pool of twenty: frame hash,
picked bitsets, clicked tile — and, in high memory, by `dyn`: forty
calls of the static `World.addLoc` on the built scene, as a loc packet makes
them, and the hashes again. What is random in the client is pinned: the
colour table is an index-revealing fill (so the minimap colours show which
entry was read), each floor's `hsl` is recomputed without `setColor`'s jitter,
and the two colour offsets `build` lets drift by -2..2 start far outside
their clamp, so they end on one of its four corners. `detail` adds one line
per tile, for finding a difference.

### `Fuzz2D`

Same script form. A case creates a frame (`target w h seed`: the pixels come
from a formula both sides share — 24 bits of colour, one pixel in eight with
the top byte set, i.e. a negative Java int, one in eight with only the top
byte), a sprite group (`sprites`, hex of the `.dat` and `index.dat`; the
archive object is filled in through `Jagfile`'s public fields, so nothing is
compressed), `pix8` / `pix32` sprites read from it, a `pix32gen` sprite with
top-byte pixels and a 94-glyph `font` generated from a seed (some mask bytes
negative), then about forty random operations. Script arguments are in an
order of their own (`x y [w] [h] colour ...`); harness and interpreter each
put them where the 225 method takes them. Drawing operations report the frame
hash on all 32 bits; the others a dump of the object. `p32scale` is
`Pix32.crop` (the scaled draw; a zero size divides by zero inside its `try`),
`p32scanrot` is `drawRotatedMasked` in the minimap's call shape, `fanti` is
`drawStringTooltip` (alpha and spacing from `java.util.Random`). `p32scan`
(`drawMasked`) and `p8halve` (`shrink`) usually throw on the generated sizes
and are run last. One case in eight ends with `textures` (three textures
generated from a seed; `setBrightness` is skipped because it jitters the
gamma with `Math.random`, the palettes are used as stored).

### `FuzzCollision`

One line per operation, `<case> <operation> <arguments...> => <result>`. One
map per case (`new sizeX sizeZ`, never square, so a transposed argument
shows), then 30-80 operations with their arguments in the Java methods' own
order (the Go methods keep that order at this revision). Edits print the size
and a hash of the whole flag grid; the three `test*` methods print their
boolean. About one position in twenty is on or over the map edge, where both
sides must throw (`EXC:IDX`, which ends the case).
