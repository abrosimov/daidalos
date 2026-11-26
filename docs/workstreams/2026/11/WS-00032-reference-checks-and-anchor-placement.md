---
note_id: "20261126100000032"
created: 2026-11-26
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00032"
implements:
  - "[[REQ-00017-validate-a-model-directory]]"
verifies:
  - "[[SC-00023-a-held-model-with-an-evidences-anchor-is-reported]]"
  - "[[INV-00029-anchor-slugs-are-well-formed-and-unique-within-the-mount]]"
  - "[[INV-00015-a-held-model-carries-no-evidences-anchor-and-reports-as-held]]"
depends_on:
  - "[[WS-00031-unit-discovery-the-layout-rules-and-the-derived-facts]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# WS-00032 — Reference checks and anchor placement

## Outcome

Validation checks that every name a check hands a tool exists in the module
closure the tool reads, and that every code anchor sits where it names one
thing.

Reference rules (the closure of a check is its module and every module of
the unit or of `dependsOn` it extends or instantiates, transitively):

| Rule | Statement |
| --- | --- |
| R38 | Every name the check's TLC configuration gives under `INIT`, `NEXT`, `SPECIFICATION`, `INVARIANT`/`INVARIANTS` and `PROPERTY`/`PROPERTIES` is an operator defined in the closure. |
| R39 | Every Apalache operator the check names (`init`, `next`, `cinit`, `inv`, `temporal`, `before`, `action`, `assertion`) is defined in the closure. |
| R40 | `project.eventVar`, `project.observationVar` and every `project.hide` entry are `VARIABLES` of the closure. |

Anchor placement:

| Rule | Statement |
| --- | --- |
| R41 | In `daidalos.jsonc` an anchor is a `//` comment line directly above one check object of `checks`, and belongs to that check. In a `.tla` module an anchor is a comment line directly above a named operator definition, a `THEOREM` or `LEMMA`, or a named `ASSUME`. "Directly above" means in the unbroken run of comment lines that ends on the line before it. An anchor anywhere else — a file header, inside a check, above a constant or variable, at the end of a file — is a finding. |

The existing anchor rules stay: the anchor's form, the uniqueness of its
slug within the mount (R26, INV-00029) and no `evidences` anchor in a held
model (R31, INV-00015). The uniqueness walk reads `daidalos.jsonc` files and
modules and skips every `.daidalos/`, `approved/` and `unreviewed/`
directory, so that the snapshot's copies never count as second
declarations.

## Scope

In:

- `internal/validation` (configuration names, Apalache operators, project
  variables, anchor placement, the mount walk)
- the module scanner's recognition of operator definitions, `THEOREM`,
  `LEMMA`, named `ASSUME` and `VARIABLES` declarations

Out:

- operators of registry and standard library modules: a name the closure
  does not define is reported even when a library defines it
- anchors in files outside units, which keep their own rules

## Done when

1. Given a configuration with `INVARIANTS TypeOK Missing` where `Missing` is
   defined nowhere in the closure, when `validate` runs, then R38 is reported
   at the configuration's line naming `Missing`.
2. Given an Apalache check with `cinit: "CInit"` on a wrapper that defines
   `CInit`, then nothing is reported; with `cinit: "CInitX"`, then R39 names
   it.
3. Given a wrapper that reaches its description by an unqualified `INSTANCE`,
   then the description's operators count as defined in the wrapper's
   closure.
4. Given `project.eventVar` naming a constant instead of a variable, then
   R40 is reported.
5. Given an anchor on the line directly above a check object in
   `daidalos.jsonc`, then it is accepted and attributed to that check; given
   the same anchor above the `checks` key, at the top of the file or inside a
   check, then R41 is reported.
6. Given an anchor directly above `LEMMA InitEstablishesIndInv`, or above a
   named `ASSUME`, then it is accepted; given an anchor in the comment block
   between the `MODULE` line and the first declaration, or separated from the
   definition by a blank line, then R41 is reported.
7. Given two units whose modules declare one slug, then INV-00029 is
   reported once; given a judged run that left a snapshot under
   `.daidalos/`, then no slug is reported as duplicated by the snapshot.
8. Given the template of [[WS-00036-the-template-recast-to-the-new-layout]],
   then none of R38 to R41 is reported.

## Notes for the executor

- Binding: D-069 to D-073, being written alongside this plan, and
  [[D-060-the-mount-is-the-highest-directory-on-the-working-directorys-file-system-and-anchors-are-checked-wherever-they-appear]],
  whose "wherever they appear" R41 narrows to the placements above.
- The comment a JWCC check object carries above it is found in the syntax
  tree; result P1 of [[WS-00028-spike-the-libraries-and-tools-under-the-model-directory-layout]]
  says where hujson keeps it.
- R38 to R41 are new rule numbers chosen by this plan, for the technical
  product manager to record.
- Unit tests by the unit-test-writer; no row needs the image.

## Evidence

- `internal/validation/references.go` (anchor form, mount walk),
  `internal/validation/tla.go` (module scanner),
  `internal/validation/configuration.go`, branch `model_directory_layout`,
  read on 2026-11-26.
