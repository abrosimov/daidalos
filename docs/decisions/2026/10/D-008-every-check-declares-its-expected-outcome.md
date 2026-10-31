---
note_id: "20261031150000108"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-008"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-008: Every check declares its expected outcome, and a missing violation is a deviation

## Decision

The tool keeps apme's discipline:

- every check declares the outcome it must report;
- a check that must be violated and is not is a deviation, never a pass;
- nothing is skipped or weakened to pass.

## Rationale

The owner's decision. It is apme's gate rule (apme `master` `8f3a049`,
`AGENTS.md`), and the same refusal to skip or list a red case is in go-kdl2's
engineering rules (go-kdl2 `e17dbf1`, `AGENTS.md`).

## Consequences

- Rules R6 to R13 of [[product-specification-model-rules]].
- [[D-018-the-expected-outcome-vocabulary]].
- [[REQ-00019-run-declared-checks-and-judge-their-outcomes]].

## Sources

- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), "What I have decided", item "Expected outcomes".
