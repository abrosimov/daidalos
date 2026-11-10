---
note_id: "20261110130000009"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00004"
implements:
  - "[[REQ-00001-run-a-named-verifier-on-a-mounted-directory]]"
  - "[[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]]"
  - "[[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]]"
verifies:
  - "[[SC-00007-an-unknown-verifier-name-is-refused-with-the-usage-code]]"
  - "[[SC-00008-stopping-the-container-stops-the-tool-and-reports-the-signal]]"
  - "[[SC-00009-files-a-run-creates-belong-to-the-caller-on-linux]]"
  - "[[INV-00007-entrypoint-exit-codes-are-disjoint-from-tool-and-docker-codes]]"
  - "[[INV-00012-files-a-run-creates-belong-to-the-directorys-owner]]"
depends_on:
  - "[[WS-00003-verifier-dispatch-with-the-documented-defaults]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00004 — Process supervision, file ownership and exit codes

Stage: [[stage-01-the-wrapper]].

## Outcome

The entrypoint is PID 1 and the parent of every tool it starts: it starts
the tool in its own process group, forwards signals, reaps every child, and
exits with the tool's status or 128 plus the signal number. Started as root
on a directory owned by another uid, it switches to that uid before any tool
starts; every tool gets its home, `ISABELLE_HOME_USER` and `java.io.tmpdir`
under the scratch directory. Its own exit codes form a documented set
disjoint from the tools' and the runtime's, and it prints its usage when
called with no argument or an unknown one.

## Scope

In:

- process supervision, signals and reaping
- user switching and the run environment under scratch, including a
  read-only mount
- the entrypoint's exit-code table, its documentation and the usage output

Out:

- the use of the process-group stop by a judged check's timeout
  ([[WS-00018-the-check-command-and-the-run-record]])

## Done when

- [[SC-00007-an-unknown-verifier-name-is-refused-with-the-usage-code]],
  [[SC-00008-stopping-the-container-stops-the-tool-and-reports-the-signal]]
  and [[SC-00009-files-a-run-creates-belong-to-the-caller-on-linux]] pass on
  a Linux host.
- A test checks the documented codes against the set in the violation signal
  of
  [[INV-00007-entrypoint-exit-codes-are-disjoint-from-tool-and-docker-codes]].

## Notes for the executor

- [[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]]
  (`proposed`) states every behaviour of this stream;
  [[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]]
  the file rules.
- Read the Isabelle-install observation recorded by
  [[WS-00002-the-linux-amd64-image-and-the-taskfile]] before relying on
  Isabelle's home.
- Docker Desktop on macOS hides ownership defects; verify on Linux
  ([[domain-analysis-verifier-behaviour]], section "The container").
