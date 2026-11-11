---
note_id: "20261031180200034"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00034"
kind: quality
serves:
  - "[[formal-verifier#Petra the outside adopter]]"
status: proposed
supersedes:
  - "[[REQ-00030-the-template-checks-in-two-minutes]]"
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00034 — The template's checks run in two minutes on two CPUs

## Need

Petra's first impression is the template run, and the owner's later CI and
apme's private repository run on two cores. The predecessor measured on
"GitHub's two-core `ubuntu-latest`", but hosted runners of public
repositories have four vCPUs, so the measurement would not test the stated
budget ([[domain-analysis]], evidence).

## Requirement

Usability: validation and the full judged run of the template complete
within two minutes of wall time in a container limited to two CPUs, once the
image is pulled, on both platforms.

## Acceptance

- Threshold: at most 120 seconds for validation plus every template check,
  TLAPS proof included, with `docker run --cpus 2`, on `ubuntu-latest` and on
  `ubuntu-24.04-arm`.
- Measurement: the release pipeline times the template run on both platforms
  under that limit and fails above the threshold; the time is recorded with
  the release.

## Anchors

- [[REQ-00030-the-template-checks-in-two-minutes]] (predecessor)
- GitHub, "Supported runners and hardware resources",
  <https://docs.github.com/en/enterprise-cloud@latest/actions/reference/runners/github-hosted-runners>,
  via search 2026-10-31.
- Owner's plan prompt `tla-toolkit-plan-prompt.md`, "parallelism that fits a
  two-core runner", read 2026-10-31.
