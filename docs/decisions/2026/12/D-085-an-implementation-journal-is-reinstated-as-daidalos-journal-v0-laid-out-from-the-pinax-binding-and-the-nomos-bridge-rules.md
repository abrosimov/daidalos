---
note_id: "20261229120000085"
created: 2026-12-29
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-085"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "journal-schema"
  - "journal-samples-read-strictly"
authorship: agent
assistant: claude-opus-5-5
---
# D-085: An implementation journal is reinstated as `daidalos.journal.v0`, laid out from the Pinax binding and the Nomos bridge rules

## Decision

- This is the decision of its own that
  [[D-081-the-journal-schema-is-removed-until-an-implementation-writes-one]]
  requires before a journal schema is written again. Its condition is met
  by a writer: Pinax's binding records journals from its Go tests (built
  with the `pinax_trace` tag) and validates them with TLC against its
  `SyncTransaction` model, then `Publish`, as milestone C4 of Pinax's
  model-conformance roadmap plans.
- daidalos owns the package `daidalos.journal.v0`, in
  `proto/daidalos/journal/v0/journal.proto`, as the carrier of that
  journal. The semantics it carries are Nomos's model–implementation bridge
  rules MBR1 to MBR6; the vocabulary of actions, stuttering steps,
  variables and parameters is the model's and the binding's mapping's, and
  the schema fixes none of it. daidalos neither writes nor reads a journal.
- The layout:
  - A journal is one `.ndjson` file, one `Line {seq, oneof start | event |
    end}` per line, each written as its canonical JSON. `seq` counts the
    lines from 1 with no gap; the first line is the `Start`, the last the
    `End`.
  - `Start` identifies the run: schema and revision, run id, the model
    (main module, configuration, source digests), the mapping (name,
    version, source digests), the scenario (the test, and the vector it
    replayed), the binding's build (version, commit, modified tree,
    toolchain, build tags), the run's parameters, and the observations of
    the initial state.
  - `Event` is one step: its origin (a recording point in the code, or
    the harness performing a control), either a model `action` or a
    `stutter` step the mapping declares, its parameters, and the
    observations read after it.
  - `End` gives the reason the run ended — completed, crash injected by
    the harness, or aborted — the crash point or the cause, and the
    terminal observations.
  - Completeness is decided from these markers alone, before and apart
    from any match: a journal without an `End`, with an aborted `End`, or
    with a missing, repeated or out-of-order `seq` is incomplete, and no
    validation of it is Accepted or Rejected.
  - An observation absent from an event was not observed; it is never read
    as unchanged. A stuttering event's observations must equal the values
    already matched, so it cannot absorb an observable change; a hidden
    model step is never recorded.
  - Events carry no clock and no time. Wall-clock time and telemetry
    correlation appear only where the schema marks a field as provenance,
    and the header lists which fields a validation compares.
- The verdict record of a validation — the checker's build, the
  completeness found, Accepted, Rejected or Inconclusive with its reason —
  is not in this package. It is laid out when a validator writes one, under
  the rule D-081 states for the journal itself.

## How the bridge rules are carried

| Rule | Carried by |
|---|---|
| MBR1 | `Start.model` and `Start.mapping` name the model instance and the mapping; `Start.initial_observation`; `Event.origin` separates the harness's controls from the code's steps; `stutter` names the declared stuttering steps; an absent observation is never a guess |
| MBR2 | `Start.scenario.vector` names the `daidalos.vector.v0` file a replay drove, by path and digest |
| MBR3 | every event is in `seq` order and none may be skipped; a stuttering event cannot change an observation; completeness comes from the markers, apart from the match |
| MBR4 | `End.reason` and `seq` make a complete, a truncated and an aborted journal distinguishable, so Inconclusive is decidable; `End.terminal_observation` carries the terminal observations |
| MBR5 | observations are read from the system after each step and harness steps are marked; the schema forbids copying them from the scenario, and the durability rule makes truncation detectable |
| MBR6 | `Start` names the model sources, configuration, mapping, scenario, binding build and run parameters; the checker's build and the completeness found belong to the verdict record |

## Rationale

The removed schema, read at commit `783de48^`, was laid out before any
writer existed, and set against the writer it falls short on six points:

- a header line and events, with no end record, so a complete journal and
  a truncated one look alike;
- `update`, the variables an event changed, with an unnamed variable
  meaning unchanged, so a missing observation silently becomes a value;
- no stuttering steps and no initial state;
- a process name, a Lamport counter and a wall time on every event, which a
  single-process writer does not need and which make every event differ
  between two runs;
- `seq` as a 64-bit integer, which proto3 JSON writes as a string a TLA+
  reader must convert;
- provenance of binding, commit and run id only, short of MBR6.

It keeps what still holds: one message per line, values in
`daidalos.trace.v0` form, and correlation with telemetry, now outside the
compared fields.

Rivals considered:

- **Keep the schema out of daidalos and let Pinax own it**, as Pinax's
  roadmap currently plans (a schema in Pinax's `proto/`, moved later). One
  repository for the writer and its format, and the fastest change, but
  Nomos places the carrier with the shared toolkit, a second binding would
  get a second format, and Pinax lists the later move as a risk of its own.
- **Revive the removed schema unchanged.** No work, but it fails on the six
  points above, four of them against MBR rules.
- **A single JSON document per run** instead of lines. A killed writer
  leaves an unreadable file, and the writer asks for JSON lines. Rejected.
- **This layout**, written from the writer's requirements and the MBR
  rules, taking the line form, the values and the telemetry correlation
  from the removed schema. Chosen.

A logical clock is left out rather than kept unused: the writer is one
process, and a field for a multi-process writer can be added later without
breaking the package.

What would overturn it: Pinax's roadmap rejected, or its journal milestone
dropped, with no other binding scheduled within the current horizon; the
Pinax owner keeping the format in Pinax; or Nomos moving ownership of the
carrier away from the shared toolkit.

## Consequences

- Added: `proto/daidalos/journal/v0/journal.proto`, three samples under
  its `testdata/` (a completed replay, a run ended by an injected crash, an
  aborted run) in the vocabulary of Pinax's `SyncTransaction`, and tests in
  `internal/schemas` that read every sample line strictly, check that each
  is its canonical JSON and that the samples set every field of the
  package.
- D-081 is not superseded. Its removal stands, its last clause is the
  condition this decision meets, and its body is landed and not edited. On
  acceptance, daidalos owns four evidence families: `trace`, `evidence`,
  `vector` and `journal`. The journal row of
  [[D-071-evidence-is-kept-by-approval-state-in-approved-and-unreviewed]]
  and the journal clause of
  [[D-057-trace-equality-is-decided-over-a-canonical-form-and-the-evidence-package-takes-its-declared-vocabulary-from-the-manifest]]
  stay withdrawn; this layout replaces them.
- No `validate-trace` command, trace-validation check kind or TLA+ module
  that decodes `daidalos.trace.v0` values is decided here.
- [[OQ-008-how-refinement-between-models-and-conformance-of-the-implementation-are-kept]]
  stays open: this supplies the carrier for its third problem, not the
  method.
- [[D-076-the-image-may-later-be-an-oci-artefact-managed-by-pinax-and-the-first-product-does-not-integrate-with-pinax]]
  is unaffected: nothing in daidalos reads Pinax's files.
- Pinax's roadmap would read `daidalos.journal.v0` where it plans a schema
  in Pinax's `proto/`. That is a change in Pinax, not made here.
- The package is not under `task proto:breaking`, which covers
  `daidalos.model.v0` only.
- If the owner rejects this decision, the files above are not merged.

## Evidence

- Pinax, branch `model_conformance_k2_proposal` at commit `7aa33fa`,
  `docs/roadmaps/model-conformance/model-conformance.md` (status
  `proposed`): "Part 3 — Conformance in both directions", "The journal
  format", milestone C4 and the cross-repository follow-ups, read
  2026-12-29.
- Pinax, same commit, `models/tla/SyncTransaction.tla` and
  `models/tla/SyncTransactionStable.cfg`: the actions, variables and
  constants the samples use.
- Nomos, commit `677306a`, `docs/assurance/model_implementation_bridge.md`,
  rules MBR1 to MBR6 and "Ownership", read 2026-12-29.
- daidalos, commit `783de48^`, `proto/daidalos/journal/v0/journal.proto`
  and `testdata/conformance.ndjson`: the removed schema.
- Decision numbers in use, across `decisions/`, `graveyard/`, every local
  branch and the history: D-082 and D-083 appear in the history only, so
  D-085 is the next free number.
- The checks run on 2026-12-29 in this worktree: `go tool buf lint` and
  `go tool buf format -d --exit-code` clean; `task proto` generated the
  package; `go build ./...` clean; `task test` passed. Lynkeus was not run:
  the vault has no validator wired.
