---
note_id: "20261126100000070"
created: 2026-11-26
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-070"
status: accepted
supersedes:
  - "[[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]]"
  - "[[D-045-every-schema-package-carries-the-suffix-v0-and-the-image-starts-at-0-1-0]]"
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# D-070: A model is one unit directory under `tla/`, named after its main module, and `daidalos init` creates one

## Decision

### Where units live

- A model is a **unit**: one directory holding one manifest,
  `daidalos.jsonc`, at its top. A unit is found by its `daidalos.jsonc`,
  and daidalos can be pointed at any unit directory.
- By default units live under `tla/` at the repository root. This is a
  default, not a requirement.
- A unit's directory is `tla/<Name>/`, named exactly after its main module
  `<Name>.tla`, which lies in it. One optional grouping level is allowed,
  `tla/<area>/<Name>/`; a grouping directory holds only units.

### Inside a unit

- The directory is flat. Its files are classified by their names, as public
  TLA+ practice names them:

| Name | Role |
|---|---|
| `<Name>.tla` | the main module, the description the unit is about |
| `MC<Module>.tla` | the model-checking wrapper of `<Module>.tla`: sizes, constants, Apalache types and test operators |
| `Trace<Module>.tla` | the trace-validation wrapper of `<Module>.tla` |
| `<Module>_proof.tla` | the TLAPS proof of `<Module>.tla`; a wrapper only when `<Module>.tla` exists in the unit |
| any other `.tla` | a helper or a variant |

- A wrapper depends on the description it wraps, never the reverse.
- A TLC configuration is named after the module it configures:
  `<Module>.cfg` for the main instance and `<Module><Variant>.cfg` for any
  other. A configuration shared by checks of two different modules is
  refused.
- daidalos's own names in a unit are exactly four: `daidalos.jsonc`, the
  manifest; `approved/` and `unreviewed/`, the kept evidence
  ([[D-071-evidence-is-kept-by-approval-state-in-approved-and-unreviewed]]);
  and `.daidalos/`, the scratch directory, never committed, which replaces
  `.build/`.

### Creating a unit

- `daidalos init <Name>`, run from the repository root, creates
  `tla/<Name>/` holding `<Name>.tla` with empty `Init` and `Next`,
  `<Name>.cfg`, a `daidalos.jsonc` with a parse check and a TLC check, and
  a `README.md` with the headings "What the model is for", "What it does
  not claim" and "Assumptions"; it adds `.daidalos/` to the repository's
  `.gitignore`. When the target exists it refuses with exit code 68 and
  writes nothing, as `template` does
  ([[D-061-a-refused-template-copy-exits-68-and-a-check-pattern-is-an-id-with-star-wildcards]]).
  The unit it creates passes `validate` and `check '*'`.
- `daidalos template [<dir>]` stays the worked example; without a
  directory it copies the template into `tla/Counter/`.

## Why public convention

The owner's decision. The layout follows public TLA+ practice —
`tlaplus/Examples`' one directory per specification, and the TLA+
directories of etcd's raft, CCF, MongoDB and CockroachDB — rather than the
repositories daidalos was first written for. apme and nomos are example
users that adapt to daidalos; their layouts are not sources of the
standard.

## Consequences

- [[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]] is
  superseded: the arrangement of a unit is no longer free, and its reserved
  names `counterexamples/` and `.build/` give way to the four names above.
  What it kept stays: the template is flat, with its modules,
  configurations, `README.md` and manifest side by side.
- [[D-045-every-schema-package-carries-the-suffix-v0-and-the-image-starts-at-0-1-0]]
  is superseded. Its first point, one `manifest.txtpb` at the top of a
  model directory, which it kept from D-015, is replaced here; its points
  on the `v0` suffix, the image's first version and REQ-00029 are restated
  by
  [[D-072-the-manifest-declares-only-what-the-files-cannot-tell-and-unknown-keys-are-judged-by-revision]].
- [[D-003-the-tool-works-on-a-directory-and-sets-its-standard]] stands; the
  common practice it adopts is public TLA+ convention.
- [[INV-00017-the-manifest-and-the-directory-name-the-same-files]] is
  replaced by the tree-based
  [[INV-00035-a-units-files-are-placed-and-named-for-their-role-and-every-configuration-is-checked]];
  rule R3 of [[product-specification-model-rules]] reads with it.
- The Apalache entry module of
  [[D-058-the-templates-apalache-checks-run-through-an-entry-module-and-no-apalache-simulate-check-enters-the-template]]
  is, in this classification, a model-checking wrapper and is named
  `MC<Module>.tla`; the mechanism D-058 records is unchanged.
- D-061 reads with the default target `tla/Counter/` for `template`; its
  other points are unchanged.
- Notes that name `manifest.txtpb`, `.build/` or `counterexamples/` keep
  their landed bodies, among them
  [[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]] and
  [[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]];
  the names they use read `daidalos.jsonc`, `.daidalos/`, and `approved/`
  or `unreviewed/` as D-071 assigns them.
- [[product-specification-model-directory]] and
  [[product-specification-model-rules]] are amended in place to this
  layout.

## Evidence

- The owner's decisions of 2026-11-22 to 2026-11-26 (Russian; rendered
  here in English): the layout rests on public TLA+ conventions, not on
  apme or nomos, which are example users that adapt to daidalos, and
  D-003's "adopt what exists" now means public TLA+ convention; units
  under `tla/` by default, found by `daidalos.jsonc`, any unit directory
  admissible; one unit per directory named after its main module, one
  optional grouping level holding only units; a flat unit with files
  classified as `MC<Module>.tla`, `Trace<Module>.tla`,
  `<Module>_proof.tla` and helpers, wrappers depending on the description;
  configurations named `<Module>.cfg` and `<Module><Variant>.cfg`, a
  configuration shared by two modules' checks refused; daidalos's names
  exactly `daidalos.jsonc`, `approved/`, `unreviewed/` and `.daidalos/`;
  `daidalos init <Name>` as described above, refusing with 68; `template`
  kept as the worked example, by default into `tla/Counter/`; this
  supersedes D-016 and the `manifest.txtpb` part of D-045.
- The public repositories the owner named, not fetched in the session that
  wrote this note: `tlaplus/Examples`, <https://github.com/tlaplus/Examples>,
  `CONTRIBUTING.md` and `specifications/<name>/`; `etcd-io/raft`,
  <https://github.com/etcd-io/raft>, `tla/`; `microsoft/CCF`,
  <https://github.com/microsoft/CCF>, `tla/consensus/`; `mongodb/mongo`,
  <https://github.com/mongodb/mongo>, `src/mongo/tla_plus/<Component>/<SpecName>/`;
  `cockroachdb/cockroach`, <https://github.com/cockroachdb/cockroach>,
  `docs/tla-plus/`.
