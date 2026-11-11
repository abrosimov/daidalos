---
note_id: "20261110120000044"
created: 2026-11-10
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-044"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-044: The first product has no cycle and no cut order

## Decision

- The section "Appetite" of [[formal-verifier]] is withdrawn. There is no
  six-week cycle, no deadline, and no scope that is cut in advance if time
  runs short.
- Its three cut items are not cuts: judged TLAPS checks are built, judged
  coverage and `dot` checks are built where an outcome exists, and the
  arm64 fallback is gone
  ([[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]]).
- Scope and order are the roadmap's
  ([[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]).
- Requirements that cite "Appetite cut order" among their anchors —
  [[REQ-00005-report-tlc-coverage]], [[REQ-00012-check-proofs-with-tlaps]],
  [[REQ-00019-run-declared-checks-and-judge-their-outcomes]] — read without
  that anchor; what they require is unchanged.

## Rationale

The owner's decision. The appetite was the specification's proposal of a
constraint; the owner does not want one, and a cut order fixed before the
work starts would cut on a schedule rather than on evidence. What would
overturn it: the owner setting a date, which would be a new decision, not a
return to this one.

## Consequences

- The concept note's body is landed and keeps the section; this decision is
  its successor, and a reader of [[formal-verifier]] relies on the section
  only through this note.
- The time box of D-025 and D-031 is void (D-043).
- The roadmap `roadmaps/first-product/` carries the stages and their order.

## Sources

- The owner's decision, relayed in the owner's brief of 2026-11-10
  (Russian; rendered here in English): the Appetite section — the six-week
  cycle and the cut order — is cancelled; there is no deadline and nothing
  is cut in advance.
