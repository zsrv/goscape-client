#!/usr/bin/env bash
# run.sh <Client-Java checkout> <work dir> [<packed 225 client cache dir>]
#
# Compiles the Java reference client and the harnesses in this directory, runs
# them, and rewrites the javaref_* fixtures under pkg/. See README.md. The map
# build fixture needs the packed cache (config, models, textures, maps/), which
# is not in the repository; it is regenerated only when the directory is given.
set -euo pipefail
ref=$1
work=$2
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
mkdir -p "$work/classes" "$work/out"
find "$ref/src/main/java" -name '*.java' >"$work/sources.txt"
javac -nowarn -d "$work/classes" @"$work/sources.txt"
javac -nowarn -cp "$work/classes" -d "$work/classes" "$here"/*.java
run() { java -cp "$work/classes" "$@"; }

# Pix3D triangles: 20 drawn cases and 4 throwing cases per (tier, routine).
run FuzzPix3D 20000 "$work/out/pix3d.txt"
awk '{ k = $1 " " $3; drawn = ($(NF-1) != "h=1475097681")
       if ($NF == "e=" && drawn) { if (n[k]++ < 20) print }
       else if ($NF != "e=") { if (m[k]++ < 4) print } }' "$work/out/pix3d.txt" \
	>"$root/pkg/jagex2/graphics/pix3d/testdata/javaref_triangles.txt"

# Model: 48 cases in the range of real content.
run FuzzModel 48 "$root/pkg/jagex2/graphics/model/testdata/javaref_model.txt" 36984440 sane compact

# Model, extreme range: 48 of 12000 independent cases — 44 that a Go Model
# without 32-bit wrapping gets wrong (bounds, scaling, rotation, drawSimple
# projection) and the first four. model_extreme_cases.txt lists the case numbers.
run FuzzModel 12000 "$work/out/model_extreme.txt" 36984440 extreme compact
awk 'NR == FNR { pick[$1] = 1; next } ($1 in pick)' "$here/model_extreme_cases.txt" "$work/out/model_extreme.txt" \
	>"$root/pkg/jagex2/graphics/model/testdata/javaref_model_extreme.txt"

# World3D.pointInsideTriangle / mulLightness: 60 lines per triangle-size tier;
# updateActiveOccluders / occluded: 60 and 240 occluders.
run FuzzWorldMath 60 "$root/pkg/jagex2/dash3d/world3d/testdata/javaref_worldmath.txt"

# World3D: ten scenes of three frames each.
run FuzzWorld 10 "$root/pkg/jagex2/dash3d/world3d/testdata/javaref_world.txt" 204

# World3D, camera 1400-65535 units above the scene: 15 of 1000 independent
# scenes — the first four and the eleven in which a Go World3D without 32-bit
# wrapping in the tile projection draws another frame. world_extreme_cases.txt
# lists the case numbers.
run FuzzWorld 1000 "$work/out/world_extreme.txt" 204 extreme
awk 'NR == FNR { pick[$1] = 1; next } ($1 in pick)' "$here/world_extreme_cases.txt" "$work/out/world_extreme.txt" \
	>"$root/pkg/jagex2/dash3d/world3d/testdata/javaref_world_extreme.txt"

# Pix2D / Pix8 / Pix32 / PixFont / texture set-up: 24 cases.
run Fuzz2D 24 "$root/pkg/jagex2/graphics/pix32/testdata/javaref_2d.txt"

# CollisionMap: 25 maps.
run FuzzCollision 25 "$root/pkg/jagex2/dash3d/testdata/javaref_collision.txt"

# World / World3D map build over the packed cache: every map square.
if [ $# -ge 3 ]; then
	run MapRun "$3" "$root/pkg/jagex2/dash3d/world/testdata/javaref_maps.txt"
fi
