# Project agent instructions — daidalos documentation vault

Owned by daidalos, as the distributed `AGENTS.md` provides; it adds placement
and conventions and redefines nothing Kadmos declares. Read `AGENTS.md`,
`standards/note-lifecycle.md` and `standards/agent-contributions.md` first.

## Placement

- `concepts/<slug>/`: one `concept` note and its `concept-detail` notes, one
  facet each.
- `decisions/<yyyy>/<mm>/<slug>.md`: one `decision`, typed `D-NNNNN`;
  `accepted` only by the owner's word.
- `open_questions/<slug>.md`: one `open-question`, typed `OQ-NNNNN`;
  `blocks` names what waits on it.
- `research-tools/<slug>.md`: one `research-tool` per reasoning tool
  selected or deferred.
- `problem-cards/PC-NNNNN/<slug>.md`: one thin card (C.22.2) per package,
  each dated observation a sibling `problem-card-evidence` note.
- `entities-of-concern/<slug>.md`: one `entity-of-concern` per exact
  referent.
- `roadmaps/<name>/`: `plan.md` and one `roadmap-item` per stage under
  `stages/`; a stage's card and options are written at entry
  ([[the-roadmap-is-high-level-and-each-stage-shapes-its-problem-at-entry]]).
- `research/<slug>.md`: one Kadmos `agent-artifact` of kind `research`,
  from `templates/ai_research_template.md`; a state-of-the-art view or a
  method catalogue the design rests on.
- Katoptron cases: `katoptron/<yyyy>/<mm>/`.

Each descendant kind is declared in the directory's `.vault-spec.txtpb`
(`vault.v1`), the language Kadmos is moving to; no `cadmus.v1` delta is
written. No general-purpose directory; no index note or Map of Content.

## Note discipline

- One note, one thing; link, do not restate.
- File names are for people and unique across the repository; the handle
  lives in `aliases` only.
- Pattern ids live in `fpf_patterns`; how one bites is written where it
  bites.
- `## Evidence` names what was read, run, measured or said, with its
  edition. Concept notes state the design in the project's own terms;
  what other projects do belongs in a card's evidence note.
- Frontmatter keys are `snake_case`; subtype values hyphenated; no
  `gov_self_evolvement`.
- Bodies are English. Dialogue with the owner is Russian and not
  transcribed; what a session settles becomes a decision.
- Prose follows FPF `F.19`: the governing claim first, every predicate with
  its participants, no guard against a reading no intended reader would
  make, a list only where the reader must hold its members together.

## Code anchors

A file outside the vault refers to a note by one comment line
`ariadne-kadmou[<slug>|<relation>|kadmos://oikos/<path>]`, relation
`implements`, `tests` or `evidences`, as
[[the-vault-follows-kadmos-at-a-named-commit-and-code-anchors-tie-code-to-notes]]
adopts from Kadmos. The note lists the slug in `anchored_by`; slugs are
unique across the repository; a note never carries a path into code.

## Skills

`.agents/skills/write-decision-or-open-question/SKILL.md` (daidalos-owned); `scoped-agent-markdown` and
`write-katoptron-case` are Kadmos-distributed.

## Statement labels and lifecycle

In concept notes, **Agreed** names the decision that established a
statement, **Proposal** marks one that needs the owner's approval, **Open**
names an `open-question` note. Nothing promotes a proposal by being cited.
A concept stays `wip` until the owner releases it; a landed body is
immutable and a change of substance is a successor note. Command lines,
text-protobuf fragments and trees in concept notes illustrate a claim until
a schema in `proto/` or a decision fixes them.
