---
note_id: 20261022210002
created: 2026-10-22
language: en
type: note
subtype: research-tool
retention: active
framework: fpf-core
pattern_id: "C.11"
companions: []
status: selected
shapes:
  - "[[how-the-tool-keeps-derives-or-compares-counterexamples]]"
  - "[[one-apalache-run-per-induction-step-and-a-reused-jvm]]"
  - "[[the-image-and-the-packages-are-built-by-goreleaser-from-one-pin-file]]"
authorship: agent
assistant: claude
---
# Choice among options (C.11)

**Tool.** FPF Core `C.11 - Decision Theory`, the choice calculus for the
moment when an option set already exists and the question is which option to
take, and whether one more probe is worth its cost before committing.
Edition: the devbox-setup bundle, `FPF-Spec.md` line 56472, read 2026-10-22.

## What it is

C.11 applies when a chooser has options in hand. It asks what is protected
(a characteristic no option may lose), what is measured, what is given up,
and whether a cheap probe would change the ranking. It does not generate the
options; it keeps unlike results distinct and names the one chosen.

## Why it was selected here

Three places in the plan are choices among options the owner or the sources
already named: how counterexamples are kept (apme's OQ-00032 lists four
rivals), how the induction step is batched (one run per step against one per
conjunct), and how the image and packages are built. The owner asked for a
recommendation in each, not a survey. C.11 gives the recommendation a shape
a reader can check: protected, measured, given up.

## What it returns

For each choice: the option the design favours, what it protects, what it
costs, and the probe that would overturn it. The receiving use is a decision
note the owner accepts or rejects; where the owner reserved the decision
(counterexamples), the result is an open question with the design's
preference stated and nothing decided by default.

## Where it bites

- [[how-the-tool-keeps-derives-or-compares-counterexamples]]: the rivals of
  apme's OQ-00032 restated for a tool that serves two repositories; the tool
  must support the owner's eventual choice, and its default is the one
  rival that decides nothing for apme.
- [[one-apalache-run-per-induction-step-and-a-reused-jvm]]: protected is
  "the violated conjunct is named on failure"; measured is wall-clock minutes
  of the full gate.
- [[the-image-and-the-packages-are-built-by-goreleaser-from-one-pin-file]]:
  protected is "one pin file feeds both artefacts".

## Evidence

- `FPF-Spec.md` § C.11 "At a glance" and § C.11:1, bundle edition above.
