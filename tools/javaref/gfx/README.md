# javaref/gfx — Java reference harnesses for `graphics` and `dash3d`

Small Java programs that call the **unmodified** reference client classes
(LostCityRS/Client-Java, the 245.2 tree at commit `176a85f`) with generated
inputs and print what they compute. The Go tests named `*JavaRef*` replay the
recorded inputs and compare against the recorded output, so their expected
values come from running the Java, not from reading it.

## Regenerating

    tools/javaref/gfx/run.sh <path to the Client-Java checkout> <scratch dir>

needs a JDK (`javac`, `java`) on `PATH`. It compiles the reference sources and
the harnesses into `<scratch dir>/classes`, runs every harness and rewrites the
fixtures listed below. The run is deterministic: every harness draws its inputs
from `Fz`, a 32-bit xorshift generator that the Go tests re-implement
(`refRand`), so nothing depends on `java.util.Random` or on the clock.

## Harnesses

| harness | reference code exercised | fixture |
|---|---|---|
| `FuzzPix3D` | `Pix3D.gouraudTriangle` / `flatTriangle` / `textureTriangle` and the three span rasterisers, on a 96x64 frame | `pkg/jagex2/graphics/pix3d/testdata/javaref_triangles.txt` |
| `Fuzz2D` | every `Pix2D` primitive; `Pix8` and `Pix32` constructors, transforms and blits; `PixFont` (constructor, widths, all string routines); `Pix3D.unpackTextures` / `getTexels` / `getAverageTextureRgb` / the texel pool | `pkg/jagex2/graphics/pix32/testdata/javaref_2d.txt` |
| `FuzzCollision` | `CollisionMap` (every edit and reach test) | `pkg/jagex2/dash3d/testdata/javaref_collision.txt` |
| `FuzzModel` | `Model` (decode, both merges, the copy constructors, `set`, the transforms, `createLabelReferences` / `applyFrame` / `applyFrames` / `applyTransform`, `calculateNormals` / `applyLighting`, the bounds, `draw` / `drawSimple` with mouse picking) and `AnimFrame.unpack` / `AnimBase` | `pkg/jagex2/dash3d/model/testdata/javaref_model.txt` |
| `FuzzWorldMath` | `World3D.pointInsideTriangle` (which tile a ground click lands on), `World3D.mulLightness` | `pkg/jagex2/dash3d/world3d/testdata/javaref_worldmath.txt` |
| `FuzzWorld` | `World3D` (every add / remove / query method, the shared-light merge, `setBridge`, `drawMinimapTile`, the occluder set-up and the occlusion tests, `draw` with mouse picking and ground clicks) and `Ground` | `pkg/jagex2/dash3d/world3d/testdata/javaref_world.txt`, `javaref_world_extreme.txt` |

### `FuzzPix3D`

One line per triangle: tier, case number, routine (`fn0` gouraud, `fn1` flat,
`fn2` texture), the `jagged` (printed as `ld=`, the Go `LowDetail`) / `lowMem` / `trans` /
`hclip` statics, the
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

All cases of a `sane` run share Java's static `Model.empty`, so that script
must be replayed from its first line. An `extreme` run starts every case with
a `reset` operation (temp-model flag and the static animation origin back to
their initial values), which makes its cases independent:
`javaref_model_extreme.txt` is the 48 cases named in `model_extreme_cases.txt`
out of a 12000-case run.

The operation names and argument order of the script are those of the rev-274
harness, so the fixtures of all revisions can be compared; at this revision
they call: `merge` `new Model(Model[], int)`, `merge3` `new Model(int, boolean,
Model[])`, `copy4` `new Model(shareColour, src, shareVertices, shareAlpha)`,
`copy5` `new Model(boolean, boolean, Model)`, `rotate90` `rotateY90`, `mirror`
`rotateY180`, `translate x y z` `offset(x, z, y)`, `resize z x y` `resize(x,
z, y)`, `rotatex` `rotateX`, `prepareanim` `createLabelReferences`, `recalc`
`calculateBoundsY`, `light` `applyLighting`, `set` `Model.empty.set`, `animate`
`applyFrame`, `maskanimate mask f1 f2` `applyFrames(mask, f2, f1)`, `animate2`
`applyTransform`, `tempdone` `calculateBoundsCylinder` (+ `picking`), `cube`
`calculateBoundsAABB`, `world` `draw`, `obj` `drawSimple`; `aabb=` is
`picking` and `lowdetail` is `Pix3D.jagged`.

### `FuzzWorld`

Same script form as `FuzzModel`. A case builds a 20x20-tile, four-level scene:
heights from a formula (`world` line), the ground from a seed (`grounds`; the
Go interpreter runs the same generator), six small models, six non-Model
sources (`src`, a `ModelSource` subclass standing in for the client's
entities), then walls, decor, ground decor, scenery, obj stacks, occluders,
draw levels, `sharelight`, bridges. `wdump` hashes the whole scene graph.
Three frames follow: `removesprites`, a few edits, `dyn` (entities re-added
through `addTemporary`), `render`. A `render` line reports the 512x334 frame
hash, the picked typecodes, the clicked tile, `tilesRemaining` (`left=`), the
number of active occluders and the `minY` of each source afterwards.

The script keeps the rev-274 operation names and argument order; at this
revision they call `World3D`: `grounds` `setTile`, `wall` `addWall`, `decor`
`addDecor`, `gdecor` `addGroundDecor`, `scenery` `addLoc`, `obj`
`addGroundObject`, `occlude` `addOccluder`, `layer` `setDrawLevel`,
`sharelight` `buildModels`, `pushdown` `setLinkBelow`, `query` the
`get*Typecode` / `getInfo` / `getWall` / `getDecor` / `getSprite` /
`getGroundDecor` methods, `mini` `drawMinimapTile`, `removesprites`
`clearLocChanges`, `edit` `removeWall` / `removeDecor` / `removeLoc` /
`removeGroundDecor` / `removeGroundObj` / `setDecorOffset`, `dyn`
`addTemporary`, `render` `click` + `draw`. The argument permutations
between the two deobfuscations were derived by aligning the method bodies
token by token and checked by the result: the 245.2 classes reproduce the
rev-274 fixtures byte for byte.

`FuzzWorld <cases> <out> <seed> [extreme]`; the seed also fills the colour
table and the texel buffers, so the Go test has to be given the same one.
`extreme` puts the camera 1400 to 65535 units above the scene, mostly looking
steeply down — the range a server-driven cutscene camera can reach (its
height is an unsigned short), where the eye-relative heights times a 16.16
sine no longer fit an `int`. `javaref_world_extreme.txt` is the 17 scenes
named in `world_extreme_cases.txt` out of a 1000-scene run: the first four
and the thirteen in which a `World3D` without 32-bit wrapping in the tile
projection draws a different frame (most frames at these heights are blank
because the scene leaves the view).

### `Fuzz2D`

Same script form. A case creates a frame (`target w h seed`: the pixels come
from a formula both sides share — 24 bits of colour, one pixel in eight with
the top byte set, i.e. a negative Java int, one in eight with only the top
byte), a sprite group (`sprites`, hex of the `.dat` and `index.dat`; the
archive object is filled in through `Jagfile`'s public fields, so nothing is
compressed), `pix8` / `pix32` sprites read from it, a `pix32gen` sprite with
top-byte pixels and a `font` generated from a seed, then about forty random
operations. Drawing operations report the frame hash on all 32 bits; the
others a dump of the object. `p32scan` and `p8halve` usually throw on the
generated sizes and are run last. One case in eight ends with `textures`
(three textures generated from a seed; `initColourTable` is skipped because it
jitters the gamma with `Math.random`, the palettes are used as stored).

At this revision a font has 94 glyphs and no wide-space flag (`font`'s first
argument is ignored), and its dump also hashes `drawWidth`; so the `font` and
string lines of this fixture differ from rev-274's, while every other
operation reproduces rev-274's results. The script keeps rev-274's operation
names: `p32quick` / `p32plot` / `p32trans` are `quickPlotSprite` /
`plotSprite` / `transPlotSprite`, `p32scanrot` `drawRotatedMasked`, `p32rot`
`drawRotated`, `p32scan` `drawMasked`.

### `FuzzCollision`

One map per case (`new sizeZ sizeX`, never square, so a transposed argument
shows), then 30-80 operations in the argument order of the
rev-274 methods (the harness passes them to the 245.2 ones: `blockground` is
`setBlocked`, `unblockground` `removeBlocked`; `addloc` takes 245.2's extra
dummy flag as false). Edits print the size and a hash of the whole flag grid; the three
`test*` methods print their boolean. About one position in twenty is on or
over the map edge, where both sides must throw.
