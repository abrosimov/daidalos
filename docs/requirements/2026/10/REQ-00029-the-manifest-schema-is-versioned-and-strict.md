---
note_id: "20261031150000329"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00029"
kind: quality
serves:
  - "[[formal-verifier#Mira the model author]]"
status: superseded
supersedes: []
superseded_by:
  - "[[REQ-00039-the-manifest-schema-names-its-revision-and-a-reader-judges-unknown-keys-by-it]]"
anchored_by:
  - "manifest-schema"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00029 — The manifest schema is versioned and strict

## Need

The image now and the Go CLI later read the same manifests; a manifest that
one reads and the other misreads would split the standard
([[D-002-every-format-is-declared-in-protobuf]]).

## Requirement

Compatibility: the manifest's schema is a versioned protobuf package; a
manifest names it in its `proto-file` and `proto-message` header; a reader
refuses an undeclared key and a value of the wrong type; a field is never
removed or retyped within a version, and a breaking change is a new version.

## Acceptance

- Threshold: every manifest the template and the tests contain reads into
  the generated type and is laid out by the formatter with no change; a
  manifest with one unknown key is refused.
- Measurement: the repository's tests read every committed manifest; a
  breaking-change check on the schema runs on every change to it.

## Anchors

- [[D-015-one-text-protobuf-manifest-per-model-directory]]
