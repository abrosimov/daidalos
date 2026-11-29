---
note_id: "20261129140000077"
created: 2026-11-29
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-077"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
---
# D-077: Findings over facts about the artefacts are derived with Mangle

## Decision

- The engine that derives findings from facts about the artefacts is
  Mangle, a Datalog used as a Go library inside the program, with no second
  run time.
- The rules keep to what the four engines of the spike all ran: plain
  Datalog with stratified negation and aggregation. This keeps a later move
  to another engine a translation.
- The rule base follows a discipline the engine does not enforce:
  - no anonymous variable in a rule, so that a derivation omits no premise;
  - the indexed fact store and a limit on derived facts, so that a rule
    that never ends becomes an error;
  - findings are sorted before they are written;
  - every rule has a case where it fires and a case where it does not;
  - the parsed rules are checked against the vocabulary of relations, so
    that an unknown relation, a wrong arity and an unknown constant are
    refused.
- Soufflé is not rejected; whether it replaces or accompanies Mangle is
  [[OQ-011-whether-souffle-replaces-or-accompanies-mangle-as-the-engine]].

This answers the engine half of
[[OQ-010-which-engine-and-method-derive-findings-from-facts-about-the-artefacts]].
The vocabulary of facts, the extractors and where the layer lives are not
decided here.

## Rationale

The owner chose Mangle on 2026-11-29 after the spike. All four candidates
gave the same findings from the same twenty rules at every size tried, so
the choice rests on what surrounds the rules. Mangle is the only candidate
reached from Go without a second run time or cgo on both platforms, and
its derivations are the only explanation an agent could act on as printed.
Rivals considered: Soufflé, stronger as an engine and set aside for now
(OQ-011); SWI-Prolog, whose wrong rules fail only when run, or silently;
clingo, which refused none of the deliberate mistakes. What would overturn
it: Mangle ceasing to be maintained, or rule volumes at which its time and
memory stop being acceptable.

## Consequences

- The strongest argument against stands and is accepted as a risk: Mangle
  is a v0 project carried by few people, whose home and import path changed
  in October 2026.
- daidalos builds and keeps the check of rules against the vocabulary
  itself; no engine caught a misspelt constant.
- A finding's order is not stable on any engine, so sorting is part of the
  layer and not an option.

## Evidence

- `spikes/ws-00040/README.md` at commit `80a5e70`: the comparison table,
  the verdict per criterion and what was run against what was only read.
- `spikes/ws-00040/q3.txt`: the explanations each engine printed for three
  findings; `q4.txt` and the README's section on wrong rules: what each
  engine said to five deliberate mistakes.
- Not verified: nothing was run on linux/arm64, where Mangle was only
  cross-compiled; Mangle's home host was unreachable from the session, so
  its maintenance figures come from the GitHub mirror and the Go module
  proxy.
