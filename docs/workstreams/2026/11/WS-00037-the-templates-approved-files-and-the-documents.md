---
note_id: "20261126100000037"
created: 2026-11-26
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00037"
implements:
  - "[[REQ-00023-ship-a-template-model-directory]]"
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
verifies:
  - "[[SC-00027-the-template-validates-with-no-finding]]"
  - "[[SC-00034-two-judged-runs-of-the-template-give-identical-records]]"
depends_on:
  - "[[WS-00032-reference-checks-and-anchor-placement]]"
  - "[[WS-00034-approved-and-unreviewed-counterexamples-and-scenarios]]"
  - "[[WS-00035-the-init-command-and-the-templates-default-directory]]"
  - "[[WS-00036-the-template-recast-to-the-new-layout]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# WS-00037 — The template's approved files and the documents

## Outcome

The recast template carries the approved files the tool wrote, validates and
passes every check in the new image, and the repository's documents describe
the new layout.

## Scope

In:

- `template/approved/counter.mutex.no-lock.counter-example.json`,
  `template/approved/counter.done.reachable.counter-example.json`,
  `template/approved/counter.apalache.mutex.no-lock.counter-example.json` and
  `template/approved/counter.done.reachable.scenario.json`, written by
  `check '*' --update-kept` in the image on a copy of the template at
  `tla/Counter/`, then committed
- `README.md` at the repository root, the READMEs under `proto/` and
  `cmd/smoke` comments that describe the manifest, the reserved directories
  or the scratch directory
- `internal/imagetest/testdata` model directories converted to units, as far
  as the Go code of this work needs them (the tests themselves are
  [[WS-00038-image-tests-for-the-on-disk-format]])

Out:

- vault notes: requirements, invariants and the product specification that
  name `manifest.txtpb`, `counterexamples/` or `.build/` are the technical
  product manager's successors

## Done when

1. `template/approved/` holds exactly the four files above, each laid out in
   the stable protobuf JSON layout, and the scenario's digest is that of
   `counter.done.reachable.counter-example.json`.
2. In the image, `template` into an empty repository, then `validate` and
   `check '*'` at its root, exit 0 (SC-00027).
3. Two judged runs of that copy give byte-identical records (SC-00034).
4. `task smoke` on `linux/amd64` passes with its budget, the template at
   `tla/Counter/`.
5. No document of the repository outside `docs/` names `manifest.txtpb`,
   `counterexamples/` or `.build/` as current.

## Notes for the executor

- Binding: D-069 to D-073, being written alongside this plan, and
  [[D-071-evidence-is-kept-by-approval-state-in-approved-and-unreviewed]]:
  the approved files are the tool's output, never written by hand.
- Rows 2 to 4 need Docker.

## Evidence

- `template/counterexamples/` (three kept files today), `README.md`,
  `Dockerfile` (copies `template/` into the image), branch
  `model_directory_layout`, read on 2026-11-26.
