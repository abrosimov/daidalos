---
note_id: "20261110120000045"
created: 2026-11-10
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-045"
status: superseded
supersedes:
  - "[[D-015-one-text-protobuf-manifest-per-model-directory]]"
superseded_by:
  - "[[D-070-a-model-is-one-unit-directory-under-tla-named-after-its-main-module-and-daidalos-init-creates-one]]"
  - "[[D-072-the-manifest-declares-only-what-the-files-cannot-tell-and-unknown-keys-are-judged-by-revision]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-045: Every schema package carries the suffix `v0`, and the image starts at `0.1.0`

## Decision

- A model is one directory with one `manifest.txtpb` at its top, and the
  manifest's fields and their origins are
  [[product-specification-model-directory]] read with the decisions that
  followed it (kept from D-015).
- The manifest's schema is the package `<name>.model.v0` (the name per
  [[OQ-006-the-repository-name-and-its-candidates]]). Every protobuf package
  this repository publishes carries the suffix `v0`: `<name>.model.v0`,
  `<name>.trace.v0`, `<name>.evidence.v0`, `<name>.vector.v0`,
  `<name>.journal.v0`
  ([[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]),
  and the pins and registry packages likewise. No package is declared `v1`;
  only the owner declares one.
- The image's version tags start at `0.1.0`
  ([[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]]).
- In [[REQ-00029-the-manifest-schema-is-versioned-and-strict]], "versioned"
  means that the package carries its version suffix. The rest of REQ-00029
  — the header naming the message, the refusal of unknown keys and wrong
  types, the breaking-change check — is unchanged.

## Rationale

The owner's decision. A `v1` promises a stability the first product has not
earned, and apme's and nomos's `v1` packages exist because those
repositories declared them so; this one says what it is. Rivals
considered: `v1` from the start (D-015, following apme and nomos); no
suffix at all (loses the path a breaking change takes under REQ-00029).
What would overturn it: the owner declaring `v1` for a package whose
consumers rely on it.

## Consequences

- D-015 is superseded; its frontmatter names this decision.
- Every `v1` in the concept package — the schema name in
  [[product-specification-model-directory]], [[domain-model-bridge]] and
  [[product-specification-image]] — reads `v0`; the notes are landed and
  this decision is their successor on that point.
- Migration maps apme's `apme.tlamodels.v1` and nomos's `nomos.tla.v1` and
  `nomos.hosting.v1` onto the `v0` packages; their own suffixes are theirs.

## Sources

- The owner's decision, relayed in the owner's brief of 2026-11-10
  (Russian; rendered here in English): no `v1`; protobuf packages carry the
  suffix `v0` (`<name>.model.v0` and so on); image tags start at `0.1.0`;
  "versioned" in REQ-00029 means "carries the suffix".
- apme `master` `b57c255`, `proto/apme/tlamodels/v1/`; nomos `ae838bb`,
  `proto/nomos/tla/v1/`, `proto/nomos/hosting/v1/` (the `v1` suffixes the
  migration maps).
