"""tsv2lp.py RELATIONS.tsv DIR > facts.lp

Writes the tab-separated facts of DIR as clingo facts, every value a string
constant, so that clingo sees the same values Soufflé and Prolog read.
"""
import sys

rels, d = sys.argv[1], sys.argv[2]
for line in open(rels, encoding="utf-8"):
    if line.startswith("#") or not line.strip():
        continue
    name, arity = line.split("\t")[:2]
    try:
        rows = open(f"{d}/{name}.facts", encoding="utf-8").read().splitlines()
    except FileNotFoundError:
        rows = []
    for r in rows:
        cols = r.split("\t")
        if len(cols) != int(arity):
            sys.exit(f"{name}: {len(cols)} columns, want {arity}: {r!r}")
        args = ",".join('"' + c.replace("\\", "\\\\").replace('"', '\\"') + '"' for c in cols)
        print(f"{name}({args}).")
