---
note_id: "20261207130000081"
created: 2026-12-07
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-081"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# D-081: The journal schema is removed until an implementation writes one

## Decision

- `proto/daidalos/journal/v0/journal.proto` and its generated package are
  removed, with every reference to them in the code and the tests.
- daidalos owns three protobuf families of evidence, `trace`, `evidence`
  and `vector`, not four. The journal row of
  [[D-071-evidence-is-kept-by-approval-state-in-approved-and-unreviewed]],
  the journal schema among the deliverables of M2 in
  [[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]
  `daidalos.journal.v0` in the package list of
  [[D-050-the-repository-is-called-daidalos]] and among the packages of
  [[D-072-the-manifest-declares-only-what-the-files-cannot-tell-and-unknown-keys-are-judged-by-revision]],
  the journal schema in the scope of
  [[stage-02-the-standard]] and the journal gap of [[plan]] no longer
  apply.
- A journal schema is written again when an implementation's binding writes
  journals or daidalos gains a command that reads them, and it is laid out
  then from that writer or reader, under a decision of its own.

## Rationale

The schema has no writer and no reader in daidalos, as its own header
says, and validation of an implementation's trace is outside the first
product. A schema nothing exercises is fixed
without evidence that its layout suits the writer that will come, and every
change to the families has to carry it. Rivals considered: keeping it, as
the accepted decisions above require, which costs that upkeep and evidences
nothing; moving it under `spikes/`, which keeps the same unexercised layout
under another name. What would overturn it: a binding or a `validate-trace`
command scheduled within the current horizon.

## Consequences

- Until the owner accepts this decision, `journal.proto` stays in place and
  nothing that references it changes.
- On acceptance the predecessors' journal statements are recorded as
  withdrawn by this decision, and the removal is one commit: the `.proto`
  file, `internal/pb/daidalos/journal/v0` (generated, not tracked), and
  the `journalv0.Clock` used in `internal/jsonform/jsonform_test.go`. That
  commit adds a direct test of `jsonform.Canonical(timestamppb.New(...))`,
  so that the well-known timestamp keeps a test of its canonical form.
- The Stage 02 scope and the plan's journal gap are recorded as withdrawn
  by this decision with the predecessors' statements; their bodies have
  landed and are not edited.
- [[D-057-trace-equality-is-decided-over-a-canonical-form-and-the-evidence-package-takes-its-declared-vocabulary-from-the-manifest]],
  which is proposed, describes the journal's layout; it would need the same
  withdrawal if accepted.

## Evidence

- The owner's brief for the Quint work of 2026-12-07 asked for the journal
  schema to be removed unless a decision or a requirement calls for it, and
  for a proposed successor decision in that case.
- `rg -i journal` over the repository at commit `d19ef83`: in code, only
  `proto/daidalos/journal/v0/journal.proto` and the test
  `internal/jsonform/jsonform_test.go`; in the vault, the accepted
  decisions D-049, D-050, D-071 and D-072, which name the package, and no
  requirement that calls for it.
