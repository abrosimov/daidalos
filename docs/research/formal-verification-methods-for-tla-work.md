---
note_id: 20261022217001
created: 2026-10-22
language: en
type: note
subtype: agent-artifact
retention: active
note_role: artifact
artifact_kind: research
publication_status: draft
status: active
authorship: agent
assistant: claude
source_refs: []
related:
  - "[[tla-toolkit]]"
  - "[[four-practices-compared]]"
fpf_patterns:
  - "G.2"
  - "A.3.1"
  - "G.4"
  - "B.3"
---
# Research — Formal verification methods for TLA+ work

## Objective

The question (G.2): given a body of TLA+ specification and a claim about
it, which method obtains a result that establishes the claim, at which
strength, under which preconditions, with which tools available on which
hosts, and how is that result accepted? Each method is stated as a reusable
way of doing with explicit applicability (A.3.1); its result is stated as
what it supports for a use (B.3); its acceptance is one clause returning
pass, fail or unknown (G.4). Source population: the tools' own sources and
manuals at the pinned versions, `tlaplus/Examples` CI, the devbox `tla-plus`
skill, apme and nomos practice, all read 2026-10-22. Disagreements between
lineages are kept, not resolved.

## Strength of a result

What a result supports, weakest to strongest, for a safety claim:

1. a counterexample found by simulation or symbolic test: the claim is
   false; nothing is established when none is found;
2. exhaustive explicit-state checking on one finite instance: the claim
   holds on that instance; nothing about other constant values;
3. bounded symbolic checking to length N under a constant initialiser:
   the claim holds within N steps for every constant value the initialiser
   admits; nothing beyond N;
4. an inductive invariant checked symbolically: the claim holds in every
   reachable state for every admitted constant value, as a small-model
   argument, not a proof;
5. a machine-checked proof: the claim is a theorem of the specification.

A liveness claim has one established rung: exhaustive checking with
fairness on a finite instance. Apalache's temporal mode has no fairness;
TLAPS proves liveness only through its temporal library, rarely used.

## Output

### 1. Syntax and semantic analysis (SANY)

- **Does.** Parses a module and its `EXTENDS`/`INSTANCE` closure, checks
  semantics and levels.
- **Returns.** Well-formedness; the module graph.
- **Applies.** Always; precondition of every other method.
- **Available.** `tla2tools.jar` (`tla2sany.SANY`), Java 11+, any host.
- **Accepted.** Exit 0 with `-error-codes` (2 syntax, 4 semantic or level).
- **Checklist.** Every module of the body in the closure; community and
  Apalache library modules on the classpath; a private temporary directory
  per JVM (SANY unpacks standard modules there).

### 2. PlusCal translation

- **Does.** Translates an algorithm in a comment into TLA+ between
  `BEGIN`/`END TRANSLATION`, writing CRC-32 checksums of algorithm and
  translation into the marker line.
- **Returns.** A TLA+ module; a currency relation between algorithm and
  translation.
- **Applies.** Algorithms with loops, labels, processes, locks; where it
  lets several modules collapse into one.
- **Not when.** The specification is a plain state machine of actions; the
  labels would hide interleavings the claim is about.
- **Available.** `pcal.trans` in `tla2tools.jar`, `-nocfg -unixEOL`.
- **Accepted.** Translation current: regenerated output equal to the
  committed module byte for byte (nomos), or the checksums match (the
  translator's own check). The two lineages differ: `tlaplus/Examples` CI
  translates and discards without comparing.
- **Checklist.** Never hand-edit between the markers; invariants over
  process-local variables after `END TRANSLATION`; a branch without `goto`
  falls through; `goto` inside `if` needs a label after it.

### 3. Type checking (Apalache Snowcat)

- **Does.** Infers and checks types from `@type` annotations on constants
  and variables.
- **Returns.** A typed specification, or a type error naming the operator.
- **Applies.** Any module to be checked by Apalache; cheap, always first.
- **Available.** `apalache-mc typecheck`, Apalache 0.62.4, Java 21+ (25
  recommended), 4 GB heap by default, `linux` and `darwin` on both
  architectures via the JVM.
- **Accepted.** Exit 0; exit 120 is a type error.
- **Checklist.** Every `CONSTANT` and `VARIABLE` annotated; model values
  as strings; sequences bounded by `Len` and element type, never `Seq(S)`
  as a set.

### 4. Exhaustive explicit-state model checking (TLC)

- **Does.** Enumerates every reachable state of one finite instance,
  checks invariants on each state and temporal properties on the state
  graph.
- **Returns.** Holds on the instance with state counts and depth, or a
  counterexample trace; deadlock unless disabled.
- **Applies.** Finite constants; state space within memory (fingerprint set
  takes a quarter of RAM by default); liveness with weak or strong fairness
  per action; symmetry reduction for safety only.
- **Not when.** The claim is for all constant values; the space exceeds
  memory; symmetry is combined with liveness (unsound); the property needs
  `ENABLED` semantics TLC's liveness checking does not support.
- **Available.** `tlc2.TLC` in `tla2tools.jar`; `v1.7.4` is the latest
  fixed release (multi-worker liveness unsoundness fixed); `v1.8.0` is a
  rolling asset republished under one tag. Java 11+.
- **Accepted.** Exit 0 holds; 10 assumption, 11 deadlock, 12 safety, 13
  liveness, 14 assert violated; 75–77 evaluation failures; 150–153 parse,
  config, state-space, system errors. Under `-tool`, each message carries
  its code. A fixed `-fp` and one worker make state counts and the trace
  reproducible.
- **Checklist.** `TypeOK` first in every configuration; every variable in
  `vars` and every action with `UNCHANGED`; constants in the `.cfg`, never
  hard-coded; `CHECK_DEADLOCK` decided and written; `-lncheck final` when
  liveness is checked once the graph is complete; `-cleanup` and a private
  `-metadir` per run.

### 5. Random simulation and generation (TLC)

- **Does.** Walks random behaviours to a depth, `num` traces, optionally
  seeded; `-generate` samples probabilistically; `stats` writes an action
  graph.
- **Returns.** A counterexample if one is hit; otherwise nothing
  established. Trace-length and action statistics.
- **Applies.** Spaces too large to enumerate; smoke checks in a cheap tier;
  finding dead actions early.
- **Available.** `-simulate [num=N,file=,stats=,sched=] -depth D -seed`,
  same jar.
- **Accepted.** The same exit codes; a run that finds nothing is reported
  as "no violation found in N traces to depth D", never as holds.
- **Checklist.** Seed recorded; depth and count declared; the
  configuration is the exhaustive check's or one the manifest names.

### 6. Bounded symbolic model checking (Apalache check)

- **Does.** Encodes `Init` and N unrollings of `Next` into SMT (Z3 or
  cvc5), with constants constrained symbolically by `CInit`, and asks for
  a state violating an invariant.
- **Returns.** No violation within N steps for all admitted constant
  values, or a counterexample in TLA+ and ITF.
- **Applies.** Typed specifications; safety; constants unbounded in value
  but fixed in cardinality by `CInit`.
- **Not when.** The specification uses `ENABLED`, `Seq(S)` as a set,
  unbounded `CHOOSE` or quantifiers, `Reals`, string operations beyond
  equality, `TLCGet`, `Permutations`; the claim is liveness under fairness
  (`--temporal` has none); `SYMMETRY`, `CONSTRAINT`, `POSTCONDITION` in a
  `.cfg` are ignored, and the `.cfg` is read only with `--config`.
- **Available.** `apalache-mc check --init --next --inv --length --cinit
  [--no-deadlock] [--max-error N --view] [--smt-encoding] [--tuning-options]
  [--profiling] [--smtprof] [--run-dir]`; one JVM per command; a gRPC
  server and a JSON-RPC server exist and are marked unstable or work in
  progress.
- **Accepted.** Exit 0 holds to N; 12 counterexample (the violated conjunct
  is not named when several `--inv` are given); 75 evaluation failure; 120
  type error; 150 parse error.
- **Checklist.** `CInit` assigns every constant; `--length` declared and
  reported with the result; `--no-deadlock` decided; the ITF trace kept in
  canonical form; cost grows with the powersets in `Init` and with N.

### 7. Inductive invariant checking (Apalache)

- **Does.** Three symbolic checks: `Init => Inv` (`--init=Init --inv=Inv
  --length=0`), `Inv /\ Next => Inv'` (`--init=Inv --inv=Inv --length=1`),
  `Inv => Safety` (`--init=Inv --inv=Safety --length=0`).
- **Returns.** Safety in every reachable state for every admitted constant
  value: a small-model argument over the constraint, not a proof.
- **Applies.** When an inductive strengthening of the safety property can be
  found; the costly rung, bounded by rounds (the devbox skill stops after
  six).
- **Not when.** The invariant needs a history the state does not carry;
  the step encodes a powerset too large for SMT in the budget.
- **Available.** As method 6; the step is where the time goes (apme: 17
  conjuncts, 79 % of its gate).
- **Accepted.** All three checks exit 0; the step check names every
  conjunct it covered.
- **Checklist.** `Inv` in assignable form (`IndInit` with `Gen`, `SUBSET`
  as assignment); each counterexample of the step from an unreachable state
  answered by a strengthening conjunct, never by weakening; the instance
  check with TLC as a cross-check.

### 8. Symbolic simulation and test (Apalache)

- **Does.** `simulate` runs random symbolic action sequences (`--max-run`);
  `test FILE BEFORE ACTION ASSERTION` checks one action from a
  precondition.
- **Returns.** Counterexamples; nothing established when none found.
- **Applies.** Large symbolic spaces; single-action contracts.
- **Available.** Apalache 0.62.4.
- **Accepted.** As method 6.
- **Checklist.** Runs and seeds recorded; reported as found or not found.

### 9. Deductive proof (TLAPS)

- **Does.** Checks a hierarchical proof of a theorem, dispatching
  obligations to Zenon, Isabelle, Z3 (default), LS4 and others.
- **Returns.** The theorem proved, every obligation discharged; or the
  obligations that failed.
- **Applies.** A safety property with an inductive invariant already found
  (method 7); a citable result. Liveness through the temporal library,
  rarely.
- **Not when.** The invariant is not inductive; no expert time; the host is
  `linux/arm64` or Intel macOS, which have no binary.
- **Available.** `tlapm 1.6.0-pre`, rolling (`--version` prints the commit),
  binaries for `x86_64-linux-gnu` and `arm64-darwin`; build from source with
  OCaml and dune elsewhere; `--strict`, `--stretch`, `--threads`,
  `--cleanfp`.
- **Accepted.** `tlapm --strict` exit 0; 10 a failed obligation, 11 an
  incomplete proof, 12 an empty target, 3 internal error.
- **Checklist.** Proof shape `Init => Inv`, `Inv /\ [Next]_vars => Inv'`,
  `Inv => Safety`, `QED BY PTL DEF Spec`; `EXTENDS TLAPS`; a timeout per
  obligation with `--stretch`; the fingerprint cache cleared on a change of
  tool.

### 10. Refinement checking (TLC)

- **Does.** Checks `Spec => A!Spec` on a finite instance where `A` is an
  `INSTANCE` of the abstract specification with a refinement mapping.
- **Returns.** The concrete specification refines the abstract one on that
  instance, or a trace that does not.
- **Applies.** Two bodies of specification at different levels of
  abstraction.
- **Available.** As method 4; the mapping is written in TLA+.
- **Accepted.** As method 4, as a temporal property.
- **Checklist.** The mapping total on the concrete state; stuttering
  allowed on both sides; the abstract body's own checks green first.

### 11. Trace validation of an implementation (TLC)

- **Does.** Replays a behaviour log of the implementation as a sequence of
  constrained steps of the specification; `POSTCONDITION TraceAccepted`
  requires the diameter to equal the log length plus one.
- **Returns.** The implementation's observed behaviours are behaviours of
  the specification; or the first unmatched line.
- **Applies.** An implementation exists and emits events at commit points
  under a contract (one `oneof` member per specification action).
- **Not when.** No implementation; the log is telemetry rather than a
  verification fixture.
- **Available.** TLC with the Community Modules `Json` and `IOUtils` on
  the classpath (`CommunityModules-deps.jar`, release `202610131629`, Java
  11+); 64-bit integers must be carried as strings.
- **Accepted.** TLC exit 0 with the postcondition; a rejection names the
  line.
- **Checklist.** Scenarios: happy path, concurrency, each admitted failure
  once, restart; actions never exercised reported; recordings outside git,
  a recording attached to a finding inside it and never edited.

### 12. Coverage and state-graph inspection (TLC)

- **Does.** `-coverage N` reports how often each action fired; `-dump dot`
  writes the state graph (`colorize`, `actionlabels`, `constrained`,
  `snapshot`, `stuttering`).
- **Returns.** Dead actions; a drawable graph for small instances.
- **Applies.** Any finite instance; the cheap tier.
- **Accepted.** An action with zero coverage is a finding, not a warning.
- **Checklist.** Coverage on the configuration the claim is about; graphs
  for release, not for CI.

### 13. Counter-checks: witnesses, rivals, findings, probes

- **Does.** A method of using checks, not a tool: beside every property
  that must hold, a witness invariant that must be violated shows the path
  is reachable; a rival (a rejected alternative reading) must violate the
  property it was rejected for; a finding records a gap the model showed
  in the accepted texts; a probe checks one reading on a minimal
  specification.
- **Returns.** Non-vacuity of a `holds`; discriminating power of an
  invariant; a kept counterexample as evidence.
- **Applies.** Every body of specification whose `holds` results are relied
  on.
- **Available.** Any checker; apme's catalogue runs 48 witnesses, 20
  rivals, 14 findings and 7 probes beside 90 properties.
- **Accepted.** The counter-check is violated and names the expected
  property; a counter-check that holds is a deviation, never a pass.
- **Checklist.** Each witness on the same configuration as the property it
  serves; each rival's counterexample kept before the change that answers
  it; nothing skipped or weakened.

## Disagreements kept

Resolved for daidalos by [[daidalos-sets-one-line-where-the-practices-disagree]].

- Translation currency: byte-for-byte regeneration (nomos) against
  checksum comparison (the translator) against none (`Examples` CI).
- Pinning: a fixed release (`v1.7.4`, apme) against the rolling `v1.8.0`
  asset (nomos, the VS Code extension's advice for Community Modules).
- Liveness: TLC only; Apalache's temporal mode without fairness is a
  different claim.
- Symmetry: a safety-only reduction; unsound with liveness.

## Evidence gaps

Apalache's full `--features` list and the contents of `profile-rules.txt`
were not fetchable; no measured JVM start-up cost on hosted runners was
found; whether cvc5 ships inside the tlapm tarball is unverified; the TLA+
Foundation's own layout guidance (`docs.tlapl.us`) was unreachable.

## Sources And Limits

`tlaplus/tlaplus` `tlc2/TLC.java`, `tlc2/output/EC.java`, `tla2sany/SanyExitCode.java`,
`pcal/trans.java`, `pcal/Validator.java`, release pages `v1.7.4`, `v1.8.0`;
`apalache-mc/apalache` `running.md`, `features.md`, `profiling.md`,
`installation/jvm.md`, `ExitCodes.scala`, `SimulateCmd.scala`,
`TestCmd.scala`, `ServerCmd.scala`, ADR-015, RFC-010; `tlaplus/tlapm`
`params.ml`, `tlapm_args.ml`, release `1.6.0-pre`; `tlaplus/CommunityModules`
README and release `202610131629`; `tlaplus/Examples` `tla_utils.py`,
`check_small_models.py`, `CONTRIBUTING.md`; devbox-setup `tla-plus/SKILL.md`
§ 3–9; apme `tla-models/catalogue.txtpb` and PC-00011; nomos
`tla/skeleton/CHECKLIST.md`. All fetched or read 2026-10-22. Nothing was
run in this session.
