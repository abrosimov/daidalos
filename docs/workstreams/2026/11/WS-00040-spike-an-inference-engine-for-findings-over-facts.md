---
note_id: "20261130110000140"
created: 2026-11-30
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00040"
implements: []
verifies: []
depends_on: []
agent: "general-purpose"
status: done
supersedes: []
superseded_by: []
authorship: agent
---
# WS-00040 — Spike: an inference engine for findings over facts

## Outcome

A recorded comparison, by running them, of four engines that derive
findings from facts about a project's artefacts, for
[[OQ-010-which-engine-and-method-derive-findings-from-facts-about-the-artefacts]].
The result is `spikes/ws-00040/README.md`; the decision taken on it is
[[D-077-findings-over-facts-about-the-artefacts-are-derived-with-mangle]],
and what it left is
[[OQ-011-whether-souffle-replaces-or-accompanies-mangle-as-the-engine]].

Soufflé, SWI-Prolog, clingo and Mangle gave the same findings from the same
twenty rules at every size tried. They differ in what a wrong rule does, in
the explanation a finding gets, and in how each is reached from Go.

## Scope

In: a first vocabulary of facts, an extractor over this repository's notes
and code anchors, twenty rules per engine, and deliberate mistakes in rules.

Out: any change to the code, the schemas or the image; a choice of engine.

## Done when

- Every criterion of OQ-010 has a verdict from a run. Done on 2026-11-29.
- Not run: anything on linux/arm64; embedding Soufflé, SWI-Prolog or clingo
  in a Go program.

## Notes for the executor

The tree keeps the report only. The extractor, facts, rules, tests, scripts
and outputs are at commit `80a5e70`. Four of the findings the rules made in
this repository were fixed in commit `4315670`.
