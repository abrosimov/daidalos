"""check.py RELATIONS.tsv TYPES.tsv RULES.mg -- a sketch of the D-077 rule check against the v1 vocabulary.

Refuses: unknown relation, wrong arity, a constant outside its column's enumeration, a constant in a key
column (other than RuleId), an anonymous variable, and a variable bound to two incompatible types.
Pack-derived relations (<pack>__<name>) declare their columns in the PACK table below.
"""
import re, sys

PACK = {
    "evidence__declared_checked": ["InvNote"],
    "regress__needs": ["CheckKey", "RegressionLevel"],
    "regress__model_any": ["CheckKey"],
    "regress__unit_observed": ["CheckKey"],
    "claims__unobservable": ["ClaimId"],
    "claims__contradicted": ["ClaimId"],
    "gate__scope": ["WsNote", "Subject"],
    "gate__blocking": ["WsNote"],
    "gate__undecided": ["WsNote"],
    "gate__reviewed": ["WsNote"],
    "gate__gated": ["WsNote"],
}

rels = {}
for line in open(sys.argv[1], encoding="utf-8"):
    if line.startswith("#") or not line.strip():
        continue
    c = line.rstrip("\n").split("\t")
    cols = [t.split(":")[1] for t in c[3].split()] if c[3] else []
    assert len(cols) == int(c[1]), c[0]
    rels[c[0]] = cols
rels.update(PACK)

types = {}
for line in open(sys.argv[2], encoding="utf-8"):
    if line.startswith("#") or not line.strip():
        continue
    name, cls, parent, values = line.rstrip("\n").split("\t")
    types[name] = (cls, None if parent == "-" else parent, values.split() if cls == "enum" else None)


def ancestors(t):
    out = []
    while t:
        out.append(t)
        t = types[t][1]
    return out


def enum_values(t):
    vals = set(types[t][2])
    for n, (cls, parent, v) in types.items():  # an enum admits its subtypes' values
        if cls == "enum" and parent == t:
            vals |= set(v)
    return vals


def compatible(a, b):
    if "Detail" in (a, b):
        return True
    return a in ancestors(b) or b in ancestors(a)


def tokens(args):
    out, cur, q = [], "", False
    for ch in args:
        if ch == '"':
            q = not q
        if ch == "," and not q:
            out.append(cur.strip()); cur = ""
        else:
            cur += ch
    if cur.strip():
        out.append(cur.strip())
    return out


src = re.sub(r"#.*", "", open(sys.argv[3], encoding="utf-8").read())
rules = [r.strip() for r in re.split(r"\.\s*\n", src) if r.strip()]
errors = 0
for r in rules:
    vartypes = {}
    for neg, name, args in re.findall(r'(!?)\b([a-z][a-z0-9_]*)\(((?:[^()"]|"[^"]*")*)\)', r):
        if name not in rels:
            print(f"unknown relation {name}: {r[:60]}"); errors += 1; continue
        a = tokens(args)
        if len(a) != len(rels[name]):
            print(f"arity {name}/{len(a)}, want {len(rels[name])}"); errors += 1; continue
        for v, t in zip(a, rels[name]):
            if v == "_":
                print(f"anonymous variable in {name}"); errors += 1
            elif v.startswith('"'):
                c = v.strip('"')
                cls = types[t][0]
                if cls == "enum" and c not in enum_values(t):
                    print(f"constant {c!r} not in {t} ({name})"); errors += 1
                elif cls in ("key", "super") and t not in ("RuleId", "Detail"):
                    print(f"constant {c!r} in key column {t} ({name})"); errors += 1
            else:
                vartypes.setdefault(v, set()).add(t)
    for v, ts in vartypes.items():
        ts = sorted(ts)
        for i in range(len(ts)):
            for j in range(i + 1, len(ts)):
                if not compatible(ts[i], ts[j]):
                    print(f"variable {v} is {ts[i]} and {ts[j]}: {r[:70]}"); errors += 1
print(f"{len(rules)} rules, {errors} errors")
sys.exit(1 if errors else 0)
