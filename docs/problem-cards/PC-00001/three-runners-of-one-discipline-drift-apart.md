---
note_id: 20261022214001
created: 2026-10-22
language: en
type: note
subtype: problem-card
retention: active
aliases:
  - "PC-00001"
status: observed
severity: high
likelihood: high
entity_of_concern: "[[the-layout-and-manifest-standard]]"
affects:
  - "[[tla-toolkit]]"
  - "[[the-layout-and-manifest-standard]]"
  - "[[migration-of-apme-and-nomos]]"
  - "[[plan]]"
fpf_patterns:
  - "C.22.2"
authorship: agent
assistant: claude
---
# PC-00001 — Three runners of one discipline drift apart

## Problem

**Signal.** The owner keeps TLA+ models in several repositories and each
grew its own way of running them. apme runs 179 checks through a Go runner
`tlam` from a catalogue in `apme.tlamodels.v1` with five check kinds and
kept counterexample packages; nomos runs four models through six POSIX
scripts from a manifest in `nomos.tla.v1` with held and active models,
assurance relations and eight expected violations confirmed by the exact
TLC message; the devbox-setup skill `tla-plus` prescribes a third layout
(`<Spec>.tla`, `MC<Spec>.tla`, `Apa<Spec>.tla`, `Trace<Spec>.tla`) with an
ITF contract and no catalogue at all. The three do not fit together: a
check of one cannot be stated in the other's file, and a result of one
cannot be reproduced by the other's runner.

**Entity of concern.** [[the-layout-and-manifest-standard]]: what a model
directory is and what its manifest declares. The models themselves and the
claims of their checks are not part of the card.

**Claim family.** Actual condition, observed: three formats, three runners,
three pin mechanisms (apme pins TLC 1.7.4 by sha256 and banner; nomos pins
the rolling `v1.8.0` asset by sha256 and build calver; devbox tracks four
GitHub release digests), two outcome vocabularies (apme: `holds`,
`invariant`, `deadlock`, `temporal` with kinds property, contrast, finding,
witness, probe; nomos: pass lanes and `expected_violation` lanes), and
features present in one and absent in the others (apme: kept packages,
snapshots, base inheritance, coverage of constructs; nomos: PlusCal
translation currency, held and active, canonical text-format round trip,
assurance relations to spec claims; devbox: ITF typed contract, trace
validation, inductive-invariant ladder).

**Why not a wish.** Whether apme's gate and nomos's gate report the same
results through one tool as they do today, check for check, is a comparison
that passes or fails. apme has already opened PC-00012 against the same
condition from its side.

**Acceptance probe.** One manifest schema in which apme's catalogue and
nomos's four manifests are restated without loss of a check, an expected
outcome, a held or active status or a kept package; one runner through which
both gates report the same outcome for every check; `cmd/tlam` and
`tla/scripts/` removed from their repositories.

**Honest next use.** Input to [[the-layout-and-manifest-standard]] and to
the first stage of [[plan]]: the schema and the restatement of both
catalogues are the first deliverable.

## Signals

- A capability added to `tlam` or to `tla/scripts/` after this card opens.
- A manifest field of one repository that the schema cannot express.
- A result the two runners report differently for the same check.

## Resolution paths

1. **DEFAULT — one standard that extends both.** Derive the manifest schema
   from apme's catalogue (check, expected outcome, kinds, bases, pins,
   counterexamples) and nomos's manifest (held and active, relations to
   claims, PlusCal translation, expected violation by exact message), adopt
   outside practice where it exists (`tlaplus/Examples` manifest fields,
   `MC*.tla`, `.cfg` conventions), and migrate both repositories onto it
   ([[migration-of-apme-and-nomos]]).
2. **Adopt apme's catalogue as the standard and bend nomos to it.** Cheaper
   for apme; loses nomos's held/active distinction and claim relations
   unless re-added, and forces a repository that uses PlusCal into a format
   that knows nothing of it.
3. **Keep three runners and share only the pins.** Stops the drift of
   versions, not of discipline; rejected by the owner's task statement.

## Register

| Date | Observation | Status after |
| --- | --- | --- |
| 2026-10-22 | card opened with the plan | observed |
