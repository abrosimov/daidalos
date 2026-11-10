---
note_id: "20261101090000001"
created: 2026-11-01
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-041"
status: superseded
supersedes: []
superseded_by:
  - "[[D-051-the-remote-is-daidalos-and-work-is-delivered-by-pull-request]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-041: The default branch is `master` and work lands on it until a remote exists

## Decision

- The repository's default branch is `master`. The bootstrap branch
  `formal_verifier_bootstrap` was renamed to `master`; its five commits are
  the first history of the repository.
- Until the owner creates the remote repository, every session commits its
  work on `master` directly. There is no feature branch, no push and no pull
  request in this period.
- The remote repository is created later by the owner, under the name
  [[OQ-001-the-repository-name]] settles. When it exists, `master` is pushed
  as is, and the ordinary delivery rule (feature branch, push, pull request
  against `master`) applies from the next change on.
- The local git configuration records the default branch as `master`
  (`claude.defaultBranch`) so that the tooling reads it without a remote.

## Rationale

The repository has no remote and the default branch had no commits, so a
feature branch had nothing to be merged into and a pull request nowhere to
go. Committing on `master` keeps the history linear and visible while the
documentation is still being shaped, and the first landing on the default
branch is what makes a note body immutable under
`standards/note-lifecycle.md`: landing now fixes the specification,
analysis and model as the baseline that successor notes build on.

The decision is overturned when the remote exists: from then on the usual
protection of `master` applies.

## Consequences

- Every note committed so far, and every note committed before the remote
  exists, is landed: a change of substance to any of them is a successor
  note, not an edit.
- The `superseded_by` frontmatter of landed notes stays editable, as the
  lifecycle standard allows.
- Sessions that run before the remote exists end with a commit on `master`
  and no push.

## Sources

- The owner's instruction of 2026-11-01 in the bootstrap session: the branch
  is `master`, the repository is created later, everything is committed here.
- `standards/note-lifecycle.md` — the landing rule.
- [[OQ-001-the-repository-name]] — the name the remote will carry.
