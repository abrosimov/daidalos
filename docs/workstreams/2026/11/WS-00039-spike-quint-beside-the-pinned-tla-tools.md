---
note_id: "20261130110000139"
created: 2026-11-30
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00039"
implements: []
verifies: []
depends_on: []
agent: "general-purpose"
status: done
supersedes: []
superseded_by: []
authorship: agent
---
# WS-00039 — Spike: Quint beside the pinned TLA+ tools

## Outcome

A recorded answer, by running the tools offline, to whether Quint fits
daidalos as a second specification language. The result is
`spikes/ws-00039/README.md`; the decision taken on it is
[[D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module]].

| Question | Result |
| --- | --- |
| Type check, tests, simulator | work |
| `quint verify` on the pinned Apalache with no network | works, when Apalache lies where Quint looks for it |
| Quint to TLC | only through TLA+ that Apalache generates |
| Liveness under fairness | through TLC only; Apalache refuses fairness and, without it, reported no violation for a violated property |
| Traces | the reader accepts Quint's ITF |
| Refinement over the generated module | holds, and breaks on a rename |

## Scope

In: Quint 0.35.0 with the pinned Apalache and JDK, on the template's
Counter algorithm written in Quint, with the network blocked.

Out: any change to the image, the pins, the schemas or the code.

## Done when

- Every question has a verdict from a run. Done on 2026-11-28.
- Not run: anything on linux/arm64; the pinned TLC build, which upstream no
  longer served.

## Notes for the executor

The tree keeps the report only. Scripts, outputs, the model and the traces
are at commit `3a08f2a`. The questions it left are
[[OQ-008-how-refinement-between-models-and-conformance-of-the-implementation-are-kept]]
and
[[OQ-009-whether-liveness-is-checked-by-automatic-reduction-to-safety]].
