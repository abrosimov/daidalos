---
note_id: "20261128213000110"
created: 2026-11-28
language: en
type: note
subtype: open-question
retention: active
aliases:
  - "OQ-010"
status: open
supersedes: []
blocks: []
authorship: agent
---
# OQ-010: Which engine and method derive findings from facts about the artefacts

**Question.** Which inference engine and which method should derive findings
from facts about a project's artefacts (invariants, model properties, checks,
runs, counterexamples, tests, code anchors, what an agent claims in a
handoff), so that consistency between the artefacts is judged by rules and
not by prose instructions to agents?

**Status.** Open. The owner expects hundreds of rules that depend on each
other, wants the tool and method chosen now, and sees the same inference as
an aid to handing knowledge between agents and to acceptance. Work starts in
daidalos; other parts are closed elsewhere later. Nothing is decided.

**What it is not.** Lynkeus judges that a note is well formed and that links
and addresses resolve; it does not judge consistency or what follows from
what. A model checker judges whether predicates can hold together. The layer
asked about here sits between the two: it reasons over facts extracted from
the artefacts.

**Shape proposed to the owner, not yet agreed.**

- A vocabulary of facts: the entities and relations the rules speak about.
- Extractors that read facts from the artefacts; no agent writes facts by
  hand.
- A claim an agent makes and an observation an extractor makes are different
  facts, and a rule may require the first to be backed by the second.
- Every finding carries the derivation that produced it.
- Every rule has a case where it fires and a case where it does not.

**Candidates.** Soufflé (typed Datalog), SWI-Prolog (with tabling, and
s(CASP)), clingo (answer set programming). Rego was set aside for lacking
recursion. None has been run for this purpose.

**Criteria.** Whether the rule shapes needed are expressible (absence,
transitive dependency, counting, claim against observation, contradiction);
the explanation a finding gets; what happens when a rule itself is wrong;
termination; the run-time footprint and how the engine is reached from Go;
licence and maintenance.

**What will resolve it.** A spike that states a first vocabulary and about
twenty rules over facts taken from this repository, runs them on each
candidate, and compares them by the criteria; then the owner's decision,
recorded as a decision note. Where the layer lives permanently is the
owner's to decide and is not part of this question.
