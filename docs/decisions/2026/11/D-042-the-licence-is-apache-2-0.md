---
note_id: "20261110120000042"
created: 2026-11-10
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-042"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-042: The licence is Apache-2.0

## Decision

- The repository — its Go code, its schemas, its template model directory
  and its documentation — is published under the Apache License, Version
  2.0. The text lives in `LICENSE` at the repository root; a `NOTICE` file
  beside it carries the attributions the licence asks for.
- The bundled tools keep their own licences. Each one's licence text ships
  in the image's licence directory together with this repository's
  ([[REQ-00028-anyone-can-pull-it]]); the list includes the parts the tlapm
  archive bundles (Isabelle's retained components, Poly/ML, Z3, Zenon, LS4),
  as [[D-031-tlaps-for-arm64-uses-the-upstream-back-end-versions-built-from-source]]
  already requires.

## Rationale

The owner's decision, taking the recommendation of
[[OQ-002-the-licence]]: the reasons for it and the three rivals (MIT,
BSD-2-Clause, MPL-2.0) are recorded there and are not repeated here. What
would overturn it: a bundled tool whose licence turned out to be
incompatible with redistribution under Apache-2.0, which none of the
licences listed in OQ-002 is.

## Consequences

- OQ-002 is resolved; its frontmatter names this decision.
- The licence directory of REQ-00028 is designed with this repository's
  `LICENSE` and `NOTICE` among its entries; open challenge 4 of
  [[domain-analysis]] (the licences inside the tlapm archive) is a work
  item of that design, not a question.
- The first public commit carries `LICENSE`.

## Sources

- The owner's decision, taken in the session before 2026-11-10 and relayed
  in the owner's brief of 2026-11-10 (Russian; rendered here in English):
  "OQ-002: the licence is Apache-2.0."
- Licences of the bundled tools: GitHub repository API, 2026-10-31, as
  recorded in [[OQ-002-the-licence]].
