"""run_clingo.py RULES.lp RELATIONS.tsv DIR

Grounds and solves RULES.lp with the facts of DIR through the clingo Python
API and prints finding/4, gate/2 and missing/3 as tab-separated rows, in the
order the model lists them. A tuple argument is a list of string fragments
and is printed concatenated (clingo has no string concatenation).
"""
import sys
import clingo

rules, rels, d = sys.argv[1:4]
facts = []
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
        facts.append(clingo.Function(name, [clingo.String(c) for c in cols]))
facts_text = "".join(f"{f}.\n" for f in facts)


def text(sym):
    if sym.type == clingo.SymbolType.String:
        return sym.string
    if sym.type == clingo.SymbolType.Function and sym.name == "" :
        return "".join(text(a) for a in sym.arguments)
    return str(sym)


ctl = clingo.Control(["--warn=all"] + sys.argv[4:])
ctl.load(rules)
ctl.add("base", [], facts_text)
ctl.ground([("base", [])])
n = 0
with ctl.solve(yield_=True) as h:
    for m in h:
        n += 1
        for s in m.symbols(shown=True):
            print(s.name + "\t" + "\t".join(text(a) for a in s.arguments))
    print(f"# {h.get()} models={n}", file=sys.stderr)
