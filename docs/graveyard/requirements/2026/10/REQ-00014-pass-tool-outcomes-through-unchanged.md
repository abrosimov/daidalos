---
note_id: "20261031150000314"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: buried
aliases:
  - "REQ-00014"
kind: functional
serves:
  - "[[formal-verifier#Petra the outside adopter]]"
  - "[[formal-verifier#Otto the modelling agent]]"
status: superseded
supersedes: []
superseded_by:
  - "[[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]]"
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00014 — Pass a tool's outcome through unchanged

## Need

Scripts and agents that already read TLC's or Apalache's exit codes and
output — `tlaplus/Examples`' CI maps TLC's exit code to a result class —
must work the same through the image ([[product-specification-research]]).

## Requirement

A pass-through run exits with the tool's own exit status and shows the
tool's own standard output and error, unaltered; the entrypoint's own
failures (bad arguments, a tool that does not match its pin) use exit codes
documented as the entrypoint's and print a message that names the
entrypoint as their source.

## Acceptance

| Given | When | Then |
|---|---|---|
| a TLC run that finds a safety violation | Petra runs it pass-through | the container's exit status equals the status TLC exits with for a safety violation outside the image |
| an Apalache check that finds a violation | Otto runs it pass-through | the exit status is Apalache's (12), and `EXITCODE: ERROR (12)` appears as Apalache prints it |
| the image's TLC jar replaced by a file with another sha256 | anyone runs the TLC verifier | the run stops before TLC starts, with the entrypoint's pin-mismatch code and a message naming the file |

## Anchors

- [[D-014-the-image-entrypoint-is-a-small-go-binary]]
