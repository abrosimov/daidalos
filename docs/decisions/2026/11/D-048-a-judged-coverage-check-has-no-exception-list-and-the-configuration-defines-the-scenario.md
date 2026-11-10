---
note_id: "20261110120000048"
created: 2026-11-10
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-048"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-048: A judged coverage check has no exception list, and the configuration defines the scenario

## Decision

- A judged coverage check carries no opt-in, no opt-out, no feature flag and
  no list of actions that may stay dead. Options (b) — declared dead actions
  with reasons — and (c) — only named actions must be taken — of
  [[OQ-004-how-a-judged-coverage-check-treats-actions-disabled-by-design]]
  are rejected.
- The configuration a check names defines the scenario: which actions can
  be taken is a fact of that configuration, and the manifest adds nothing
  to it.
- What remains open is whether coverage is reported and never judged
  (option (a)) or every action must be reached (option (d)):
  [[OQ-005-whether-a-judged-coverage-check-only-reports-or-requires-every-action-reached]],
  which the owner researches separately. Until it is answered, TLC's
  `COVERAGE` mode admits no expected outcome (DM-14 of [[domain-model]]) and
  [[REQ-00005-report-tlc-coverage]] is not built.
- The research starts from `tlaplus/tlaplus` issue #1475 (Sources).

## Rationale

The owner's decision: a list of actions allowed to stay dead is the list
that [[D-008-every-check-declares-its-expected-outcome]] forbids — nothing
is skipped, weakened or listed to make a check pass — and a flag that
switches judging on or off per check hides the same thing one level up.
Whether a configuration that disables a layer should fail coverage or
coverage should stay a report is a question about what the check is for,
and the owner wants the evidence before deciding. What would overturn it:
nothing short of a new reading of D-008.

## Consequences

- OQ-004 is superseded by OQ-005; its frontmatter names the successor and
  it moves to the graveyard.
- The template ([[REQ-00023-ship-a-template-model-directory]]) ships no
  coverage check until OQ-005 is answered; the pass-through of `-coverage`
  is unaffected.
- [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]'s
  statement that coverage has no value reads with OQ-005 in place of
  OQ-004.

## Sources

- The owner's decision, relayed in the owner's brief of 2026-11-10
  (Russian; rendered here in English): OQ-004 stays open and the owner
  researches it separately; firmly, no opt-in, opt-out, feature flags or
  lists of dead actions; the configuration defines the scenario; options
  (a) and (d) remain; until then `COVERAGE` has no admissible outcome
  (DM-14) and REQ-00005 is not built; the input for the research is
  `tlaplus/tlaplus` #1475.
- `tlaplus/tlaplus` issue #1475, fetched 2026-11-10: as recorded in
  [[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]]
  — an empty state space exits 0; the maintainer's position is that CI
  reads the state counts or uses `POSTCONDITION`.
