---
note_id: "20261031180200032"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00032"
kind: functional
serves:
  - "[[formal-verifier#Petra the outside adopter]]"
  - "[[formal-verifier#Otto the modelling agent]]"
status: proposed
supersedes:
  - "[[REQ-00014-pass-tool-outcomes-through-unchanged]]"
superseded_by: []
anchored_by:
  - "pass-through-defaults"
  - "pin-check-before-start"
  - "tool-supervision"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00032 — Pass a tool's outcome through, under a documented set of defaults

## Need

Scripts and agents read the tools' exit codes and output. Passed through
literally, SANY exits 0 on a parse error and tlapm exits 0 on a failed
proof, so a CI job built on the image would go green on a broken
specification ([[domain-analysis-verifier-behaviour]]). The predecessor
required the outcome unchanged, which reproduces those false successes.

## Requirement

A pass-through run starts the named verifier with the caller's arguments
plus exactly the defaults listed by
[[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]], a default
yielding to the same option given by the caller; the container exits with
the tool's exit status, or 128 plus the signal number when the tool was
killed, and shows the tool's standard output and error unaltered; the
entrypoint's own failures use codes disjoint from every tool's and print a
message naming the entrypoint.

## Acceptance

| Given | When | Then |
|---|---|---|
| a TLC run that finds a safety violation | Petra runs it pass-through | the exit status is 12, as TLC exits for it outside the image |
| a module with a syntax error | Petra runs SANY pass-through with no flags | SANY's error is shown and the exit status is non-zero (2) |
| a proof with an unprovable step | Petra runs TLAPS pass-through | the exit status is 10 and tlapm's own report is shown |
| an Apalache check that finds a violation | Otto runs it pass-through | the exit status is 12 and `EXITCODE: ERROR (12)` appears as Apalache prints it |
| a TLC run interrupted with `docker stop` | Petra stops it | the container exits with 143, and no TLC process remains |
| the image's TLC jar replaced by a file with another sha256 | anyone runs the TLC verifier | the run stops before TLC starts, with the entrypoint's pin-mismatch code and a message naming the file |
| the tools report | Otto asks for it | it lists every injected default per verifier |

## Anchors

- [[REQ-00014-pass-tool-outcomes-through-unchanged]] (predecessor)
- [[INV-00007-entrypoint-exit-codes-are-disjoint-from-tool-and-docker-codes]]
- [[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]]
- `tlaplus/tlaplus` master `090e85c`, `tla2sany/drivers/SANY.java`,
  `SanyExitCode.java`, fetched 2026-10-31.
- <https://proofs.tlapl.us/doc/web/content/Documentation/Tutorial/Advanced_options.html>,
  fetched 2026-10-31.
