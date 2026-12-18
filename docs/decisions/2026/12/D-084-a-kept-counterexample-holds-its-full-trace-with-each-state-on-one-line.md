---
note_id: "20261218150000084"
created: 2026-12-18
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-084"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# D-084: A kept counterexample holds its full trace, with each state on one line

## Decision

- A kept counterexample always holds its full trace, as
  [[D-071-evidence-is-kept-by-approval-state-in-approved-and-unreviewed]]
  decides; it is not reduced to its regression key and `trace_sha256`.
- Its file keeps the stable layout of
  [[D-057-trace-equality-is-decided-over-a-canonical-form-and-the-evidence-package-takes-its-declared-vocabulary-from-the-manifest]],
  except that each element of `trace.state` is written as its canonical JSON
  (RFC 8785) on one line. Reading and `trace_sha256` do not change.
- This answers
  [[OQ-012-whether-a-kept-counterexample-holds-the-full-trace-or-only-its-key-and-hash]].

## Rationale

Keeping only the key and the hash, with the trace reproduced by running the
check again, is rejected: an Apalache counterexample and the trace of
`quint verify` cannot be recovered by re-running the check, and an Apalache
one is already compared by its key alone
([[D-065-check-exits-69-when-a-judged-run-fails-and-an-apalache-kept-counterexample-is-compared-by-its-regression-key-only]]),
so its kept trace is the only copy. One state per line keeps every trace
in the repository while a file shrinks to about a line per state, and a
difference between two kept files shows as the states that differ.

## Consequences

- The layout clause of D-057 is replaced for kept counterexamples; D-057's
  body has landed and is not edited.
- OQ-012 stays open until this decision is accepted, and is then resolved by
  it.

## Evidence

- The owner's choice of 2026-12-18 in the minimisation round, relayed by the
  coordinator's brief.
- The template's seven kept files, re-laid on 2026-12-18 by a program that
  changes the layout only: each reads back `proto.Equal` with the same
  `trace_sha256`, and together they drop from 5140 to 764 lines.
