# javaref/gfx — Java reference harnesses for `graphics` and `dash3d`

Small Java programs that call the **unmodified** reference client classes
(LostCityRS/Client-Java, branch `225-clean`, commit `cc3781d`) with generated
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
| `FuzzCollision` | `CollisionMap` (every edit and reach test) | `pkg/jagex2/dash3d/testdata/javaref_collision.txt` |
| `FuzzModel` | `Model` (both merges, the copy constructors, the transforms, `createLabelReferences` / `applyTransform` / `applyTransforms`, `calculateNormals` / `applyLighting`, the bounds, `draw` / `drawSimple` with mouse picking) | `pkg/jagex2/graphics/model/testdata/javaref_model.txt`, `javaref_model_extreme.txt` |
| `FuzzWorldMath` | `World3D.pointInsideTriangle` (which tile a ground click lands on), `World3D.mulLightness` | `pkg/jagex2/dash3d/world3d/testdata/javaref_worldmath.txt` |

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

### `FuzzCollision`

One line per operation, `<case> <operation> <arguments...> => <result>`. One
map per case (`new sizeX sizeZ`, never square, so a transposed argument
shows), then 30-80 operations with their arguments in the Java methods' own
order (the Go methods keep that order at this revision). Edits print the size
and a hash of the whole flag grid; the three `test*` methods print their
boolean. About one position in twenty is on or over the map edge, where both
sides must throw (`EXC:IDX`, which ends the case).
