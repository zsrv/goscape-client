# javaref/gfx — Java reference harnesses for `graphics` and `dash3d`

Small Java programs that call the **unmodified** reference client classes
(LostCityRS/Client-Java, revision 244, commit `01f1608`) with generated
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
| `FuzzModel` | `Model` (decode, both merges, the copy constructors, `set`, the transforms, `createLabelReferences` / `applyTransform` / `applyTransforms`, `calculateNormals` / `applyLighting`, the bounds, `draw` / `drawSimple` with mouse picking) and `AnimFrame.unpack` / `AnimBase` | `pkg/jagex2/dash3d/model/testdata/javaref_model.txt`, `javaref_model_extreme.txt` |
| `FuzzWorldMath` | `World3D.pointInsideTriangle` (which tile a ground click lands on), `World3D.mulLightness` | `pkg/jagex2/dash3d/world3d/testdata/javaref_worldmath.txt` |
| `FuzzGround` | `World3D.drawTileUnderlay` / `drawTileOverlay`, called directly the way `drawTile` calls them, on a 512x334 frame with the click test on | `pkg/jagex2/dash3d/world3d/testdata/javaref_ground.txt`, `javaref_ground_extreme.txt` |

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
the `int` products of the rotation wrap. This revision has no whole-scene
`FuzzWorld` harness yet; `FuzzGround` covers the two routines that harness
found to differ on rev-225 (`6aaf331`).
