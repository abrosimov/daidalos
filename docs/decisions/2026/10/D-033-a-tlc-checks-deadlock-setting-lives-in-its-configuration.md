---
note_id: "20261031180300033"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-033"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-033: A TLC check's deadlock setting lives in its configuration; the manifest holds only the reason

## Decision

- For a TLC check, `CHECK_DEADLOCK` in the configuration is the only place
  deadlock checking is switched; the manifest's `deadlock` field is not
  allowed on a TLC check.
- A TLC check whose configuration says `CHECK_DEADLOCK FALSE` carries
  `deadlock_reason` in the manifest; validation refuses one without it, and
  refuses a reason on a check whose configuration does not switch deadlock
  off.
- For an Apalache check, the manifest's `deadlock` field and reason remain,
  since Apalache reads no configuration file.

## Rationale

[[D-017-a-check-names-a-configuration-file-on-disk]] makes the configuration
the single source of what TLC checks, to remove nomos's `§property` trap. The
deadlock setting is the same kind of fact, and keeping it in two places
recreates the trap: nomos switches deadlock off in 92 of its 106
configurations, with the reason in comments or `assumptions` prose, while
apme renders it from the catalogue as TLC's `-deadlock` flag. Rivals
considered: manifest only, rendered as `-deadlock` (as apme; then the
configuration TLC reads by hand differs from the judged run); both, checked
for agreement (two edits for one change). What would overturn it: a TLC
version without `CHECK_DEADLOCK` in configurations.

## Consequences

- Rule R10 of [[product-specification-model-rules]] and
  [[INV-00025-deadlock-checking-is-off-only-with-a-stated-reason]] read with
  this placement.
- apme's migration writes `CHECK_DEADLOCK FALSE` into the configurations of
  checks with `deadlock: "ignore"` and moves `deadlock_reason` beside them.

## Sources

- nomos `51455e1`: count of `CHECK_DEADLOCK FALSE` over `tla/*/*.cfg`;
  `tla/skeleton/CHECKLIST.md` (`§deadlock`).
- apme `master` `8f3a049`: `catalogue.proto` (`deadlock`, `deadlock_reason`),
  `internal/tlamodels/tlc/tlc.go` (`-deadlock`).
