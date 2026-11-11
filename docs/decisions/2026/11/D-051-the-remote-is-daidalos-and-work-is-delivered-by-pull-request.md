---
note_id: "20261110150000051"
created: 2026-11-10
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-051"
status: accepted
supersedes:
  - "[[D-041-the-default-branch-is-master-and-work-lands-on-it-until-a-remote-exists]]"
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-051: The remote is `abrosimov/daidalos`, and work is delivered by pull request

## Decision

- The remote of this repository is `abrosimov/daidalos`
  ([[D-050-the-repository-is-called-daidalos]]); its default branch is
  `master`, as D-041 fixed.
- From this decision on, the ordinary delivery rule applies: every change is
  committed on a feature branch, pushed, and opened as a pull request
  against `master`; nothing is committed on `master` directly. The commits
  made on the local `master` before the remote existed are carried over as
  the first pull request.
- The remote already holds an initial commit (`17f1ed4`, a `.gitignore`), so
  the local history is rebased onto it rather than pushed as is; the local
  `master` is then reset to the remote's `master` once that pull request
  is merged.
- The repository's settings — visibility, Actions, rulesets — are governed
  by the owner's `gh-repo-settings` repository and never changed by hand on
  GitHub. The repository is private today and becomes public
  ([[D-011-the-repository-is-public]]) when the owner makes it so; the
  release workflow of [[stage-04-the-release]] needs Actions enabled in its
  entry.
- The landing rule of `standards/note-lifecycle.md` is unchanged: a note is
  landed when it reaches `master`, now through a merged pull request.

## Rationale

D-041 committed on `master` only because no remote existed; the owner has
named one, so the reason for the exception is gone. The remote's own
initial commit means the local branch cannot be pushed without first
sharing that history; a rebase of a feature branch onto `origin/master`
keeps the local commits intact and leaves `master` untouched until the pull
request merges. Rivals considered: pushing the local `master` with force
(deletes the remote's history and is forbidden by the repository's
baseline ruleset); merging the remote's commit into the local `master` and
pushing `master` (a direct push to the default branch, which the ruleset
and the delivery rule both forbid). What would overturn it: nothing; this
is the standing rule.

## Consequences

- D-041 is superseded; its frontmatter names this decision.
- The two edits to [[plan]] and [[stage-04-the-release]] made after they
  landed on the local `master` are committed as a correction in the same
  pull request, on the owner's word of 2026-11-10; the lifecycle rule
  applies to them from their landing on the remote's `master`.
- The hooks of the owner's tooling that refuse commits on `master` now
  apply as intended.

## Sources

- The owner's words of 2026-11-10 in this session (Russian; rendered here
  in English): "we make a pull request to daidalos"; "yes, it is this
  repository"; "go ahead" to committing the two plan edits as a correction.
- GitHub API `repos/abrosimov/daidalos`, read 2026-11-10: one commit
  `17f1ed4` "Initial commit", default branch `master`, private.
- `gh-repo-settings` `README.md` at `c297e01`: the baseline ruleset (no
  force-push, signed commits, pull request required), "Creating a
  repository", "Default branch".
