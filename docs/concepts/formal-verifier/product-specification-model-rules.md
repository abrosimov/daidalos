---
note_id: "20261031150000006"
created: 2026-10-31
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[formal-verifier]]"
status: wip
authorship: agent
assistant: claude-fable-5-1
source_refs:
  - "abrosimov/apme master 8f3a049, AGENTS.md, docs/open_questions/whether-a-counterexamples-trace-is-kept-or-derived.md"
  - "abrosimov/nomos 51455e1, tla/skeleton/CHECKLIST.md, tla/scripts/check-translations.sh"
  - "abrosimov/kadmos 09e0352, standards/code-anchors.md"
fpf_patterns: []
---
# Product specification — the rules for creating a model

This note states the rules a model directory follows, in the layout of
[[product-specification-model-directory]]. Rules marked **checked** are part
of the entrypoint's validation
([[REQ-00017-validate-a-model-directory]]) or of a judged run
([[REQ-00019-run-declared-checks-and-judge-their-outcomes]]); the others are
authoring guidance an author or a reviewer applies. Each rule keeps its id;
a rule that is dropped is marked, never renumbered.

## What a directory must contain

- **R1 — one manifest** named `manifest.txtpb`, valid against the schema,
  laid out by the formatter. **checked**
- **R2 — a README** saying what the model is for and what it does not claim,
  in prose a reader without TLA+ can follow.
- **R3 — every file the manifest names exists, and every `.tla` and `.cfg`
  file in the directory is named by the manifest**, outside the two reserved
  directories (nomos `§configs`). **checked**
- **R4 — every module parses** with the pinned SANY and the declared
  libraries. **checked**
- **R5 — nothing generated is committed** except kept counterexamples:
  `.build/`, TLC's `states/` and `*_TTrace_*` files, `_apalache-out/` are
  ignored. **checked** for the files the manifest would otherwise have to
  name.

## How a check declares its outcome

**Agreed** ([[D-008-every-check-declares-its-expected-outcome]]): every check
declares the outcome it must report; a check that must be violated and is
not is a deviation, never a pass; nothing is skipped or weakened to pass.

- **R6 — every check has `expect`.** There is no default and no `unknown`.
  **checked**
- **R7 — every expected violation except a deadlock names the property in
  `violates`, and that property is declared in the check's configuration** (or
  in its Apalache `inv`), so that the violation can occur (nomos `§lanes`).
  **checked**
- **R8 — every expected violation has a `kind`**: `contrast` (a rejected
  rival that must keep failing), `finding` (a gap in the accepted texts that
  an open question names), `witness` (a case is reachable, so a `holds` is
  not vacuous), `probe` (a cross-check of an open question). `property` goes
  only with `holds`. **checked**
- **R9 — a judged run is `pass` only when the observed outcome is the
  declared one and, for a violation, the violated property is the named
  one.** A different property violated, an error, or no violation is `fail`;
  a timeout is `inconclusive`. **checked**
- **R10 — deadlock checking is on unless the check says why it is off**
  (nomos `§deadlock`). **checked**
- **R11 — a counterexample of a contrast or a finding lands in a commit of
  its own before the change that answers it** (apme `AGENTS.md`, go-kdl2
  D-056). Guidance: the tool cannot see commits.
- **R12 — symmetry is not combined with a liveness property** (nomos
  `§symmetry`). **checked** when the configuration declares both.
- **R13 — a simulation that holds is labelled as such in its claim**: it
  found no violation in the declared number of traces, which is not an
  exhaustive result.

## How PlusCal is used

**Agreed** ([[D-005-pluscal-is-first-class]]): PlusCal is used where it is
useful or where it lets three to five modules collapse into one, and left out
where it would be overhead.

- **R14 — a module with an algorithm is declared `pluscal`**, and a module
  declared `pluscal` contains one (Examples' feature, nomos's detection, both
  directions). **checked**
- **R15 — the committed translation is current**: translating the committed
  module with the pinned translator gives the same bytes, after the same
  whitespace normalisation for every model (nomos `§translation`). The
  translation between the markers is never edited by hand. **checked**
- **R16 — definitions that read process-local variables go after the
  translation's end marker** (nomos `§scope`). Guidance.
- **R17 — every terminal branch ends in an explicit `goto Done`; liveness
  relies on `await`, not on `either` with a skip branch** (nomos
  `§fallthrough`, `§fairness`). Guidance.
- **R18 — PlusCal is chosen per model and the README says why**: the module
  count it saves, or the readability it buys for engineers.

## How libraries are referenced

**Agreed** ([[D-006-standard-modules-first-and-a-library-registry]]). The
registry and its contents are [[product-specification-libraries]].

- **R19 — a standard module is used where it suffices**; a registry library
  only where the standard modules do not go far enough. Guidance.
- **R20 — every library beyond the standard modules is declared by registry
  name in `libraries`**, and every module a model `EXTENDS` or `INSTANCE`s
  resolves to the directory, a source dependency, a standard module or a
  declared library. **checked**
- **R21 — no model vendors a copy of a registry module, and no model module
  carries a registry module's name.** **checked**
- **R22 — a dependency on another model's module is a
  `source_dependencies` path inside the mount**; the model is mounted with
  its repository, not alone, when it has one. **checked**

## How counterexamples are kept

**Open.** apme's OQ-00032 decides this for apme and is not decided here. The
standard makes the policy a declared fact of each model, with no default
([[D-021-each-model-declares-its-counterexample-policy]]), so that apme and
nomos each keep what they do today until their owner decides.

- **R23 — a model with any expected violation declares its
  `counterexamples` policy.** **checked**
- **R24 — a kept trace is written only by the tool on an explicit request,
  never by hand**, one file per check id under `counterexamples/`, in apme's
  package form. **checked** by comparison on every judged run.

The options, as an owner would decide them:

| Option | What is kept | What a judged run compares | Cost | Who does this today |
|---|---|---|---|---|
| (a) kept, byte for byte | run record and full trace | the trace, byte for byte | an unrelated change can rewrite many packages (25 at once in apme) | apme |
| (b) kept, canonical | run record and full trace | the trace after a canonical form of TLA+ values | a canonical form of TLC's printed values, declared in protobuf | nobody |
| (c) record and digest | run record and a digest of the canonical trace | the digest; the trace is derived and attached to the run | the same canonical form; a trace readable only through the tool | nobody |
| (d) derived | nothing | only the outcome and the violated property | evidence a decision cites can change silently | nomos |

The first product supports (a) and (d), because both exist today and need
nothing new. (b) and (c) wait for a canonical form of values.

**What the design favours, and why.** Option (c). The image pins every tool
and runs a judged TLC check with one worker and a fixed fingerprint, so a
trace is reproducible from the commit; what a decision needs is assurance
that its evidence did not change, which a digest of the canonical trace
gives without committing files that churn. That preference is not a default:
a model states its policy, and apme's owner settles OQ-00032.

## How a model links to notes

**Proposal** ([[D-020-models-link-to-notes-by-code-anchor]]), following
kadmos's code anchors.

- **R25 — a property that evidences a note carries an anchor on the line
  above it**, in the module:
  `\* ariadne-kadmou[<slug>|evidences|kadmos://oikos/<path>#<heading>]`.
- **R26 — a check whose result is evidence carries an anchor in a comment
  above it in the manifest**, as apme's catalogue does. **checked**: the
  anchor's slug matches the declared pattern and is unique in the
  repository.
- **R27 — references point into the model's own repository vault
  (`oikos`)** or a declared direct dependency; never at a repository path,
  never at a vault handle such as `D-00059` alone.
- **R28 — the note lists the anchor's slug in `anchored_by`.** Guidance; the
  vault's validator checks it, not this tool.

## How held and active models are declared

**Proposal** ([[D-019-held-and-active-are-declared-per-model]]), adopting
nomos.

- **R29 — `status` is `ACTIVE` or `HELD`.** **checked**
- **R30 — an active model's results are evidence**: its checks may carry
  `evidences` anchors.
- **R31 — a held model is a candidate, not a contract**: its checks run and
  are judged exactly like an active model's — nothing is skipped — but it
  carries no `evidences` anchor, its `qualification` says what it is a
  candidate for, and its results are reported as held. **checked** for the
  anchors in its manifest.

## Evidence

- apme `8f3a049`: `AGENTS.md` (the gate's rules), OQ-00032.
- nomos `51455e1`: `tla/skeleton/CHECKLIST.md`,
  `tla/skeleton/manifest.txtpb.template`,
  `tla/scripts/check-translations.sh`.
- kadmos `09e0352`: `standards/code-anchors.md`,
  `standards/cross-instance-references.md`.
- go-kdl2 `e17dbf1`: `AGENTS.md` (a counterexample lands before its fix).
