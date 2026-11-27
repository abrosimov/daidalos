---
note_id: "20261126100000030"
created: 2026-11-26
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00030"
implements:
  - "[[REQ-00039-the-manifest-schema-names-its-revision-and-a-reader-judges-unknown-keys-by-it]]"
  - "[[REQ-00017-validate-a-model-directory]]"
  - "[[REQ-00020-write-the-record-of-a-run]]"
verifies:
  - "[[SC-00051-a-misspelt-key-in-a-manifest-of-the-readers-revision-is-refused-with-a-hint]]"
  - "[[SC-00052-a-manifest-of-the-readers-revision-that-declares-a-counterexample-policy-is-refused]]"
depends_on:
  - "[[WS-00028-spike-the-libraries-and-tools-under-the-model-directory-layout]]"
  - "[[WS-00029-the-reset-of-the-model-schema-and-the-evidence-fields]]"
agent: "software-engineer-go"
related:
  - "[[D-074-the-manifest-reader-refuses-an-enum-number-and-a-null-and-finds-unknown-keys-in-the-syntax-tree]]"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# WS-00030 — Reading daidalos.jsonc under the revision rules

## Outcome

The manifest of a unit is `daidalos.jsonc`, a JWCC file whose comments survive every change. It is
read by standardising it with hujson and reading the result with the
protobuf JSON reader into the generated type, and it must be laid out as
hujson's formatter lays it out. The schema and revision rules decide what an
unknown key or value means:

| Situation | Result |
| --- | --- |
| `schema` absent, or not a package this reader knows (another package, or `daidalos.model` with another major) | refused: one finding, nothing else read |
| `revision` absent, zero or not a whole number | refused: one finding |
| unknown key, manifest `revision` greater than the reader's | warning at the key's line and column, with the nearest known key of that message as a suggestion; the key is ignored and the rest is read |
| unknown key, manifest `revision` the reader knows (equal or lower) | finding at the key's line and column, with the suggestion |
| key spelt as the proto field name (`deadlock_reason`) instead of its JSON name | finding naming the lowerCamelCase spelling |
| unknown enum name in a known field, any revision | finding at the value's line and column, naming the admissible values |
| duplicate key in one object | finding at the second occurrence |
| file not laid out by hujson's formatter | finding naming the first line that differs |

Warnings, the manifest's revision, the reader's revision and the ignored
keys are part of the result of every read: `validate`, `list` and `check`
print each warning, which does not change the exit status, and a judged run
writes all four into its record. No daidalos command rewrites a manifest
whose revision is greater than the reader's.

## Scope

In:

- `internal/validation` (the manifest reader that replaces the text-format
  reader, the header and layout findings it replaces, the enum check over the
  new reader)
- `internal/judging` (the record's new reading fields)
- `go.mod` and `go.sum` (the hujson module)
- `internal/jsonform` only if the stable layout needs to write the reading
  fields
- the manifest samples of `internal/validation/testdata`, converted to
  `daidalos.jsonc`

Out:

- where a manifest is found and what is derived from the unit
  ([[WS-00031-unit-discovery-the-layout-rules-and-the-derived-facts]])
- anchors in comments ([[WS-00032-reference-checks-and-anchor-placement]])
- `registry.txtpb` and converter vector files, which stay text-format and
  JSON as today

## Done when

1. Given a manifest with a comment at the top, a comment directly above a
   check, trailing commas and the formatter's layout, when `validate` runs,
   then it reports no finding about the manifest.
2. Given the same manifest re-indented by hand, when `validate` runs, then
   it reports one finding at the first differing line, and none after it
   about the layout.
3. Given `"schema": "daidalos.model.v1"`, or `"schema"` absent, when
   `validate` runs, then it exits 67 with one finding about the schema and no
   other finding.
4. Given `"revision": 0` or no `revision`, when `validate` runs, then it
   exits 67 with a finding about the revision.
5. Given a manifest of the reader's revision with the key `"expected"` inside
   a check, when `validate` runs, then it exits 67 with a finding at that
   key's line and column suggesting `expect` (SC-00051).
6. Given the same key in a manifest whose revision is one above the
   reader's, when `validate` runs on an otherwise valid unit, then it exits
   0, prints a warning with the key's line and column and the suggestion
   `expect`, and a judged run's record lists the key as ignored, the warning,
   and both revisions.
7. Given `"tool": "TOOL_TLAC"` in a manifest of any revision, when `validate`
   runs, then it exits 67 with a finding at the value naming the admissible
   tools.
8. Given `"deadlock_reason"` in a check, when `validate` runs, then it exits
   67 with a finding that names `deadlockReason`.
9. Given a manifest with a counterexample policy field, when `validate` runs,
   then it is refused as carrying an unknown key (SC-00052).
10. Given a unit whose manifest revision is above the reader's, when `check
    '*' --update-kept` runs, then the manifest's bytes are unchanged.

## Notes for the executor

- Binding: D-069 to D-073, being written alongside this plan.
  [[D-059-validate-exits-67-reports-one-finding-per-line-and-names-rules-by-r-number-or-invariant]]
  keeps the report's form; the reading findings keep rule R1.
- Standardising replaces comments and trailing commas with spaces, so a
  position in the standardised text is the author's line and column, subject
  to result P2 of [[WS-00028-spike-the-libraries-and-tools-under-the-model-directory-layout]].
- With unknown fields discarded the protobuf JSON reader also drops unknown
  enum names, so the warning case cannot simply discard: unknown keys and
  values have to be found against the schema's descriptors, which also gives
  each a position. P3 confirms this.
- The suggestion is the closest known key of the same message; the brief
  calls it "did-you-mean". A key with no close match gets no suggestion.
- Unit tests by the unit-test-writer cover each row of the table; rows 3 to
  9 need no image.

## Evidence

- `internal/validation/manifest.go` (text-format reader, header, layout and
  enum findings), branch `model_directory_layout`, read on 2026-11-26.
