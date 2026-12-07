---
note_id: "20261207140000082"
created: 2026-12-07
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-082"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "write-each-results-reach"
  - "each-finished-result-states-its-reach"
authorship: agent
assistant: claude-opus-5-5
---
# D-082: Every result line states how far its result reaches

## Decision

- Each check result of `daidalos.evidence.v0.RunRecord` carries a `reach`:
  a kind and one phrase, the extent. The summary prints it in a REACH column
  between the verdict and the reason.
- The kinds are static (a parse, a typecheck, or a translation compared; no
  behaviour explored), exhaustive (every reachable state of the instance a
  TLC configuration fixes), bounded (every behaviour up to a number of
  steps, or one step from the states a test admits), sampled (a number of
  random runs, with the seed) and proved (a TLAPS proof).
- The extent is built from the check as declared, the pinned tool's default
  for a bound the check leaves out, and the state counts the tool reported.
  It carries "deadlock not checked" where the check turns deadlock checking
  off, and always for Quint's simulator, which does not look for one.
- A violation is stated as found within the search ("a violation found
  within behaviours of up to 10 steps"), never as a search completed.
- No reach is stated when the tool did not finish by itself, reported an
  error, left a report that could not be read, or reported a class its mode
  does not admit. A static reach is stated only on parses, typechecks or
  current, and a proved reach only on proved.

## Rationale

A verdict of PASS says that the observed outcome matched the declared one;
it does not say how much of the model's behaviour the tool looked at. A
simulation that holds and an exhaustive check that holds read the same
without it, and a reader citing a result needs the difference. The check's
`claim` states the reach in prose, but it is written by hand and nothing
checks it against the run. Rivals considered: leaving the reach to the
claim (unchecked); a field per bound in the record (each reader would have
to assemble the phrase, and the summary would still need it).

## Consequences

- [[REQ-00020-write-the-record-of-a-run]] does not list the reach among
  what the record carries; if this decision is accepted, a successor
  requirement adds it.
- The code that writes and tests the reach carries anchors on this note.

## Evidence

- The owner's brief for the Quint work of 2026-12-07 asked that each result
  line state how far it reaches, for Quint and for the existing tools.
- `internal/judging/reach.go` and `reach_test.go` on branch
  `claude/tla-tlc-daidalos-optimization-nui24v`, and the template's
  21 checks run in the image built from that branch on 2026-12-07.
