---
note_id: "20261031150000315"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: buried
aliases:
  - "REQ-00015"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
status: superseded
supersedes: []
superseded_by:
  - "[[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]]"
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00015 — Write only inside the model directory, as the caller

## Need

Root-owned files and stray tool directories (`states/`, `_apalache-out/`,
`*_TTrace_*`, `.tlacache`) in a working tree are the commonest nuisance of
running these tools; nomos's `.gitignore` exists for them
([[product-specification-research]]).

## Requirement

Every file a run writes is inside the mount, under the model's `.build/`
directory, owned by the user the caller runs the container as; the one
exception is a kept counterexample, written to `counterexamples/` and only on
an explicit request.

## Acceptance

| Given | When | Then |
|---|---|---|
| Mira runs the image with `--user` set to her uid and gid | she runs every verifier once | every new file is under `.build/` and owned by her |
| a judged run of a contrast in a model whose policy keeps traces | Mira runs it without the request to update kept files | nothing under `counterexamples/` changes |
| the same run with that request | Mira runs it | only `counterexamples/<check id>.json` is written |
| the mount is read-only | Mira runs a pass-through parse | it succeeds if the tool needs no scratch space, or fails with a message that names the read-only mount |

## Anchors

- [[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]]
- [[D-021-each-model-declares-its-counterexample-policy]]
