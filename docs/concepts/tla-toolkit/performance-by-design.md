---
note_id: 20261022215004
created: 2026-10-22
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[tla-toolkit]]"
status: wip
authorship: agent
assistant: claude
source_refs: []
fpf_patterns:
  - "C.11"
  - "SYSE.31"
---
# Performance by design

This note settles how daidalos is built to beat apme's measurement, as a
**Proposal** whose decision note is
[[one-apalache-run-per-induction-step-and-a-reused-jvm]]. The card is
[[a-full-gate-costs-more-than-a-runner-can-carry]].

## The case to beat

apme, `tlam verify --jobs 2 --results` at `51659a3` on four cores and
15 GB:

| Part | Seconds | Share |
| --- | --- | --- |
| all 179 checks | 9,400 | wall time about 82 minutes |
| the 17 `kernel.L.step.*` Apalache runs | 7,400 | 79 % |
| of which `kernel.L.step.FailedIsOver` | 2,263 | |
| `admission.Q1.retries`, TLC, 11,335 states | 954 | 10 % |
| the other 160 checks | 1,000 | 11 % |

The 17 runs each start a JVM, encode the same `IndInit` over powersets of
24 and 18 records, and prove one conjunct, because `tlam` cannot tell which
of several `--inv` conjuncts Apalache reports as violated.

## Four measures

1. **One Apalache run per induction step.** A check in mode `induction
   step` names every conjunct; the tool runs `apalache-mc check
   --init=IndInit --next=Next --inv=A,B,C,... --length=1` once. On exit 0
   the step holds. On exit 12 the tool runs the conjuncts again one by one,
   in the order the manifest lists them, until the first violation, and
   records that conjunct as `violated`; the second pass costs only what a
   failure costs today. The violated conjunct is named only on failure, as
   the owner asked. The expected saving on apme's gate is the difference
   between seventeen encodings of `IndInit` and one; the stage measures it
   rather than promising a number.
2. **A reused JVM, measured before adopted.** Apalache's server mode
   exists in two forms: the gRPC `Checker` (Shai, `TransEX`), whose README
   says breaking changes still go into the same package, and the JSON-RPC
   `Explorer`, marked work in progress and local-only; RFC-010 names
   avoiding repeated JVM start-up as a goal. The CLI itself runs one command
   per JVM. The tool therefore has a `jvm` setting per directory: `per-check`
   (the default; one JVM per check, warm classpath, what every runner does
   today) and `server` (one Apalache server per run, checks sent over
   gRPC). Stage 04 measures both on apme's gate and the decision records
   the numbers; `server` becomes the default only if it is both faster and
   gives the same 179 outcomes.
3. **Profiling commands.** `profile` runs selected checks with wall time
   per check and, for Apalache, `--profiling` (`profile-rules.txt`) and
   `--smtprof` (`profile.csv`, incremental mode only); for TLC the
   `-coverage` report and the state statistics of `-tool` output. The
   output is a run record with timing, which the ordinary run record omits
   so that two runs of one commit compare equal, as apme's `results.json`
   does.
4. **Parallelism that fits two cores.** Jobs default to half the cores, as
   apme's runner does, because TLC runs its own garbage-collector and SANY
   threads; a kept kind runs with one worker, as apme requires for
   reproducible traces; Apalache's default heap is 4 GB, so on an 8 GB
   runner one Apalache check runs at a time and TLC checks fill the other
   job; the scheduler orders long checks first, as `tlaplus/Examples` sorts
   its small models, using the recorded runtime when the manifest has one.
   The hosted runner for a public repository has four cores and 16 GB; the
   design assumes two and eight, the owner's floor.

## What stays apme's

The size of `IndInit`, the reformulation of `FailedIsOver` and the liveness
cost of `admission.Q1.retries` are model work and stay in apme's PC-00011,
as apme's PC-00012 divides it.

## Evidence

- apme `docs/problem-cards/PC-00011/the-gate-takes-eighty-minutes-and-ci-runs-it-twice-per-commit.md`
  and `internal/tlamodels/apalache/apalache.go` lines 60–68 at `32563c1`.
- `apalache-mc/apalache`: `docs/src/apalache/running.md`,
  `docs/src/apalache/profiling.md`, `docs/src/adr/010rfc-transition-explorer.md`,
  `shai/` README, `json-rpc/README.md`, `CHANGES.md`, fetched 2026-10-22.
- `tlaplus/Examples` `.github/scripts/check_small_models.py` (longest
  first, 120 s for Apalache "since Apalache needs time for JVM and solver
  startup"), fetched 2026-10-22.
- GitHub-hosted runner sizes, `github/docs`
  `data/reusables/actions/supported-github-runners.md`, fetched
  2026-10-22.
