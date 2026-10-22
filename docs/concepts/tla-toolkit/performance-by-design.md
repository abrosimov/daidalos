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

Card [[a-full-gate-costs-more-than-a-runner-can-carry]]; decision
[[one-apalache-run-per-induction-step-and-a-reused-jvm]].

## The case to beat

apme at `51659a3`, `--jobs 2`, four cores, 15 GB:

| Part | Seconds | Share |
| --- | --- | --- |
| 179 checks (about 82 minutes wall) | 9,400 | |
| 17 `kernel.L.step.*` Apalache runs | 7,400 | 79 % |
| `kernel.L.step.FailedIsOver` | 2,263 | |
| `admission.Q1.retries`, TLC, 11,335 states | 954 | 10 % |
| other 160 checks | 1,000 | 11 % |

Each step run starts a JVM and encodes the same `IndInit` (powersets of 24
and 18 records) for one conjunct, because `tlam` cannot tell which `--inv`
conjunct Apalache reports.

## Four measures

1. **One run per step**: `--inv=A,B,C --length=1` once; on exit 12 the
   conjuncts rerun one by one in manifest order until the first violation,
   which the record names.
2. **JVM reuse, measured first**: Apalache's gRPC server still takes
   breaking changes, its JSON-RPC server is work in progress, the CLI is one
   JVM per command. `jvm: per-check` by default, `server` an option; stage
   04 measures both.
3. **Profiling**: `profile` adds wall time, Apalache `--profiling`
   (`profile-rules.txt`) and `--smtprof` (`profile.csv`), TLC `-coverage`
   and `-tool` statistics; ordinary records carry no times.
4. **Two cores**: jobs default to half the cores; kept kinds one worker;
   Apalache's 4 GB heap allows one Apalache check at a time on 8 GB; long
   checks first by recorded runtime. Public repositories get four cores and
   16 GB; the design assumes two and eight.

The induction state, `FailedIsOver` and `admission.Q1.retries` stay in
apme's PC-00011.

## Evidence

apme PC-00011 measurement note, `apalache.go` 60–68; Apalache `running.md`,
`profiling.md`, RFC-010, `shai/` README, `json-rpc/README.md`; Examples
`check_small_models.py`; `github/docs` runner sizes. Fetched 2026-10-22.
