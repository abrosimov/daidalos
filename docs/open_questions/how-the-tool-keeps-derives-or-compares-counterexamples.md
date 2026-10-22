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

**Question.** When a check that must be violated is violated, what does the
tool keep under version control, what does it derive on each run, and what
does it compare? apme's open question OQ-00032 asks the same of `tlam` and
is open; the owner asked that daidalos not decide it by default. The rivals
are apme's, restated for a tool that serves more than one repository:

- (a) keep the full trace as the tool printed it and compare it byte for
  byte on every run — apme's practice today. A change of model unrelated to
  a check rewrites a package whenever the tool prints values in another
  order; apme recorded one such change rewriting 25 packages whose states
  and actions were identical.
- (b) keep the full trace in a canonical form of the TLA+ values, declared
  in protobuf, so that print order is not a difference. Needs a canonical
  form for TLC's text output and for Apalache's ITF; the devbox ITF contract
  is a start for the second.
- (c) keep the run record and a digest of the canonical trace; a command
  derives the trace on demand and CI attaches it to the run as an artefact.
  Readable without the tools only after a run.
- (d) keep nothing and derive everything: the catalogue entry that expects
  the violation and the commit identify the red run. Gives up a trace
  readable without the tools and the check that cited evidence has not
  silently changed.

**What the design favours, and why.** The tool's design favours (b) as the
representation and lets the project choose between (a), (b), (c) and (d)
per directory in the manifest, with (b) as the default for a new directory.
The reason is the two repositories: apme keeps packages and compares them
(criterion 7 of its layering decision), nomos keeps nothing and confirms a
violation by the exact TLC message. One tool must serve both without
deciding for either, so the kept form is a manifest field, not a constant.
(b) is favoured over (a) because the canonical form is needed anyway to
compare a TLC trace with an Apalache trace of the same check, and because
it removes the one cost apme measured. The tool decides nothing for apme by
default: apme's manifest will say (a) until the owner answers OQ-00032.

**What will resolve it.** The owner's choice of the default for a new
directory and of what apme's manifest says at migration. Under (b), (c) or
(d) for apme, the answer is also a successor to apme's OQ-00032 and an
amendment of its criterion 7, written in apme.

## Answered so far

<!-- Append-only. One entry per settled part, newest last, each linking the
research note or decision that settled it. Never rewrite an entry. When the
whole question is settled, set `status: resolved` and `resolved_by`. -->
