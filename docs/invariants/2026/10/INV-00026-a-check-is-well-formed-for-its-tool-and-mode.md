---
note_id: "20261031200100026"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00026"
predicate: '∀ m ∈ M, c ∈ Checks(m): c.mode ∈ Modes(c.tool) ∧ c.expect.class ∈ Outcomes(c.tool, c.mode) ∧ (c.expect.class ∈ Violation ⇔ c.expect.kind ∈ {CONTRAST, FINDING, WITNESS, PROBE}) ∧ (c.expect.class ∈ Holding ⇒ c.expect.kind = ⊥) ∧ (Named(c) ⇔ c.expect.violates ≠ ⊥) ∧ Required(c.tool, c.mode) ⊆ Options(c) ∧ Options(c) ⊆ Allowed(c.tool, c.mode) ∧ c.module ∈ {mod.path : mod ∈ Modules(m)} ∧ c.constructs ⊆ ConstructNames(m) ∧ ((c.expect.class ∈ Violation ∨ (c.tool = TLC ∧ c.mode = SIMULATE)) ⇒ c.workers = 1)'
severity: critical
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "validation-refuses-ill-formed-checks"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00026 — A check is well formed for its tool and mode

## Statement

Every check's mode is one its tool offers, and its expected outcome is one
that tool and mode can report. A violation carries a kind and a holding
outcome carries none; the violated property is given exactly when the
violation names one. The check carries every option field its tool and mode
require and no other, names a module the manifest lists and only constructs
the manifest declares, and runs with one worker when it expects a violation
or is a TLC simulation.

## Why it must hold

A check whose options do not fit its tool is either run with options that
are silently ignored (a TLC check with Apalache operators) or judged against
an outcome its tool cannot report (a SANY check expecting a deadlock), and
either can read green for the wrong reason, against
[[D-008-every-check-declares-its-expected-outcome]]. The single worker keeps
the record and the trace of a violation reproducible
([[INV-00018-two-judged-runs-give-byte-identical-records]]). The table of
modes and outcomes is in [[domain-model-glossary]]; the rule is
[[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]].

## Violation signals

Validation reports a check whose `mode`, `expect`, `kind`, `violates` or an
option field does not fit its tool; a construct name no `constructs` entry
declares ([[REQ-00035-report-constructs-no-holding-check-establishes]],
second row); a contrast with `workers: 4`.

## Evidence

- Admissible classes per tool:
  [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]
  and [[domain-analysis-verifier-behaviour]].
- Trace order with several TLC workers is not fixed (assumption A17 of
  [[domain-analysis]]; inference, not run).
