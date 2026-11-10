---
note_id: "20261031150000115"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-015"
status: superseded
supersedes: []
superseded_by:
  - "[[D-045-every-schema-package-carries-the-suffix-v0-and-the-image-starts-at-0-1-0]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-015: One text-protobuf manifest, `manifest.txtpb`, per model directory

## Decision

- A model is one directory with one `manifest.txtpb` at its top.
- The manifest's schema is this repository's versioned package
  `<name>.model.v1` (name per [[OQ-001-the-repository-name]]); its fields
  and their origins are [[product-specification-model-directory]].
- Model-level fields come from nomos's manifest, the module list from
  `tlaplus/Examples`, the check fields from apme's catalogue; fields no
  source has are marked new there.

## Rationale

A per-directory manifest is what both nomos and `tlaplus/Examples` use;
apme's single catalogue serves one model directory and is the same thing at
a different scale ([[product-specification-practice-comparison]]). The name
`manifest.txtpb` is nomos's, and the text-protobuf form is the owner's
([[D-002-every-format-is-declared-in-protobuf]]). Rivals considered: apme's
`catalogue.txtpb` name (one repository's term); Examples' `manifest.json`
(JSON carries no comments, so no code anchors); a repository-level manifest
listing several models (no source does it, and it breaks "works on a
directory", [[D-003-the-tool-works-on-a-directory-and-sets-its-standard]]).
What would overturn it: a migration that cannot express an apme or nomos
check in it.

## Consequences

- apme's `catalogue.txtpb` and nomos's manifests are migrated into this
  form later; the one gap is constant inheritance
  ([[D-017-a-check-names-a-configuration-file-on-disk]]).
- [[REQ-00017-validate-a-model-directory]],
  [[REQ-00029-the-manifest-schema-is-versioned-and-strict]].

## Sources

- nomos `51455e1`, `proto/nomos/tla/v1/model_manifest.proto`.
- apme `master` `8f3a049`, `proto/apme/tlamodels/v1/catalogue.proto`.
- `tlaplus/Examples` `manifest-schema.json`, fetched 2026-10-31.
