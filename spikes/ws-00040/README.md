# WS-00040 — An inference engine for findings over facts about the artefacts

The recorded result of a time-boxed spike for
[OQ-010](../../docs/open_questions/OQ-010-which-engine-and-method-derive-findings-from-facts-about-the-artefacts.md):
which engine and which method should derive findings from facts about a
project's artefacts, so that consistency between invariants, model
properties, checks, runs, counterexamples, tests, code anchors and what an
agent claims in a handoff is judged by rules and not by prose instructions?
The spike states a first fact vocabulary, extracts facts from this
repository, writes the same twenty rules for four engines and compares the
engines by running them. It decides nothing; the decision is the owner's.

The work stream is
[WS-00040](../../docs/workstreams/2026/11/WS-00040-spike-an-inference-engine-for-findings-over-facts.md).
Only this report is kept in the tree. The extractor, the fact files, the
rules per engine, the rule tests, the scripts `q1.sh` to `q9.sh` and the
outputs `q1.txt` to `q9.txt` it cites are in this directory at commit
`80a5e70`.

## What is here

| Path | What it is |
| --- | --- |
| `vocabulary.md` | Fact vocabulary v0: entities, relations, observed against claimed |
| `facts/RELATIONS.tsv` | The same vocabulary for the loaders: name, arity, origin, columns |
| `extractor/main.go` | The extractor (Go, standard library only, package main in the repository module); reads only files git tracks |
| `facts/real/` | Observed facts of this checkout (`16a5b9b`), as the extractor wrote them |
| `facts/synthetic/` | **Synthetic** facts: every claim and handoff, and observed kinds this repository has no instance of (run records, a fairness assumption, a liveness check given to Apalache, a design-flaw counterexample) |
| `rules/RULES.md` | The twenty rules, the gate and the "what is missing" query |
| `rules/souffle/`, `rules/prolog/`, `rules/clingo/`, `rules/mangle/` | The same rules per engine; `prolog/why.pl` is the meta-interpreter used for explanations |
| `rules/scasp/r19.pl`, `rules/xclingo/r06.lp` | One rule chain each for s(CASP) and xclingo justifications |
| `mangle/` | Its own Go module: Mangle embedded as a library, the driver every Mangle run uses |
| `tests/<rule>/{fires,quiet}/` | Rule tests: a fact set on which the rule must fire, one on which it must not, and the expected rows |
| `mutants/` | Deliberately wrong rules (Q4) |
| `hygiene/` | Namespaces, an unused relation, a contradiction between rules (Q7) |
| `bin/setup.sh` | Installs every candidate into `$TOOLS`, outside the repository |
| `bin/env.sh` | Sourced by every script: one function per engine, the fact merge, timing |
| `bin/ruletest.sh` | The rule-test harness, the same cases on every engine |
| `bin/run_clingo.py`, `bin/tsv2lp.py`, `bin/tsv2pl.py`, `bin/scale.py`, `bin/measure.py`, `bin/offline` | Loaders and converters, the scale-up generator, the timer, the network-free namespace (copied from `ws-00039`) |
| `q1.sh` … `q9.sh`, `q1.txt` … `q9.txt` | One script per question and its output as printed |

## How the probes ran

On 2026-11-28, in a cloud container (linux/amd64, Ubuntu 24.04, four cores
of an Intel Xeon at 2.10 GHz, 15 GB), from the repository root at commit
`16a5b9b`:

```sh
TOOLS=/some/dir/outside/the/repo bash spikes/ws-00040/bin/setup.sh
for q in q1 q2 q3 q4 q5 q6 q7 q8 q9; do
  TOOLS=/some/dir/outside/the/repo bash spikes/ws-00040/$q.sh 2>&1 | sed "s|$TOOLS|\$TOOLS|g" > spikes/ws-00040/$q.txt
done
```

The `sed` only replaces the scratch path with `$TOOLS`. `setup.sh`, `q1.sh`
(`go run`) and `q9.sh` (PyPI and git) use the network; every engine run in
`q2.sh` to `q8.sh` goes through `bin/offline` (`unshare -n`, loopback only),
the network the image's containers get.

| Candidate | Version | How it was installed |
| --- | --- | --- |
| Soufflé | 2.5 | the release asset `x86_64-ubuntu-2204-souffle-2.5-Linux.deb` (sha256 `7543cd52…a6fb`), unpacked with `dpkg-deb -x`; its preprocessor `mcpp` 2.7.2 from Ubuntu's archive the same way |
| SWI-Prolog | 11.0.0 | built from the tag `V11.0.0` (`aa18cf1`) with its submodules: `swi-prolog.org` answers 403 here, so neither the source tarball nor `pack_install` was usable |
| s(CASP) | 2.0.1 | the tag `V2.0.1` (`1d221fc`) of `SWI-Prolog/sCASP`, used from the checkout |
| clingo | 5.8.0 | the PyPI wheel (the Python module; it brings no `clingo` executable). xclingo 2.0b24 pins it |
| xclingo | 2.0b24 | PyPI, in a Python 3.12 virtual environment: on Python 3.13 it fails (Q3) |
| Mangle | v0.7.0 | the Go module `codeberg.org/TauCeti/mangle-go` through `proxy.golang.org`; `go.sum` in `mangle/` pins it |

Mangle is the fourth candidate the task allowed: daidalos is Go, and Mangle
is a Datalog that embeds as a Go library. `github.com/google/mangle@v0.7.0`
cannot be required under that path: its `go.mod` declares
`codeberg.org/TauCeti/mangle-go` (setup log; Q9).

## Results

All four engines ran all twenty rules, the gate and the "what is missing"
query, and gave **identical sorted output** on the real facts (44 rows), the
real and synthetic facts (63 rows), 112 352 facts and 1 123 520 facts (Q2,
Q8). The differences are in everything around the rules.

| Criterion | Soufflé 2.5 | SWI-Prolog 11.0.0 (+ s(CASP) 2.0.1) | clingo 5.8.0 (+ xclingo 2.0b24) | Mangle v0.7.0 |
| --- | --- | --- | --- | --- |
| All rule shapes expressible | yes | yes | yes | yes |
| Code lines, rules + declarations | 94 + 38 | 71 (+ 25 loader) | 71 + 28 (+ 41 driver) | 83 (+ 146 driver) |
| Awkward encodings | every derived relation needs a `.decl` | goal order and tabling mode decide performance | no string building: tuples the driver concatenates | counts need `\|> do fn:group_by`, a zero default, and helper relations; `!p(X, _)` is refused |
| Explanation of a finding | provenance tree: very wide ASCII, constants in constraints printed as symbol numbers, `explainnegation` crashed | 25-line meta-interpreter: readable, ours to shape; negation only "absent"; s(CASP) explains *why not* but did not answer on 1 077 facts in 60 s | xclingo: the clearest prose, but every rule and fact hand-annotated, named variables only, Python ≤ 3.12 | proof DAG with rule text, substitution, absence and aggregate groups; premises with `_` dropped (`[partial]`) |
| (a) arity mistake | compile error | run-time error, only if the rule is reached | `info`, silent empty | analysis error |
| (a) type mistake (slug as note) | **compile error** (subtypes) | silent empty | silent empty | silent empty |
| (b) negation cycle | compile error | `\+`: silent empty; `tnot`: 283 undefined answers printed as true | two answer sets; by default one is chosen silently | stratification error |
| (c) non-terminating rule | hangs | resource error after 10 s | hangs | hangs; with the created-fact limit an error in 0.9 s |
| (d) misspelt relation | compile error | run-time error if reached; `check/0` finds it statically | `info`, silent empty | analysis error |
| (e) misspelt constant | silent | silent | silent | silent |
| Same raw output order run to run | yes (`-j 4`: no) | yes | yes | **no** (every run differs) |
| Raw order independent of input order | no | no | no | no |
| Namespaces | `.comp` components (run) | modules (run) | none: same-named rules merge (run) | `Package` declarations (read, not run) |
| Contradiction between rules | a relation that must stay empty, reported with the findings | same | integrity constraint: the whole program has no model, every finding lost | same as Soufflé (not run) |
| "What is missing" query | natural | natural | natural | natural |
| 3 511 facts | 0.09 s | 0.10 s | 0.15 s | 0.10 s |
| 112 352 facts | 0.18 s, 21 MB | 0.98 s, 56 MB | 1.88 s, 86 MB | 2.02 s, 218 MB |
| 1 123 520 facts | 1.29 s, 110 MB | 9.8 s, 453 MB (variant tabling: > 300 s) | 20.5 s, 641 MB | 24.1 s, 2.1 GB (simple store: > 300 s) |
| Runtime on linux/amd64 | 18 MB interpreter + `mcpp`; or the rules compiled to a 1.7 MB program (31 s with g++) | 20 MB install, `libswipl.so` 2.8 MB | 6.8 MB Python module + Python, or the C library | none: a library; the whole driver is a 6.9 MB static binary |
| linux/arm64 | no release asset (probed names 404); source build, not tried | source build, not tried; Ubuntu ships 9.0.4 | PyPI aarch64 wheel (2.2 MB) | cross-compiled here (6.4 MB), not run |
| From Go | exec, or C++ through cgo (not tried) | exec, or the C API through cgo (not tried) | exec of a CLI it does not ship here, or the C API through cgo (not tried) | `go get`, in process |
| Licence | UPL-1.0 | BSD-2-Clause; s(CASP) Apache-2.0 | MIT; xclingo MIT | Apache-2.0 |
| Latest release | 2.5, 2025-03-24 | 11.0.0, 2026-11-18; s(CASP) 2.0.1, 2026-10-30 | 5.8.3, 2026-11-03; xclingo 2.0b24 on PyPI 2026-05-15 | v0.7.0, 2026-10-14 |
| Commits since 2026-05-28 | 17 | 1 122 (1 072 by one author); s(CASP) 43, all by one author | 40 (35 by one author); xclingo repository: none since 2022 | 44 on the GitHub mirror, four main authors |

### Expressibility (Q2)

**Verdict: every shape is expressible on every engine; none needed a
workaround that changes the meaning.** Verified by running: identical
sorted output on four fact sets (`q2.txt`, `q8.txt`).

- *Absence* (R01–R05) is stratified negation everywhere. Mangle refuses an
  anonymous variable inside a negated atom (`!note(T, _, _, _)`: `variable X0
  is not bound`) and needs a helper `is_note(N)`; Soufflé, Prolog and clingo
  accept it (Q7).
- *Transitive dependency* (R06–R08, `decided`) is a recursive rule
  everywhere. In SWI-Prolog the plain recursive rule was correct but its
  cost depended on the tabling mode: R07 calls `decided(R)` once per
  requirement, variant tabling builds one table per call, each the whole
  closure again, and 1.1 million facts did not finish in 300 s;
  `:- table decided/1 as subsumptive.` made it 9.8 s (Q8, the profile
  showed `decided/1` at 92 % of the time). The bottom-up engines have no
  such choice to make.
- *Counting* (R09–R12): Soufflé `count : { … }` (an empty group counts 0),
  Prolog `aggregate_all/3`, clingo `#count { … }`. Mangle's `|> do
  fn:group_by(S), let N = fn:count()` produces no row for an empty group, so
  R09 and R12 each needed an `…_or_zero` helper, and counting distinct
  tuples needed a helper relation that names the tuple. Mangle has 34
  helper relations against 17–21 elsewhere.
- *Claim against observation* (R13, R14) and *tool policy* (R15, R16) are
  plain joins with negation.
- *Contradiction* (R17, R18) is a join of two facts that cannot both hold;
  the facts carry it, not the engine.
- *Three levels* (R19: `evidenced` → `established` → `req_weak` → finding)
  and the gate are ordinary stratified layers everywhere.
- Strings: clingo builds none, so a detail made of parts is a tuple the
  driver concatenates; the others concatenate in the rule.

### Explanations (Q3)

**Verdict: Mangle's built-in provenance is the only one an agent could act
on as it stands, once rules use no anonymous variables; s(CASP) alone
explains a negation, but not at this size.** Verified by running
(`q3.txt`). The three findings: F1 R06 (an anchor on a superseded
invariant, transitive), F2 R19 (a requirement on an invariant that is not
established, three levels and a negation), F3 R14 (a claim an observed run
contradicts); and R09 for an aggregate.

Soufflé, `souffle -t explain`, F1 (shortened; the real lines are up to
about 400 columns wide):

```
fm_link("INV-00035", "supersedes", "INV-00017")
--------------------------------------------(R1)
      superseded("INV-00017", "INV-00035")        note("INV-00035", "invariant", "formal", "invariants") !is_superseded("INV-00035") 909 != 204 794 != 794
---------------------------------------------(R1) -----------------------------------------------------------------------------------------------------(R1)
anchor("validation-matches-…", "tests", "INV-00017", "Statement", "internal/validation/directory_test.go", "20")      superseded_tc("INV-00017", "INV-00035")      current("INV-00035")
---------------------------------------------------------------------------------------------------------------------------------------------------------------(R6)
                                      finding("R06", "blocking", "validation-matches-the-directory-and-the-manifest", "INV-00017 -> INV-00035")
```

The tree is complete, negated premises included (`!is_superseded(…)`), but
the inequalities `S != "superseded"` and `H != "graveyard"` are printed as
symbol-table numbers, one of them as `794 != 794`, which reads as false;
`(R1)`, `(R6)` are Soufflé's clause numbers, not the rule identifiers; and
the layout is a two-dimensional drawing. `explainnegation
established("INV-00017")` printed `stoi` and exited 1. The aggregate R09 is
explained down to `16 = 16 908 = 908`.

SWI-Prolog, `rules/prolog/why.pl` (25 lines over `clause/2`), F2:

```
finding('R19',warning,'REQ-00023','INV-00017')
  because
    req_weak('REQ-00023','INV-00017')
      because
        fm_link('SC-00027',covers,'REQ-00023')  [fact]
        fm_link('SC-00027',exercises,'INV-00017')  [fact]
        invariant('INV-00017',superseded,high)  [fact]
        current('SC-00027')
          because
            note('SC-00027',scenario,proposed,scenarios)  [fact]
            proposed\==superseded  [builtin]
            scenarios\==graveyard  [builtin]
            not superseded('SC-00027',_2992)  [no such fact or derivation]
        not established('INV-00017')  [no such fact or derivation]
    requirement('REQ-00023',functional)  [fact]
    current('REQ-00023')
      …
```

Readable, with the anchor's file and line in F1 and the two counts and the
division in R09; it is our code, so it can emit JSON. A negation says only
that nothing was found.

s(CASP), the same F2 on a 38-fact slice (answer in 0.1 s), the part that the others
cannot give:

```
         there is no evidence that established holds for 'INV-00017', because
            there is no evidence that invariant holds for 'INV-00017', checked, and C
```

That is the actionable reason: INV-00017 is not `checked`. On all 1 077
facts of the five relations the rule reads it printed no answer within 60 s
(a ground query: none in 100 s; open: none in 300 s), and even on the slice
the justification enumerates the negation over every constant it knows
(`… superseded holds for 'SC-00027', and B not 'INV-00017', 'INV-00035',
'OQ-004', …`), about 270 lines for one finding.

clingo, xclingo 2.0b24 on `rules/xclingo/r06.lp`, F1 (3.6 s):

```
  *
  |__"anchor validation-matches-the-directory-and-the-manifest still points at INV-00017, whose current successor is INV-00035"
  |  |__"code anchor validation-matches-the-directory-and-the-manifest in internal/validation/directory_test.go line 20 names INV-00017"
  |  |__"INV-00017 is superseded, through a chain, by INV-00035"
  |  |  |__"INV-00035 supersedes INV-00017 (frontmatter of INV-00035)"
  |  |__"INV-00035 is current: status formal, home invariants, nothing supersedes it"
```

The clearest prose of all, because every sentence is written by hand in a
`%!trace_rule` annotation. Without annotations, `--auto-tracing all` on
Python 3.13 fails with `TypeError: read_text() got an unexpected keyword
argument 'resource'`; on 3.12 it rejects every rule with an anonymous
variable (`error: unsafe variables in: _xclingo_sup(…)`), so the full rule
set cannot be explained without rewriting it. The annotation syntax had to
be found by trial: `%!show_trace {atom}` and `%!trace {atom, "text", …}`.

Mangle, `provenance.BuildFromRecording` (`mangle/main.go -why`), F3:

```
finding("R14","blocking","H-1/C-4","observed run failed: template:counter.proof")  (/proof/515be787…)
  by rule /rule/2c410855…:  finding("R14","blocking",HC,W) :- contradicted(H,C,W), HC = fn:string:concat(H,"/",C).
  with C="C-4", H="H-1", HC="H-1/C-4", W="observed run failed: template:counter.proof"
  premises:
    contradicted("H-1","C-4","observed run failed: template:counter.proof")  (/proof/c13973df…)
      by rule /rule/5770f3d4…:  contradicted(H,C,W) :- claim(H,C,"run_passed",K), failed(K), W = …
      with C="C-4", H="H-1", K="template:counter.proof", W="…"
      premises:
        claim("H-1","C-4","run_passed","template:counter.proof")  (/proof/ba6c03be…)
          [EDB]
        failed("template:counter.proof")  (/proof/c9e115ef…) [partial]
          by rule /rule/5d77bb9a…:  failed(C) :- run(_,C,"fail").
          with C="template:counter.proof"
```

Every node names its rule's source, the substitution and stable content
hashes; negations are `[absent: !established("INV-00017")]`; the R09
aggregate lists the group key and every input fact. But a premise with an
anonymous variable is left out and the node marked `[partial]`: above, the
observed `run("run-2", …, "fail")` that the agent needs is missing, and in
F1 the anchor fact itself is missing. With the variables named (the last
part of `q3.sh`) both proofs are complete and `[partial]` disappears. Like
Prolog, a negation says only "absent".

### Wrong rules (Q4)

**Verdict: Soufflé rejects four of the five mistakes before running;
Mangle three; Prolog finds two only when the rule runs; clingo none. No
engine catches a misspelt constant.** Verified by running (`q4.txt`).

- (a) Arity: Soufflé `Mismatching arity of relation anchor (expected 6, got
  5)`; Mangle `could not find predicate anchor(A0, A1, A2, A3, A4)`; Prolog
  `Unknown procedure: anchor/5` at run time, because the rule happened to
  be reached; clingo `info: atom does not occur in any rule head`, exit 0,
  empty.
- (a) Type: only Soufflé, because the vocabulary declares `Slug` and
  `NoteId` as distinct subtypes of `symbol`: `Type of variable 'S' should
  be a subtype of 'NoteId' … should be a subtype of 'Slug'`. The others,
  untyped here, silently return nothing.
- (b) Negation cycle: Soufflé `Unable to stratify relation(s) {p,q}`;
  Mangle `program cannot be stratified`. SWI-Prolog with `\+` under tabling
  returned no answer and exit 0; with `tnot` it printed 283 findings that
  are undefined under the well-founded semantics (`call_delays/2` shows the
  delay), indistinguishable from true ones in ordinary output. clingo
  computed two answer sets, one with the finding and one without; with its
  default of one model it silently printed one of them (283 findings over
  all notes).
- (c) A rule that creates a new number each step: Soufflé, clingo and
  Mangle ran until the 20 s budget; SWI-Prolog stopped with `Not enough
  resources: private_table_space` after about 10 s; Mangle with
  `engine.WithCreatedFactLimit(100000)` stopped with `fact size limit
  reached` in 0.9 s.
- (d) Misspelt relation: Soufflé `Undefined relation invarient`; Mangle
  `could not find predicate invarient(A0, A1, A2)`; Prolog `Unknown
  procedure: invarient/3 … However, there are definitions for:
  invariant/3` at run time, and `check/0` reports it without running
  (Q7); clingo `info`, empty.
- (e) `"chekced"` for `"checked"`: every engine runs and the rule never
  fires. Only a check of constants against the vocabulary's enumerations
  would catch it, and none of the engines has the vocabulary's
  enumerations.

### Termination and determinism (Q4, Q5)

**Verdict: every engine can be made to run for ever by one rule; the
output must be sorted by the layer, because no engine's order is a
contract.** Verified by running (`q5.txt`).

- Five runs on the same facts gave byte-identical raw output for Soufflé
  (one thread), SWI-Prolog and clingo; Soufflé on four threads gave four
  different orders in five runs; Mangle gave five different orders in five
  runs (its store iterates Go maps).
- With every fact file reversed, the raw order changed on every engine.
- Sorted, all outputs were identical in every case.
- Datalog without functions in heads terminates; the hang in (c) needs
  arithmetic in a recursive head. Mangle's created-fact limit and Prolog's
  table-space limit turn it into an error; Soufflé and clingo need an
  outside deadline.

### Rule-base hygiene (Q6, Q7)

**Verdict: the decisive tool is a fires/quiet test per rule, which works
the same on every engine; engine diagnostics help unevenly.** Verified by
running (`q6.txt`, `q7.txt`).

- `bin/ruletest.sh` runs five rules (R01 absence, R06 transitive, R13
  claim, R16 tool policy, R19 three levels), each with a firing and a quiet
  fact set, on all four engines: 40 of 40 pass. With R16's
  `!assumption(…)` premise deleted, the quiet case produces the R16 row it
  must not.
- Which rules fire on which facts (Q7): R05, R08 and R18 fire on no fact
  set at all, and have no test case; R01 fires only in its test case. Data
  alone cannot tell a dead rule from a healthy rule that has nothing to
  find; a per-rule test can.
- Diagnostics on the shipped rules: none from any engine. With added
  defects: Soufflé warns of a variable used once, not of a derived relation
  nothing reads; clingo reports body atoms nothing defines (`info`, not an
  error); SWI-Prolog `check/0` lists undefined predicates; Mangle refuses
  undefined predicates at analysis.
- Namespaces: two rule packs that both define `current/1` stay apart as
  Soufflé components (`.comp`, `.init`) and as Prolog modules; in clingo
  the two definitions become one predicate, the union. Mangle has `Package
  <pkg>!` declarations and a `packages` library (read in the source, not
  run).
- A contradiction between rules (a rule that makes the gate accept while
  it rejects): in Soufflé and the Datalog style a relation that must stay
  empty reports it beside the findings; in clingo the natural integrity
  constraint makes the whole program unsatisfiable (`UNSAT models=0`), so
  every finding is lost with it.

### "What is missing" (Q2)

**Verdict: natural on every engine.** M1 is four clauses of the same shape
everywhere: each claim not backed, each claim contradicted, each scope
invariant not established, each scope check without a passing run. For
the synthetic handoff H-1 it lists eight items (`q2.txt`); for H-2 none.
The gate (G1) is one aggregate over blocking findings: on the real facts
`reject 5` (three R06, one R10, one R11), with the synthetic facts
`reject 14`.

### Performance (Q8)

**Verdict: Soufflé is ten to twenty times faster than the others; all four
are fast enough for this repository (3 511 facts in 0.1 s); Prolog and
Mangle each have a trap that costs two orders of magnitude.** Verified by
running (`q8.txt`): disjoint copies of the real and synthetic facts, the
sorted output of every engine identical at every size.

- 1 123 520 facts: Soufflé 1.29 s / 110 MB (four threads 1.16 s; compiled
  with `souffle -o`, 1.09 s); SWI-Prolog 9.8 s / 453 MB; clingo 20.5 s /
  641 MB; Mangle 24.1 s / 2.1 GB.
- The traps: SWI-Prolog with `decided/1` under variant tabling, more than
  300 s at 1.1 million facts (3.5 s at 112 000); Mangle on
  `factstore.NewSimpleInMemoryStore`, which `cmd/mgwhy` uses, 27.8 s at
  112 000 and more than 300 s at 1.1 million (`factstore.Matches` and
  `ast.Constant.Equals` took 72 % of the CPU profile); the driver now uses
  `NewMultiIndexedInMemoryStore` (2.0 s at 112 000).
- Compiling the Soufflé rules to a program took 31 s and 815 MB of g++ and
  gave a 1.7 MB executable linked against `libstdc++`, `libsqlite3`, `libz`
  and `libgomp`.

### Footprint, integration, licence, maintenance (Q9)

**Verdict: only Mangle is reached from Go without a second runtime; the
others are a process to start or a C/C++ library behind cgo.** Sizes and
artefacts verified (`q9.txt`); maintenance read from blobless clones of
the repositories and from PyPI and the Go proxy on 2026-11-28. The GitHub
API, the GitHub release pages, `swi-prolog.org` and `codeberg.org` answer
403 from this session; no linux/arm64 binary was run, because there is no
arm64 host.

- Soufflé: an 18 MB interpreter that also needs `mcpp`, or rules compiled
  ahead with g++ to a native program. Release assets exist for Ubuntu
  22.04 and 24.04 and Fedora 39 on x86-64; the arm64 names probed answer
  404, so arm64 means a source build (not tried). The last release, 2.5, is
  from 2025-03-24; 17 commits since 2026-05-28.
- SWI-Prolog: 20 MB as built here, no upstream Linux binary; the C API
  makes it embeddable through cgo (not tried). Very active (11.0.0 on
  2026-11-18), carried by one author; s(CASP) likewise.
- clingo: the PyPI wheel is the Python module (6.8 MB plus Python, 2.2 MB
  aarch64 wheel); the CLI and the C library come from a source build or
  conda (not used). xclingo's PyPI release is from 2026-05-15 while the
  repository PyPI names has no commit since 2022.
- Mangle: a library; the whole driver is a 6.9 MB static binary on amd64
  and 6.4 MB cross-compiled for arm64. Apache-2.0. The module moved from
  `github.com/google/mangle` to `codeberg.org/TauCeti/mangle-go` at v0.7.0
  (README: "started out as an open source project released by Google but
  is now developed independently"); GitHub is a mirror. v0.5.0 to v0.7.0
  within eight months, 44 commits on the mirror since 2026-05-28, four main
  authors.

## What was run and what was only read

Run: the extractor; every rule on every engine on four fact sets; the
explanations shown; every mutant; determinism; the rule tests; the
hygiene probes except Mangle's packages; the performance runs; the sizes,
the arm64 cross-compile, the PyPI and asset probes, the clones.

Read, not run: Mangle's `Package` mechanism and `mgwhy -format facts`
(provenance as queryable facts); embedding Soufflé, SWI-Prolog or clingo
through cgo; any arm64 build or run; SWI-Prolog's `plunit` (the
cross-engine harness was used instead). Not verified: Codeberg's state of
Mangle, because the host is blocked here; the mirror and the Go proxy were
read instead.

## What the vocabulary exercise revealed

- **Identifiers are not unique by construction.** `D-074` names two
  decision notes (R10), although PROJECT_AGENTS.md says an identifier is
  never reused. Notes without an alias have repeating stems (three
  `SKILL.md`), so a note's identity had to become its path. Check ids are
  unique only within a model directory and had to be qualified.
- **Anchors and `anchored_by` disagree in both directions**, and anchors
  survive supersession: `REQ-00025` lists `pins-schema`, which no file
  carries (R03); two anchors name notes that do not list them (R04); three
  anchors still name superseded notes (R06: `INV-00017`, `SC-00014`,
  `SC-00015`); `first-pins` stands in `pins.env` and in a testdata copy of
  it (R11), which a rule cannot tell from a real duplicate without a fact
  saying which files are testdata.
- **No `evidences` anchor exists anywhere**; every invariant marked
  `checked` is backed by a `tests` anchor. "Checked" therefore means "a
  test names it", never "a model check establishes it": no anchor links a
  model property or a check to an invariant, so the rule "a checked
  invariant is established by a holding check" could not be stated over
  real facts.
- **Runs leave no observed fact.** `daidalos check` writes its record to
  scratch, so a claim "the run passed" cannot be compared with anything
  real; every `run` fact is synthetic.
- **The manifest has no place for assumptions** (fairness, bounds) and no
  link from a kept counterexample to the test that replays it; the
  template has no temporal property, no fairness and no `KIND_FINDING`
  check. R02, R15 and R16 run only on synthetic facts.
- **Decisions decide nothing in a typed way.** A decision links to a
  requirement only in its prose, so R07 ("a requirement no decision
  reaches") follows untyped body links and reports ten requirements; a
  `decides` relation in frontmatter would make it exact.
- **Claims have no artefact.** Handoffs exist only as prose; the claimed
  relations are entirely synthetic.
- **Reading the artefacts needed parsers the repository does not offer to
  a tool:** a frontmatter reader, a text-protobuf reader for
  `manifest.txtpb` (the generated Go code is not tracked), and a `.cfg`
  reader.

## Recommendation

**Mangle, embedded in the daidalos binary, with the rule base held to a
discipline the engine does not enforce.** Proposal, not agreed; the owner
decides.

Reasons:

1. It is reached from Go as a library: no second runtime, no cgo, both
   platforms from one `go build` (Q9). Soufflé, SWI-Prolog and clingo would
   each add a pinned external artefact per platform, and Soufflé has no
   arm64 release.
2. Its provenance is the only explanation that is complete, structured and
   machine-shaped out of the box: rule source, substitution, facts, absence
   and aggregate groups, with stable hashes (Q3). That is what an agent
   receiving a finding, or a handoff gate, needs.
3. It rejects arity mistakes, undefined relations and negation cycles
   before evaluation, and its created-fact limit turns a runaway rule into
   an error (Q4).
4. The rules are plain stratified Datalog with aggregation: they ran with
   identical results on four engines, so the bet is reversible; moving the
   rule base to Soufflé later is a mechanical translation.

The discipline, each item answering a measured gap: no anonymous variables
in rules (Q3, proofs drop such premises); the multi-indexed store and a
created-fact limit (Q8, Q4); findings sorted before they are written (Q5);
a fires/quiet test for every rule (Q6, Q7); and a small Go check over the
parsed rules (`parse.Unit`) against `RELATIONS.tsv` that refuses unknown
relations, wrong arities and constants outside a column's enumeration,
which closes the type and constant mistakes no engine here catches except
Soufflé's types (Q4 (a), (e)).

**The strongest argument against:** Soufflé is the stronger engine on
everything except integration and explanation. It alone rejected a type
mistake, it is ten to twenty times faster with a tenth of Mangle's memory
(Q8), and it is the more established project. Mangle is a v0.x library
whose home and import path changed in October 2026, carried by a handful
of people, with a host this session cannot even reach; its provenance
silently omits premises unless rules follow a style; it is not
deterministic in output order; and its performance depends on choosing the
right store. Betting hundreds of rules on it is a bet on a young project's
continuity, and the type check it lacks must be built and maintained by
daidalos.
