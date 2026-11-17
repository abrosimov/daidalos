---
note_id: "20261031200100031"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00031"
predicate: '∀ p ∈ P: p.effectiveArgs = p.callerArgs ∪ {d ∈ Defaults(p.verifier) : opt(d) ∉ OptionsOf(p.callerArgs)} ∧ Reported(p.verifier) = Defaults(p.verifier)'
severity: high
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "defaults-the-caller-did-not-give"
  - "reported-defaults"
  - "reported-defaults-are-the-added-ones"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00031 — A pass-through run adds exactly the documented defaults the caller did not give

## Statement

A pass-through run starts its verifier with every argument the caller gave
and, beyond them, exactly the documented defaults of that verifier whose
option the caller did not give; the defaults the image's tools report lists
are the ones it adds.

## Why it must hold

A caller compares a run in the image with the same command outside it. An
undocumented addition makes the two differ for no visible reason; a default
that overrides the caller's own option changes what was asked; a missing
default brings back a false success (SANY without `-error-codes`, tlapm
without `--strict`) or litter in the model directory
([[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]],
[[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]]).

## Violation signals

The started command line, as `VerifierStarted` records it, holds an argument
neither the caller nor the verifier's default table gave, lacks a default
whose option the caller did not give, or holds a default beside the
caller's own value for the same option; the tools report's defaults differ
from the table.

## Evidence

- The default table and its reasons:
  [[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]] and
  [[domain-analysis-verifier-behaviour]].
