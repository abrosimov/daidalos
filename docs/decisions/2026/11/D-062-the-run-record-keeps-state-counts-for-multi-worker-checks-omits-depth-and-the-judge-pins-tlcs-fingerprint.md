---
note_id: "20261119130000062"
created: 2026-11-19
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-062"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-062: The run record keeps state counts for multi-worker checks, omits depth, and the judge pins TLC's fingerprint

## Decision

- The spike [[WS-00021-spike-state-counts-under-several-tlc-workers]] is
  recorded. On the template's two instances, 72 multi-worker runs of a
  holding TLC check reported the same `states generated`, `distinct
  states` and `depth` every time; on a stress model whose states are
  reachable by paths of different lengths (`spikes/ws-00021/Grid.tla`),
  eight workers reported five different depths in ten runs, every one
  above the true depth, while the generated and distinct counts never
  changed. TLC's own help warns that the reported depth may differ across
  runs with several workers. Risk R7 of [[domain-model]] names the wrong
  field: `states_generated` is stable under breadth-first search with any
  number of workers, `depth` is not.
- Therefore the `RunRecord` of
  [[WS-00018-the-check-command-and-the-run-record]] keeps
  `states_generated` and `distinct_states` for every exhaustive TLC check,
  and records `depth` only when the check ran with one worker. For a
  simulation that finds a violation, no state counts are recorded, since
  they varied between one-worker runs.
- The judge passes a fixed fingerprint polynomial (`-fp`) and a fixed
  `-seed` to every TLC run, so that the fingerprint function, the
  collision estimate and the banner are the same on every run; the
  manifest's seed remains required for TLC `SIMULATE`
  ([[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]]) and
  takes precedence there.
- The one-worker rule of D-038 for expected violations and simulations
  stands: with four workers, the contrast's trace differed in 11 runs
  (three distinct traces) and the counts varied, and `-fp 1 -seed 1` did
  not make them stable; with one worker, the trace and the counts were the
  same in every run.
- [[SC-00040-a-multi-worker-holding-check-gives-identical-records]] fails as
  stated for a holding check in general, because of `depth`, and passes on
  the template; the entry work of [[stage-03-the-judge]] has its recorded
  result here.

## Rationale

Under breadth-first search every distinct state is expanded exactly once,
so the generated count is the sum of out-degrees of the distinct states
and does not depend on which worker expanded which state; the depth a
worker records for a state does. Omitting a field the tool itself calls
unreliable keeps
[[INV-00018-two-judged-runs-give-byte-identical-records]] without losing
the counts a reader uses to see that a check was not vacuous. Rivals
considered: omit `states_generated` as R7 proposed (loses a stable field
and keeps an unstable one); force one worker for every check (slows large
holding checks for no gain in the fields that matter). What would overturn
it: a TLC run in which generated or distinct counts differed between
multi-worker runs, which 72 runs did not show.

## Consequences

- WS-00018 implements the record fields as above and adds `-fp` and
  `-seed` to the judged TLC command line; the pass-through defaults of
  [[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]] are
  unchanged.
- The outdegree line TLC prints differs between one and several workers;
  no record field is taken from it.
- A holding simulation with several workers multiplies `num` per worker
  (four workers generated 4000 traces for `num=1000`); the judge runs
  simulations with one worker, as D-038 requires.
- The stress model and the TLC help text of the pinned build are kept
  under `spikes/ws-00021/` as the evidence of this decision.

## Sources

- The executing agent's 96 runs of 2026-11-19 against image
  `sha256:08b25242…` (tla2tools `2026.11.15.002146`, commit `bc1b506`):
  `Counter.cfg` with 4 workers, 16 runs, always 211 generated, 136
  distinct, depth 19; `Counter_sim.cfg` (3 processes, 3 increments) with
  2, 4, 8 and `auto` workers, 30 runs, always 39901 generated, 18512
  distinct, depth 40; `Grid.cfg` with 8 workers, 10 runs, 480801
  generated, 160801 distinct, depths 404 to 408 against 401 with one
  worker; `Counter_nolock.cfg` with 4 workers, 11 runs, three distinct
  five-state traces and generated counts 41 to 49, against one trace and
  17 generated with one worker.
- The TLC help of the pinned build (`spikes/ws-00021/tlc-help.txt`): "When
  using more than one worker, the reported depth might differ across runs.
  For small models, use a single worker."; `-seed` listed for simulation
  only.
