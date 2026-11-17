---
note_id: "20261118160000059"
created: 2026-11-18
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-059"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-059: `validate` exits 67, reports one finding per line, and names rules by R-number or by invariant

## Decision

- The entrypoint's exit code for an invalid manifest or any validation
  finding is 67, `invalid manifest`, added to the table of
  [[D-055-the-entrypoints-exit-codes-are-64-usage-65-pin-mismatch-and-66-run-failed]];
  nothing runs after it. A file unreadable for a reason other than its
  absence is a run failure (66).
- `validate` writes one line per finding to stdout,
  `<file>[:<line>[:<col>]]: <rule> [<field>]: <message>`, every finding of
  one run, then a summary line to stderr. A valid directory prints nothing
  and exits 0. A strict-parse failure is reported alone, with the key and
  its line and column.
- A rule is named by its R-number from
  [[product-specification-model-rules]] where one exists, otherwise by the
  invariant it enforces (`INV-00023`, `INV-00024`, `INV-00026`), so that no
  note body is edited to allocate a number.
- Readings this stream fixed where the notes left room:
  `INVARIANT_VIOLATED` must name an `INVARIANT` of the configuration and
  `PROPERTY_VIOLATED` a `PROPERTY`
  ([[INV-00004-an-expected-violation-names-a-property-its-run-checks]] read
  per class); every `PROPERTY` of a TLC configuration counts as a liveness
  property for
  [[INV-00027-symmetry-is-not-combined-with-a-liveness-property]], since
  telling safety from liveness needs module parsing; a `FINDING` requires
  `notes`; `traces`, `depth`, `workers` and `timeout` are refused at zero;
  `heap` has the `-Xmx` form; check ids are dotted names of letters, digits,
  `-` and `_`, so an id is always a safe file name
  ([[INV-00024-check-ids-are-unique-and-stable]]); an enum number the
  schema does not declare is refused; the manifest's header and its layout
  by `txtpbfmt` are rule R1 findings.
- A configuration or module a check names that is missing or unreadable is
  reported once under rule R3 by this stream; module parsing, resolution
  and orphan files stay with
  [[WS-00010-validate-the-directory-the-modules-and-the-references]], which
  must not report the same file twice. The named-`ASSUME` check for
  `ASSUMPTION_VIOLATED` also waits for WS-00010.
- `txtpb:check` covers the repository's own `.txtpb` files and not the
  vault's distributed ones under `docs/`; `proto:breaking` passes while
  `master` holds no `daidalos.model.v0` yet and compares against it once it
  does.

## Rationale

67 is the next free code of the 64 to 74 range
([[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]]). One
finding per line in a file-first form is what editors and CI logs already
parse, and reporting every finding at once is what
[[REQ-00017-validate-a-model-directory]] row 6 asks. Naming unnumbered
rules by their invariant keeps the ids stable without a body edit to a
landed note. Rivals considered: a JSON findings report (deferred until a
consumer needs it); allocating new R-numbers (a body edit to a landed
concept note). What would overturn it: the owner preferring a separate
exit code per finding class, or a consumer that needs machine-readable
findings now.

## Consequences

- [[SC-00014-a-misspelt-key-in-a-manifest-is-refused]],
  [[SC-00015-a-manifest-that-declares-a-counterexample-policy-is-refused]],
  [[SC-00018-an-expected-violation-without-a-property-is-reported]],
  [[SC-00019-an-apalache-contrast-listing-two-invariants-is-refused]] and
  [[SC-00020-a-construct-no-holding-check-establishes-is-reported]] pass
  against the image; the ten invariants this stream verifies carry tests
  anchored on their statements and move to `checked`.
- The layout check depends on the pinned `txtpbfmt`; an author formatting
  with another version may get an R1 finding the image cannot clear, so
  [[WS-00011-list-the-checks-and-copy-the-template]] considers a `format`
  command.
- Every `PROPERTY` under `SYMMETRY` is refused, including a safety-only
  one; WS-00010 may refine R12 once modules are parsed.

## Sources

- The executing agent's runs of 2026-11-18: `task test` green in every
  package; `golangci-lint run` with and without the `image` tag clean;
  `task txtpb:check` and `task proto:breaking` exit 0; `task image:test`
  with 22 image tests passing, among them the six of this stream; the
  three-findings fixture printing three lines and `daidalos: error:
  manifest.txtpb is invalid: 3 findings`, exit 67; SC-00014 printing
  `manifest.txtpb:19:3: R1: not a daidalos.model.v0.Manifest: unknown
  field: expected`.
- TLC 1.8.0 `ModelConfig` keywords, as read for the configuration reader.
