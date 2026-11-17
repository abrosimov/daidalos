---
note_id: "20261031200100029"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00029"
predicate: '(∀ a1, a2 ∈ AnchorsIn(Mount): a1.slug = a2.slug ⇒ a1 = a2) ∧ (∀ a ∈ AnchorsIn(Mount): SlugForm(a.slug) ∧ a.relation ∈ {IMPLEMENTS, TESTS, EVIDENCES} ∧ RefForm(a.reference))'
severity: medium
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "validation-checks-anchor-form-and-uniqueness"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00029 — Anchor slugs are well formed and unique within what is mounted

## Statement

Every code anchor in the manifests and modules of the mount has a slug,
a relation and a reference in kadmos's syntax, and no two anchors in the
mount share a slug.

## Why it must hold

A note names the anchors that point at it by slug (`anchored_by`); two
anchors with one slug make that link ambiguous, and a malformed anchor is
invisible to the vault's validator, so a claim of evidence would go
unchecked. The image sees only the mount, so it checks uniqueness there and
leaves resolution to the vault's validator
([[D-032-model-links-follow-the-repositorys-documentation-form]]; rule R26
of [[product-specification-model-rules]]).

## Violation signals

Validation reports two anchors with one slug, with both locations, or an
anchor whose relation or reference does not parse.

## Evidence

- kadmos `09e0352`, `standards/code-anchors.md` (slug unique within the
  repository), as cited by D-032.
