#!/usr/bin/env python3
"""lift.py <java-src-root> <stub.java.in> <out.java> - copy the stub, replacing each line
"//@LIFT [path/File.java] a-b" with lines a..b of the reference source (default
jagex2/client/Client.java) VERBATIM, except that @ObfuscatedName lines are dropped and
"super." becomes "this."; "//@LIFTM [path/File.java] name[#n]" lifts a whole method by name.
A marker line is left before each lifted block."""
import re
import sys

root = sys.argv[1].rstrip("/") + "/"
cache = {}


def src(p):
    if p not in cache:
        cache[p] = open(root + p, encoding="utf-8").read().split("\n")
    return cache[p]


out = []
for line in open(sys.argv[2], encoding="utf-8").read().split("\n"):
    mm = re.match(r"\s*//@LIFTM\s+(?:(\S+\.java)\s+)?(\w+)(?:#(\d+))?\s*$", line)
    if mm:
        p = mm.group(1) or "jagex2/client/Client.java"
        L = src(p)
        k = int(mm.group(3) or 1)
        starts = [
            i
            for i, x in enumerate(L)
            if re.match(r"\t(public|private|protected|static|final).*\b" + mm.group(2) + r"\(.*\{\s*$", x)
            and not x.startswith("\t\t")
        ]
        a = starts[k - 1]
        b = a
        while L[b] != "\t}":
            b += 1
        out.append("\t// ---- %s:%d-%d @01f1608 %s verbatim" % (p, a + 1, b + 1, mm.group(2)))
        out += [x.replace("super.", "this.") for x in L[a : b + 1]]
        out.append("\t// ---- end")
        continue
    m = re.match(r"\s*//@LIFT\s+(?:(\S+\.java)\s+)?(\d+)-(\d+)\s*$", line)
    if not m:
        out.append(line)
        continue
    p = m.group(1) or "jagex2/client/Client.java"
    a, b = int(m.group(2)), int(m.group(3))
    out.append("\t// ---- %s:%d-%d @01f1608 verbatim" % (p, a, b))
    out += [x.replace("super.", "this.") for x in src(p)[a - 1 : b] if "@ObfuscatedName" not in x]
    out.append("\t// ---- end")
open(sys.argv[3], "w", encoding="utf-8").write("\n".join(out))
