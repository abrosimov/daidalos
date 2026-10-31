# Agent Guide

This repository is formal-verifier. Its documentation vault uses Kadmos
distribution `0.2.0` for structure, authoring rules and
validation. Kadmos is tooling used by this project, not its identity.

## Vault boundary

The directory containing this file is the vault root and carries
`.vault-profile`. When it is a child of a larger repository, that repository
names it in a root `.vault-root`; a child `.vault-profile` alone does not
retarget repository operations.

## Validation

The schema is stated in the distributed `.vault-schema.txtpb` (cadmus.v1) and
`.vault-spec.txtpb` (Lynkeus language) files, which the external validator
Lynkeus (`lynkeus-kadmou`) reads. An edit to the schema keeps both in step.
The vault carries no validator, language toolchain or CI wrapper. Validation
reports structure and consistency, not the truth of prose claims. A finding
stays visible until it is fixed on purpose.

## Notes

- Read `standards/note-lifecycle.md` before creating or editing a note.
- Every note has a kind. Every note body is immutable once landed, with no
  appended sections; a change is a successor note. Frontmatter stays editable.
  This takes precedence over any standard or skill that says otherwise.
- Link to other notes instead of reproducing their prose.
- Write first-party documentation in English.
- A broken internal link is a validation failure.
- Agent-authored material follows `standards/agent-contributions.md`. Preserve
  human authorship and human-owned assessment.
- Do not create a task system, state snapshot, index note, Map of Content,
  `rule` note or additional content hierarchy unless this project defines and
  validates one.
- Which files are managed is stated in `standards/distribution.md` and the
  installed manifest. Do not edit managed files to add project policy; their
  hashes are checked against the distribution receipt.

## Katoptron

Katoptron records an authority incident the operator declares. The agent whose
actions caused it writes its own postmortem on request, under
`standards/katoptron-postmortem.md`.

## Project instructions

Project-specific agent instructions go in `PROJECT_AGENTS.md`; read it when
present. It may add constraints and cannot redefine this file.
