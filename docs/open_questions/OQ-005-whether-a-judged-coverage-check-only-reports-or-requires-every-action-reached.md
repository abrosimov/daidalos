---
note_id: "20261110120000105"
created: 2026-11-10
language: en
type: note
subtype: open-question
retention: active
aliases:
  - "OQ-005"
status: open
supersedes:
  - "[[OQ-004-how-a-judged-coverage-check-treats-actions-disabled-by-design]]"
blocks:
  - "[[REQ-00005-report-tlc-coverage]]"
  - "[[REQ-00023-ship-a-template-model-directory]]"
  - "[[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]"
authorship: agent
assistant: claude-fable-5-1
---
# OQ-005: Does a judged coverage check only report, or does it require every action to be reached?

**Question.** Under
[[D-048-a-judged-coverage-check-has-no-exception-list-and-the-configuration-defines-the-scenario]]
— no exception list, no flag, the configuration defines the scenario — what
does a judged TLC coverage check do: report every action with its count and
have no verdict of its own, or pass only when every action of the
specification is taken at least once?

**Why only the owner can answer.** Both readings satisfy D-048; they differ
in what a red coverage run means for a layered model whose configuration
switches a layer off by a constant (the case
[[OQ-004-how-a-judged-coverage-check-treats-actions-disabled-by-design]]
raised). The owner is researching the question separately and has asked
that no option be built meanwhile.

**What will resolve it.** The owner's research, recorded as a decision that
gives TLC's `COVERAGE` mode its expected outcome in
[[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]].
Until then `COVERAGE` admits no expected outcome (DM-14 of
[[domain-model]]), [[REQ-00005-report-tlc-coverage]] is not built and the
template ships no coverage check.

**Options**, the two that D-048 leaves:

| Option | What Mira declares | What a judged run says | Cost |
|---|---|---|---|
| (a) coverage is reported, never judged | nothing | the record lists every action with its count; the check has no pass or fail of its own | a dead action is found only by reading the record; the cheap CI tier gets no signal |
| (d) every action is taken, no exceptions | nothing | fail naming every action never taken | a configuration that disables a layer on purpose cannot carry a judged coverage check; such a model splits its coverage over configurations that enable each layer, or keeps coverage as a report |

**Input for the research.** `tlaplus/tlaplus` issue #1475: TLC's exhaustive
modes exit 0 and report no error over an empty state space; the
maintainer's position is that CI reads the state counts TLC reports or
enforces non-emptiness with `POSTCONDITION`. A coverage verdict built on
TLC's own counts, rather than on an exit code, is the same reading applied
to actions; whether that reading makes (d) workable for layered models is
the question's core.

**Recommendation.** None from this note: the owner has reserved the
question for a separate research and rejected the recommendation of OQ-004.
