---
name: write-decision-or-open-question
description: Write, resolve or supersede a decision (D-NNNNN) or an open question (OQ-NNNNN) in the apme vault. Use when a rule, vocabulary, boundary, name or schema of the design changes, when a question only the owner can settle outlives the session, or when a landed decision must be replaced.
---
# Write Decision or Open Question

An apme-owned adaptation of the Kadmos skill of the same name
(`abrosimov/kadmos` at commit `0735f4b`, `.agents/skills/write-decision-or-open-question/SKILL.md`),
written to the conventions of `../../../PROJECT_AGENTS.md`. Read that file,
`../../../standards/note-lifecycle.md` and
`../../../standards/agent-contributions.md` before authoring. The schemas are
`../../../decisions/.vault-schema.txtpb` and
`../../../open_questions/.vault-schema.txtpb`; the templates are
`../../../templates/decision_template.md` and
`../../../templates/open_question_template.md`.

## Choose the record

- A **decision** records what the owner agreed: a rule, a vocabulary, a
  boundary, a name, a schema, or the rejection of one. An edit to a concept
  note that applies an accepted decision needs no new decision.
- An **open question** records a question only the owner can settle, whose
  answer a decision or a piece of work depends on, and that outlives the
  session. A question the agent can settle from the repository or the model is
  research, not an open question.
- A reading the owner has not decided is a constant of the formal model, never
  a change to a concept note; the open question carries the trace
  (`../../../../AGENTS.md`, the formal model).

## Allocate identity

1. The handle is the highest existing number of that prefix plus one, counted
   across the live directory, `archive/` and `graveyard/`, zero-padded to five
   digits. Numbers are never reused.
2. `note_id` is the creation timestamp as fourteen digits, `yyyymmddHHMMSS`.
   Search the vault to confirm it is unclaimed.
3. Paths are `decisions/<yyyy>/<mm>/<slug>.md` and `open_questions/<slug>.md`.
   The slug is lowercase ASCII kebab-case made for people; it does not repeat
   the handle, which lives in `aliases` alone. The heading carries both:
   `# D-NNNNN — {{title}}`; an open question's heading is its title.
4. Omit `gov_self_evolvement`; it is reserved for Kadmos.

## Write a decision

Copy the template. Fill the three sections; none is optional.

- **Decision** states what is decided so that a reader can check it. Rules,
  names and boundaries go here; reasons may follow under a `## Why …` heading
  when the choice needs them. Link every note the decision acts on.
- **Consequences** lists what changes: notes amended, model constants fixed,
  checks that become contrasts, follow-ups, rivals rejected and where they are
  recorded, and what deliberately stays.
- **Evidence** holds evidence only: who agreed, when, in which words; what was
  read, run or measured, with its edition. A wikilink already in the body is
  not evidence.

Do not quote, restate or paraphrase another note's prose anywhere in the body.
Link it.

A drafted decision carries `status: proposed`. Set `status: accepted` only on
the owner's word; silence is not approval, and nothing promotes a proposal by
being cited, repeated or built upon.

## Write an open question

Copy the template. State one question, its rivals where they are known, and
what will resolve it. A question that would need several decisions is several
open questions. Link the work it holds up in `blocks`.

`Answered so far` is append-only and receives entries only before the note
first lands: the `open-question` subtype declares no append-only section, so a
landed question is answered in frontmatter alone (apme's decision "how a
stage is opened when its note has landed", not distributed here). Findings
and traces live in linked notes and in the model directory, not in the
question.

## Resolve or supersede

- An open question whose decision has landed gets `status: resolved` and
  `resolved_by` naming the decision, and nothing else changes: its body is
  landed and its path stays. The concept notes the decision amends are edited
  in place while the concept is `wip`; the decision names them.
- A reformulated question is a new note; the old one gets
  `status: superseded`, `superseded_by`, `retention: buried` and moves below
  `graveyard/`.
- A decision is replaced, never edited. Write the successor with `supersedes`
  naming the predecessor; give the predecessor `status: superseded`,
  `superseded_by` and `retention: buried`, and move it below
  `graveyard/decisions/<yyyy>/<mm>/`. Links by basename keep resolving; check
  any path-qualified link before the move.

## Tie the code to the decision

When a module, property, check or test realises or evidences the decision,
declare the anchor in that file as `../../../PROJECT_AGENTS.md` describes, and
list the slug in the decision's `anchored_by`. A decision that changes a
reading of the model fixes the constant, turns the finding that showed the
rejected reading into a contrast, and keeps its counterexample.

## Before handing off

Run `git diff --check`. If `tla-models/` changed, run
`task model:verify` from the repository root. External
validation is Lynkeus (`lynkeus-kadmou`); report its absence as an evidence
limit, not as success. Do not commit, push or set a status beyond what the
owner asked for.
