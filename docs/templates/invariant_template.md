---
note_id:
created:
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-NNNNN"
predicate: ""
severity: critical
status: prose
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant:
---
# INV-NNNNN — {{title}}

<!-- One invariant per note. `status` moves `prose` → `formal` → `checked`:
`prose` when only the Statement exists, `formal` when `predicate` holds a
checkable expression, `checked` when a model checker or a test evidences it
through a code anchor on `#Statement`. `severity` is `critical`, `high`,
`medium` or `low`. -->

## Statement

<!-- The property in one or two sentences, in domain words, over named
entities. This heading is the anchor target
`kadmos://oikos/invariants/<path>.md#Statement` for `evidences` and `tests`
relations; keep the heading text exactly `Statement`. -->

## Why it must hold

<!-- What breaks when it does not: the failure the owner would see. Link the
requirement or problem card; do not restate it. -->

## Violation signals

<!-- What a counterexample, a log line or a metric shows when the invariant
is violated. -->

## Evidence

<!-- What was read, run or measured that supports the statement, with its
edition. Omit when there is none. -->
