---
note_id: "20261031180100012"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00012"
predicate: '∀ x ∈ Runs, f ∈ Created(x): owner(f) = IF x.containerUid = 0 THEN owner(x.workdir) ELSE x.containerUid'
severity: high
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "files-belong-to-the-owner"
  - "template-files-belong-to-the-owner"
  - "smoke-files-belong-to-the-directory-owner"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00012 — Files a run creates belong to the caller, never to root

## Statement

Every file and directory a run creates in the mount is owned by the user the
caller ran the container as or, when the container was started as root, by
the owner of the working directory; on a Linux host no run leaves a
root-owned file in a tree owned by another user.

## Why it must hold

Root-owned files in a working tree cannot be deleted by the person or CI job
that owns it, which breaks the next step of a pipeline.
[[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]].

## Violation signals

`find . -user 0` in a non-root-owned model directory on a Linux runner lists
anything after a run.

## Evidence

- Docker's documentation and issue reports on file sharing (via search,
  2026-10-31, listed in [[domain-analysis-verifier-behaviour]]): macOS hides
  the problem; Linux shows it.
