---
note_id: 20261022215007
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
fpf_patterns:  - "C.22.2"
  - "SYSE.31"
---
# Migration of apme and nomos

This note settles how each repository moves onto daidalos and what counts
as done. The owner's criterion is **Agreed**: each repository's gate reports
the same results as today, check for check. Everything below is a
**Proposal** of the route.

## The comparison that decides

Migration is judged by one artefact per repository: a comparison table with
one row per check as the repository's runner names it today, the outcome
that runner reported at a named commit, the outcome daidalos reported at the
same commit from the same pinned tools, and whether they agree. For apme the
rows are the 179 checks of `catalogue.txtpb` and the columns include the
violated property, the state counts and the depth that `results.json`
carries, so that agreement is not only pass or fail. For nomos the rows are
the eighteen lanes of the four manifests, with the exact TLC message the
scripts grep for on the eight expected-violation lanes and the translation
check as one more row. The comparison is produced by a daidalos command
that reads both runners' outputs, so that it is reproducible and lands in
the repository as the evidence of the migration decision.

## apme

apme's card PC-00012 already states the route from its side; this note
agrees with it and adds what daidalos must do first.

1. daidalos restates `catalogue.txtpb` in the manifest schema. Every base,
   check, kind, expectation, construct, cover handle, timeout, worker and
   Apalache option table maps to a field of the standard; the restatement
   is produced by a converter command, not by hand, so that the 179 checks
   are provably the same. The 34 kept packages are kept as they are,
   compared byte for byte, until the owner answers OQ-00032 in apme
   ([[counterexamples]]).
2. apme's gate runs through daidalos from the image and from the package on
   the same commit, and the comparison table shows 179 agreements.
3. apme's CI calls daidalos in both tiers, `cmd/tlam`, `internal/tlamodels`
   and `proto/apme/tlamodels/v1/` are removed, and a decision in apme
   supersedes D-00062.

What daidalos must carry before step 2 can pass: the `-fp 7`, one-worker,
`-cleanup`, `-metadir` and private `java.io.tmpdir` discipline of apme's TLC
adapter, because the state counts and the traces apme compares are
reproducible only under it; the snapshot copy of the modules before a run;
the exit-code vocabulary 1, 2, 3; `--update-packages` as the only writer of
a package. These are not features to improve on in the first release; they
are the comparison's preconditions.

## nomos

1. daidalos restates the four `manifest.txtpb` files in the manifest
   schema: model status held or active, the assurance relations with their
   claim references carried through as data, the variants as checks, with
   `expected_violation` becoming a check that must be violated and `checks`
   becoming the declared invariants and properties the configuration
   actually names ([[a-check-that-passes-for-the-wrong-reason]]). The
   PlusCal translation check becomes the standard's translation-currency
   check, byte for byte as today.
2. nomos's gate runs through daidalos on the same commit with the pinned
   `v1.8.0` build (sha256 and calver as `tla2tools.env` records), and the
   comparison shows eighteen agreements plus the translation row.
3. nomos's `Taskfile.yml` and `tla-check.yml` call daidalos;
   `tla/scripts/` and `tla2tools.env` are removed; the validation that
   `validate-models.sh` performs on held and active models (at least one
   VERIFIES on active, none on held, attestation only on active) stays in
   nomos as a nomos rule expressed over the manifest, because it is Nomos
   policy and not TLA+ practice.

What daidalos must carry before step 2: the exact-message confirmation of a
violated property (TLC's `Invariant X is violated.` and `Temporal property
X was violated.`), the canonical text-format round trip of a manifest, and
the rolling-asset pin by digest and calver.

## What moves and what stays

Moves to daidalos: the runners, the pins, the expected-outcome judgement,
the counterexample comparison, the translation check, the CI job shapes.
Stays in each repository: the models, the manifests, the claims the checks
are evidence of, the code anchors from checks to notes, and any rule about
which claims a model may verify.

## Evidence

- apme `docs/problem-cards/PC-00012/apme-runs-its-model-with-its-own-runner-while-daidalos-is-the-shared-tool.md`
  at `32563c1`: the acceptance probe and the default resolution path.
- apme `internal/tlamodels/tlc/tlc.go` lines 177–229 and
  `internal/tlamodels/check/results.go` at `32563c1`: the reproducibility
  flags and the fields `results.json` carries.
- nomos `tla/scripts/run-models.sh` lines 78–110 and
  `tla/scripts/validate-models.sh` lines 65–69 and 209–291 at `73ce4f8`:
  the exact-message check, the round trip and the held/active rules.
