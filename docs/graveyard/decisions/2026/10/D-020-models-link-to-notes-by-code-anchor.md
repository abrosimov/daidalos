---
note_id: "20261031150000120"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-020"
status: superseded
supersedes: []
superseded_by:
  - "[[D-032-model-links-follow-the-repositorys-documentation-form]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-020: A model links to notes by kadmos code anchors; the manifest's `notes` are references for context

## Decision

- A property that is a note's evidence carries an `evidences` anchor on the
  line above it in its module; a check whose result is evidence carries one
  in a comment above it in the manifest.
- Anchors name notes of the model's own repository vault (`oikos`) or a
  declared direct dependency.
- The manifest's `notes` field lists `kadmos://` references to what the model
  is about; they are context and claim nothing.
- Vault handles alone (`D-00059`) and repository paths to documents are not
  link forms of the standard.

## Rationale

Kadmos defines anchors as the one way a file refers to a note, found by
scanning wherever the file lies; apme already writes them above catalogue
checks and the prototype above properties. Rivals considered: apme's
`covers` list of handles (unresolvable outside its vault); nomos's typed
relations with `claim_refs` (a second, model-specific link vocabulary — its
`VERIFIES` becomes an `evidences` anchor on an active model, `EXPLORES` the
held status, `ASSUMES` and `SCOPED_BY` the `assumptions` and
`qualification` prose); a manifest field listing anchors (a copy of what the
scanner already finds). What would overturn it: kadmos adding relation
values that carry nomos's distinctions, which this standard would then
adopt.

## Consequences

- Rules R25 to R28 of [[product-specification-model-rules]].
- The image checks the anchors' syntax and uniqueness; the vault's validator
  checks resolution and `anchored_by`.

## Sources

- kadmos `09e0352`, `standards/code-anchors.md`,
  `standards/cross-instance-references.md`.
- apme `master` `8f3a049`, `tla-models/catalogue.txtpb` (comment anchors,
  `covers`).
- nomos `51455e1`, `proto/nomos/tla/v1/model_manifest.proto` (`relations`).
- devbox-setup `e098863`, `roles/devbox/files/dot_ai/skills/tla-plus/SKILL.md`
  §2.
