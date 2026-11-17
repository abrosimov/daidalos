---
note_id: "20261110130000006"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00001"
implements:
  - "[[REQ-00025-every-artefact-is-verified-by-sha256]]"
  - "[[REQ-00013-report-the-tools-inside]]"
  - "[[REQ-00002-parse-with-sany]]"
verifies:
  - "[[SC-00001-the-first-pins-file-names-every-external-artefact-of-the-amd64-image]]"
  - "[[INV-00008-every-external-artefact-matches-its-pinned-sha256]]"
depends_on: []
agent: "api-designer"
status: in-progress
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00001 — Pins and library registry schemas, with the first pins

Stage: [[stage-01-the-wrapper]].

## Outcome

The protobuf packages of the pins file and of the library registry exist,
each with the suffix `v0`
([[D-045-every-schema-package-carries-the-suffix-v0-and-the-image-starts-at-0-1-0]]),
with the message the tools report is written in, and with their first data:
a pins file naming every external artefact of the `linux/amd64` image of
[[stage-01-the-wrapper]] — version, source, sha256 per platform, upstream
build and commit where the upstream tag moves, banner — and a registry file
naming, per library, its modules and the tools that resolve each.

## Scope

In:

- the pins schema, the registry schema and the tools-report message
- the first pins file and the first registry file, as text protobuf
- one conformance example per schema

Out:

- the Go code that reads these files:
  [[WS-00002-the-linux-amd64-image-and-the-taskfile]],
  [[WS-00003-verifier-dispatch-with-the-documented-defaults]],
  [[WS-00005-the-tools-report]]
- the content of the mirror: the field for a mirror URL exists, the mirror
  does not ([[WS-00024-the-mirror-of-pinned-artefacts]])
- pins for `linux/arm64`: the per-platform field exists, the entries arrive
  with [[stage-04-the-release]]
- the manifest schema ([[WS-00007-the-manifest-schema-model-v0]])

## Done when

-
  [[SC-00001-the-first-pins-file-names-every-external-artefact-of-the-amd64-image]]
  passes once [[WS-00002-the-linux-amd64-image-and-the-taskfile]] reads the
  file.
- Every committed pins and registry file reads into its schema with the
  generic protobuf tooling and no unknown key.
- The tlapm entry names a commit of the owner's fork and the archive of its
  release, not the upstream `1.6.0-pre` bytes.

## Notes for the executor

- Shape of a pin: [[D-023-tools-are-pinned-in-one-file-and-mirrored]] (one
  file, extending apme's `Pin`) and
  [[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]]
  (a rolling build is pinned by its build identifier and commit). Both are
  `proposed`; the stage rests on them.
- tlapm:
  [[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]].
  The amd64 pin of D-030 names bytes upstream no longer serves; the archive
  comes from the fork's release.
- Registry: [[product-specification-libraries]] read with
  [[D-034-the-registry-states-which-tools-each-library-serves]] (which tools
  resolve each module, enumerated from the pinned artefacts).
- Aggregates: PinSet and LibraryRegistry in
  [[domain-model-execution-and-supply]]; files baked into the image in
  [[domain-model-bridge]].
- Formats: [[D-002-every-format-is-declared-in-protobuf]]. The package name
  carries `<name>` ([[OQ-006-the-repository-name-and-its-candidates]]); use
  the working name until the owner answers.
