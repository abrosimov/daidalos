---
note_id: "20261031200300037"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-037"
status: superseded
supersedes: []
superseded_by:
  - "[[D-072-the-manifest-declares-only-what-the-files-cannot-tell-and-unknown-keys-are-judged-by-revision]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-037: A module declaration carries a path and the PlusCal flag, and no role, in the first manifest version

## Decision

- A `module` entry of the manifest has `path` and `pluscal` only.
- The `role` the drafted manifest proposed (specification, model-checking
  entry, Apalache entry, proof, probe, trace witness) is not in the first
  schema version.

## Rationale

No rule of [[product-specification-model-rules]], no invariant and no
command of [[domain-model]] reads a module's role: a check names its module
directly, its tool and mode say how it is used, and a probe or a witness is
already a check's `kind`. A typed field that nothing reads promises a
behaviour the tool does not have, and under
[[REQ-00029-the-manifest-schema-is-versioned-and-strict]] a field once in a
version cannot be removed from it, while adding one later is not a breaking
change. Rivals considered: keep `role` as documentation (a free comment does
that without a schema promise); keep it and add a rule, such as "an Apalache
check's module has the Apalache-entry role" (a rule invented to justify a
field, which the owner's "invent only where none exists" argues against,
[[D-003-the-tool-works-on-a-directory-and-sets-its-standard]]). What would
overturn it: a rule or a later command, such as the CI tier selection, that
needs to know a module's role and cannot derive it from the checks.

## Consequences

- The ModuleDeclaration of [[domain-model-model-definition]] has two
  fields; the difference is listed in [[domain-model-bridge]].
- The prototype's `MC` and `Apa` prefixes stay unnecessary: checks name
  modules by path ([[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]]).

## Sources

- [[product-specification-model-directory]], "Model-level fields", the
  `module` row and the paragraph on `role`.
