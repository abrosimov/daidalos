---
note_id: 20261022210003
created: 2026-10-22
language: en
type: note
subtype: research-tool
retention: active
framework: dpf-systems-engineering
pattern_id: "SYSE.30"
companions:  - "SYSE.31"
status: selected
shapes:
  - "[[the-image-and-the-packages-are-built-by-goreleaser-from-one-pin-file]]"
  - "[[a-cheap-tier-per-pull-request-and-a-full-tier-weekly]]"
  - "[[doctor-checks-the-host-against-the-pins]]"
authorship: agent
assistant: claude
---
# Repeatable builds and trustworthy CI (SYSE.30, SYSE.31)

**Tool.** Systems Engineering DPF `SYSE.30` (recover source, dependencies,
toolchain and environment before a label counts as a build identity) and
`SYSE.31` (for one change, what each check establishes, on what, and who
acts on failure). Edition: `SYSTEMS-ENGINEERING-PRINCIPLES-FRAMEWORK.md`
lines 13257 and 13400, read 2026-10-22.

**Why here.** A TLA+ run depends on five tools, a JVM and, for TLAPS, a tree
of provers; a result is evidence only if those bytes are recoverable. The
two CI tiers must each establish something a reviewer acts on.

**Where it bites.** D-00012: one pin file is the build identity of image and
package. D-00013: a host that passes `doctor` reproduces the image. D-00005:
the cheap tier establishes parse, types, currency, simulation and coverage;
the full tier the catalogue. go-kdl2's `Taskfile.yml` and `bin/bootstrap.sh`
at `5c6ffd0` are a working instance.
