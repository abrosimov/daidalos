---
note_id: 20261022214003
created: 2026-10-22
language: en
type: note
subtype: problem-card
retention: active
aliases:
  - "PC-00003"
status: observed
severity: high
likelihood: medium
entity_of_concern: "[[a-check-run]]"
affects:
  - "[[the-layout-and-manifest-standard]]"
  - "[[every-check-declares-the-outcome-it-must-report]]"
  - "[[the-command-set]]"
fpf_patterns:
  - "C.22.2"
authorship: agent
assistant: claude
---
# PC-00003 — A check that passes for the wrong reason

## Problem

**Signal.** nomos recorded on 2026-09-03 a property that no configuration
named, so its lane passed in silence; its `CHECKLIST.md` keeps the trap,
and its cross-artefact note names the gap as finding F9 and proposes P10,
"a declared check must be a run check", which the gate does not yet
enforce. nomos's manifest `properties` block is reconciled against no
configuration by any script, and three of its configurations omit
properties the variant claims to check. apme's catalogue validator has the
opposite discipline (a `holds` check with nothing to check must keep
deadlock checking; every checked name must be defined in a module) but
Apalache cannot name which of several `--inv` conjuncts failed, so a
batched run reports a violation without saying of what.

**Entity of concern.** [[a-check-run]]: whether the outcome a run reports
is the outcome of the check that was declared, and not of a weaker check
that silently took its place.

**Claim family.** Actual condition, observed in nomos; anticipated for any
tool that batches checks or reads a manifest it does not reconcile with the
files it runs.

**Why not a wish.** Each failure mode is a test the tool can carry: a
property declared and not configured, a configuration file not declared, a
violation reported without the violated property, a check that must be
violated and reports `holds`.

**Acceptance probe.** The tool refuses a manifest whose declared properties
are not what its configurations run, in both directions; every run record
names the violated property or says why it cannot; a check that must be
violated and is not is reported as a deviation with an exit status that
fails the tier; nomos's F9 case and apme's deviation case are fixtures of
the tool's own test suite.

**Honest next use.** Input to [[the-layout-and-manifest-standard]] (what
the validator checks against the files) and [[the-command-set]] (what a
run record carries).

## Signals

- A lane green while its manifest names a property no configuration runs.
- A run record with `violated` empty on a violation.
- A tier green after a check was removed from it.

## Resolution paths

1. **DEFAULT — reconcile before running, record after.** The manifest
   validator compares declared properties, invariants and configurations
   with the modules and files on disk in both directions, as nomos's gate
   does for configurations and apme's for names; the runner judges every
   outcome against the declaration and writes the violated property into
   the run record; a batched Apalache run that fails is re-run per conjunct
   to name the one that failed.
2. **Trust the manifest.** nomos's position today, documented as taking
   `checks` on trust; it is the condition the card names.

## Register

| Date | Observation | Status after |
| --- | --- | --- |
| 2026-10-22 | card opened with the plan | observed |
