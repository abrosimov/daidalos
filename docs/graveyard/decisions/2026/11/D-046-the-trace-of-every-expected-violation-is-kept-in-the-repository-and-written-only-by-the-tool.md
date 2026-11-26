---
note_id: "20261110120000046"
created: 2026-11-10
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-046"
status: superseded
supersedes:
  - "[[D-021-each-model-declares-its-counterexample-policy]]"
superseded_by:
  - "[[D-071-evidence-is-kept-by-approval-state-in-approved-and-unreviewed]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-046: The trace of every expected violation is kept in the repository, compared structurally, and written only by the tool

## Decision

- There is no per-model counterexample policy. The manifest has no
  `counterexamples` field, and the four options of D-021 (kept byte for
  byte, kept canonical, record and digest, derived) are withdrawn for this
  standard. apme's open question OQ-00032 stays apme's.
- For every check that expects a violation — a contrast, a finding, a
  witness or a probe alike — a judged run produces two artefacts and keeps
  them in the repository as one file, `counterexamples/<check id>.json`, a
  `Counterexample` message of the package `<name>.evidence.v0`
  ([[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]):
  the **regression key** — the observed class, the names of the violated
  properties, the state counts as the tool reports them, and the length of
  the trace — and the **trace**, with structural values in their canonical
  form.
- Comparison is structural, never byte for byte: the kept and the produced
  counterexample are equal when their regression keys are equal and the
  canonical forms of their traces are equal. A difference fails the check,
  and the record names the key field or the first state that differs.
- A kept counterexample is written by the tool and by nothing else, in two
  cases only: on the update request (`--update-kept`), from a run of that
  check whose outcome matched; and when a check expecting a holding outcome
  is violated instead, in which case the run fails and the trace is written
  to `counterexamples/<check id>.json` so that the evidence is not lost.
- A file written for an unexpected violation is, by construction, a file
  that no check expecting a violation owns. Validation reports it as an
  orphan ([[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]])
  and no judged run starts
  ([[D-040-a-judged-run-starts-only-on-a-valid-model-and-runs-on-a-snapshot]])
  until the author takes one of two ways: the check becomes an expected
  violation of `kind: FINDING` with a reference in its `notes` to the
  problem card or discovery note that records it, so that the file is owned;
  or the model is repaired and the author deletes the file. The tool never
  deletes it.
- A check that expects `HOLDS` and whose run distinguished no state is not
  a pass: its verdict is `fail`, with the reason that no state was
  distinguished.
- A violation runs with one worker
  ([[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]]), so
  the trace length of the regression key is defined.
- Rule R11 of [[product-specification-model-rules]] — the counterexample of
  a contrast or a finding lands in a commit of its own before the change
  that answers it — stays guidance.
- D-039 stands: a missing kept counterexample fails its check; an orphan is
  a validation finding; the tool never deletes a kept file.

## Rationale

The owner's decision. A witness's or a probe's trace is evidence of the same
kind as a contrast's — it shows the case that makes a holding check
non-vacuous — and leaving it derived let that evidence change without a red
run, the defect D-021's option (d) carried. Structural comparison over a
canonical form keeps the evidence in the repository, where a decision can
cite it, without the churn of option (a), whose byte comparison rewrote
twenty-five of apme's packages on one unrelated change and would rewrite
every package on a tool upgrade that reprints values. Writing the trace of
an unexpected violation and letting validation see it as an orphan turns a
red run into a fact the author must own in the manifest or remove from the
model; nothing can be left half-noticed. The zero-state rule closes the
hole `tlaplus/tlaplus` issue #1475 describes: TLC exits 0 and reports no
error over an empty state space, so a `HOLDS` over no states would read as
a pass while checking nothing. Rivals considered: D-021's four options as
a per-model choice (the owner withdrew the choice: one rule for every
model); option (c), which the specification favoured (a digest proves that
something changed and shows nothing of what; the kept trace shows it);
deriving witnesses and probes while keeping contrasts and findings, as apme
does today (a witness that disappears is the vacuity the discipline exists
to catch). What would overturn it: a canonical form that cannot be defined
for a value some tool prints, which the `unserializable` value of
`<name>.trace.v0` is meant to absorb.

## Consequences

- D-021 is superseded; its frontmatter names this decision.
- Successors: [[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]
  replaces [[REQ-00021-keep-or-derive-counterexamples-by-declared-policy]];
  [[INV-00032-a-kept-counterexample-is-written-only-by-the-tool-on-request-or-on-an-unexpected-violation]]
  replaces [[INV-00013-a-kept-counterexample-is-written-only-on-explicit-request]];
  [[INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared]]
  replaces [[INV-00014-a-model-with-an-expected-violation-declares-its-counterexample-policy]];
  [[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]
  replaces [[INV-00030-a-kept-counterexample-must-match-the-run-unless-it-is-rewritten]].
- The section "How counterexamples are kept" of
  [[product-specification-model-rules]] — rules R23 and R24 and the option
  table — is replaced by [[product-specification-counterexample-rules]],
  which adds rule R32 for the zero-state case. The KeptCounterexample
  aggregate of [[domain-model-judging]] is replaced by
  [[domain-model-kept-counterexample]].
- The field `counterexamples` leaves the manifest; the field tables of
  [[product-specification-model-directory]] and [[domain-model-bridge]]
  read without it, and the terms CounterexamplePolicy, Keeping policy and
  Derived trace of [[domain-model-glossary]] are void. Its predicate symbol
  `KeepsTrace(m, c)` reads as `c.expect.class ∈ Violation`, and
  `Implemented` is void.
- Rows DM-3, DM-7 and DM-11 of [[domain-model]] read with this decision:
  the aggregate stays its own, the orphan rule stands, and the policy
  DM-11 debated no longer exists.
- Rule R5 of [[product-specification-model-rules]] is unchanged: kept
  counterexamples are the one generated thing that is committed.
- apme's thirty-four packages are converted into the `Counterexample` form
  at its migration, and its forty-eight witnesses and seven probes gain
  kept files then (D-047).

## Sources

- The owner's decision, relayed in the owner's brief of 2026-11-10
  (Russian; rendered here in English): Q-B is accepted and replaces D-021;
  the per-model policy and the four options are cancelled; the trace of
  every expected violation (contrast, finding, witness, probe) is kept in
  the repository and written only by the tool; two artefacts — the
  regression key (class, violated property, state counts, length at one
  worker) and the kept trace `counterexamples/<check id>.json` with
  structural values and a canonical form — compared structurally and
  updated only by `--update-kept`; an unexpected violation fails the run,
  writes the trace under `counterexamples/`, validation sees an orphan and
  the judged run does not start until the author either turns the check
  into an expected violation of kind finding with a reference to a problem
  card or discovery, or repairs the model and deletes the file; R11 stays
  guidance; a `HOLDS` check with zero distinguished states is not a pass.
- `tlaplus/tlaplus` issue #1475, <https://github.com/tlaplus/tlaplus/issues/1475>,
  fetched 2026-11-10: opened 2026-10-14 by `younes-io`, open; TLC's
  breadth-first and depth-first modes exit 0 and report "No error has been
  found" when no state satisfies the initial predicate; maintainer `lemmy`,
  2026-10-15: "TLC reports that no error was found in the explored state
  space, which does not imply that the state space is nonempty" and "TLC
  already reports the number of states explored, and `POSTCONDITION`
  provides a way to enforce nonemptiness when required".
- apme `master` `b57c255`, `proto/apme/tlamodels/v1/counterexample.proto`
  (`CounterexamplePackage`: `Run` with `id`, `kind`, `claim`, `tool`,
  `flags`, `violated`; `Trace` with `loop_to`, `stuttering`, `states` of
  `n`, `action`, `vars`, `changed`, values as TLC's printing).
- apme `master` `8f3a049`, `docs/open_questions/whether-a-counterexamples-trace-is-kept-or-derived.md`
  (one unrelated change rewrote twenty-five packages), as read for D-021.
