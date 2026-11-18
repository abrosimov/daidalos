---
note_id: "20261118140000058"
created: 2026-11-18
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-058"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-058: The template's Apalache checks run through an entry module, and no Apalache simulate check enters the template

## Decision

- The spike [[WS-00013-spike-apalache-on-a-pluscal-translation]] is
  recorded: [[SC-00028-apalache-typechecks-the-template-pluscal-translation]]
  fails as written. The pinned translator erases every `@type` comment
  inside the algorithm and rewrites the `VARIABLES` line between the
  markers, so no annotation of a variable survives retranslation; the
  pinned Apalache then refuses `Counter.tla` for want of a type on
  `tmp`. Constant annotations above `CONSTANTS`, outside the markers, do
  survive. Risk R5 of [[domain-analysis]] is confirmed.
- Therefore the template's Apalache checks name a separate entry module,
  `ApaCounterMin.tla`, that declares the constants and variables with
  their `@type` annotations and `INSTANCE`s `Counter`; `Counter.tla` stays
  as the translator writes it (rules R15 and R16 of
  [[product-specification-model-rules]]). The entry module carries the
  operators `CInit` and `CInitNoLock`, stating the instances of
  `Counter.cfg` and `Counter_nolock.cfg`, which the checks name through
  `cinit`: the manifest admits no `config` on an Apalache check
  ([[D-056-the-manifest-schema-reserves-no-names-prefixes-enum-values-and-places-resource-limits-on-the-check]])
  and `apalache test` has no `--config` option, so one mechanism serves
  every Apalache check at the cost of stating each instance twice; the
  README tells authors to keep the operators and the configurations in
  step. A variable added to the algorithm makes SANY refuse the entry
  module, so drift is caught.
- The template's Apalache checks in
  [[WS-00012-the-template-with-its-manifest]]: `typecheck` of the entry
  module expecting typechecks; `check` with `cinit: CInit`,
  `inv: MutualExclusion` and length 18 expecting holds (18 is TLC's depth
  of the instance minus one, so the bounded check covers every reachable
  state); the contrast with `cinit: CInitNoLock` and length 10 expecting
  `MutualExclusion` violated; a `test` of one increment with `cinit: CInit`
  expecting holds.
- The spike [[WS-00014-spike-a-seed-for-apalache-simulate]] is recorded:
  [[SC-00029-two-apalache-simulations-with-one-seed-explore-the-same-runs]]
  fails. The pinned Apalache `simulate` has no seed option; the only
  randomness knob, `smt.randomSeed` through `--tuning-options`, reaches the
  solver and not the transition shuffle, which uses Scala's global
  unseeded `Random`. Two runs with identical command lines and a fixed
  solver seed explored different runs and wrote different traces. Risk R8
  of [[domain-model]] is confirmed.
- Therefore no Apalache `SIMULATE` check enters the template, and
  `ApalacheOptions` of `daidalos.model.v0` gains no `seed` field; a seed is
  required for TLC `SIMULATE` only
  ([[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]]). An
  Apalache `SIMULATE` check in a user's model is admitted by the schema but
  cannot give a byte-identical record
  ([[INV-00018-two-judged-runs-give-byte-identical-records]]); the judge of
  [[stage-03-the-judge]] treats its trace as non-reproducible.

## Rationale

The entry module is the smallest change that gives Apalache what it needs
without touching the translator's output, which the staleness check
([[INV-00019-a-committed-pluscal-translation-regenerates-unchanged]])
compares byte for byte. Rivals considered: annotating variables inside the
algorithm (erased by the translator, run 2 of the spike); annotating the
generated `VARIABLES` line by hand (rewritten at the next translation, run
4); taking the constants through `--config` (not expressible in the
manifest, and unavailable to `apalache test`). For simulate: a `seed` field would promise a
reproducibility the pinned tool cannot give. What would overturn it: a
translator that keeps annotations, or an Apalache release with a seeded
transition choice, either of which a pin change would bring.

## Consequences

- WS-00012 adds the entry module and the three Apalache checks to the
  template, and its README says why the module exists.
- The option tables of D-038 and D-056 are unchanged.
- The entry work of [[stage-02-the-standard]] is complete: its eleven
  proposed decisions were accepted by
  [[D-053-stages-02-to-04-are-opened-by-the-owners-hand-over-and-delivered-as-a-chain-of-pull-requests]]
  and both spikes have their recorded result here.

## Sources

- The executing agent's runs of 2026-11-18 in `daidalos:dev` (Apalache
  0.62.4 at `7954daf`, tla2tools `2026.11.15.002146`, `pcal.trans Version
  1.12 of 01 July 2024`): `apalache typecheck Counter.tla` → `Typing input
  error: Expected a type annotation for VARIABLE tmp`, `EXITCODE: ERROR
  (255)`; after annotating the `variables` of the algorithm, `pcal` wrote
  `VARIABLES pc, counter, lock, tmp, done` with every annotation dropped;
  `apalache typecheck ApaCounterMin.tla` → `Type checker [OK]`; `apalache
  check --config=Counter.cfg --inv=MutualExclusion --length=18
  ApaCounterMin.tla` → `NoError`, 28.8 s; with `Counter_nolock.cfg` and
  length 10 → `Found 1 error(s)`, `EXITCODE: ERROR (12)`, a five-state
  trace; `apalache simulate --help` lists no seed option; two `simulate`
  runs with `--tuning-options=smt.randomSeed=42`, `--length=10`,
  `--max-run=5` differed in their transition picks from symbolic run 1 step
  10 on, and all six ITF traces differed with `#meta` removed.
- `apalache-mc/apalache` at `v0.62.4`, `SeqModelChecker.scala`:
  `Random.shuffle(transitions.indices.toList)` on the global `Random`;
  `docs/src/apalache/tuning.md`: `smt.randomSeed` goes to the SMT backend.
- Apalache documentation, "Checking PlusCal specifications" and ADR-002,
  fetched 2026-11-18.
