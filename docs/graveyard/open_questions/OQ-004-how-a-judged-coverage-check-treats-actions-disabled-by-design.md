---
note_id: "20261031180400004"
created: 2026-10-31
language: en
type: note
subtype: open-question
retention: buried
aliases:
  - "OQ-004"
status: superseded
superseded_by:
  - "[[OQ-005-whether-a-judged-coverage-check-only-reports-or-requires-every-action-reached]]"
blocks:
  - "[[REQ-00005-report-tlc-coverage]]"
  - "[[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]"
  - "[[REQ-00023-ship-a-template-model-directory]]"
authorship: agent
assistant: claude-fable-5-1
---
# OQ-004: When does a judged coverage check pass, if a configuration disables some actions on purpose?

**Question.** [[REQ-00005-report-tlc-coverage]] judges a coverage check as
passing only when every action of the specification is taken at least once.
How should a judged coverage check treat an action that its configuration
disables by design?

**Why only the owner can answer.** apme composes its model in layers and
switches layers off by constants: under the J1 configurations the actions of
the switched-off layers can never be taken, by design, so "every action
taken" fails most of apme's configurations. Accepting an exception means
writing a list of actions that may stay dead, and apme's rules say nothing is
"skipped, weakened or listed to make it pass" (apme `AGENTS.md`). Whether a
declared exception with a reason counts as such a list is the owner's reading
of his own rule.

**What will resolve it.** The owner's choice, recorded as a decision that
adds the coverage outcome to
[[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]].

**Options**, as Mira would see them on apme's `journal.J1.write-ahead`
configuration, where say the cancellation actions are disabled by
`CancelEnabled = FALSE`:

| Option | What Mira declares | What a judged run says | Cost |
|---|---|---|---|
| (a) coverage is reported, never judged | nothing | the record lists every action with its count; the check has no pass or fail of its own | dead actions are found only by reading the record; the cheap CI tier gets no signal |
| (b) every action is taken except those declared dead, each with its reason | `dead_actions: ["Cancel", "CancelAck"]`, reason "cancellation is off in this layer" | pass when exactly the declared actions are dead; fail naming any other dead action, and naming a declared one that was taken | one more declared list per check; it is a list of exceptions |
| (c) only named actions must be taken | `must_take: ["Crash", "Resume"]` | pass when each named action is taken | an action nobody named can die unnoticed; overlaps witness checks |
| (d) every action is taken, no exceptions | nothing | fail on `journal.J1.write-ahead` until the disabled layers are removed from the configuration | apme's layered composition cannot use judged coverage |

**Recommendation.** (b). A declared dead action with its reason is a fact of
the configuration, like the reason for switching deadlock checking off
([[D-033-a-tlc-checks-deadlock-setting-lives-in-its-configuration]]); the
check fails both when an unexpected action dies and when a declared dead
action comes alive, so the list cannot hide a change. If the owner reads it
as the kind of list his rule forbids, (a) is the fallback.

## Answered so far
