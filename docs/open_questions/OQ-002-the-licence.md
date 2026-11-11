---
note_id: "20261031150000202"
created: 2026-10-31
language: en
type: note
subtype: open-question
retention: active
aliases:
  - "OQ-002"
status: resolved
resolved_by: "[[D-042-the-licence-is-apache-2-0]]"
blocks:
  - "[[REQ-00028-anyone-can-pull-it]]"
authorship: agent
assistant: claude-fable-5-1
---
# OQ-002: Which licence the repository carries

**Question.** Under which licence is the public repository — its Go code,
its schemas, its template and its documentation — published?

**What will resolve it.** The owner's choice, recorded as a decision before
the first public commit. The bundled tools keep their own licences in any
case: tla2tools and Community Modules MIT, Apalache Apache-2.0, tlapm
BSD-2-Clause (GitHub repository API, 2026-10-31); all permit
redistribution in an image and a mirror.

**Options.**

| Option | For | Against |
|---|---|---|
| Apache-2.0 | an explicit patent grant, which matters for a tool other organisations run in CI; the licence of Apalache, the largest bundled tool; compatible with every bundled licence | longer; requires a `NOTICE` discipline |
| MIT | shortest; the licence of tla2tools and Community Modules, so the TLA+ community knows it | no patent grant |
| BSD-2-Clause | the licence of TLAPS; as short as MIT | no patent grant; less common in Go |
| MPL-2.0 | file-level copyleft keeps changes to the tool's own files open | unusual for a CLI and image; adds friction for outside adopters |

**Recommendation.** Apache-2.0, for the patent grant to outside users who
run it in CI and its match with Apalache; MIT is the close second if the
owner prefers brevity.

## Answered so far
