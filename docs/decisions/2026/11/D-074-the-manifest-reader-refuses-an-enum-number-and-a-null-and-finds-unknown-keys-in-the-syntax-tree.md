---
note_id: "20261127100000074"
created: 2026-11-27
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-074"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# D-074: The manifest reader refuses an enum number and a null, and finds unknown keys in the syntax tree

## Decision

- The reader of `daidalos.jsonc` of
  [[WS-00030-reading-daidalos-jsonc-under-the-revision-rules]] admits an
  enum field's value only as one of the enum's names, written as a JSON
  string. A number in an enum field, whether or not the enum has a value of
  that number, is a finding at the value's line and column naming the
  admissible names, at every revision.
- `null` is admitted for no key. A key whose value is `null` is a finding
  at the value's line and column; a key is omitted to leave its field
  unset.
- The reader finds unknown keys, snake_case spellings, enum numbers and
  `null` values by walking hujson's syntax tree against the descriptor of
  the generated type before the protobuf JSON reader runs, and runs that
  reader with unknown fields refused. It never sets the reader's option to
  discard unknown fields: with it, an unknown enum name in a known field
  is dropped without an error, which would read a misspelt tool or outcome
  as an unset one.
- A key the walk judged a warning (an unknown key of a newer revision) is
  removed from the standardised text before that reader runs, so that the
  warning stays a warning.

## Rationale

[[D-072-the-manifest-declares-only-what-the-files-cannot-tell-and-unknown-keys-are-judged-by-revision]]
makes an unknown enum name an error at every revision because a misspelt
value would silently weaken a check. The spike
[[WS-00028-spike-the-libraries-and-tools-under-the-model-directory-layout]]
showed that the pinned protobuf JSON reader lets the same weakening in by
two other doors: a number for an enum, which it accepts even when no value
has it, and `null`, which it reads as an absent field. A manifest is
written by people and read by reviewers; a check reading
`"tool": 3` or `"expect": null` says less than it seems to, so the reader
holds it to the names. Rivals considered: accepting known numbers and
refusing unknown ones (keeps a spelling no reviewer can read at a glance);
leaving it to validation after reading (an unknown number reaches the
generated type as an unnamed value and `null` leaves no trace to validate).
What would overturn it: an owner's wish to let generated manifests use
numbers, which nothing in the brief asks for.

## Consequences

- WS-00030's table gains two rows — an enum value given as a number, and a
  `null` value — each a finding at the value's position at every revision.
- WS-00030's reader is a walk over hujson's tree plus a strict protobuf
  JSON read; the second never discards unknown fields.
- The same rule applies to every JWCC file daidalos reads under
  [[D-069-every-format-is-declared-in-protobuf-and-a-file-whose-comments-must-survive-is-jwcc]].
- Nothing changes in the schema of
  [[WS-00029-the-reset-of-the-model-schema-and-the-evidence-fields]].

## Evidence

- The probe `spikes/ws-00028/probe/main.go` and its output
  `spikes/ws-00028/probe/output.txt`, run on 2026-11-27 against
  `google.golang.org/protobuf` `v1.36.13-0.20261016172727-e9ee2a76ab8e` and
  the generated `daidalos.model.v0` of commit `7572546`:
  `{"status":7}` read with no error as status 7; `{"status":1}` as
  `MODEL_STATUS_ACTIVE`; `{"model":null,"check":[{"expect":null}]}` with no
  error as an absent model and an absent `expect`; with `DiscardUnknown`,
  `{"model":"M","status":"MODEL_STATUS_NOPE"}` with no error and status
  unset; without it, the same unknown name refused at `(line 1:11)`.
- `spikes/ws-00028/README.md`, the spike's recorded result (P3).
