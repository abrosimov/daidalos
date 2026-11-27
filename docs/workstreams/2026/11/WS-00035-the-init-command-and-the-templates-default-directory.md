---
note_id: "20261126100000035"
created: 2026-11-26
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00035"
implements:
  - "[[REQ-00023-ship-a-template-model-directory]]"
verifies:
  - "[[SC-00026-the-image-copies-the-template-into-an-empty-directory]]"
depends_on:
  - "[[WS-00028-spike-the-libraries-and-tools-under-the-model-directory-layout]]"
  - "[[WS-00033-units-in-the-commands-and-the-scratch-directory]]"
agent: "software-engineer-go"
related:
  - "[[D-075-the-module-daidalos-init-writes-has-one-variable-that-never-changes]]"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# WS-00035 — The init command and the template's default directory

## Outcome

A new command starts an empty model in the standard layout, and the template
lands where discovery finds it.

`daidalos init <Name>`, run from the repository root:

- creates `tla/<Name>/` holding `<Name>.tla` (a module with an empty `Init`
  and `Next`), `<Name>.cfg`, `daidalos.jsonc` declaring a SANY parse check
  and a TLC check that holds, and `README.md` with the headings "What the
  model is for", "What it does not claim" and "Assumptions";
- adds the line `.daidalos/` to the working directory's `.gitignore`,
  creating the file when absent and leaving it unchanged when the line is
  already there;
- prints the files it wrote;
- exits 68 and writes nothing, `.gitignore` included, when `tla/<Name>`
  already exists;
- exits 64 when `<Name>` is not a TLA+ module name.

The model it writes passes `validate` and `check '*'` as it stands.

`daidalos template [<dir>]` keeps its behaviour, with `tla/Counter/` as the
default directory instead of the working directory.

## Scope

In:

- `cmd/daidalos` (the `init` command, the template command's default, the
  help texts)
- `internal/modeltemplate` or a sibling package for the files `init` writes
- `cmd/smoke`, which copies the template and runs it, so that it judges the
  template at `tla/Counter/`

Out:

- the template's contents ([[WS-00036-the-template-recast-to-the-new-layout]])
- any change to an existing `.gitignore` line other than the one added

## Done when

1. Given an empty repository root, when `init Foo` runs, then it prints
   `tla/Foo/Foo.tla`, `tla/Foo/Foo.cfg`, `tla/Foo/daidalos.jsonc`,
   `tla/Foo/README.md` and `.gitignore`, and `.gitignore` holds `.daidalos/`
   once.
2. Given that result, when `validate` and then `check '*'` run at the root,
   then both exit 0.
3. Given `tla/Foo` already present, even empty, when `init Foo` runs, then it
   exits 68 and no file changes, `.gitignore` included.
4. Given a `.gitignore` that already holds `.daidalos/`, when `init Bar`
   runs, then `.gitignore` is byte-identical afterwards.
5. Given `init 9bad` or `init a/b`, then it exits 64 and writes nothing.
6. Given an empty directory, when `template` runs, then the template lies at
   `tla/Counter/`; when `template other/dir` runs, then it lies there; an
   occupied target exits 68 and one outside the mount 64, as today.
7. Every file `init` writes belongs to the working directory's owner.

## Notes for the executor

- Binding: D-069 to D-073, being written alongside this plan, and
  [[D-061-a-refused-template-copy-exits-68-and-a-check-pattern-is-an-id-with-star-wildcards]]
  for exit 68.
- The fresh model is declared `MODEL_STATUS_HELD`: a model nobody has
  reviewed is a candidate, and it carries no `evidences` anchor.
- Result P6 of [[WS-00028-spike-the-libraries-and-tools-under-the-model-directory-layout]]
  says whether TLC accepts a module with no variables and an empty `Next`
  without a deadlock; the generated module and configuration follow that
  result, and row 2 is the check.
- Unit tests by the unit-test-writer; rows 2 and 7 run in the image
  ([[WS-00038-image-tests-for-the-on-disk-format]]).

## Evidence

- `cmd/daidalos/template.go`, `internal/modeltemplate/copy.go`,
  `cmd/smoke/suite.go`, branch `model_directory_layout`, read on
  2026-11-26.
