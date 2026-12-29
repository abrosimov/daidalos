# Project agent instructions — formal-verifier documentation vault

This file is owned by formal-verifier, as the distributed `AGENTS.md`
provides. It adds placement rules and authoring conventions; it redefines
nothing Kadmos declares. Read `AGENTS.md`, `standards/note-lifecycle.md` and
`standards/agent-contributions.md` first.

## State of the vault

- The vault was materialised by hand from kadmos distribution `0.2.0`
  (`distribution/manifest.json` in the kadmos source repository), profile
  `instance`. No materialiser ran: the generated receipts
  `.cadmus-manifest.json` and `.cadmus-distribution.json` are absent on
  purpose, and the managed files are tracked without a hash receipt.
- No machine validation runs yet. Lynkeus (`lynkeus-kadmou`) is not invoked
  and the `.vault-schema.txtpb` and `.vault-spec.txtpb` deltas for the
  project-owned homes below are not written. The templates are the authority
  for a note's shape until the deltas exist. Structure that a validator would
  reject is still a defect; fix it when found.
- Nothing has landed on the default branch yet. Until the first landing, a
  note body may still be edited; after it, `standards/note-lifecycle.md`
  applies and a change is a successor note.

## Placement (declared rule)

Every home follows the dated layout `<home>/<yyyy>/<mm>/<ID>-<slug>.md` unless
stated otherwise. The typed handle lives in `aliases`; the file name starts
with it so that a path is readable on its own.

- `concepts/<slug>/` — one concept package: exactly one `concept` note (the
  entry point, named after the package) and its `concept-detail` notes, one
  facet each. Templates: `concept_template.md`, `concept_detail_template.md`.
  The product specification, the domain analysis and the domain model of
  formal-verifier are facets of `concepts/formal-verifier/`.
- `requirements/<yyyy>/<mm>/REQ-NNNNN-<slug>.md` — one `requirement` per
  note, `kind: functional | quality`. Written by the technical product
  manager. Template: `requirement_template.md`.
- `invariants/<yyyy>/<mm>/INV-NNNNN-<slug>.md` — one `invariant` per note,
  `status: prose | formal | checked`, body with a `## Statement` heading.
  The domain expert writes the prose; the domain modeller adds `predicate`
  and moves `status` to `formal`; a model check or a test with a code anchor
  on `#Statement` moves it to `checked`. Template: `invariant_template.md`.
- `scenarios/<yyyy>/<mm>/SC-NNNNN-<slug>.md` — one `scenario` per note, one
  Given/When/Then, `covers` at least one requirement. Template:
  `scenario_template.md`.
- `workstreams/<yyyy>/<mm>/WS-NNNNN-<slug>.md` — one `workstream` per note,
  the unit an implementing agent receives. Template:
  `workstream_template.md`.
- `decisions/<yyyy>/<mm>/D-NNN-<slug>.md` — one `decision` per note. A
  decision is `accepted` only by the owner's word; an agent writes it as
  `proposed`. Template: `decision_template.md` (kadmos).
- `open_questions/OQ-NNN-<slug>.md` — one `open-question` per note; `blocks`
  names the notes that wait on the answer. Template:
  `open_question_template.md` (kadmos).
- `problem-cards/PC-NNNNN/<slug>.md` — the problem-card register, one package
  per card. Template: `problem_card_template.md` (from apme).
- `entities-of-concern/<slug>.md` — one `entity-of-concern` note per exact
  referent claims are about. Template: `entity_of_concern_template.md`.
- `roadmaps/<roadmap-name>/` — a `plan` note named `plan.md` and one
  `roadmap-item` note per stage under `stages/`. Templates:
  `roadmap_plan_template.md`, `roadmap_stage_template.md`.
- `research/<yyyy>/<mm>/<slug>.md` — one Kadmos `agent-artifact` of
  `artifact_kind: research` per note: a survey or a method catalogue that an
  open question or a decision rests on. It carries no typed handle and no
  `aliases`; the slug alone names it. Template: `ai_research_template.md`.
- Katoptron cases follow the kadmos convention `katoptron/<yyyy>/<mm>/`.

Identifiers are allocated as the next free number in the home, zero-padded
to the width the template shows (`D-NNN`, `OQ-NNN`, `REQ-NNNNN`, `INV-NNNNN`,
`SC-NNNNN`, `WS-NNNNN`, `PC-NNNNN`). An identifier is never reused or
renumbered.

No `Inbox/`, `Notes/`, `Projects/` or other general-purpose directory. No
Map of Content, index note or hand-written coverage table: coverage
(requirement → scenarios, invariant → scenarios, invariant → anchors) is
derived by following `covers`, `exercises`, `implements`, `verifies` and
`anchored_by`.

## Note discipline

- One note, one thing. Do not restate another note; link it with a wikilink
  or a relative Markdown link.
- A file name is for people and unique across the vault. The typed handle
  lives in `aliases` and as the file-name prefix.
- `## Evidence` holds evidence only: what was read, run, measured or said,
  with its edition or commit. A wikilink already in the body is not evidence.
- Frontmatter keys are lowercase `snake_case`; subtype values are hyphenated.
  Notes authored here omit `gov_self_evolvement`; it is reserved for kadmos.
- Agent-authored notes carry `authorship: agent` and `assistant` set to the
  model that wrote them; a human who edits the body changes `authorship`.
- Bodies are British English. Dialogue with the owner is Russian and is not
  transcribed; what a session settles becomes a decision, not a log.
- Evidence from another repository names the repository, the commit or the
  tag, and the path. A claim about an external tool names the source fetched
  and its date.

## Decision status vocabulary

Statements in concept notes are labelled where the label changes what a
reader may rely on:

- **Agreed** — established by the owner (the task statement or a later
  decision); the statement names the decision note.
- **Proposal** — a suggested approach with its rivals still live; it needs the
  owner's approval before it may be built on.
- **Open** — an unresolved question; it names an `open-question` note.

A proposal becomes agreed only through a `decision` note the owner accepts.
Nothing promotes a proposal by being cited, repeated or built upon.

## Code anchors

A file outside the vault refers to a note by a code anchor, one comment line
`ariadne-kadmou[<slug>|<relation>|kadmos://oikos/<path>]` as kadmos's
`standards/code-anchors.md` defines it. The relation is `implements`, `tests`
or `evidences`; the path is the note's path relative to this directory with
its `.md` extension, optionally with `#<heading>`. A slug is unique across the
repository. A note that an anchor names lists the slug in `anchored_by`. A
note never carries a path into code. Cross-vault references follow kadmos's
`standards/cross-instance-references.md`.

## Authoring skills

- `.agents/skills/write-decision-or-open-question/SKILL.md` — write, resolve
  or supersede a decision or an open question (adapted from apme; the
  placement rules of this file take precedence where they differ).
- `.agents/skills/scoped-agent-markdown/SKILL.md` and
  `.agents/skills/write-katoptron-case/SKILL.md` are kadmos-distributed.
