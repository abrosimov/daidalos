---
note_id: "20261130100000079"
created: 2026-11-30
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-079"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
---
# D-079: The fact vocabulary starts as a small core, v0, and only runs from CI or a declared gate count

## Decision

- The first agreed vocabulary of facts is a small core and is named v0. It
  holds the observed relations an artefact carries today, and the relations
  of runs once a run record names the digests of the sources it ran on.
  Relations for artefacts that do not exist yet are added when the
  artefact does.
- A run counts as an observation only when it comes from CI or from a gate
  that is declared apart from any agent. A run from an agent's working
  directory is never an observation at the gate.
- The handoff between agents will be a format that daidalos reads and
  writes: JSONC declared in protobuf. The format itself is decided later.

Still open from
[[OQ-010-which-engine-and-method-derive-findings-from-facts-about-the-artefacts]]:
how the vocabulary is declared, the extractors, who moves an invariant to
`checked`, and where the layer lives.

## Rationale

The owner decided these on 2026-11-30 on reading the proposal
`spikes/ws-00041/vocabulary-v1.md`. Its strongest argument against itself
is that nearly every fact observable today is written by an agent, while
the independent ones (runs bound to a snapshot, test runs, handoffs) are
carried by no artefact, so a full vocabulary fixes names for things that do
not exist and its acceptance rules run only on synthetic facts. A small
core rests on what can be extracted now. Rival considered: the whole
proposal as v1. What would overturn it: the formats landing faster than
the rules over the core are written.

## Consequences

- `RunRecord` has to name the digests of its sources, or a run of this
  commit cannot be told from an older one; until then the run relations are
  in the core by name only.
- A gate that is not an agent has to be declared somewhere a rule can read.
- The proposal stays as the source the core is cut from and later grows
  from; the core as cut on 2026-11-30 is
  `spikes/ws-00041/core-v0/RELATIONS.tsv`.
- Rules that need claims, assumptions, test runs or replays wait.

## Evidence

- `spikes/ws-00041/vocabulary-v1.md` and `RELATIONS.tsv` at commit
  `dde75b3`: of 62 observed relations, 30 carried today, 19 partly, 13 not.
- `spikes/ws-00041/core-v0/RELATIONS.tsv`: 43 rows, cut mechanically from
  the proposal's table by its `carried` column; not reviewed relation by
  relation, and no extractor has produced these facts.
