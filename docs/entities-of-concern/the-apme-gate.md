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
reference_scheme: "the apme repository, its branch and commit, and the catalogue's check names"
status: active
concerned_in:
  - "[[migration-of-apme-and-nomos]]"
  - "[[three-runners-of-one-discipline-drift-apart]]"
  - "[[a-full-gate-costs-more-than-a-runner-can-carry]]"
authorship: agent
assistant: claude
---
# The apme gate

**Referent.** apme's formal-model gate as run today: the checks of
`tla-models/catalogue.txtpb` executed by `tlam` under `Taskfile.yml` and
`.github/workflows/tla-models.yml`, with their expected outcomes and kept
counterexample packages.

**Reference scheme.** The apme repository, branch `model-toolchain-go` and
its commit, and the check names of the catalogue at that commit.

**Claim scope.** Claims about what the gate reports check for check, how
long it takes and what it keeps. The migration's acceptance probe is a
comparison against this entity. Not claims about the apme model's meaning.

## Claims about it live in

- [[migration-of-apme-and-nomos]].
- Cards: [[three-runners-of-one-discipline-drift-apart]],
  [[a-full-gate-costs-more-than-a-runner-can-carry]].
