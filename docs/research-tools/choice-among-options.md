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
  - "[[one-check-is-one-run-and-an-induction-step-is-one-apalache-run]]"
  - "[[the-image-and-the-packages-are-built-by-goreleaser-from-one-pin-file]]"
authorship: agent
assistant: claude
---
# Choice among options (C.11)

**Tool.** FPF Core `C.11 - Decision Theory`: when options exist, choose by
what is protected, what is measured, what is given up, and whether a cheap
probe would change the ranking. Edition: `FPF-Spec.md` line 56472, read
2026-10-22.

**Why here.** Three choices had their options already named: how
counterexamples are kept (OQ-00032's four rivals), how an induction step is
batched, how image and packages are built. The owner asked for a
recommendation each time.

**Where it bites.** OQ-00001: the design prefers one rival and decides
nothing for an adopter by default. D-00011: protected is "the violated conjunct is
named on failure"; the probe of PC-00002 is the stop rule. D-00012: protected is
"one pin file feeds both artefacts".
