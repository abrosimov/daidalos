---
note_id: "20261126110000339"
created: 2026-11-26
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00039"
kind: quality
serves:
  - "[[formal-verifier#Mira the model author]]"
status: accepted
supersedes:
  - "[[REQ-00029-the-manifest-schema-is-versioned-and-strict]]"
superseded_by: []
anchored_by:
  - "manifest-schema"
authorship: agent
assistant: claude-opus-5-5
---
# REQ-00039 — The manifest schema names its revision, and a reader judges an unknown key by it

## Need

The image now and the Go CLI later read the same manifests, and a manifest
one reads and the other misreads would split the standard. A reader older
than the manifest must still run it, while a misspelt key in a manifest of
the reader's own revision would silently weaken a check
([[D-072-the-manifest-declares-only-what-the-files-cannot-tell-and-unknown-keys-are-judged-by-revision]],
[[D-069-every-format-is-declared-in-protobuf-and-a-file-whose-comments-must-survive-is-jwcc]]).

## Requirement

Compatibility: a manifest names its schema, `"schema": "daidalos.model.v0"`,
and its `"revision"`; a reader refuses an unknown package or major version,
an unknown enum name in a known field and a value of the wrong type; it
reports an unknown key with its line, column and a did-you-mean hint, as a
warning when the manifest's revision is newer than its own and as an error
when it knows the manifest's revision; the run record carries the warnings,
both revisions and the ignored keys; a field added in a later revision means
the old behaviour when absent; an older reader never rewrites a file written
under a newer revision; within a version no field is removed or retyped,
and a breaking change is a new version.

## Acceptance

| Given | When | Then |
|---|---|---|
| a manifest of the reader's revision whose check carries `expected` instead of `expect` | Mira validates the unit | an error naming the key, its line and column and the hint `expect`; exit 67; nothing runs |
| a manifest whose revision is newer than the reader's, carrying a key the reader does not know | Mira runs `check '*'` | a warning naming the key, its line and column; the checks run; the run record carries both revisions, the warning and the ignored key |
| a manifest naming `daidalos.model.v1`, or a package that is not `daidalos.model` | Mira validates | the manifest is refused, naming the schema |
| a manifest of the reader's revision with `"tool": "TOOL_TLA"` | Mira validates | an error naming the enum value and its line and column |
| a manifest of an older revision that lacks a field added since | Mira runs the check | the check behaves as it did under the older revision |
| an approved counter-example written under a newer revision | an older daidalos runs `check --update-kept` | the file is not rewritten |

- Threshold: every manifest the template and the tests contain reads into
  the generated type and is laid out by hujson's formatter with no change.
- Measurement: the repository's tests read every committed manifest; `buf
  breaking` runs on every change to the schema, against the baseline
  restarted at the commit of the one-time reset of `daidalos.model.v0`.

## Anchors

- [[REQ-00029-the-manifest-schema-is-versioned-and-strict]] (predecessor)
- [[D-072-the-manifest-declares-only-what-the-files-cannot-tell-and-unknown-keys-are-judged-by-revision]],
  [[D-069-every-format-is-declared-in-protobuf-and-a-file-whose-comments-must-survive-is-jwcc]],
  [[D-059-validate-exits-67-reports-one-finding-per-line-and-names-rules-by-r-number-or-invariant]]
