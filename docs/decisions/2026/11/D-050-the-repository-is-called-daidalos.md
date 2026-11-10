---
note_id: "20261110150000050"
created: 2026-11-10
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-050"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-050: The repository is called `daidalos`

## Decision

- The project's public name is `daidalos` (Δαίδαλος). The repository is
  `abrosimov/daidalos` on GitHub; the image is `ghcr.io/abrosimov/daidalos`
  ([[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]]);
  the protobuf packages are `daidalos.model.v0`, `daidalos.trace.v0`,
  `daidalos.evidence.v0`, `daidalos.vector.v0` and `daidalos.journal.v0`
  ([[D-045-every-schema-package-carries-the-suffix-v0-and-the-image-starts-at-0-1-0]],
  [[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]).
- Every `<name>` in the concept package and in the plan reads `daidalos`.
- The repository `abrosimov/daidalos` that already exists is this project's
  remote; how it is connected is
  [[D-051-the-remote-is-daidalos-and-work-is-delivered-by-pull-request]].
- The vault keeps its directory name and the concept package keeps the name
  `formal-verifier`: they are landed, and a rename changes no note body.

## Rationale

The owner's choice among the candidates of
[[OQ-006-the-repository-name-and-its-candidates]]; the reasons for and
against each are recorded there. What would overturn it: nothing short of
the owner renaming the repository, which GitHub redirects.

## Consequences

- OQ-006 is resolved; its frontmatter names this decision.
- Stage 04 of the roadmap ([[stage-04-the-release]]) no longer waits on the
  name.
- The Go module path, the image name and the package names of the first
  code commit carry `daidalos`.

## Sources

- The owner's answer of 2026-11-10 in this session (Russian; rendered here
  in English): "yes, it is this repository", to the question whether
  `abrosimov/daidalos` is this project's remote; the owner's candidate
  `daidalos` relayed in the brief of the same day.
- GitHub API `repos/abrosimov/daidalos`, read 2026-11-10: created
  2026-10-22T18:16:26Z, private, default branch `master`, description
  "formal system modelling tooling based on TLA+ family", one commit
  (`17f1ed4`, "Initial commit") holding a Go `.gitignore`.
- `gh-repo-settings` `master` `c297e01` (2026-11-01),
  `stacks/abrosimov/repositories.tf`: `"daidalos" = {}`.
