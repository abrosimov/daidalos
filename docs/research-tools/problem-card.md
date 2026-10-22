---
note_id: 20261022210001
created: 2026-10-22
language: en
type: note
subtype: research-tool
retention: active
framework: fpf-core
pattern_id: "C.22.2"
companions:
  - "C.2.1"
status: selected
shapes:
  - "[[three-runners-of-one-discipline-drift-apart]]"
  - "[[a-full-gate-costs-more-than-a-runner-can-carry]]"
  - "[[a-check-that-passes-for-the-wrong-reason]]"
  - "[[tla-toolkit]]"
authorship: agent
assistant: claude
---
# Problem card (C.22.2)

**Tool.** FPF Core `C.22.2 - ProblemCard`, thin first-use form (`C.22.2:2.1`),
with `C.2.1` for the constitution of what a card is about. Edition: the
devbox-setup bundle at `dot_ai/skills/fpf-thinking/references/FPF-Spec.md`,
read 2026-10-22.

## What it is

A problem card turns a signal — a drift, a cost, a risk, a request shaped like
a solution — into one reviewable problem-side record before any method or
work is chosen. The thin form has six items: the signal that made the
practitioner stop; the one exact entity of concern with its reference scheme
and claim scope; which claim family is current (an actual problem, an
anticipated condition, a solvability claim); why this is not a wish or a
ticket; what would count as improvement or as an acceptance probe; and one
honest next use. A card that lacks an acceptance probe may preserve the signal
but cannot claim to be ready for planning.

## Why it was selected here

The owner's request arrived shaped like a solution: one tool, in Go, with a
named command set. The cards separate the three problems that tool answers —
drift between three runners, a gate too expensive for CI, and checks that
pass for the wrong reason — from the tool that is proposed to answer them, so
that each stage of the roadmap can be judged against a probe and not against
the presence of code.

## What it returns

One thin card per problem under `problem-cards/`, each naming its entity of
concern and an acceptance probe the migration stage can run. The receiving
use is the roadmap [[plan]]: a stage opens against a card and closes against
its probe.

## Where it bites

- [[three-runners-of-one-discipline-drift-apart]]: the probe is "the same
  results, check for check", which the owner stated as the migration's
  acceptance criterion.
- [[a-full-gate-costs-more-than-a-runner-can-carry]]: the probe is the
  measured minutes of apme's PC-00011, the case to beat.
- [[a-check-that-passes-for-the-wrong-reason]]: the probe is a run in which a
  check that must be violated is not, and the tool reports a deviation.
- [[tla-toolkit]]: the entry note carries the project-level card by link, not
  by restatement.

## Neighbours not taken

- `C.22.PFR`: whether an actual adverse condition obtains today. The drift
  card is anticipated, not actual; the cost card is actual and cites apme's
  measurement rather than re-establishing it.
- `C.22` (TaskSignature): method selection, which the owner has already done
  for the stack and the formats. Not reopened.

## Evidence

- `FPF-Spec.md` § C.22.2:1 and § C.22.2:2.1–2.2, lines 63543–63720 of the
  bundle edition above.
