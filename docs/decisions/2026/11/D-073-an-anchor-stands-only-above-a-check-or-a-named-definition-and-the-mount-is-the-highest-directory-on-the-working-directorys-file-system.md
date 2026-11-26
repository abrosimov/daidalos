---
note_id: "20261126100000073"
created: 2026-11-26
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-073"
status: accepted
supersedes:
  - "[[D-060-the-mount-is-the-highest-directory-on-the-working-directorys-file-system-and-anchors-are-checked-wherever-they-appear]]"
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# D-073: An anchor stands only above a check or a named definition, and the mount is the highest directory on the working directory's file system

## Decision

### Where an anchor may stand

- In `daidalos.jsonc`, a code anchor (`ariadne-kadmou[...]`) stands only in
  the comment directly above one check object.
- In a `.tla` module, an anchor stands only directly above a named
  definition (`Name == …`), a named `THEOREM` or `LEMMA`, or a named
  `ASSUME`.
- An anchor never stands in a file header. An anchor anywhere else is a
  validation finding.
- A comment in the manifest is written `//` or `/* */`.

### Kept from D-060

- For [[REQ-00036-resolve-modules-across-listed-directories-and-dependencies]]
  and [[INV-00029-anchor-slugs-are-well-formed-and-unique-within-the-mount]],
  "the mount" is the highest directory above the working directory that
  lies on the same file system; when that walk reaches the root, the
  working directory is its own mount. A unit the model depends on must lie
  inside it (rule R22); anchor slugs must be unique across every
  `daidalos.jsonc` and `.tla` in it.
- Module resolution per tool follows
  [[D-034-the-registry-states-which-tools-each-library-serves]]: every
  module of the unit is resolved for SANY, each check's module for its own
  tool, transitively through `EXTENDS` and `INSTANCE`; a name resolves to
  exactly one module of the unit or of a unit it depends on, or to a
  registry module whose entry lists the tool; the standard modules are the
  registry's implicit library, so the code holds no module list. PlusCal
  checks resolve nothing.
- Every module of the unit is parsed with the pinned SANY through the
  entrypoint's own runner, with the directories of the unit and the units
  it depends on ahead of the image's library path, under `.daidalos/`; a
  module whose names do not all resolve, or that uses a module that failed
  to parse, is not parsed, so one cause gives one finding.
- Code anchors are checked in a repository with or without a vault,
  because a vault cannot be detected reliably from inside the mount; a slug
  is lowercase ASCII kebab-case; any line carrying the anchor marker is an
  attempted anchor. Rule R31 covers the manifest only, as
  [[INV-00015-a-held-model-carries-no-evidences-anchor-and-reports-as-held]]
  states.
- Rule names follow
  [[D-059-validate-exits-67-reports-one-finding-per-line-and-names-rules-by-r-number-or-invariant]]:
  R3 for the unit's tree and a missing dependency, R4 for a parse failure,
  R20 to R22 for libraries and resolution, R24 for an orphan kept file,
  R26 for a manifest anchor and `INV-00029` for a module anchor, R27 for
  the form of `notes`, R31 for a held model's `evidences` anchor,
  `INV-00021` for two modules with one name. The generated directories
  `states/`, `_apalache-out/` and `.tlacache/` are skipped at any depth.

## Consequences

- [[D-060-the-mount-is-the-highest-directory-on-the-working-directorys-file-system-and-anchors-are-checked-wherever-they-appear]]
  is superseded: an anchor is no longer admitted wherever it appears, only
  in the positions above. Its mount rule is restated unchanged; its other
  points are restated with the unit of
  [[D-070-a-model-is-one-unit-directory-under-tla-named-after-its-main-module-and-daidalos-init-creates-one]]
  for the listed modules and `.daidalos/` for `.build/`.
- [[D-032-model-links-follow-the-repositorys-documentation-form]] reads
  with this decision: an `evidences` anchor above a property or a check is
  one of the positions above, and a model-level anchor in the manifest is
  no longer admitted.
- Rules R25 and R26 of [[product-specification-model-rules]] are amended
  in place to the positions above.

## Evidence

- The owner's decisions of 2026-11-22 to 2026-11-26 (Russian; rendered
  here in English): an anchor stands in `daidalos.jsonc` only in the
  comment directly above one check object, and in a `.tla` module only
  directly above a named definition, a named `THEOREM` or `LEMMA`, or a
  named `ASSUME`; never in a file header; anywhere else is a validation
  finding; the manifest's comment syntax is `//` and `/* */`; this
  supersedes the anchor-position part of D-060, whose mount rule stays
  unchanged.
- For the points restated from D-060, kadmos `standards/code-anchors.md`
  and its anchor vectors, as read for D-060.
