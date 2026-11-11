---
note_id: "20261110130000016"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00011"
implements:
  - "[[REQ-00018-list-the-declared-checks]]"
  - "[[REQ-00022-report-held-and-active-status]]"
  - "[[REQ-00023-ship-a-template-model-directory]]"
verifies:
  - "[[SC-00024-a-pattern-lists-only-the-checks-it-matches]]"
  - "[[SC-00025-a-listing-names-the-model-status]]"
  - "[[SC-00026-the-image-copies-the-template-into-an-empty-directory]]"
  - "[[INV-00015-a-held-model-carries-no-evidences-anchor-and-reports-as-held]]"
  - "[[INV-00012-files-a-run-creates-belong-to-the-directorys-owner]]"
depends_on:
  - "[[WS-00009-validate-the-manifest-and-its-checks]]"
  - "[[WS-00004-process-supervision-file-ownership-and-exit-codes]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00011 — List the checks and copy the template

Stage: [[stage-02-the-standard]].

## Outcome

`list` shows the declared checks — id, tool, mode, expected outcome,
violated property, kind, claim — in manifest order, with the model's status,
for the id patterns the check command will accept, as text or protobuf JSON.
A `template` command copies the template into a new directory, owned by the
caller.

## Scope

In:

- the `list` command and the id-pattern rules it shares with `check`
- the `template` command

Out:

- running checks ([[WS-00018-the-check-command-and-the-run-record]])

## Done when

- [[SC-00024-a-pattern-lists-only-the-checks-it-matches]],
  [[SC-00025-a-listing-names-the-model-status]] and
  [[SC-00026-the-image-copies-the-template-into-an-empty-directory]] pass.
- The copy refuses a target already holding a file it would write, and
  leaves it unchanged (DM-13 of [[domain-model]]).

## Notes for the executor

- Commands ListChecks and CopyTemplate: [[domain-model-bridge]] and
  [[domain-model-model-definition]].
- Held and active: [[D-019-held-and-active-are-declared-per-model]]
  (`proposed`). The template copied is the one of
  [[WS-00012-the-template-with-its-manifest]].
