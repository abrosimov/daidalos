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
  - "[[layout-and-manifest]]"
  - "[[adopting-the-tool]]"
  - "[[plan]]"
fpf_patterns:
  - "C.22.2"
authorship: agent
assistant: claude
---
# PC-00001 — Three runners of one discipline drift apart

## Problem

**Signal.** apme runs 179 checks through `tlam` from a catalogue in
`apme.tlamodels.v1` with five kinds and kept packages; nomos runs four models
through six POSIX scripts from `nomos.tla.v1` manifests with held and active
models and eight expected violations confirmed by TLC's exact message; the
devbox skill prescribes a third layout (`<Spec>`, `MC<Spec>`, `Apa<Spec>`,
`Trace<Spec>`) with an ITF contract and no catalogue. A check of one cannot
be stated in another's file.

**Entity.** [[the-layout-and-manifest-standard]]; not the models or their
claims.

**Claim family.** Observed: three formats, three runners, three pin
mechanisms (sha256 and banner; sha256 and calver; GitHub asset digest), two
outcome vocabularies, and features each has alone (apme: packages,
snapshots, base inheritance, construct coverage; nomos: translation
currency, held and active, canonical round trip, relations to claims; devbox:
ITF contract, trace validation, induction ladder).

**Not a wish.** Whether both gates report today's results through one tool,
check for check, passes or fails. apme opened PC-00012 against the same
condition.

**Acceptance probe.** One schema restating apme's catalogue and nomos's four
manifests without losing a check, an outcome, a status or a package; one
runner reporting the same outcome for every check; `cmd/tlam` and
`tla/scripts/` removed.

**Next use.** [[layout-and-manifest]] and the first stage of [[plan]].

## Signals

A capability added to `tlam` or `tla/scripts/`; a manifest field the schema
cannot express; a result the runners report differently.

## Resolution paths

1. **Default: one standard extending both**, with Examples' fields where
   practice exists, then [[adopting-the-tool]].
2. apme's catalogue as the standard: loses nomos's held and active status
   and claim relations unless re-added, and knows nothing of PlusCal.
3. Three runners sharing only pins: stops version drift, not discipline
   drift; rejected by the task statement.

## Register

| Date | Observation | Status after |
| --- | --- | --- |
| 2026-10-22 | card opened with the plan | observed |
| 2026-10-22 | [[four-practices-compared]]: the four practices read side by side | observed |
