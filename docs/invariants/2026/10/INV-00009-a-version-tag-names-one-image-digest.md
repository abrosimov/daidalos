---
note_id: "20261031180100009"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00009"
predicate: '∀ img ∈ I: Cardinality(DigestHistory(img.tag)) = 1'
severity: high
status: formal
supersedes: []
superseded_by: []
anchored_by:
  - "version-tag-is-never-moved"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00009 — A version tag names one image digest, for ever

## Statement

Once an image version tag is published, it names the same multi-platform
digest for as long as it exists; a new pin or a rebuild is a new version.

## Why it must hold

Otto cites a verdict by image version; an owner can rerun it only if that
version still means the same bytes. A digest-based counterexample policy
also relies on it: the old trace is derivable only from the old image
([[domain-analysis]], section "Counterexamples").
[[REQ-00026-results-are-reproducible]],
[[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]].

## Violation signals

The registry reports a different digest for a published version tag than
the release notes record.

## Evidence

- None measured; GitHub's registry was not checked for tag protection in
  this session.
