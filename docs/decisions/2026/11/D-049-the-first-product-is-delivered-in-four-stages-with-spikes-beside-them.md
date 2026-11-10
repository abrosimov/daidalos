---
note_id: "20261110120000049"
created: 2026-11-10
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-049"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-049: The first product is delivered in four stages, each usable on its own, with spikes beside them

## Decision

- The first product ([[D-013-the-first-product-is-the-image-the-template-and-the-rules]])
  is delivered in four stages in this order, each a deliverable a user can
  take up before the next exists. The plan is the stages, not a graph of
  work streams by dependency.

| Stage | Name | What exists at its end |
|---|---|---|
| M1 | the wrapper | a `linux/amd64` image with the pinned tools; a thin Go entrypoint that maps a verifier name to a command with the defaults of [[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]]; the `tools` report; a Taskfile; a template directory without a manifest |
| M2 | the standard | the manifest schema `<name>.model.v0`; `validate` and `list`; the template with its manifest; the schemas `<name>.trace.v0`, `<name>.evidence.v0` and `<name>.journal.v0` |
| M3 | the judge | `check`; the outcome readers, each tested against fixtures captured from the pinned builds before the reader is written (open challenge 2 of [[domain-analysis]]); the run record; kept counterexamples under [[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]]; `vector` as an option of a witness check |
| M4 | the release | TLAPS for arm64 from the fork ([[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]]); the mirror; the two-platform build; the smoke suite; publication |

- Spikes run beside the stages, each ending in a recorded result: Z3 4.8.9
  on aarch64 (D-043); Apalache on a PlusCal translation (risk R5 of
  [[domain-analysis]]); state counts under several TLC workers (risk R7 of
  [[domain-model]]); a seed for Apalache `simulate` (risk R8).
- The plan's artefacts are notes of this vault: `roadmaps/first-product/`
  with a `plan` note and one `roadmap-item` note per stage, one
  `workstream` note per work stream, and `scenario` notes under each work
  stream's `verifies`, written to the templates `PROJECT_AGENTS.md` names.
  The owner's word opens a stage.

## Rationale

The owner's decision: a user with Docker gets a working image at M1 and
keeps getting more at each stage, where a dependency graph would deliver
nothing until its last node. Fixtures before the judge because the messages
the analysis quotes come from source, not from runs. Rivals considered: a
dependency graph of work streams (the planner's default; delivers once);
one release at the end (the same, with the arm64 build on its critical
path). What would overturn it: a stage whose deliverable turns out to have
no user before the next, which would merge the two.

## Consequences

- [[D-044-the-first-product-has-no-cycle-and-no-cut-order]]: the stages
  have no dates.
- M1 to M3 are `linux/amd64` only; the two platforms of
  [[D-009-one-full-public-docker-image-for-amd64-and-arm64]] and
  [[REQ-00024-two-platforms-with-identical-tools]] arrive at M4. Nothing is
  published to the registry before M4.
- The template of [[REQ-00023-ship-a-template-model-directory]] exists in
  two forms: at M1 without a manifest, usable only through pass-through; at
  M2 with its manifest.
- [[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]
  places its packages in M2 and M3 as stated there.
- The homes `roadmaps/`, `workstreams/` and `scenarios/` of this vault
  receive their first notes.

## Sources

- The owner's decision, relayed in the owner's brief of 2026-11-10
  (Russian; rendered here in English): the plan's form is four deliverable
  stages, not a dependency graph — M1 the wrapper (an amd64 image with
  pinned tools, a thin Go dispatcher "verifier → command with D-029's
  defaults", `tools`, a Taskfile, a template directory without a manifest;
  handed to users at once), M2 the standard (manifest schema v0, validate,
  list, the template with a manifest, the trace, evidence and journal
  schemas), M3 the judge (check, outcome readers with fixtures captured
  before the judge is written, the run record, traces under Q-B, vector),
  M4 the release (arm64 TLAPS through the fork, the mirror, the
  two-platform build, smoke, publication); spikes for Z3 4.8.9 on aarch64,
  Apalache on a PlusCal translation (R5), multi-worker counts (R7), the
  seed of Apalache simulate (R8); the plan's artefacts are
  `roadmaps/first-product/` (plan and stages) and WS notes to
  `templates/workstream_template.md`, with SC notes under each work
  stream's `verifies`.
