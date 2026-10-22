---
note_id: 20261022212006
created: 2026-10-22
language: en
type: note
subtype: entity-of-concern
retention: active
aliases:
  - "EOC-00006"
nature: work
reference_scheme: "the nomos repository and commit, and the manifest's model and configuration names"
status: active
concerned_in:
  - "[[migration-of-apme-and-nomos]]"
  - "[[three-runners-of-one-discipline-drift-apart]]"
  - "[[a-check-that-passes-for-the-wrong-reason]]"
authorship: agent
assistant: claude
---
# The nomos gate

**Referent.** nomos's TLA+ gate as run today: the four model directories
under `tla/`, their `manifest.txtpb`, the lanes `run-models.sh` executes
with TLC, the expected violations it confirms by the exact TLC message, and
the PlusCal translation check.

**Reference scheme.** The nomos repository and its commit, and the model and
configuration names its manifests declare at that commit.

**Claim scope.** Claims about which lanes run, which pass, which must be
violated, and what the gate establishes and takes on trust. Not claims about
the Nomos specifications the models explore.

## Claims about it live in

- [[migration-of-apme-and-nomos]].
- Cards: [[three-runners-of-one-discipline-drift-apart]],
  [[a-check-that-passes-for-the-wrong-reason]].
