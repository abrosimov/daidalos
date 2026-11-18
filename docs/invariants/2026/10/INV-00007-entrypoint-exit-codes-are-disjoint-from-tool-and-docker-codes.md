---
note_id: "20261031180100007"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00007"
predicate: 'EntrypointCodes ∩ (ToolCodes ∪ JvmCodes ∪ RuntimeCodes) = {} ∧ ∀ p ∈ P: p.containerExit = IF p.killedBy = ⊥ THEN p.toolExit ELSE 128 + p.killedBy'
severity: high
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "entrypoint-exit-codes"
  - "entrypoint-exit-codes-disjoint"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00007 — The entrypoint's own exit codes are disjoint from the tools' and the runtime's

## Statement

Every exit code the entrypoint uses for its own outcomes (usage error,
invalid manifest, pin mismatch, a judged run that failed) differs from every
code a bundled tool or the JVM launcher can return and from the codes the
container runtime reserves; a pass-through run exits with the tool's code,
or with 128 plus the signal number when the tool was killed by a signal.

## Why it must hold

Scripts and agents read the container's exit code. If the entrypoint's
"usage" equals SANY's syntax failure, or its "check failed" equals the JVM's
uncaught-exception code, a caller cannot tell an argument mistake from a
model defect. [[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]].

## Violation signals

The documented entrypoint codes intersect the set 0, 1, 2, 3, 4, 10–14,
75–77, 120, 125–127, 150–153, 255, or 128+N.

## Evidence

- Codes collected in [[domain-analysis-verifier-behaviour]] from TLC's
  `EC.java`, `SanyExitCode.java`, Apalache's `ExitCodes.scala` and the
  tlapm documentation, fetched 2026-10-31.
- apme `8f3a049`, `cmd/tlam/main.go`: codes 1, 2 and 3, each also used by a
  bundled tool or the JVM.
