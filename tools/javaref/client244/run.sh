#!/usr/bin/env bash
# run.sh <Client-Java checkout at 01f1608 (rev 244)> <scratch dir>
#
# Compiles the reference sources and every harness in this directory into the
# scratch dir, runs them, and leaves one <Name>.txt per harness there. The four
# fixtures under pkg/jagex2/client/testdata/ are the outputs of HeightMap,
# MenuHover, TabInput and Script below their '#' header lines.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
ref="$1/src/main/java"
out="$2"
mkdir -p "$out/classes" "$out/src"
javac -nowarn -Xlint:none -encoding UTF-8 -d "$out/classes" $(find "$ref" -name '*.java')
for stub in "$here"/*.java.in; do
	name="$(basename "$stub" .java.in)"
	python3 "$here/lift.py" "$ref" "$stub" "$out/src/$name.java"
	mkdir -p "$out/lifted/$name"
	javac -nowarn -Xlint:none -encoding UTF-8 -d "$out/lifted/$name" "$out/src/$name.java"
	java -cp "$out/lifted/$name" "$name" >"$out/$name.txt"
done
for h in "$here"/*.java; do
	name="$(basename "$h" .java)"
	javac -nowarn -Xlint:none -encoding UTF-8 -cp "$out/classes" -d "$out/classes" "$h" 2>/dev/null
	java -Djava.awt.headless=true -cp "$out/classes" "$name" >"$out/$name.txt" 2>/dev/null
done
ls "$out"/*.txt
