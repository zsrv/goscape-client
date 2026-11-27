#!/usr/bin/env bash
# run.sh <Client-Java checkout> <work dir> [<cache dir>]
#
# Compiles the Java reference client and the harnesses in this directory, runs
# them, and rewrites the javaref_* fixtures under pkg/. See README.md.
# The fixtures made from the real cache (javaref_font.txt, the fonts of the
# title archive, and javaref_maps.txt, the map squares) are only rewritten when
# a directory with a rev-244 main_file_cache.dat / .idx0-4 is given.
set -euo pipefail
ref=$1
work=$2
cache=${3:-}
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
mkdir -p "$work/classes" "$work/out"
find "$ref/src/main/java" -name '*.java' >"$work/sources.txt"
javac -nowarn -d "$work/classes" @"$work/sources.txt"
javac -nowarn -cp "$work/classes" -d "$work/classes" "$here"/*.java
run() { java -Djava.awt.headless=true -cp "$work/classes" "$@"; }

# Pix3D triangles: 20 drawn cases and 4 throwing cases per (tier, routine).
run FuzzPix3D 20000 "$work/out/pix3d.txt"
awk '{ k = $1 " " $3; drawn = ($(NF-1) != "h=1475097681")
       if ($NF == "e=" && drawn) { if (n[k]++ < 20) print }
       else if ($NF != "e=") { if (m[k]++ < 4) print } }' "$work/out/pix3d.txt" \
	>"$root/pkg/jagex2/graphics/pix3d/testdata/javaref_triangles.txt"

# Model: 48 cases in the range of real content, replayed in order (they share
# Java's one Model.empty).
run FuzzModel 48 "$root/pkg/jagex2/dash3d/model/testdata/javaref_model.txt" 36984440 sane compact

# Model, extreme range: 48 of 12000 independent cases — 44 that a Go Model
# without 32-bit wrapping gets wrong (bounds, scaling, drawSimple projection)
# and the first four. model_extreme_cases.txt lists the case numbers.
run FuzzModel 12000 "$work/out/model_extreme.txt" 36984440 extreme compact
awk 'NR == FNR { pick[$1] = 1; next } ($1 in pick)' "$here/model_extreme_cases.txt" "$work/out/model_extreme.txt" \
	>"$root/pkg/jagex2/dash3d/model/testdata/javaref_model_extreme.txt"

# World3D.pointInsideTriangle / mulLightness: 60 lines per triangle-size tier.
run FuzzWorldMath 60 "$root/pkg/jagex2/dash3d/world3d/testdata/javaref_worldmath.txt"

# World3D.drawTileUnderlay / drawTileOverlay called directly: 300 calls with
# the eye in the normal range and 300 with it up to 65535 units away, where the
# int rotation products wrap.
run FuzzGround 300 "$root/pkg/jagex2/dash3d/world3d/testdata/javaref_ground.txt"
run FuzzGround 300 "$root/pkg/jagex2/dash3d/world3d/testdata/javaref_ground_extreme.txt" 204 extreme

# World3D: ten scenes of three frames each.
run FuzzWorld 10 "$root/pkg/jagex2/dash3d/world3d/testdata/javaref_world.txt" 204

# World3D, camera 1400-65535 units above the scene: 17 of 1000 independent
# scenes — the first four and the fourteen in which a Go World3D without 32-bit
# wrapping in the tile projection draws another frame. world_extreme_cases.txt
# lists the case numbers.
run FuzzWorld 1000 "$work/out/world_extreme.txt" 204 extreme
awk 'NR == FNR { pick[$1] = 1; next } ($1 in pick)' "$here/world_extreme_cases.txt" "$work/out/world_extreme.txt" \
	>"$root/pkg/jagex2/dash3d/world3d/testdata/javaref_world_extreme.txt"

# CollisionMap: 25 maps.
run FuzzCollision 25 "$root/pkg/jagex2/dash3d/testdata/javaref_collision.txt"

# Pix2D / Pix8 / Pix32 / PixFont / texture set-up: 24 cases.
run Fuzz2D 24 "$root/pkg/jagex2/graphics/pix32/testdata/javaref_2d.txt"

# PixFont over the four fonts of the cache's title archive.
if [ -n "$cache" ]; then
	run Fuzz2D font "$cache" "$root/pkg/jagex2/graphics/pix32/testdata/javaref_font.txt"
fi

# World / World3D map build over every map square of the cache.
if [ -n "$cache" ]; then
	run MapRun "$cache" "$root/pkg/jagex2/dash3d/world3d/testdata/javaref_maps.txt"
fi
