---
note_id: 20261022212007
created: 2026-10-22
language: en
type: note
subtype: entity-of-concern
retention: active
aliases:
  - "EOC-00007"
nature: episteme
reference_scheme: "the check it answers, the model directory's commit and the run identity that produced it"
status: active
concerned_in:
  - "[[counterexamples]]"
  - "[[how-the-tool-keeps-derives-or-compares-counterexamples]]"
  - "[[every-check-declares-the-outcome-it-must-report]]"
authorship: agent
assistant: claude
---
# A counterexample package

**Referent.** What a check that must be violated leaves behind: the run
record, the trace a tool printed or its canonical form, and whatever the
project keeps under version control to show the violation happened.

**Reference scheme.** The check it answers, the commit of the model
directory and the identity of the run that produced it.

**Claim scope.** Claims about what the package contains, how it is compared
on later runs and when it is rewritten. Not the decision whether a trace is
kept or derived, which the owner reserved.

## Claims about it live in

- [[counterexamples]],
  [[how-the-tool-keeps-derives-or-compares-counterexamples]],
  [[every-check-declares-the-outcome-it-must-report]].
