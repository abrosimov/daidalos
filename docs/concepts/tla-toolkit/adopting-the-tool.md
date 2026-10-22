---
note_id: 20261022215007
created: 2026-10-22
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[tla-toolkit]]"
status: wip
authorship: agent
assistant: claude
source_refs: []
fpf_patterns:
  - "SYSE.31"
---
# Adopting the tool

A directory that already has a runner adopts daidalos when daidalos reports,
for every check, the outcome the old runner reports. Entity:
[[an-adopters-gate]].

1. **Import.** `import <format>` restates the old catalogue or manifest in
   the standard, field for field; kept packages stay as they are until the
   adopter decides their policy.
2. **Compare.** The old runner and daidalos run on the same commit with the
   same pins; `compare` writes one table: a row per check, both outcomes,
   violated property, states and depth where the old runner recorded them,
   agreement. The table is the evidence of the adopter's decision.
3. **Switch.** The adopter's CI calls daidalos in both tiers and removes its
   runner. Rules the adopter had about which models may verify which claims
   stay with the adopter, as rules over its manifest.

Moves to daidalos: runners, pins, outcome judgement, package comparison,
translation checks, CI job shapes. Stays: models, manifests, claims, code
anchors.

The first adopters are apme (179 checks, kept packages, an Apalache
induction kernel) and nomos (four models, eight checks that must be
violated, PlusCal); PC-00001 records what each needs carried through.
