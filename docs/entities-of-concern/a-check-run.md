---
note_id: 20261022212004
created: 2026-10-22
language: en
type: note
subtype: entity-of-concern
retention: active
aliases:
  - "EOC-00004"
nature: work
reference_scheme: "the check's name in the manifest, the model directory's commit, the pin file's digest and the run's identity"
status: active
concerned_in:
  - "[[the-command-set]]"
  - "[[every-check-declares-the-outcome-it-must-report]]"
  - "[[a-full-gate-costs-more-than-a-runner-can-carry]]"
  - "[[a-check-that-passes-for-the-wrong-reason]]"
  - "[[performance-by-design]]"
authorship: agent
assistant: claude
---
# A check run

**Referent.** One performed execution of one declared check: a tool in a
mode on a module with a configuration, started by daidalos, ending in a
reported outcome that is compared with the declared one.

**Reference scheme.** The check's name in the manifest, the model
directory's commit, the digest of the pin file the run used, and a run
identity the tool assigns; a run record carries all four.

**Claim scope.** Claims about what the run reported, how long it took, what
it wrote and whether its outcome matched the declaration. Not claims about
whether the declared outcome is the right one for the model.

## Claims about it live in

- [[the-command-set]], [[performance-by-design]],
  [[every-check-declares-the-outcome-it-must-report]].
- Cards: [[a-full-gate-costs-more-than-a-runner-can-carry]],
  [[a-check-that-passes-for-the-wrong-reason]].
