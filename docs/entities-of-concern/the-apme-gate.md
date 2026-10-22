---
note_id: 20261022212005
created: 2026-10-22
language: en
type: note
subtype: entity-of-concern
retention: active
aliases:
  - "EOC-00005"
nature: work
reference_scheme: "the apme repository, branch model-toolchain-go, its commit, the catalogue's check names"
status: active
concerned_in:
  - "[[migration-of-apme-and-nomos]]"
  - "[[three-runners-of-one-discipline-drift-apart]]"
  - "[[a-full-gate-costs-more-than-a-runner-can-carry]]"
authorship: agent
assistant: claude
---
# The apme gate

**Referent.** The checks of `tla-models/catalogue.txtpb` run by `tlam` under
`Taskfile.yml` and `tla-models.yml`, with expected outcomes and kept
packages.

**Claim scope.** What it reports check for check, how long it takes, what it
keeps. The migration's probe compares against it.

Claims: [[migration-of-apme-and-nomos]]; cards
[[three-runners-of-one-discipline-drift-apart]],
[[a-full-gate-costs-more-than-a-runner-can-carry]].
