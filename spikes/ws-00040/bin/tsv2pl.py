"""tsv2pl.py RELATIONS.tsv DIR [RELATION...] > facts.pl

Writes the tab-separated facts of DIR as Prolog facts with quoted atoms, for
s(CASP), which reads its program from source files. With RELATION names,
only those relations are written.
"""
import sys

rels, d, only = sys.argv[1], sys.argv[2], set(sys.argv[3:])
for line in open(rels, encoding="utf-8"):
    if line.startswith("#") or not line.strip():
        continue
    name, arity = line.split("\t")[:2]
    if only and name not in only:
        continue
    try:
        rows = open(f"{d}/{name}.facts", encoding="utf-8").read().splitlines()
    except FileNotFoundError:
        rows = []
    for r in rows:
        cols = r.split("\t")
        args = ",".join("'" + c.replace("\\", "\\\\").replace("'", "\\'") + "'" for c in cols)
        print(f"{name}({args}).")
