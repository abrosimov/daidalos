# Agent Guide

This repository is **daidalos** — one tool that runs TLA+ work (SANY, TLC,
PlusCal, Apalache, TLAPS and the Community Modules) against any directory it is
pointed at, and sets the standard for how such a directory is laid out and
described. It serves the owner's repositories that keep formal models (apme,
nomos) and the owner's agents. The repository is in its planning stage: no Go
code exists yet. The plan is the first phase, and it lives in the
documentation vault.

## Layout

| Layer | Where | Entry points |
| --- | --- | --- |
| Tool (the product) | repository root, Go module to be declared at the first implementation stage | none yet |
| Documentation vault (Kadmos descendant) | `docs/`, selected by the root `.vault-root` | `docs/AGENTS.md`, `docs/PROJECT_AGENTS.md` |

## What the owner has settled

The settled points are recorded as accepted decisions under
`docs/decisions/`; this file does not restate them. In short: Go with Kong and
Task, every data format declared in protobuf (text protobuf for files people
edit, protobuf JSON for files programs write), a directory-scoped tool that
adopts common practice and invents only where none exists, a cheap CI tier per
pull request and a full tier weekly, apme's discipline of declared expected
outcomes, a public `full` Docker image and GoReleaser packages, and a public
repository.

## The Go layer

Engineering rules for code, tests, lint and tooling are not written yet. They
arrive with the first implementation stage and follow the go-kdl2 conventions
(Task as the single entry point, hermetic tooling under `.hermetic/`, strict
`golangci-lint`, testify `require`, rapid properties) unless a decision says
otherwise.

## The documentation layer

`docs/` is a Kadmos vault materialised by hand from the distribution manifest
of `abrosimov/kadmos` at commit `f37c225` (distribution version 0.2.0): Kadmos
ships no materialiser and the external validator, Lynkeus (`lynkeus-kadmou`),
was not available. The generated installed manifest and receipt were not
written; validation is not possible until the tool arrives. Write to the rules
in `docs/PROJECT_AGENTS.md` and expect them to be checked later.

The active design is the concept package `docs/concepts/tla-toolkit/`. Read
its entry note before touching anything under `docs/`. The work that follows
the concept is ordered by the roadmap `docs/roadmaps/tla-toolkit-delivery/`; a
stage opens only by the owner's word.

A file outside the vault refers to a note by a code anchor, one comment line
`ariadne-kadmou[<slug>|<relation>|kadmos://oikos/<path>]` with the relation
`implements`, `tests` or `evidences`; the note lists the slug in `anchored_by`.
Slugs are unique across the repository, and a note never carries a path into
code.

## Language

Written artefacts are in British English. Dialogue with the owner is in
Russian and is not transcribed: what a session settles is recorded as a
decision, not as a log.

## Agent instruction files

- `AGENTS.md` is the canonical shared instruction file at the repository root;
  `docs/AGENTS.md` is the Kadmos-distributed file and `docs/PROJECT_AGENTS.md`
  the vault-level project file.
- Keep `CLAUDE.md` as the single import line `@AGENTS.md`; do not duplicate
  rules there.
- Never point an instruction file at an absolute path or at another
  repository's working copy.
