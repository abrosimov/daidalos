---
note_id: "20261110130000010"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00005"
implements:
  - "[[REQ-00013-report-the-tools-inside]]"
  - "[[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]]"
verifies:
  - "[[SC-00010-the-tools-report-lists-every-pinned-tool-with-its-digest]]"
  - "[[SC-00011-the-tools-report-as-protobuf-json-lists-the-injected-defaults]]"
  - "[[INV-00008-every-external-artefact-matches-its-pinned-sha256]]"
  - "[[INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give]]"
depends_on:
  - "[[WS-00001-pins-and-library-registry-schemas-with-the-first-pins]]"
  - "[[WS-00003-verifier-dispatch-with-the-documented-defaults]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00005 — The tools report

Stage: [[stage-01-the-wrapper]].

## Outcome

A `tools` command reports every pinned tool and library — name, version, the
sha256 it was verified against, its banner — with the image's version and
platform and, per verifier, the defaults a pass-through run adds; as text,
and as protobuf JSON with the machine-readable flag.

## Scope

In:

- the `tools` command and its two output forms

Out:

- the arm64 rows (row 3 of [[REQ-00013-report-the-tools-inside]]), which
  arrive with [[stage-04-the-release]]

## Done when

- [[SC-00010-the-tools-report-lists-every-pinned-tool-with-its-digest]] and
  [[SC-00011-the-tools-report-as-protobuf-json-lists-the-injected-defaults]]
  pass.
- No entry of the report lacks a sha256 (violation signal of
  [[INV-00008-every-external-artefact-matches-its-pinned-sha256]]).

## Notes for the executor

- The message comes from
  [[WS-00001-pins-and-library-registry-schemas-with-the-first-pins]]; the
  default table from
  [[WS-00003-verifier-dispatch-with-the-documented-defaults]].
- Until publication the image carries a development version; `0.1.0` is the
  first published tag
  ([[D-045-every-schema-package-carries-the-suffix-v0-and-the-image-starts-at-0-1-0]]).
- Query ReportTools in [[domain-model-execution-and-supply]].
