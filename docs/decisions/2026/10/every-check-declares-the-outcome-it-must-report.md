---
note_id: 20261022211006
created: 2026-10-22
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00006"
status: accepted
supersedes: []
superseded_by: []
fpf_patterns: []
---
# D-00006 — Every check declares the outcome it must report, and a mismatch is a deviation

## Decision

daidalos keeps apme's discipline. Every check declares the outcome it must
report. A check that must be violated and is not violated is a deviation,
never a pass. Nothing is skipped or weakened to make a run pass: no case is
marked expected-to-fail without a declared outcome, no check is removed from
a tier to go green.

## Consequences

- The outcome vocabulary of the manifest is closed and covers at least:
  holds, violated with the violated property named, and the expectation kinds
  apme names, where a rival, a finding and a witness are checks that must be
  violated.
- A run's result is a comparison of the reported outcome with the declared
  one; the tool's exit status is that comparison, not the tool's own exit
  status.
- A counterexample of a check that must be violated is evidence and lands
  before the change that answers it, as apme and go-kdl2 require.

## Evidence

- The owner's task statement "Prompt: plan a TLA+ toolkit repository", received 2026-10-22, § "What I have decided": the points there are settled; a concern with one is raised in a sentence.
