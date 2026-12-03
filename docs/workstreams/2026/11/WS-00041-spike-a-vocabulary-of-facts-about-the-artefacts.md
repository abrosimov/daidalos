---
note_id: "20261130110000141"
created: 2026-11-30
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00041"
implements: []
verifies: []
depends_on: []
agent: "general-purpose"
status: done
supersedes: []
superseded_by: []
authorship: agent
---
# WS-00041 — Spike: a vocabulary of facts about the artefacts

## Outcome

A proposal for the vocabulary of facts the findings layer reasons over:
`spikes/ws-00041/vocabulary-v1.md`. The decision taken on it is
[[D-079-the-fact-vocabulary-starts-as-a-small-core-v0-and-only-runs-from-ci-or-a-declared-gate-count]]:
only a small core, named v0, is agreed, and the rest of the proposal waits
for the artefacts it describes.

Of the 62 observed relations it names, an artefact carries 30 today, 19
partly and 13 not.

## Scope

In: the entities and their keys, every relation with its origin, how a
claim is told from an observation and an unknown from a falsehood, and a
worked example run on Mangle.

Out: an extractor; a declaration in protobuf; how invariants are described,
which the owner works out separately.

## Done when

- The proposal is written and its example has run. Done on 2026-11-30.
- Not done: no extractor produced any fact of the example.

## Notes for the executor

The tree keeps the proposal only. Its tables and the example are at commit
`dde75b3`. The proposal leaves fourteen decisions to the owner, in its
section 9.
