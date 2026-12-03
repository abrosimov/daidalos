---
note_id: "20261128192120108"
created: 2026-11-28
language: en
type: note
subtype: open-question
retention: active
aliases:
  - "OQ-008"
status: open
supersedes: []
blocks: []
authorship: agent
---
# OQ-008: How refinement between models, and conformance of the implementation, are kept

**Question.** How does a model directory state, check and keep true that a
detailed model refines an abstract one, and that the implementation and the
model agree?

**Status.** Deferred. The owner named refinement the hardest part of the
formal-verification approach and set it aside as a topic of its own, to be
worked out separately from the question of adding Quint. Nothing is decided.

**The three problems the owner named.**

1. **The mapping.** Finding and writing the refinement mapping: which
   variables of the detailed model stand for which of the abstract one, and
   the auxiliary (history, prophecy) variables it needs.
2. **Upkeep.** The abstract and the detailed model drift apart as either is
   edited, and the refinement check breaks or, worse, stops saying what it
   said.
3. **Conformance.** Checking that the implementation and the model
   correspond to each other.

**What is known so far.** One run only, in `spikes/ws-00039/` at commit `3a08f2a` (question 7,
`q7.sh`, `q7.txt`, `refinement/`): a hand-written
`INSTANCE AbsLock WITH …` over the TLA+ that `quint compile` generates
holds for the locked counter and fails for the unlocked one, and renaming
the Quint instance module or a variable breaks it at parse time. So a
detailed model written in Quint does not remove problem 1, and makes
problem 2 depend on the names the generator emits.

**Out of scope here.** nomos and apme are where the approach is being tried
and are not changed by this question.

**What will resolve it.** A discussion with the owner on each of the three
problems, recorded as decision notes.
