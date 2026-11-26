---
note_id: "20261126100000031"
created: 2026-11-26
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00031"
implements:
  - "[[REQ-00017-validate-a-model-directory]]"
  - "[[REQ-00036-resolve-modules-across-listed-directories-and-dependencies]]"
  - "[[REQ-00037-translate-pluscal-without-touching-other-files-and-detect-stale-translations]]"
verifies:
  - "[[SC-00021-an-undeclared-configuration-is-reported]]"
  - "[[SC-00022-two-listed-modules-with-one-name-are-refused]]"
  - "[[INV-00021-every-module-reference-resolves-to-exactly-one-source]]"
depends_on:
  - "[[WS-00030-reading-daidalos-jsonc-under-the-revision-rules]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# WS-00031 — Unit discovery, the layout rules and the derived facts

## Outcome

Validation knows what a unit is, where units are found, how its files are
named, and what it derives instead of reading from the manifest.

Discovery:

- A unit is a directory holding `daidalos.jsonc`.
- With no directory given, the units are those under `tla/` of the working
  directory, at `tla/<Name>/` or one grouping level down at
  `tla/<area>/<Name>/`, in path order. When the working directory itself
  holds `daidalos.jsonc`, it is the one unit.
- Any unit directory inside the mount can be given instead.
- A unit inside another unit, or deeper than one grouping level under
  `tla/`, is a finding; no unit at all is a usage error (exit 64) that names
  `tla/`.

Layout rules (new rule numbers continue after R32):

| Rule | Statement |
| --- | --- |
| R33 | The unit `<Name>/` holds its main module `<Name>.tla`. The unit is flat: no `.tla` or `.cfg` file lies in a subdirectory of it. |
| R34 | `MC<M>.tla`, `Trace<M>.tla` and `<M>_proof.tla` are wrappers of `<M>.tla` when `<M>.tla` is in the unit. A wrapper extends or instantiates its description; the description never reaches one of its wrappers. |
| R35 | A configuration is `<M>.cfg` or `<M><Variant>.cfg`, where `<M>` is the module of every check that names it and `<Variant>` starts with an upper-case letter or a digit. A configuration named by checks of two different modules is refused. |
| R36 | `daidalos.jsonc`, `approved/`, `unreviewed/` and `.daidalos/` are daidalos's: no check names a file in the three directories, `approved` and `unreviewed` are directories when present, and `.daidalos/` is never read by any rule. |
| R37 | The unit holds `README.md` with the level-two headings "What the model is for", "What it does not claim" and "Assumptions", each followed by text. |
| R3 | (kept, narrowed) Every `.cfg` file of the unit is named by some check. |

Derived facts, which the manifest no longer declares:

| Fact | Derived as |
| --- | --- |
| model name | the unit directory's name |
| module list | every `.tla` file of the unit |
| PlusCal flag | a module holds a PlusCal algorithm marker; such a module is the module of a PLUSCAL TRANSLATION_CURRENT check (INV-00028's rule, now on the derived flag) |
| libraries | the registry libraries the modules' references resolve to |

`dependsOn` keeps the meaning of the former `source_dependencies`: paths,
relative to the manifest and inside the mount, of modules of other units.

## Scope

In:

- `internal/validation` (directory, module and manifest-field rules;
  removal of the rules over declared modules, libraries and qualification)
- `internal/listing` and `internal/judging`, where they read the model name,
  the module list or the libraries from the manifest
- the validation samples under `internal/validation/testdata`, laid out as
  units

Out:

- reference checks and anchors ([[WS-00032-reference-checks-and-anchor-placement]])
- the commands' arguments and the scratch directory
  ([[WS-00033-units-in-the-commands-and-the-scratch-directory]])
- `approved/` and `unreviewed/` contents ([[WS-00034-approved-and-unreviewed-counterexamples-and-scenarios]])

## Done when

1. Given `tla/A/daidalos.jsonc` and `tla/area/B/daidalos.jsonc`, when the
   units are discovered from the repository root, then exactly `tla/A` and
   `tla/area/B` are found, in that order.
2. Given `tla/x/y/C/daidalos.jsonc`, or a unit inside another unit, then a
   finding names the misplaced manifest.
3. Given a working directory that holds `daidalos.jsonc`, then it is the one
   unit, whatever lies under `tla/`.
4. Given a repository with no `tla/` and no `daidalos.jsonc` in the working
   directory, then `validate` exits 64 naming `tla/`.
5. Given `tla/Counter/` without `Counter.tla`, then R33 is reported; given
   `tla/Counter/spec/Extra.tla`, then R33 is reported for that file.
6. Given `MCCounter.tla` that neither extends nor instantiates `Counter`, or
   `Counter.tla` extending `MCCounter`, then R34 is reported.
7. Given `Counter_nolock.cfg` named by a check of `Counter.tla`, then R35 is
   reported; given `CounterNoLock.cfg` named by checks of `Counter.tla` and
   of `MCCounter.tla`, then R35 is reported once for the shared file; given
   `CounterNoLock.cfg` named only by checks of `Counter.tla`, then nothing.
8. Given a check whose `config` lies under `approved/`, or a file named
   `unreviewed`, then R36 is reported; a `.tla` file under `.daidalos/` is
   never reported.
9. Given a README lacking the heading "Assumptions", or no README, then R37
   is reported.
10. Given a module with a PlusCal algorithm and no TRANSLATION_CURRENT check
    on it, then the PlusCal rule is reported; given a module that extends
    `TLAPS`, then it resolves through the registry with no library declared.
11. Given the template recast by [[WS-00036-the-template-recast-to-the-new-layout]],
    then none of R3 and R33 to R37 is reported.

## Notes for the executor

- Binding: D-069 to D-073, being written alongside this plan, and
  [[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]] as
  they replace it (the reserved names change; the manifest lists no module).
- R33 to R37 are new rule numbers chosen by this plan; the technical product
  manager records them in a successor of [[product-specification-model-rules]].
- R37 replaces the required `qualification` the reset removes: the owner
  moved the qualification and the assumptions into the README's headings,
  and without the rule nothing would require them.
- Result P5 of [[WS-00028-spike-the-libraries-and-tools-under-the-model-directory-layout]]:
  if Apalache reads `<Module>.cfg` by itself, an Apalache check on a module
  with such a file is a finding, or the judged run stops Apalache reading it;
  the result decides which, recorded as a proposed decision.
- Unit tests by the unit-test-writer cover rows 1 to 10 without the image.

## Evidence

- `internal/validation/validate.go`, `directory.go`, `modules.go`,
  `references.go`, branch `model_directory_layout`, read on 2026-11-26.
