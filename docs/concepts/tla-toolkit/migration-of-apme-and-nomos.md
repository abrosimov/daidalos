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
fpf_patterns:
  - "C.22.2"
  - "SYSE.31"
---
# Migration of apme and nomos

Criterion (the owner's): each gate reports today's results, check for check.

**The comparison.** One table per repository from `compare`: a row per
check as the old runner names it, old outcome at a named commit, daidalos's
outcome at the same commit and pins, agreement. apme: 179 rows with violated
property, states and depth from `results.json`. nomos: 18 lanes with the
exact TLC message on the eight expected-violation lanes, plus the
translation row. The table is the evidence of the migration decision.

**apme.** `convert apme` restates `catalogue.txtpb` field for field; the 34
packages stay until apme answers OQ-00032. The gate runs from image and
package: 179 agreements. Then CI calls daidalos, `cmd/tlam`,
`internal/tlamodels` and `proto/apme/tlamodels/v1/` go, a decision
supersedes D-00062. Preconditions: apme's TLC flags (`-fp 7`, one worker,
`-cleanup`, `-metadir`, private `java.io.tmpdir`), the snapshot, exit codes
1, 2, 3, `--update-packages` as the only writer.

**nomos.** `convert nomos` restates the four manifests: status, relations
as data, variants as checks, `expected_violation` as a must-violate check,
`checks` as the properties the configuration names; translation stays byte
for byte. The gate runs with the pinned `v1.8.0` build: 18 agreements plus
translation. Then `Taskfile.yml` and `tla-check.yml` call daidalos,
`tla/scripts/` and `tla2tools.env` go; the held and active rules of
`validate-models.sh` stay in nomos as its policy over the manifest.
Preconditions: exact-message confirmation, canonical round trip, digest and
calver pin.

**Moves**: runners, pins, judgement, package comparison, translation check,
CI shapes. **Stays**: models, manifests, claims, code anchors, rules about
which claims a model may verify.

## Evidence

apme PC-00012, `tlc.go` 177–229, `results.go`; nomos `run-models.sh`
78–110, `validate-models.sh` 65–69, 209–291.
