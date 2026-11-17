---
note_id: "20261117120000053"
created: 2026-11-17
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-053"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-053: Stages 02 to 04 are opened by the owner's hand-over, and the remaining work is delivered as a chain of pull requests

## Decision

- [[stage-02-the-standard]], [[stage-03-the-judge]] and
  [[stage-04-the-release]] are open from 2026-11-17 by the owner's word,
  given as one hand-over: the remaining work streams of [[plan]] are
  executed to the end without a further opening word per stage. The
  ordering of [[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]
  stands: a stage's work streams start when the streams they depend on
  are done.
- The proposed decisions those stages rest on —
  [[D-017-a-check-names-a-configuration-file-on-disk]],
  [[D-019-held-and-active-are-declared-per-model]],
  [[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]],
  [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]],
  [[D-032-model-links-follow-the-repositorys-documentation-form]],
  [[D-033-a-tlc-checks-deadlock-setting-lives-in-its-configuration]],
  [[D-036-an-expected-outcome-is-a-holding-outcome-or-a-violation]],
  [[D-037-a-module-declaration-carries-a-path-and-the-pluscal-flag-only]],
  [[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]],
  [[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]] and
  [[D-040-a-judged-run-starts-only-on-a-valid-model-and-runs-on-a-snapshot]]
  — are accepted as written; their frontmatter records it. No proposed
  decision remains outside the graveyard.
- Delivery is one pull request per work stream, each branched from the
  previous one, so that every pull request shows only its own stream. The
  owner merges them in order with a merge commit; a squash merge would
  rewrite the base of every later pull request in the chain. Stage and
  work-stream notes change frontmatter only (`status`, `anchored_by`);
  landed bodies are not edited.
- Stage 04's steps outside this repository wait for the owner, as the
  stage note lists them: GitHub Actions enabled on `abrosimov/daidalos`
  through `gh-repo-settings`; the repository made public
  ([[D-011-the-repository-is-public]]); Actions enabled on the fork of
  `tlaplus/tlapm` once it exists; the go for the pull request to
  `tlaplus/tlapm`; the go for publication. Everything that does not depend
  on them — the fork's changes, the workflows, the smoke suite, the
  `linux/amd64` half of the release — is delivered first, and the run
  stops at the first step that does.

## Rationale

The owner's word: finish the remaining stages so that the result can be
merged pull request by pull request, instead of one work stream per
conversation. D-049 made the owner's word the gate of each stage so that
a stage's proposed decisions are settled before anything is built on them;
one word for the three remaining stages settles them at once and keeps the
gate. Rivals considered: one pull request per stage (fewer merges, but a
review of six streams at once and a stage that lands or fails whole); one
pull request for everything (unreviewable); independent pull requests from
`master` per stream (each later stream would carry its predecessors' diff
until they merge). What would overturn it: the owner rejecting one of the
eleven decisions, which supersedes it and reopens the streams that rest on
it.

## Consequences

- The three stage notes carry `status: in-progress` from this decision,
  and each work-stream note moves to `in-progress` when its agent starts
  and to `done` when its pull request is open and its scenarios pass.
- Spikes run inside the chain where their result is first needed:
  [[WS-00014-spike-a-seed-for-apalache-simulate]] and
  [[WS-00021-spike-state-counts-under-several-tlc-workers]] after
  [[WS-00002-the-linux-amd64-image-and-the-taskfile]],
  [[WS-00013-spike-apalache-on-a-pluscal-translation]] after
  [[WS-00006-the-template-directory-without-a-manifest]],
  [[WS-00022-spike-z3-4-8-9-on-aarch64]] in the owner's fork when Actions
  run there.
- [[OQ-005-whether-a-judged-coverage-check-only-reports-or-requires-every-action-reached]]
  stays open; [[REQ-00005-report-tlc-coverage]] is not built, as
  [[D-048-a-judged-coverage-check-has-no-exception-list-and-the-configuration-defines-the-scenario]]
  states.
- A decision the run has to make inside a stream is recorded as a
  `proposed` decision in that stream's pull request, for the owner to
  accept or replace at review.

## Sources

- The owner's words of 2026-11-17 in this session (Russian; rendered here
  in English): "can you finish all the remaining stages, so that in the
  end I can just merge all the pull requests one after another, instead of
  waiting for the work to be done a teaspoon an hour?".
- GitHub API `repos/abrosimov/daidalos`, read 2026-11-17: squash and merge
  commits allowed, rebase merges not, branches deleted on merge; Actions
  disabled (`actions/permissions.enabled` false); private.
- The entry-work sections of the three stage notes, read 2026-11-17, for
  the list of proposed decisions and external steps.
