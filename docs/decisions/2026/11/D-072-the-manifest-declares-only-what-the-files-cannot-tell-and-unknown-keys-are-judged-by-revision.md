---
note_id: "20261126100000072"
created: 2026-11-26
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-072"
status: accepted
supersedes:
  - "[[D-045-every-schema-package-carries-the-suffix-v0-and-the-image-starts-at-0-1-0]]"
  - "[[D-056-the-manifest-schema-reserves-no-names-prefixes-enum-values-and-places-resource-limits-on-the-check]]"
  - "[[D-037-a-module-declaration-carries-a-path-and-the-pluscal-flag-only]]"
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# D-072: The manifest declares only what the files cannot tell, and an unknown key is judged by the manifest's revision

## Decision

### What the manifest declares

- `daidalos.jsonc` declares only what the unit's files cannot tell: the
  checks, each with its tool, mode, module, configuration, expected
  outcome, claim, options, constructs and notes; the model's status and
  notes; the constructs; and the units the model depends on.
- Derived from the unit, no longer declared: the model's name, which is
  the unit directory's name
  ([[D-070-a-model-is-one-unit-directory-under-tla-named-after-its-main-module-and-daidalos-init-creates-one]]);
  the module list, which is the unit's `.tla` files; whether a module is
  PlusCal, read from the module; and the libraries, read from the
  registry modules the unit's modules use. There is no module declaration,
  and a module's role is read from its name (D-070).
- Removed: `qualification` and `assumptions`. They were prose that retold
  the README; the unit's `README.md` carries the headings "What the model
  is for", "What it does not claim" and "Assumptions".
- Every reference is checked against what it names: the `INVARIANT`,
  `PROPERTY`, `INIT`, `NEXT` and `SPECIFICATION` names of a configuration
  and the operators an Apalache check names are defined in the closure of
  the check's module; the variables of `project` are `VARIABLES` of the
  module.
- Keys are lowerCamelCase.

### The schema's shape (kept from D-056)

- `daidalos.model.v0` declares no `reserved` field name: a removed field is
  simply absent, so that the reader sees its key and judges it by the
  rules below.
- Enum values carry their enum's prefix (`TOOL_TLC`,
  `HOLDING_CLASS_HOLDS`), as buf's `STANDARD` lint requires.
- One `Mode` enum serves every tool; which tool offers which mode is a
  validation rule. `MODE_COVERAGE` exists as a name only, and every check
  in it is refused until
  [[OQ-005-whether-a-judged-coverage-check-only-reports-or-requires-every-action-reached]]
  is answered.
- The expected outcome is a nested message `expect { holding | violation }`
  ([[D-036-an-expected-outcome-is-a-holding-outcome-or-a-violation]]); a
  violation carries `class`, `violates` and `kind`.
- Resource limits stay flat on the check: `workers` for TLC only, `heap`
  for the JVM tools only, `timeout` for every tool. A TLC check that
  expects a violation runs with exactly one worker. Apalache's `deadlock`
  setting is `apalache.deadlock`, an optional bool whose `false` requires
  `deadlockReason`
  ([[D-033-a-tlc-checks-deadlock-setting-lives-in-its-configuration]]
  for TLC); `TEST` carries `before`, `action`, `assertion` and `cinit`
  only.
- `project` is admitted on a witness check of TLC `EXHAUSTIVE`, TLC
  `SIMULATE`, Apalache `CHECK` or Apalache `SIMULATE` whose class is not
  `ASSUMPTION_VIOLATED`; widening the list later is not a breaking change.

### Compatibility

- Every package daidalos publishes carries the suffix `v0`:
  `daidalos.model.v0`, `daidalos.trace.v0`, `daidalos.evidence.v0`,
  `daidalos.vector.v0`, `daidalos.journal.v0`, and the registry and other
  packages likewise. No package is declared `v1`; only the owner declares
  one. The image's version tags start at `0.1.0`
  ([[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]]).
- A file names its schema and revision: `"schema": "daidalos.model.v0"`
  and `"revision": N`.
- A reader refuses an unknown package or major version.
- An unknown key is a warning, with its line and column and a
  did-you-mean hint, when the manifest's revision is newer than the
  reader's. It is an error when the reader knows the manifest's revision:
  then the key cannot come from a newer schema and is a typo that would
  silently weaken a check.
- An unknown enum name in a known field is an error.
- The run record carries the warnings, both revisions and the ignored
  keys.
- A field added in a later revision means the old behaviour when it is
  absent.
- An older daidalos never rewrites a file written under a newer revision.
- `daidalos.model.v0` is reset once, before the image's `0.1.0` release,
  since nothing has been published; the baseline of `buf breaking` restarts
  at that commit, and the check runs against the package as landed on
  `master` from then on.

## Consequences

- [[D-045-every-schema-package-carries-the-suffix-v0-and-the-image-starts-at-0-1-0]]
  is superseded: its manifest point by D-070, its suffix and version points
  restated above; its reading of REQ-00029 gives way to the successor
  requirement.
- [[D-056-the-manifest-schema-reserves-no-names-prefixes-enum-values-and-places-resource-limits-on-the-check]]
  is superseded: what rested on prototext — the reason for having no
  reserved names, the `txtpbfmt` formatter, the `.txtpb` samples — gives
  way to [[D-069-every-format-is-declared-in-protobuf-and-a-file-whose-comments-must-survive-is-jwcc]]
  and the rules above; its other points are restated above, with keys in
  lowerCamelCase.
- [[D-037-a-module-declaration-carries-a-path-and-the-pluscal-flag-only]]
  is superseded: there is no module declaration left to carry a path or
  a flag.
- [[REQ-00029-the-manifest-schema-is-versioned-and-strict]] is replaced by
  [[REQ-00039-the-manifest-schema-names-its-revision-and-a-reader-judges-unknown-keys-by-it]];
  [[SC-00014-a-misspelt-key-in-a-manifest-is-refused]] by
  [[SC-00051-a-misspelt-key-in-a-manifest-of-the-readers-revision-is-refused-with-a-hint]];
  [[SC-00015-a-manifest-that-declares-a-counterexample-policy-is-refused]]
  by
  [[SC-00052-a-manifest-of-the-readers-revision-that-declares-a-counterexample-policy-is-refused]].
- [[D-019-held-and-active-are-declared-per-model]] reads with this
  decision: what a held model is a candidate for is said in its README,
  not in `qualification`.
- [[D-034-the-registry-states-which-tools-each-library-serves]] reads with
  this decision: a model no longer declares its libraries; they are read
  from the modules, and the rest of D-034 is unchanged.
- [[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]] holds,
  with its option names in lowerCamelCase.
- The field tables of [[product-specification-model-directory]],
  [[domain-model-bridge]] and [[domain-model-model-definition]], and the
  terms of [[domain-model-glossary]] for the removed fields, are amended in
  place.

## Evidence

- The owner's decisions of 2026-11-22 to 2026-11-26 (Russian; rendered
  here in English): the manifest is lean and declares only what the files
  cannot tell — checks with tool, mode, module, config, expected outcome,
  claim, options, constructs, status, notes and depends-on units; the
  model name, the module list, the `pluscal` flag and `libraries` are
  derived; `qualification` and `assumptions` are removed as prose that
  retells the README, which carries the three headings; every reference is
  checked against what it names; keys are lowerCamelCase; a file names
  `"schema": "daidalos.model.v0"` and `"revision": N`; an unknown package
  or major version is refused; an unknown key is a warning with
  line:column and a did-you-mean hint when the manifest's revision is
  newer than the reader's, and an error when the reader knows that
  revision; an unknown enum name in a known field is an error; warnings,
  both revisions and the ignored keys go into the run record; an added
  field means the old behaviour when absent; an older daidalos never
  rewrites a file written by a newer revision; one reset of
  `daidalos.model.v0` before `0.1.0`, restarting the `buf breaking`
  baseline at that commit; this supersedes REQ-00029, SC-00014, SC-00015
  and D-056 where it rests on prototext.
