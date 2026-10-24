# Agent Guide

**daidalos** is one tool that runs TLA+ work (SANY, TLC, PlusCal, Apalache,
TLAPS, the Community Modules) against any directory it is pointed at and
sets the standard for that directory's layout and manifest. It serves the
owner's model repositories (apme, nomos) and the owner's agents. No Go code
exists yet; the plan is the first phase and lives in the vault.

| Layer | Where | Entry points |
| --- | --- | --- |
| Tool | repository root; Go module declared at the first implementation stage | none yet |
| Documentation vault (Kadmos descendant) | `docs/`, named by the root `.vault-root` | `docs/AGENTS.md`, `docs/PROJECT_AGENTS.md` |

The owner's settled points are accepted decisions under `docs/decisions/`.
Engineering rules for Go arrive with the first implementation stage and
follow go-kdl2 (Task as the entry point, hermetic tooling under
`.hermetic/`, strict `golangci-lint`, testify `require`, rapid properties)
unless a decision says otherwise.

`docs/` is materialised by hand from `abrosimov/kadmos` at `f37c225`
(distribution 0.2.0), as the subset this project uses: the `vault.v1`
specs, the note-lifecycle and agent-contributions standards, the note and
research templates, the portable Obsidian profile. The `cadmus.v1` schema,
the Katoptron, changelog and distribution machinery are left out until
needed. Kadmos ships no materialiser and Lynkeus was unavailable, so no
installed manifest or receipt was written and validation waits for the
tool. Write to `docs/PROJECT_AGENTS.md`. The active design is
`docs/concepts/tla-toolkit/`; read its entry note before touching `docs/`.
Stages are in `docs/roadmaps/tla-toolkit-delivery/` and open only by the
owner's word.

Code refers to a note by one comment line
`ariadne-kadmou[<slug>|<relation>|kadmos://oikos/<path>]`, relation
`implements`, `tests` or `evidences`; the note lists the slug in
`anchored_by`; slugs are unique; a note never carries a path into code.

Written artefacts are British English; dialogue with the owner is Russian and
not transcribed. `AGENTS.md` is canonical; `CLAUDE.md` is the single line
`@AGENTS.md`; no instruction file points at an absolute path or another
repository's working copy.
