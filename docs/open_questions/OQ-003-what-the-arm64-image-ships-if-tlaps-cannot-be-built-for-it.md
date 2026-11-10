---
note_id: "20261031150000203"
created: 2026-10-31
language: en
type: note
subtype: open-question
retention: active
aliases:
  - "OQ-003"
status: resolved
resolved_by: "[[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]]"
blocks:
  - "[[D-025-tlaps-for-arm64-is-built-from-source]]"
  - "[[REQ-00024-two-platforms-with-identical-tools]]"
authorship: agent
assistant: claude-fable-5-1
---
# OQ-003: What the arm64 image ships if TLAPS cannot be built for it within the cycle

**Question.** If building TLAPS for `linux/arm64` from source
([[D-025-tlaps-for-arm64-is-built-from-source]]) does not succeed by the
middle of the cycle, what is published for `linux/arm64`?

**Why only the owner can answer.** Every option bends
[[D-009-one-full-public-docker-image-for-amd64-and-arm64]] — one full image
on both platforms — in a different direction; which bend is acceptable is
the owner's call. Upstream publishes no Linux arm64 TLAPS (`tlaplus/tlapm`
`1.6.0-pre`, GitHub API 2026-10-31).

**What will resolve it.** The owner's choice, recorded as a decision; it is
needed only if the time box expires.

**Options**, as a user on an Apple Silicon Mac (where Docker runs
`linux/arm64` natively and `linux/amd64` under emulation) would see them:

| Option | What Mira sees on an arm64 host | Cost |
|---|---|---|
| (a) publish arm64 without TLAPS; the TLAPS verifier there says it is not in this platform's image and names the command to run the amd64 image instead; the release notes and the image labels say so | every tool but TLAPS runs natively; a proof run needs `--platform linux/amd64` | the arm64 image is not "full" until the build works |
| (b) publish `linux/amd64` only until TLAPS builds for arm64 | everything runs, all of it under emulation, slower | no native arm64 image at all |
| (c) delay the whole first release until TLAPS builds for arm64 | nothing until then | the image, the template and the rules all wait on one tool |

**Recommendation.** (a): every other tool, and the whole manifest-driven
workflow, runs natively for the owner's own arm64 machine and for agents
there; the gap is stated where a user meets it and closes with a pin change
when the build works.

## Answered so far
