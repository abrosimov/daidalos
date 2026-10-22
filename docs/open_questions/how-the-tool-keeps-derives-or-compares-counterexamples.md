---
note_id: 20261022213001
created: 2026-10-22
language: en
type: note
subtype: open-question
retention: active
aliases:
  - "OQ-00001"
status: open
blocks:
  - "[[standard-and-schema-stage]]"
  - "[[gate-and-performance-stage]]"
---
# How the tool keeps, derives or compares counterexamples

**Question.** When a check that must be violated is violated, what is kept
under version control, derived per run, and compared? apme's OQ-00032 is
open on the same question, and daidalos must not decide it by default.

- (a) the full trace as printed, compared byte for byte: apme today; an
  unrelated model change rewrote 25 packages whose states were identical;
- (b) the full trace in a canonical form of TLA+ values, declared in
  protobuf, so that print order is no difference;
- (c) the run record and a digest of the canonical trace; the trace is
  derived on demand and attached to CI runs;
- (d) nothing kept; the catalogue entry and the commit identify the red run.

**The design's preference.** (b) as the representation, and the policy
chosen per directory in the manifest (`full`, `digest`, `none`), (b) the
default for a new directory. apme compares packages; nomos keeps nothing;
one tool must serve both. The canonical form is needed anyway to compare a
TLC trace with an Apalache trace of one check, and it removes the cost apme
measured. apme's manifest says (a) until the owner answers OQ-00032.

**What resolves it.** The owner's choice of the default for a new directory
and of apme's policy at migration; under (b), (c) or (d) for apme, a
successor to its criterion 7, written in apme.

## Answered so far

<!-- Append-only; one entry per settled part, each linking the decision. -->
