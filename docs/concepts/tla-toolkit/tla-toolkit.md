---
note_id: 20261022215001
created: 2026-10-22
language: en
type: note
subtype: concept
retention: active
aliases:
  - "CONCEPT-00001"
status: wip
authorship: agent
assistant: claude
source_refs:
  - "Owner's task statement 'Prompt: plan a TLA+ toolkit repository', received 2026-10-22"
  - "Owner's dialogue of 2026-10-22 (Russian, not transcribed): Kadmos vault in docs, plan as the first phase, daidalos as the tool's repository"
fpf_patterns:
  - "C.22.2"
  - "C.11"
  - "SYSE.30"
  - "SYSE.31"
---
# The TLA+ toolkit

This is the entry note of the concept package for **daidalos**, one tool that
runs TLA+ work against any directory it is pointed at and sets the standard
for how such a directory is laid out and described. It carries the problem,
the concept's identity and its work product; every facet is a sibling note
listed under [[#Facets]]. The package is the plan the owner asked for and
is work in progress until the owner releases it.

## Problem

Three thin cards (C.22.2) are register entries under `problem-cards/`:

- [[three-runners-of-one-discipline-drift-apart]] (PC-00001): the owner's
  repositories run their models three ways that no longer fit together.
- [[a-full-gate-costs-more-than-a-runner-can-carry]] (PC-00002): apme's
  full gate takes 82 minutes, four fifths of it in 17 Apalache runs of one
  induction step.
- [[a-check-that-passes-for-the-wrong-reason]] (PC-00003): a lane can be
  green while the check it was meant to run never ran.

The entities those cards are about are register entries under
`entities-of-concern/`: [[the-daidalos-tool]], [[a-model-directory]],
[[the-layout-and-manifest-standard]], [[a-check-run]], [[the-apme-gate]],
[[the-nomos-gate]], [[a-counterexample-package]], [[the-pinned-toolchain]].

## What this concept is

daidalos is a command-line tool, in Go, that is pointed at a model directory
and does everything the owner's repositories do to their models today, the
same way in every repository: parses, translates PlusCal, typechecks, checks
with TLC and Apalache, simulates, measures coverage, draws state graphs,
proves with TLAPS, and judges every outcome against the one the manifest
declares. The directory's layout and its manifest are the standard the tool
publishes; the manifest is a text-protobuf file under a schema the tool
owns. The tool is distributed as a public image with every tool inside and
as packages that fetch the pinned tools themselves. All of this is
**Agreed** ([[the-tool-is-go-with-kong-and-task]],
[[every-data-format-is-declared-in-protobuf]],
[[the-tool-works-on-a-directory-and-sets-the-standard-for-its-layout]],
[[the-tools-inside-are-sany-tlc-pluscal-apalache-tlaps-and-the-community-modules]],
[[a-cheap-tier-per-pull-request-and-a-full-tier-weekly]],
[[every-check-declares-the-outcome-it-must-report]],
[[a-full-image-and-goreleaser-packages-with-a-doctor-command]],
[[the-repository-is-public]]).

What the tool is *not*: it does not write models, does not decide what a
model means, and does not carry any one repository's claims. apme's
constructs and nomos's assurance relations to specification claims stay in
their manifests as data the tool carries through and reports, never as
semantics the tool interprets. This boundary is a **Proposal** stated in
[[the-layout-and-manifest-standard]].

Two readings of the owner's task statement are made explicit here because
they shape the plan:

- "Mode" of a check, which the owner lists as a manifest field, is read as
  apme reads it: the expected outcome (`holds`, or the violation of a named
  property) together with the kind of claim (property, rival, finding,
  witness, probe), plus the tool's own mode where it has one (TLC
  exhaustive or simulation; Apalache check, simulate or test). The reason:
  apme's catalogue has no field named mode and needs none; the pair
  `expect` and `kind` carries what a reader asks of a check.
- The repository is already named daidalos by the owner's act of creating
  it, so the prompt's request for three names is answered; the plan
  proposes none.

## Work product and completion

The work product is the released tool: a version of daidalos whose image
and packages run apme's 179 checks and nomos's 18 lanes and report, for
every one, the outcome the repository's own runner reports today. The
owner's acceptance criterion for the migration is that comparison, check
for check. Completion of the concept is that both repositories' CI call
daidalos and their own runners are removed; until then the concept stays
`wip` ([[the-roadmap-is-high-level-and-each-stage-shapes-its-problem-at-entry]]).

## Decision status

Statements are labelled **Agreed**, **Proposal** or **Open** where the
label changes what a reader may rely on. Agreed statements name the
decision; proposals name the facet that argues them; open statements name
the `open-question` note. The open questions of this package are
[[how-the-tool-keeps-derives-or-compares-counterexamples]] and
[[which-licence-the-repository-carries]].

## Facets

- [[the-layout-and-manifest-standard]] — the feature-by-feature comparison
  of apme, nomos, the devbox prototype and outside practice; the proposed
  directory layout; the manifest schema with the origin of every field.
- [[the-command-set]] — every command, with what it reads, runs and writes.
- [[performance-by-design]] — the case to beat and the four measures: one
  Apalache run per step, a reused JVM, profiling, two-core parallelism.
- [[counterexamples]] — how the tool keeps, derives or compares them, as
  options the owner decides.
- [[distribution-and-pinning]] — image, packages, versions, pins, upgrades
  and what `doctor` checks.
- [[migration-of-apme-and-nomos]] — how each repository moves onto the
  tool against the check-for-check criterion.

The stages that build the tool are in [[plan]].

## Evidence

- `abrosimov/apme`, branch `model-toolchain-go` at `32563c1`:
  `tla-models/catalogue.txtpb` (179 checks), `tla-models/pins.txtpb`,
  `cmd/tlam/`, `internal/tlamodels/`, `proto/apme/tlamodels/v1/`,
  `docs/problem-cards/PC-00011/`, `docs/problem-cards/PC-00012/`,
  `docs/open_questions/whether-a-counterexamples-trace-is-kept-or-derived.md`,
  read 2026-10-22.
- `abrosimov/nomos` at `73ce4f8`: `tla/`, `proto/nomos/tla/v1/model_manifest.proto`,
  `tla/scripts/`, `tla/skeleton/CHECKLIST.md`, `.github/workflows/tla-check.yml`,
  read 2026-10-22.
- `abrosimov/devbox-setup`, `roles/devbox/files/dot_ai/skills/tla-plus/` and
  `agents/formal_model_writer.md`, read 2026-10-22.
- `abrosimov/go-kdl2` at `5c6ffd0`: `Taskfile.yml`, `bin/bootstrap.sh`,
  `.golangci.yaml`, `AGENTS.md`, read 2026-10-22.
