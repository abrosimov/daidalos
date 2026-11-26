---
note_id: "20261126100000069"
created: 2026-11-26
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-069"
status: accepted
supersedes:
  - "[[D-002-every-format-is-declared-in-protobuf]]"
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# D-069: Files people edit are JWCC, read into the protobuf types, and files a program writes stay protobuf JSON

## Decision

- Every data format the tool reads or writes is declared in protobuf.
- A file people edit is JWCC, JSON with comments and trailing commas. It is
  read with `tailscale/hujson`'s `Standardize` and the standardised JSON is
  unmarshalled with protojson into the generated type. Its layout is the
  one hujson's formatter gives, and its extension is `.jsonc`.
- A file a program writes is protobuf JSON in a stable layout. The writer
  owns the layout, because the protobuf libraries vary their whitespace on
  purpose.
- The exception of
  [[D-068-tools-are-pinned-in-a-flat-pins-env-moved-by-renovate]] stands:
  `pins.env` is not declared in protobuf.

## Why JWCC

The only recorded reason for text protobuf in the decision this replaces
was that JSON has no comments, and a configuration that explains its
choices needs them. JWCC carries comments, so that reason no longer holds.

## Consequences

- [[D-002-every-format-is-declared-in-protobuf]] is superseded. Its rule
  that a file people edit is text protobuf laid out by a formatter is
  replaced by the JWCC rule above; the rest of it is restated above
  unchanged.
- The manifest is the JWCC file `daidalos.jsonc`
  ([[D-070-a-model-is-one-unit-directory-under-tla-named-after-its-main-module-and-daidalos-init-creates-one]]),
  read under the compatibility rules of
  [[D-072-the-manifest-declares-only-what-the-files-cannot-tell-and-unknown-keys-are-judged-by-revision]].
- The library registry `registry.txtpb` and the converter conformance
  vector files of
  [[D-064-a-vector-unrolls-a-lasso-once-and-converters-are-pinned-by-vector-sets-read-through-a-conformance-package]]
  come under the same rule later. This decision does not convert them;
  until they are converted they stay text protobuf, laid out by `txtpbfmt`.
- The kept counter-examples, the approved scenarios and the run record are
  files a program writes and stay protobuf JSON
  ([[D-071-evidence-is-kept-by-approval-state-in-approved-and-unreviewed]]).
- The concept notes that describe the manifest as text protobuf —
  [[product-specification-model-directory]], [[domain-model-bridge]] and
  [[domain-model-model-definition]] — still say text protobuf and are to be
  amended to this rule.

## Evidence

- The owner's decisions of 2026-11-22 to 2026-11-26 (Russian; rendered
  here in English): files people edit are JWCC, read with hujson's
  `Standardize` and then protojson-unmarshalled into the generated type,
  laid out by hujson's formatter, with the extension `.jsonc`; protobuf
  declares every schema; files a program writes stay protobuf JSON in the
  stable layout; this replaces the text-protobuf rule of D-002, whose only
  recorded reason was that JSON has no comments; the same rule applies
  later to `registry.txtpb` and the converter vector files.
- `tailscale/hujson`, <https://github.com/tailscale/hujson>, the library
  the owner named; not fetched in the session that wrote this note.
