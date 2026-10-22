---
note_id: 20261022210004
created: 2026-10-22
language: en
type: note
subtype: research-tool
retention: active
framework: fpf-core
pattern_id: "A.19.ECS"
companions:
  - "E.22"
  - "C.16"
  - "E.13"
status: selected
shapes:
  - "[[cost-and-measurement]]"
  - "[[full-gate-stage]]"
  - "[[a-full-gate-costs-more-than-a-runner-can-carry]]"
authorship: agent
assistant: claude
---
# What counts as better for a gate run (A.19.ECS)

**Tool.** `A.19.ECS` constructs the evaluation that says what "better" means
before any improvement loop; `E.22` frames the question; `C.16` makes the
one number interpretable; `E.13` keeps the number a gate and not a target.
Edition: the devbox-setup bundle, `FPF-Spec.md` lines 35149, 112459, 58349,
103130, read 2026-10-22.

## The question (E.22)

Object version: one run of one tier over one directory by one daidalos
release, with named pins, on a named runner, at a named commit of the
directory. What the owner needs to learn: may this tier be placed where
D-00005 places it, and is a change to the runner accepted. A floor
question; no "exceptional" is defined.

## Contrast cases

Admissible: every outcome equals the reference and the run fits the budget.
Below floor: one outcome differs, however fast the run. Outside the kind: a
run on other pins, another release, another commit or another runner; its
row says "basis differs" and no value is read.

## Coordinates

| Coordinate | Scale | Floor | Movement |
| --- | --- | --- | --- |
| outcome agreement, per check against the reference table | nominal: equal, differs, not run | all equal | protected |
| violated property named, per violated check | nominal: named, unnamed | all named | protected |
| kept package agreement, under the directory's policy | nominal: equal, differs, not kept | equal where kept | protected |
| wall time of the tier run | ratio, seconds | at most the budget | lower is preferred only until the floor; past it, no preference |
| time per check | ratio, seconds | none | orientation only, never a target |

Wall time (C.16): the measurand is the elapsed time from the first tool
start to the last tool exit of the run; the method is `profile`'s clock
around each tool process; the conditions are cores, memory, pins, commit,
`--jobs` and `--workers`; the uncertainty is run-to-run variance from JVM
start and garbage collection, so the value is the larger of two runs on
the same basis; the validity window ends when any condition changes. The
budget is the job timeout of the tier's placement on the named runner.

Protected trade-offs: the three nominal coordinates; and the runner's own
simplicity, so that a change that fits the budget by adding a second code
path (a per-conjunct rerun, a long-lived process) is accepted only with
that cost named.

## Status and stop

Floor met: the three nominal coordinates at floor and wall time within
budget, on two runs. Stop there. Reopen when pins, release, runner, commit
or budget change: that is a new basis, and results across bases are not
compared without a change account naming what changed.

## Proxy alignment (E.13)

Intended value: the full tier runs where D-00005 places it with nothing
weakened (D-00006). Proxy: wall time. Proxy use: gate. Blocked overread:
"faster is better" past the budget, and "a change that saved time is
justified". What can get worse while the proxy improves: an outcome, a
named conjunct, a reproducible trace, the runner's simplicity.

## Anti-patterns this blocks

An improvement threshold on seconds; a comparison across bases; per-check
time as a target; a faster run with one differing outcome counted as
progress.
