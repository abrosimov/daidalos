# Project agent instructions — daidalos documentation vault

This file is owned by daidalos, as the distributed `AGENTS.md` provides. It
adds placement rules and authoring conventions; it redefines nothing Kadmos
declares. Read `AGENTS.md`, `standards/note-lifecycle.md` and
`standards/agent-contributions.md` first.

## Placement (declared rule)

The placement follows the apme vault, the owner's other Kadmos descendant,
so that one convention serves both repositories.

- `concepts/<slug>/` — one concept package: exactly one `concept` note (the
  entry point) and its `concept-detail` notes, one facet each. Declared in
  `concepts/.vault-schema.txtpb` and `concepts/.vault-spec.txtpb`.
- `decisions/<yyyy>/<mm>/<slug>.md` — one `decision` per note, typed
  `D-NNNNN`. A decision records what the owner agreed; it is `accepted` only
  by the owner's word. Declared in `decisions/`.
- `open_questions/<slug>.md` — one `open-question` per note, typed
  `OQ-NNNNN`, from `templates/open_question_template.md`. `blocks` names the
  notes that wait on the answer.
- `research-tools/<slug>.md` — one `research-tool` note per reasoning tool
  the design selected or deferred: what it is, why here, what it returns,
  where it bites.
- `problem-cards/PC-NNNNN/<slug>.md` — the problem-card register: one package
  per card (the thin card of C.22.2 naming its entity of concern), with each
  dated observation a sibling `problem-card-evidence` note in the package.
- `entities-of-concern/<slug>.md` — the register of entities of concern: one
  `entity-of-concern` note per exact referent claims are about, with its
  reference scheme, claim scope and the notes that concern it.
- `roadmaps/<roadmap-name>/` — one roadmap: a `plan` note named `plan.md` and
  one `roadmap-item` note per stage under `stages/`. A stage's problem card
  and options are written when the stage is entered, under `problem-cards/`
  and `decisions/` as everywhere else
  ([[the-roadmap-is-high-level-and-each-stage-shapes-its-problem-at-entry]]).
- Katoptron cases follow the Kadmos convention `katoptron/<yyyy>/<mm>/`.

Every descendant-owned kind is declared twice, in a `.vault-schema.txtpb`
(cadmus.v1) and a `.vault-spec.txtpb` (vault.v1) beside each other, as the
distributed `AGENTS.md` requires while Kadmos states its schema in both
languages. An edit keeps both in step. Conditional rules of the form "when
`status` is X, Y is forbidden" exist only in the cadmus.v1 file: vault.v1 has
no counterpart for them.

No `Inbox/`, `Notes/`, `Projects/` or other general-purpose directory. No Map
of Content or index note: a register is a directory of typed notes, and links
and backlinks are its index.

## Note discipline

- One note, one thing. Do not restate another note; link it.
- A file name is for people and unique across the repository. The typed handle
  lives in `aliases`; neither the name nor the path repeats it.
- Pattern ids live in `fpf_patterns`; how a pattern bites is written in the
  sentence where it bites. No `## FPF grounding` section.
- `## Evidence` holds evidence only: what was read, run, measured or said, with
  its edition. A wikilink already in the body is not evidence. A claim about
  another repository names the file read and the commit; a claim about an
  outside tool names the page fetched and its date.
- Frontmatter keys are lowercase `snake_case`; subtype values are hyphenated.
- Notes authored here omit `gov_self_evolvement`; it is reserved for Kadmos.
- Bodies are English. Dialogue with the owner is Russian and is not
  transcribed; what a session settles becomes a decision, not a log.

## Code anchors

A file outside the vault — Go code, a test, a protobuf schema, a Taskfile —
refers to a note by a code anchor, one comment line
`ariadne-kadmou[<slug>|<relation>|kadmos://oikos/<path>]` as Kadmos's
`standards/code-anchors.md` defines it and
[[the-vault-follows-kadmos-at-a-named-commit-and-code-anchors-tie-code-to-notes]]
adopts it. The relation is `implements`, `tests` or `evidences`; the path is
the note's path relative to this directory with its `.md` extension,
optionally with `#<heading>`. A slug is unique across the repository. A note
that an anchor names lists the slug in `anchored_by`, exact when present. A
note never carries a path into code.

## Authoring skills

- `.agents/skills/write-decision-or-open-question/SKILL.md` — write, resolve
  or supersede a decision or an open question to the rules of this file; a
  daidalos-owned adaptation of the Kadmos skill of the same name.
- `.agents/skills/scoped-agent-markdown/SKILL.md` and
  `.agents/skills/write-katoptron-case/SKILL.md` are Kadmos-distributed.

## Decision status vocabulary

Statements in concept notes are labelled where the label changes what a reader
may rely on:

- **Agreed** — established by the owner (the task statement or a later
  decision); the statement names the decision note.
- **Proposal** — a suggested approach with its rivals still live; it needs the
  owner's approval before it may be built on.
- **Open** — an unresolved question; it names an `open-question` note.

A proposal becomes agreed only through a `decision` note the owner accepts.
Nothing promotes a proposal by being cited, repeated or built upon.

## Lifecycle

The body of a landed note is immutable (`standards/note-lifecycle.md`). A
concept stays `status: wip` until the owner declares it released; the owner's
word, not the state of a branch, flips `status` to `approved`, and a decision
records it. A `wip` package may land on the default branch; after landing, any
change of substance is a successor note under the Kadmos lifecycle.

## Illustrations

Command lines, text-protobuf fragments and directory trees in concept notes
are illustrations of a claim, not contracts or implementation instructions,
until a protobuf schema in `proto/` or a decision fixes them. Each fragment
names the claim it illustrates.
