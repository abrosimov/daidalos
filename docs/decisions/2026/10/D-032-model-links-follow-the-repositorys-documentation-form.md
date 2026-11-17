---
note_id: "20261031180300032"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-032"
status: accepted
supersedes:
  - "[[D-020-models-link-to-notes-by-code-anchor]]"
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-032: A model links to its documentation in the form its repository uses; kadmos anchors where there is a vault

## Decision

- In a repository with a kadmos vault, D-020 applies unchanged: an
  `evidences` anchor above a property or a check names a note of `oikos` or
  of a direct dependency, and vault handles alone are not a link form.
- In a repository without a kadmos vault, `notes` holds repository-relative
  paths or URLs, no anchor is required or checked, and rules R25 to R28 of
  [[product-specification-model-rules]] do not apply.
- A check, not only the model, may carry `notes`: references for context
  that claim nothing, in the same form as the model's.
- The image checks the syntax of every reference and the uniqueness of
  anchor slugs within what is mounted; resolution stays with the vault's
  validator.

## Rationale

D-020 assumed kadmos everywhere. nomos has no vault (no `.vault-root` at
`51455e1`) and links by `spec_doc`, `references` and `claim_refs` into its
`docs/`; Petra has no vault at all. Under D-020 their links would be lost,
against the owner's rule to adopt existing practice
([[D-003-the-tool-works-on-a-directory-and-sets-its-standard]]). apme's
`covers` attach 211 references to 120 checks, 46 of them to open questions a
check bears on; anchors with `evidences` would overstate those, and a
model-level list would lose which check they belong to. A slug is unique per
repository, so a mounted subdirectory can only check what it sees. Rivals
considered: kadmos only (D-020); free-form strings everywhere (loses the
checkable form for repositories that have it); a typed relation vocabulary
like nomos's (a second link vocabulary beside kadmos's). What would overturn
it: kadmos adding a relation for "bears on", which per-check `notes` would
then become.

## Consequences

- [[product-specification-model-directory]]'s `notes` field takes either
  form and is allowed on a check.
- Gaps G3 and G5 of [[domain-analysis-model-walkthrough]] close.
- [[REQ-00022-report-held-and-active-status]]'s refusal of an `evidences`
  anchor in a held model applies only where anchors exist.
- D-020 is superseded; its frontmatter names this decision.

## Sources

- nomos `51455e1`: `proto/nomos/tla/v1/model_manifest.proto`,
  `tla/bounded_call/manifest.txtpb`; no `.vault-root` at the repository root.
- apme `master` `8f3a049`, `tla-models/catalogue.txtpb` (120 `covers` lines;
  165 decision and 46 open-question handles).
- kadmos `09e0352`, `standards/code-anchors.md` (slug unique within the
  repository).
