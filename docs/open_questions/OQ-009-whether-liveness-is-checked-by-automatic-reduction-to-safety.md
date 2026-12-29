---
note_id: "20261128201500109"
created: 2026-11-28
language: en
type: note
subtype: open-question
retention: active
aliases:
  - "OQ-009"
status: open
supersedes: []
blocks: []
related:
  - "[[liveness-checking-techniques-and-where-each-fits]]"
authorship: agent
---
# OQ-009: Whether liveness is checked by automatic reduction to safety

**Question.** Should a liveness property be checked by a tool that reduces it
to a safety property automatically, or by a symbolic liveness method, so that
the absence of a lasso can be shown beyond the instances TLC enumerates, and
if so, with which tool and for which models?

**Status.** Open; the owner named it the next step after the Quint spike.
Nothing is decided and no tool has been tried.

**Where it stands.** Three ways of showing that no lasso exists are within
the tools the image carries: TLC on a finite instance, which proves it for
that instance only; a bounded-response property written by hand as an
invariant over a step counter, which any safety check then covers; and a
deductive proof in TLAPS. The spike in `spikes/ws-00039/` at commit `3a08f2a` (question 4,
`q4.txt`) showed that Apalache refuses fairness and reports no violation for
a liveness property TLC shows violated, so it gives nothing here today.

**What to find out.**

- Which tools perform the reduction or a symbolic liveness check (the
  liveness-to-safety construction, k-liveness, IC3-based checkers, Ivy), on
  what input language, and whether any reads TLA+ or the TLA+ that
  `quint compile` generates.
- Whether fairness per action survives the reduction.
- What a result of such a check is evidence of: every instance, or a bound.
- The cost of carrying the tool in the image: artefacts, platforms, licence.

**What will resolve it.** A spike that runs one candidate on the fair
termination property of `spikes/ws-00039/`, then the owner's decision,
recorded as a decision note.
