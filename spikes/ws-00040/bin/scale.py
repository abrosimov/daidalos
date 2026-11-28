"""scale.py RELATIONS.tsv IN_DIR OUT_DIR K

Writes K disjoint copies of the facts of IN_DIR to OUT_DIR: in copy k every
identifier column (a note, slug, check, file, ...) gets the suffix "~k",
while enumerated columns (status, relation, kind, tool, ...) keep their
values, so every rule fires K times as often and joins stay within a copy.
"""
import os, sys

IDENT = {"id", "path", "src", "dst", "target", "note", "slug", "file", "check", "unit", "name",
         "module", "config", "property", "run", "handoff", "claim", "subject", "workstream",
         "text", "line", "from", "to", "violates"}
rels, src, dst, k = sys.argv[1], sys.argv[2], sys.argv[3], int(sys.argv[4])
os.makedirs(dst, exist_ok=True)
total = 0
for line in open(rels, encoding="utf-8"):
    if line.startswith("#") or not line.strip():
        continue
    name, arity, _, cols = line.rstrip("\n").split("\t")
    ident = [c in IDENT for c in cols.split()]
    rows = open(f"{src}/{name}.facts", encoding="utf-8").read().splitlines()
    with open(f"{dst}/{name}.facts", "w", encoding="utf-8") as out:
        for i in range(k):
            for r in rows:
                vals = r.split("\t")
                out.write("\t".join(v + f"~{i}" if ident[j] and v != "none" else v
                                    for j, v in enumerate(vals)) + "\n")
                total += 1
print(f"{total} facts in {k} copies", file=sys.stderr)
