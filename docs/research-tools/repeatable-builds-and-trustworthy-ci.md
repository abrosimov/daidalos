---
note_id: 20261022210003
created: 2026-10-22
language: en
type: note
subtype: research-tool
retention: active
framework: dpf-systems-engineering
pattern_id: "SYSE.30"
companions:
  - "SYSE.31"
status: selected
shapes:
  - "[[the-image-and-the-packages-are-built-by-goreleaser-from-one-pin-file]]"
  - "[[a-cheap-tier-per-pull-request-and-a-full-tier-weekly]]"
  - "[[doctor-checks-the-host-against-the-pins]]"
authorship: agent
assistant: claude
---
# Repeatable builds and trustworthy CI (SYSE.30, SYSE.31)

**Tool.** Systems Engineering DPF `SYSE.30 - Make Software Builds Repeatable
and Traceable` and `SYSE.31 - Keep Software Feedback and Continuous
Integration Fast and Trustworthy`. Edition: the devbox-setup bundle,
`DPFs/Engineering DPF Suite/SYSTEMS-ENGINEERING-PRINCIPLES-FRAMEWORK.md`,
lines 13257 and 13400, read 2026-10-22.

## What it is

SYSE.30 asks for one required output and one actual build attempt, and
recovers its source, resolved dependencies, instructions, toolchain and
environment before a source label is taken as a build identity. The result
is a repeatable procedure and an input/output account, or the one
uncontrolled input that prevents it. SYSE.31 asks, for one change, what each
check can establish, on which artefact, under which conditions, and who acts
on failure; the result is a feedback arrangement with interpretable outcomes
and a bounded response to a failed or missing result, not a target number of
checks.

## Why it was selected here

A TLA+ run depends on five tools of three languages, a JVM and, for TLAPS, a
tree of provers. A check's result is only evidence if the bytes that produced
it are recoverable: the pin file, the image digest and `doctor` exist for
that. The two CI tiers the owner decided are a SYSE.31 arrangement: the cheap
tier must establish something a reviewer can act on in minutes, and the full
tier must not be rerun until green.

## What it returns

The pin-file contract, the `doctor` checklist and the rule that an image and a
package built from the same pin file report the same results; and for CI, the
list of what each tier establishes and what a red result means.

## Where it bites

- [[the-image-and-the-packages-are-built-by-goreleaser-from-one-pin-file]]:
  one pin file is the build identity for both artefacts.
- [[doctor-checks-the-host-against-the-pins]]: a host that passes `doctor`
  reproduces what the image reports.
- [[a-cheap-tier-per-pull-request-and-a-full-tier-weekly]]: the cheap tier
  establishes parse, types, translation currency, simulation and coverage;
  the full tier establishes the catalogue.

## Evidence

- SYSE.30:1 and SYSE.31:1, bundle edition above.
- go-kdl2's `Taskfile.yml` (`ci` task) and `bin/bootstrap.sh` at commit
  `5c6ffd0`, read 2026-10-22, as a working instance of both patterns.
