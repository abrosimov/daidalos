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
- The vocabulary is declared in protobuf, as every format is
  ([[D-069-every-format-is-declared-in-protobuf-and-a-file-whose-comments-must-survive-is-jwcc]]).
  The tables of tab-separated values in the spikes are scaffolding for
  comparing engines and are not a format of daidalos.
- An agent writes the `status` of an invariant note and a rule judges it:
  `checked` without evidence from CI or the gate is a finding. No rule
  takes the `status` as a premise; rules rest on what is derived.

Still open from
[[OQ-010-which-engine-and-method-derive-findings-from-facts-about-the-artefacts]]:
the extractors and where the layer lives. How invariants are described is
worked out separately.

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
  from. The core is the relations its table marks as carried today, with
  the relations of runs; it is not yet declared in protobuf.
- Rules that need claims, assumptions, test runs or replays wait.

## Evidence

- `spikes/ws-00041/vocabulary-v1.md` and `RELATIONS.tsv` at commit
  `dde75b3`: of 62 observed relations, 30 carried today, 19 partly, 13 not.
- Cut by the `carried` column of that table the core is about forty
  relations; it has not been reviewed relation by relation, and no
  extractor has produced these facts.
