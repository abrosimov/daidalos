---
note_id: "20261031150000312"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00012"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
  - "[[formal-verifier#Petra the outside adopter]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00012 — Check proofs with TLAPS and its back ends

## Need

TLAPS is the tool the owner's repositories have held back from because it is
the hardest to install; with it in the image, a model can carry a proof of
the inductive invariant Apalache found
([[product-specification-research]]).

## Requirement

The TLAPS verifier runs `tlapm` on a named module with its back ends —
Zenon, Isabelle, Z3, LS4 — and the TLAPS library available, keeping its
fingerprints under the model's scratch directory; a judged proof check
passes only when every obligation is proved within its timeout.

## Acceptance

| Given | When | Then |
|---|---|---|
| `Counter_proof.tla` whose theorem is proved by `BY DEF Inv` and by `BY SMT` and by `BY Isa` steps | Mira runs the TLAPS verifier on it | every obligation is reported proved; exit status success |
| a step that no back end can prove | Mira runs the judged proof check | it fails and names the unproved obligation's location |
| the same module on `linux/arm64` | Otto runs it there | the same obligations are proved, or the platform's gap is stated as [[OQ-003-what-the-arm64-image-ships-if-tlaps-cannot-be-built-for-it]] decides |
| a run that finishes | Mira lists the directory | no `.tlacache` directory appears outside `.build/` |

## Anchors

- [[D-004-the-tools-inside]]
- [[D-025-tlaps-for-arm64-is-built-from-source]]
- Appetite cut order 1 in [[formal-verifier]]: the judged form may be cut,
  the pass-through may not.
