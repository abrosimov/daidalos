---
note_id: "20261126100000033"
created: 2026-11-26
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00033"
implements:
  - "[[REQ-00017-validate-a-model-directory]]"
  - "[[REQ-00018-list-the-declared-checks]]"
  - "[[REQ-00019-run-declared-checks-and-judge-their-outcomes]]"
  - "[[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]]"
verifies:
  - "[[SC-00009-files-a-run-creates-belong-to-the-caller-on-linux]]"
  - "[[SC-00024-a-pattern-lists-only-the-checks-it-matches]]"
  - "[[SC-00034-two-judged-runs-of-the-template-give-identical-records]]"
depends_on:
  - "[[WS-00028-spike-the-libraries-and-tools-under-the-model-directory-layout]]"
  - "[[WS-00031-unit-discovery-the-layout-rules-and-the-derived-facts]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# WS-00033 — Units in the commands and the scratch directory

## Outcome

`validate`, `list` and `check` work from the repository root on the units
discovery finds, or on the unit directories given; every tool's implicit
output and every judged run's files lie under the unit's `.daidalos/`, which
replaces `.build/`.

| Command | With no directory | With directories | Output |
| --- | --- | --- | --- |
| `validate [<dir>...]` | every discovered unit | those units | findings and warnings of all units, paths relative to the working directory; exit 67 when any unit has a finding |
| `list [<pattern>...] [--dir <dir>]...` | every discovered unit | those units | one block per unit, headed by its path and status; `--json` requires exactly one unit, otherwise exit 64 |
| `check <pattern>... [--dir <dir>]...` | every discovered unit | those units | the patterns select checks in every unit; a pattern that selects no check in any unit exits 69 and nothing runs; each unit's record is `<unit>/.daidalos/run-record.json`; `--record` requires exactly one unit, otherwise exit 64; exit 69 when any unit's run fails |
| pass-through verifiers | — | — | scratch under `.daidalos/` of the working directory, or outside a read-only mount as today |

In a judged run the snapshot is `<unit>/.daidalos/snapshot/`, mirroring the
mount so that `dependsOn` keeps its relative paths; each tool runs in the
snapshot's copy of the unit; TLC's states, Apalache's output, tlapm's cache,
every home and temporary directory lie under `<unit>/.daidalos/`. Validation's
SANY parses write there too. Every file a command creates belongs to the
owner of the working directory.

## Scope

In:

- `cmd/daidalos` (arguments, defaults, help texts, the summary of several
  units, the record path)
- `internal/execution` (the scratch directory's name and its root per unit;
  the exit code table's wording, which names the manifest)
- `internal/judging` (snapshot, check directories, record path)
- `internal/listing` (several units)
- `internal/toolsreport` (the text naming the scratch directory)
- `cmd/smoke` (the paths it treats as scratch)

Out:

- the template command's default directory and `init`
  ([[WS-00035-the-init-command-and-the-templates-default-directory]])
- counterexample and scenario files ([[WS-00034-approved-and-unreviewed-counterexamples-and-scenarios]])
- the docker-run alias, which the owner will discuss later

## Done when

1. Given a repository with `tla/Counter/` (the template) and
   `tla/area/Other/`, when `validate` runs at the root, then both are
   validated and a finding in `Other` is printed as
   `tla/area/Other/daidalos.jsonc:<line>:<column>: …`.
2. Given the same repository, when `check '*'` runs at the root, then every
   check of both units runs, each unit's record is under its `.daidalos/`,
   and the summary names both records.
3. Given a pattern that matches checks of `Counter` only, when `check` runs,
   then `Other` runs nothing and writes no record, and the run exits as
   `Counter`'s does.
4. Given two units, when `check '*' --record out.json` or `list --json` runs
   without a directory, then it exits 64 and nothing runs.
5. Given `check '*' --dir tla/Counter`, then only `Counter` runs.
6. After a judged run of the template, every file created or changed lies
   under `tla/Counter/.daidalos/`, except files the counterexample rules
   write on purpose, and no `.build/`, `states/`, `_apalache-out/` or
   `.tlacache/` exists anywhere in the repository.
7. Given a read-only mount, when a pass-through parse and a TLC check run,
   then they succeed with the scratch directory outside the mount.
8. Given a root caller and a working directory another user owns, then every
   file under `.daidalos/` belongs to that user (SC-00009).
9. Two judged runs of the template from the root give byte-identical records
   (SC-00034).

## Notes for the executor

- Binding: D-069 to D-073, being written alongside this plan, and
  [[D-040-a-judged-run-starts-only-on-a-valid-model-and-runs-on-a-snapshot]],
  [[D-060-the-mount-is-the-highest-directory-on-the-working-directorys-file-system-and-anchors-are-checked-wherever-they-appear]],
  [[D-061-a-refused-template-copy-exits-68-and-a-check-pattern-is-an-id-with-star-wildcards]].
- The scratch root changes from the working directory to the unit: today the
  runner places it under its working directory, which is now the repository
  root. Results P4 and P7 of
  [[WS-00028-spike-the-libraries-and-tools-under-the-model-directory-layout]]
  say whether each tool runs unchanged from the new places.
- The choices in the table above that go beyond the owner's decisions —
  `--dir` on `list` and `check` (their positional arguments are patterns),
  `--json` and `--record` limited to one unit, one record per unit — are this
  plan's; they keep every existing message and exit code.
- Unit tests by the unit-test-writer; rows 2, 6, 7, 8 and 9 need the image
  ([[WS-00038-image-tests-for-the-on-disk-format]]).

## Evidence

- `cmd/daidalos/main.go`, `validate.go`, `check.go`,
  `internal/execution/run.go` (`ScratchDir`, `prepareScratch`),
  `internal/judging/run.go`, `snapshot.go`, `cmd/smoke/tree.go`, branch
  `model_directory_layout`, read on 2026-11-26.
