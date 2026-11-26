---
note_id: "20261126100000034"
created: 2026-11-26
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00034"
implements:
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
  - "[[REQ-00019-run-declared-checks-and-judge-their-outcomes]]"
verifies:
  - "[[SC-00036-a-lengthened-trace-fails-against-its-kept-counterexample]]"
  - "[[SC-00037-an-unexpected-violation-leaves-an-orphan-that-blocks-the-next-run]]"
  - "[[SC-00038-a-witness-without-a-kept-counterexample-fails]]"
  - "[[INV-00032-a-kept-counterexample-is-written-only-by-the-tool-on-request-or-on-an-unexpected-violation]]"
  - "[[INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared]]"
  - "[[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]"
depends_on:
  - "[[WS-00029-the-reset-of-the-model-schema-and-the-evidence-fields]]"
  - "[[WS-00033-units-in-the-commands-and-the-scratch-directory]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# WS-00034 — Approved and unreviewed counterexamples and scenarios

## Outcome

The kept counterexamples move into two directories with the meaning the
owner gave them, and a witness's scenario is kept beside its counterexample.

| File | Written | Compared |
| --- | --- | --- |
| `approved/<id>.counter-example.json` (`Counterexample`, now with `revision` and `native`) | only by `check --update-kept`, for a selected check expecting a violation whose outcome matched | every judged run, structurally, as the kept file is today (Apalache by its regression key only) |
| `approved/<id>.scenario.json` (`Vector`) | together with the approved counter-example, for a check that declares `project`; projected from the approved counter-example, not from the run, and carrying its digest | every judged run: the file equals the projection of the approved counter-example, and its digest is that counter-example's |
| `unreviewed/<id>.counter-example.json` | automatically, when a check expecting a holding outcome is violated | — : its presence is a validation finding (R24), so every later `validate`, `list` and `check` is refused until it is resolved |

An unreviewed file is resolved in one of two ways: the author deletes it
after repairing the model, or the author makes the check an expected
violation of kind FINDING and runs `check --update-kept` selecting it. That
run is the one exception to the refusal: an unreviewed file whose check is
selected and now expects a FINDING does not block it. When the run's
counterexample equals the unreviewed one structurally, the approved files
are written from the run and the unreviewed file is removed — the move.
When it differs, the check fails with the difference and nothing moves.
Apart from the move, the tool deletes nothing; an approved file no check
owns stays and is reported (R24).

The judged run no longer writes a vector under the scratch directory: the
scenario comes from the approved counter-example only.

## Scope

In:

- `internal/judging` (the kept rules, the scenario projection and its
  comparison, the move, the record's comparison fields)
- `internal/validation` (R24 over `approved/` and `unreviewed/`, with the
  one exception for `--update-kept`)
- `cmd/daidalos` (`--update-kept` help text)
- `internal/traceconv` or the readers only as far as `native.sha256` needs
  the bytes of the tool's own trace file

Out:

- the template's approved files, written by the tool in
  [[WS-00037-the-templates-approved-files-and-the-documents]]
- reading `counterexamples/`: the old directory is not migrated (one-time
  reset before 0.1.0)

## Done when

1. Given a contrast whose approved counter-example has one state fewer than
   the run's trace, when `check` runs, then the check fails naming the first
   differing state (SC-00036).
2. Given a witness with `project` and no approved files, when `check` runs,
   then it fails naming the missing counter-example; when `check
   --update-kept` runs, then both `approved/<id>.counter-example.json` and
   `approved/<id>.scenario.json` are written, and a following `check` passes
   (SC-00038).
3. Given an approved scenario edited by hand, or one whose digest is not the
   approved counter-example's, when `check` runs, then the witness fails
   naming the scenario.
4. Given a holding check that is violated, when `check` runs, then it fails,
   `unreviewed/<id>.counter-example.json` is written, nothing is written
   under `approved/`, and the next `check` exits 67 with R24 naming the file
   (SC-00037).
5. Given that unreviewed file and the check changed to expect the violation
   as KIND_FINDING with `notes` naming its problem card, when `check <id>
   --update-kept` runs, then the approved files are written, the unreviewed
   file is gone, and a following `check` passes; when the same run selects a
   different check instead, then it exits 67.
6. Given that unreviewed file deleted and the model repaired, when `check`
   runs, then it passes and no file is written under `unreviewed/`.
7. Given `--update-kept` selecting one check, then no other check's approved
   file changes; no command deletes a file in `approved/`.
8. Every written counter-example carries `revision` and `native` with the
   format of the tool's trace file and the sha256 of its bytes; a TLC check
   run twice gives the same `native.sha256`.

## Notes for the executor

- Binding: D-069 to D-073, being written alongside this plan, and
  [[D-071-evidence-is-kept-by-approval-state-in-approved-and-unreviewed]],
  [[D-057-trace-equality-is-decided-over-a-canonical-form-and-the-evidence-package-takes-its-declared-vocabulary-from-the-manifest]],
  [[D-064-a-vector-unrolls-a-lasso-once-and-converters-are-pinned-by-vector-sets-read-through-a-conformance-package]],
  [[D-065-check-exits-69-when-a-judged-run-fails-and-an-apalache-kept-counterexample-is-compared-by-its-regression-key-only]].
- The comparison logic of today's kept files stays; what changes is where
  the files live, the scenario beside them, and the move.
- "Moves it to approved/" is read as: the approved files come from the
  `--update-kept` run, as every approved write does, and the unreviewed file
  is removed only when that run reproduces it, so the trace the author
  reviewed is the one approved.
- Apalache's `native.sha256` changes between runs of the same inputs
  ([[D-065-check-exits-69-when-a-judged-run-fails-and-an-apalache-kept-counterexample-is-compared-by-its-regression-key-only]]);
  it is recorded and never compared.
- Unit tests by the unit-test-writer; rows 1, 2, 4, 5 and 6 also run in the
  image ([[WS-00038-image-tests-for-the-on-disk-format]]).

## Evidence

- `internal/judging/kept.go` (CompareKept, RewriteKept, RecordUnexpected),
  `internal/judging/vector.go`, `internal/validation/directory.go` (R24),
  branch `model_directory_layout`, read on 2026-11-26.
