---
note_id: "20261110130000062"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00030"
covers:
  - "[[REQ-00019-run-declared-checks-and-judge-their-outcomes]]"
  - "[[REQ-00031-check-with-apalache-naming-a-violation-only-when-the-report-identifies-it]]"
exercises:
  - "[[INV-00005-an-expected-violation-is-identifiable-from-the-tools-report]]"
  - "[[INV-00006-a-violated-property-is-named-only-from-the-tools-report]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "fixture-captures-checked-against-the-pinned-build"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00030 — Every tool and outcome has a fixture captured from the pinned build

**Given** a fixture model for every pair of a tool and an outcome of
[[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]],
and for the outcomes outside it — a postcondition, an evaluation failure, a
parse and a configuration error, a timeout

**When** each fixture runs pass-through in the image that carries the pinned
builds

**Then** its exit status and report are captured beside the tools report of
that image, and every message [[domain-analysis-verifier-behaviour]] quotes
from source is either confirmed by a capture or recorded as differing from
it