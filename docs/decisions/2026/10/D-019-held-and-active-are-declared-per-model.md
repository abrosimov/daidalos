---
note_id: "20261031150000119"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-019"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-019: Held and active are declared per model, as nomos does

## Decision

- Every manifest declares `status` `ACTIVE` or `HELD`.
- An active model's results are evidence; its checks may carry `evidences`
  anchors.
- A held model is a candidate: its checks run and are judged exactly like an
  active model's, it carries no `evidences` anchor, its `qualification` says
  what it is a candidate for, and every result is reported as held.

## Rationale

nomos is the only source with the distinction, and its rules for it (no
`VERIFIES` on a held model, at least one `EXPLORES`) carry over directly once
anchors take the place of typed relations
([[D-020-models-link-to-notes-by-code-anchor]]). Running held checks keeps
the owner's "nothing is skipped"
([[D-008-every-check-declares-its-expected-outcome]]); nomos also runs held
models ("held model integrity"). Rival considered: status per check, which
no source has and which would let one model mix contracts and candidates.
What would overturn it: a model that is partly accepted and partly a
candidate, which would rather be split into two models.

## Consequences

- Rules R29 to R31 of [[product-specification-model-rules]].
- [[REQ-00022-report-held-and-active-status]].

## Sources

- nomos `51455e1`, `proto/nomos/tla/v1/model_manifest.proto`,
  `tla/skeleton/manifest.txtpb.template`, `.github/workflows/tla-check.yml`.
