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
  - "[[layout-and-manifest]]"
  - "[[every-check-declares-the-outcome-it-must-report]]"
  - "[[the-command-set]]"
fpf_patterns:
  - "C.22.2"
authorship: agent
assistant: claude
---
# PC-00003 — A check that passes for the wrong reason

## Problem

**Signal.** On 2026-09-03 a nomos lane passed while the property it claimed
was named by no configuration; `CHECKLIST.md` keeps the trap, the
cross-artefact note records it as F9 and proposes P10, "a declared check must
be a run check", not yet enforced. nomos reconciles its `properties` block
against no configuration, and three configurations omit properties their
variant claims. apme validates names and closures, but Apalache cannot say
which of several `--inv` conjuncts failed, so a batched run reports a
violation of nothing named.

**Entity.** [[a-check-run]]: whether the reported outcome is the declared
check's, not a weaker one's.

**Claim family.** Observed in nomos; anticipated for any tool that batches
or trusts an unreconciled manifest.

**Not a wish.** Each mode is a test: a property declared and not configured,
a file not declared, a violation without its property, a must-violate check
that reports `holds`.

**Acceptance probe.** `validate` refuses declared properties that no
configuration runs, both directions; every record names the violated
property or says why not; a deviation fails the tier; nomos's F9 and apme's
deviation case are fixtures.

**Next use.** [[layout-and-manifest]] (validator), [[the-command-set]]
(record).

## Signals

A green lane whose manifest names an unrun property; `violated` empty on a
violation; a tier green after a check was removed.

## Resolution paths

1. **Default: reconcile before, record after**; a failed batched run reruns
   per conjunct to name the one.
2. Trust the manifest: nomos's documented position; the condition itself.

## Register

| Date | Observation | Status after |
| --- | --- | --- |
| 2026-10-22 | card opened with the plan | observed |
