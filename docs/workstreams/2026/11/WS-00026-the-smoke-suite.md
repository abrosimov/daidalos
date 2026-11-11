---
note_id: "20261110130000031"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00026"
implements:
  - "[[REQ-00024-two-platforms-with-identical-tools]]"
  - "[[REQ-00026-results-are-reproducible]]"
  - "[[REQ-00027-runs-without-network]]"
  - "[[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]]"
  - "[[REQ-00034-the-template-checks-in-two-minutes-on-two-cpus]]"
verifies:
  - "[[SC-00045-the-template-records-of-both-platforms-differ-only-in-the-platform]]"
  - "[[SC-00046-the-template-checks-in-two-minutes-on-two-cpus]]"
  - "[[SC-00047-the-smoke-suite-leaves-a-clean-tree-and-no-root-owned-file]]"
  - "[[INV-00001-a-check-passes-only-on-its-declared-outcome-and-property]]"
  - "[[INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions]]"
  - "[[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]]"
  - "[[INV-00012-files-a-run-creates-belong-to-the-directorys-owner]]"
  - "[[INV-00018-two-judged-runs-give-byte-identical-records]]"
  - "[[INV-00020-no-run-reads-outside-the-mount-and-the-image]]"
depends_on:
  - "[[WS-00025-the-two-platform-build]]"
  - "[[WS-00019-kept-counterexamples]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00026 — The smoke suite

Stage: [[stage-04-the-release]].

## Outcome

Before anything is published, each platform's image runs the smoke suite
with the network disabled: one call of every verifier, the template's
validation and full judged run twice with the records compared, the
comparison of the two platforms' records, the two-CPU timing, the clean-tree
and ownership checks, and the mutation fixtures, none of which may be judged
`pass`.

## Scope

In:

- the smoke suite in the release workflow

Out:

- publication ([[WS-00027-publication-to-ghcr-as-0-1-0]])

## Done when

-
  [[SC-00045-the-template-records-of-both-platforms-differ-only-in-the-platform]],
  [[SC-00046-the-template-checks-in-two-minutes-on-two-cpus]] and
  [[SC-00047-the-smoke-suite-leaves-a-clean-tree-and-no-root-owned-file]]
  pass on both platforms.
- No mutation fixture of
  [[WS-00015-fixtures-captured-from-the-pinned-builds]] is judged `pass` on
  either platform
  ([[INV-00001-a-check-passes-only-on-its-declared-outcome-and-property]]).

## Notes for the executor

- Metrics: section "Quality metrics" of [[domain-analysis]].
- Apalache on arm64 is unverified (assumption A9 of [[domain-analysis]]);
  the suite's Apalache calls are its first evidence.
