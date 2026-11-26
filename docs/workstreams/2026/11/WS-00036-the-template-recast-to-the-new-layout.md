---
note_id: "20261126100000036"
created: 2026-11-26
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00036"
implements:
  - "[[REQ-00023-ship-a-template-model-directory]]"
verifies:
  - "[[SC-00012-tlc-finds-the-template-contrast-violation-in-pass-through]]"
  - "[[SC-00013-the-template-specification-holds-under-tlc-in-pass-through]]"
depends_on:
  - "[[WS-00029-the-reset-of-the-model-schema-and-the-evidence-fields]]"
agent: "formal-model-writer"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# WS-00036 — The template recast to the new layout

## Outcome

The template under `template/` is a unit in the new layout, with the same
checks, the same ids and the same results:

| Today | After |
| --- | --- |
| `ApaCounterMin.tla` (module `ApaCounterMin`) | `MCCounter.tla` (module `MCCounter`), a wrapper of `Counter.tla` |
| `Counter_nolock.cfg` | `CounterNoLock.cfg` |
| `Counter_done.cfg` | `CounterDone.cfg` |
| `Counter_sim.cfg` | `CounterSimulation.cfg` |
| `Counter.tla`, `Counter.cfg`, `Counter_proof.tla` | unchanged names; `Counter_proof.tla` is a wrapper |
| `manifest.txtpb` | `daidalos.jsonc` in the lean manifest, laid out by hujson's formatter |
| `counterexamples/*.json` | removed; the tool writes `approved/` in [[WS-00037-the-templates-approved-files-and-the-documents]] |
| README with two headings, `qualification` and `assumptions` in the manifest | README with "What the model is for", "What it does not claim" and "Assumptions", carrying what the qualification and the two assumptions said |

Every comment that names a renamed file or module names the new one.

## Scope

In:

- every file under `template/`: the `.tla` and `.cfg` files, `README.md`,
  `daidalos.jsonc`, and the removal of `manifest.txtpb` and
  `counterexamples/`

Out:

- `approved/` files, which only the tool writes
- Go code and image tests that name the old files (the streams that change
  them)

## Done when

1. `template/` holds exactly `Counter.tla`, `MCCounter.tla`,
   `Counter_proof.tla`, `Counter.cfg`, `CounterNoLock.cfg`, `CounterDone.cfg`,
   `CounterSimulation.cfg`, `daidalos.jsonc` and `README.md`.
2. Every module parses with SANY in pass-through, and the PlusCal translator
   leaves `Counter.tla` byte-identical.
3. TLC in pass-through finds the `MutualExclusion` violation with
   `CounterNoLock.cfg` (SC-00012) and reports no violation with
   `Counter.cfg` (SC-00013).
4. `daidalos.jsonc` declares the same check ids, tools, modes, expected
   outcomes, claims and options as `manifest.txtpb` did, with the renamed
   modules and configurations, `"schema": "daidalos.model.v0"` and the
   reader's revision; it reads with the strict reader of
   [[WS-00030-reading-daidalos-jsonc-under-the-revision-rules]] with no
   unknown key.
5. Every anchor, if any is added, sits where
   [[WS-00032-reference-checks-and-anchor-placement]] allows.

## Notes for the executor

- Binding: D-069 to D-073, being written alongside this plan, and
  [[D-058-the-templates-apalache-checks-run-through-an-entry-module-and-no-apalache-simulate-check-enters-the-template]]
  (the Apalache entry module is the `MC` wrapper now).
- Rows 2 and 3 need the image of today's `master`, which runs pass-through
  verifiers on any directory.
- Validation of the whole unit and its judged run are checked once the tool
  supports the layout, in [[WS-00037-the-templates-approved-files-and-the-documents]].

## Evidence

- `template/` (manifest, modules, configurations, README), branch
  `model_directory_layout`, read on 2026-11-26.
