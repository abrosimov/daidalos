---
note_id: "20261031180200033"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00033"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
  - "[[formal-verifier#Otto the modelling agent]]"
status: proposed
supersedes:
  - "[[REQ-00015-write-only-inside-the-model-directory-as-the-caller]]"
superseded_by: []
anchored_by:
  - "run-as-directory-owner"
  - "read-only-mount-scratch"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00033 — Keep implicit tool output in scratch, and write as the directory's owner

## Need

The tools write beside the specification or in the working directory unless
told otherwise: TLC's `states/` and `*_TTrace_*` files, Apalache's
`_apalache-out/`, tlapm's `.tlacache/`, the translator's `.old` file. A
pass-through run must also honour outputs the caller names, so "everything
under `.build/`" cannot hold for pass-through as the predecessor stated it.
On Linux a container writes files as its own uid, and Isabelle needs a
writable home that an arbitrary uid lacks
([[domain-analysis-verifier-behaviour]]).

## Requirement

A judged run and every manifest-driven command write only under `.build/`
(and kept counterexamples as INV-00013 allows); a pass-through run writes
the files the caller's arguments name where they name them, and directs
every other file a tool would write by default under `.build/` wherever the
tool has an option for it, the remaining exceptions being listed in the
image's documentation; every file is owned by the container's user, or by
the working directory's owner when the container starts as root; every tool
runs with a writable home under `.build/`.

## Acceptance

| Given | When | Then |
|---|---|---|
| Mira runs the image on a Linux host without `--user` | she runs every verifier once | every new file is owned by her uid, none by root |
| a TLC pass-through run that finds a violation | Mira lists the model directory | `states/` and `*_TTrace_*` files appear only under `.build/` |
| `-dump dot counter.dot` on the command line | Mira runs TLC pass-through | `counter.dot` is written where she named it, owned by her |
| a judged TLAPS check under `--user 1001:1001` with no passwd entry | Otto runs it | Isabelle starts and the proof is checked; `.tlacache` is under `.build/` |
| a judged run of a contrast whose policy keeps traces, without the update request | Mira runs it | nothing outside `.build/` changes |
| the mount is read-only | Mira runs a judged parse | it succeeds, using a scratch directory outside the mount, or fails with a message that names the read-only mount |

## Anchors

- [[REQ-00015-write-only-inside-the-model-directory-as-the-caller]] (predecessor)
- [[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]],
  [[INV-00012-files-a-run-creates-belong-to-the-directorys-owner]]
- [[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]],
  [[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]]
- Isabelle System Manual, <https://isabelle.in.tum.de/doc/system.pdf>
  (`ISABELLE_HOME_USER`), via search 2026-10-31.
