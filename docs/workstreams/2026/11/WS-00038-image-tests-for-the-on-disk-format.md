---
note_id: "20261126100000038"
created: 2026-11-26
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00038"
implements:
  - "[[REQ-00017-validate-a-model-directory]]"
  - "[[REQ-00019-run-declared-checks-and-judge-their-outcomes]]"
  - "[[REQ-00023-ship-a-template-model-directory]]"
  - "[[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]]"
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
verifies:
  - "[[SC-00009-files-a-run-creates-belong-to-the-caller-on-linux]]"
  - "[[SC-00051-a-misspelt-key-in-a-manifest-of-the-readers-revision-is-refused-with-a-hint]]"
  - "[[SC-00026-the-image-copies-the-template-into-an-empty-directory]]"
  - "[[SC-00027-the-template-validates-with-no-finding]]"
  - "[[SC-00034-two-judged-runs-of-the-template-give-identical-records]]"
  - "[[SC-00036-a-lengthened-trace-fails-against-its-kept-counterexample]]"
  - "[[SC-00037-an-unexpected-violation-leaves-an-orphan-that-blocks-the-next-run]]"
  - "[[SC-00038-a-witness-without-a-kept-counterexample-fails]]"
depends_on:
  - "[[WS-00037-the-templates-approved-files-and-the-documents]]"
agent: "unit-test-writer"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# WS-00038 — Image tests for the on-disk format

## Outcome

The image tests (`go test -tags image`, run by `task image:test`, which
needs Docker) cover the new format end to end, and every existing image test
that names the old layout reads the new one.

What the image tests must cover, each a test against the built image:

| # | Behaviour | From |
| --- | --- | --- |
| I1 | `template` into an empty directory writes the template at `tla/Counter/`; `validate` and `check '*'` at the root exit 0; two runs give byte-identical records | [[WS-00035-the-init-command-and-the-templates-default-directory]], [[WS-00037-the-templates-approved-files-and-the-documents]] |
| I2 | `init Foo` then `validate` and `check '*'` exit 0; a second `init Foo` exits 68 and changes nothing; `.gitignore` holds `.daidalos/` once | [[WS-00035-the-init-command-and-the-templates-default-directory]] |
| I3 | Every tool of the template's checks (SANY, PlusCal, TLC exhaustive and simulate, Apalache typecheck, check and test, tlapm) runs from the snapshot under `tla/Counter/.daidalos/` with the mount at the repository root, and after the run nothing changed outside `tla/Counter/.daidalos/` | [[WS-00033-units-in-the-commands-and-the-scratch-directory]] |
| I4 | On a read-only mount, a pass-through parse and model check run with scratch outside the mount | [[WS-00033-units-in-the-commands-and-the-scratch-directory]] |
| I5 | Started as root on a directory another user owns, every file under `.daidalos/`, `approved/`, `unreviewed/` and every file `init` writes belongs to that user | [[WS-00033-units-in-the-commands-and-the-scratch-directory]], [[WS-00035-the-init-command-and-the-templates-default-directory]] |
| I6 | A lengthened trace fails against its approved counter-example; a witness with no approved files fails and `--update-kept` writes the counter-example and the scenario; a hand-edited scenario fails | [[WS-00034-approved-and-unreviewed-counterexamples-and-scenarios]] |
| I7 | An unexpected violation writes `unreviewed/<id>.counter-example.json` and the next `check` exits 67; changing the check to KIND_FINDING and `check <id> --update-kept` moves it to `approved/`; deleting it after repairing the model lets the run pass | [[WS-00034-approved-and-unreviewed-counterexamples-and-scenarios]] |
| I8 | Two units, `tla/A/` and `tla/area/B/`: `check '*'` at the root runs both and writes one record under each `.daidalos/`; a pattern matching only `A` runs nothing of `B` | [[WS-00033-units-in-the-commands-and-the-scratch-directory]] |
| I9 | A misspelt key exits 67 at the reader's revision and 0 with a warning at a newer revision, and the record of the newer one lists the ignored key and both revisions | [[WS-00030-reading-daidalos-jsonc-under-the-revision-rules]] |
| I10 | An Apalache check on a module that has a `<Module>.cfg` beside it behaves as result P5 decided | [[WS-00028-spike-the-libraries-and-tools-under-the-model-directory-layout]], [[WS-00031-unit-discovery-the-layout-rules-and-the-derived-facts]] |

## Scope

In:

- every file under `internal/imagetest/`, its `testdata` included: the
  existing tests that name `manifest.txtpb`, `counterexamples/`, `.build/`
  or the old template file names, and the new tests I1 to I10

Out:

- production code: a test that fails for a reason in production code is
  reported to the engineer of the stream named in the table
- the release smoke suite, changed in
  [[WS-00035-the-init-command-and-the-templates-default-directory]]

## Done when

1. `task image:test` passes on `linux/amd64` with I1 to I10 among its tests.
2. No image test names `manifest.txtpb`, `counterexamples/`, `.build/`,
   `ApaCounterMin` or an underscore configuration name of the old template.
3. Each test that changed keeps its scenario anchor, pointing at the same
   scenario note.

## Notes for the executor

- Binding: D-069 to D-073, being written alongside this plan.
- The unit tests of each stream are written with that stream; this stream
  owns only the tests behind the `image` build tag.

## Evidence

- `internal/imagetest/*_test.go` (tests naming `manifest.txtpb`,
  `counterexamples/` and `.build/`), `Taskfile.yml` task `image:test`,
  branch `model_directory_layout`, read on 2026-11-26.
