---
note_id: "20261130100000080"
created: 2026-11-30
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-080"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "run-record-names-its-source-digests"
  - "write-the-run-records-source-digests"
authorship: agent
---
# D-080: The run record names the digest of every source of its snapshot and of each kept counterexample it read

## Decision

- `daidalos.evidence.v0.RunRecord` gains `source`, a list of
  `SourceFile` (path and sha256), sorted by path and distinct: the manifest,
  with the digest of the bytes validation read and the judge judged, and
  every file of the source snapshot the checks executed on, with the digest
  of the bytes copied into it. The snapshot holds the unit's modules, the
  source dependencies and every configuration a check of the manifest names,
  whether or not the check was selected. Paths are relative to the model
  directory with `/` as separator; a source dependency keeps the `../` path
  the manifest gives it.
- The list belongs to the run, not to a check. Every check executes on the
  same snapshot with all of it on the tool's search path, so a per-check
  list would repeat the run's list once per check. A check's sources are the
  run's `source` and the kept counterexample its comparison read.
- `KeptComparison` gains `kept_file`, a `SourceFile` naming the kept
  counterexample the comparison read and the digest of its bytes. It is set
  whenever the bytes were read: `MATCHED`, and `DIFFERED` including a file
  refused as not written by the tool. It is absent for `MISSING`, where the
  outcome itself states that the file was absent, for `REWRITTEN` and
  `RECORDED`, where the run wrote the file and read none, and for
  `NOT_APPLICABLE`.
- The list is an honest over-approximation of what a tool read: daidalos
  does not know which modules a tool loaded. It names every file the run
  placed where a tool could read it, never a narrower set inferred from the
  modules' text. A module of a registry library comes from the image and is
  covered by the tool's artefact `sha256`, which the record already carries;
  no tool digest is added.
- No `revision` is added to the record. Both fields are additive; an empty
  `source` can only come from a writer older than the field, since every run
  reads its manifest, as `manifest_reading` already reads "absent in a
  record written before the field existed".
- Two runs over identical sources give identical lists: the digests depend
  on the bytes alone and the order is by path.

## Rationale

The consequence of
[[D-079-the-fact-vocabulary-starts-as-a-small-core-v0-and-only-runs-from-ci-or-a-declared-gate-count]]
that a run record must name its sources is met with the smallest additive
change that lets a rule tell a run of the current checkout from a run of an
older one, and it reuses the `SourceFile` message the kept counterexample's
provenance already carries, so `run_source` and `kept_cex_source` of the
vocabulary proposal read one shape.

Rivals considered:

- A list per check of exactly the modules the check's module extends or
  instantiates, from the closure validation computes. Rejected: that closure
  comes from a scan of the modules' text, not a parse, and a reference it
  misses would make a stale run look current, the one error the field exists
  to prevent. Whether the pinned Apalache reads a configuration the check
  does not name is not confirmed either
  ([[D-065-check-exits-69-when-a-judged-run-fails-and-an-apalache-kept-counterexample-is-compared-by-its-regression-key-only]]).
  Over-approximation only makes a run stale too often.
- The run's list repeated in every check. Rejected: under the
  over-approximation every copy is the same, which a reader would have to
  check rather than trust.
- Recording only the kept file's `trace_sha256`, which the comparison
  already carries. Rejected: it names the trace, not the file, says nothing
  of a refused file, and the regression key outside the trace also decides
  the comparison.
- Digesting the manifest from the mount when the snapshot is taken.
  Rejected: the file can change between validation and the snapshot, and the
  digest would then name a manifest the run did not judge. The manifest's
  bytes are carried from validation to the judge instead.

What would overturn it: daidalos learning from SANY which modules a check's
tool loads, which would let a narrower list be added per check beside this
one; or the owner wanting the record of a held model to compare equal to an
active one's, which the manifest's digest now prevents.

## Consequences

- A rule over runs can bind a run to a checkout: a run is current for its
  model only if the set of paths the snapshot would hold now equals the set
  in `source` and every digest equals the file's. Comparing only the digests
  of the listed paths misses a module or configuration added since.
- A run that failed for `MISSING` stays stale for a rule that also checks
  that `counterexamples/<check id>.json` is still absent; the record does
  not list absent files.
- The record of a held model now differs from an active model's in the
  manifest's digest as well as in the status, since the two manifests
  differ; the image test of
  [[INV-00016-held-checks-run-and-are-judged-as-active-ones]] compares them
  with that exception.
- [[REQ-00020-write-the-record-of-a-run]] does not list the sources among
  what a record carries; a successor requirement may state them.
  [[INV-00018-two-judged-runs-give-byte-identical-records]] holds unchanged,
  since the digests depend on the model's content only.
- `validation.ValidManifest` returns the manifest's bytes with the manifest,
  and `judging.Model` carries them; a judged run without them is refused
  before any tool starts.
- Which run counts as an observation, and the rules `run_bound`,
  `run_stale` and `run_current`, are not decided here.

## Evidence

- `proto/daidalos/evidence/v0/run_record.proto` and `provenance.proto` at
  commit `25b1704`: the record carried each tool's artefact sha256 and each
  kept comparison's trace digests, and no source digest; the kept
  counterexample's `provenance.source` listed the snapshot's files with
  their digests, built in `internal/judging/kept.go`.
- `internal/judging/snapshot.go` at the same commit: the snapshot copies
  every `.tla` file of the unit, the source dependencies and every
  configuration a check names, and every tool runs with all of their
  directories on its search path (`internal/judging/command.go`).
- `internal/validation/modules.go` and `tla.go` at the same commit: the
  closure of a module is computed from `EXTENDS` and `INSTANCE` found by
  regular expressions over the text with comments and strings blanked.
- `go test -count=1 ./...` on 2026-11-30 with the change: every package
  passes except `internal/checkpins`, whose test that a read-only directory
  refuses a write fails when run as root, as it does without the change.
  The image tests did not run: no Docker daemon was reachable.
