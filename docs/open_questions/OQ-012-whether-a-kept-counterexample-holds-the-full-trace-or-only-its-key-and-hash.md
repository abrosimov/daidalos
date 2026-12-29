---
note_id: "20261218120000112"
created: 2026-12-18
language: en
type: note
subtype: open-question
retention: active
aliases:
  - "OQ-012"
status: resolved
resolved_by: "[[D-084-a-kept-counterexample-holds-its-full-trace-with-each-state-on-one-line]]"
supersedes: []
blocks:
  - "[[WS-00034-approved-and-unreviewed-counterexamples-and-scenarios]]"
authorship: agent
assistant: claude-opus-5-5
---
# OQ-012: Whether a kept counterexample holds the full trace or only its key and hash

**Question.** Should a kept counterexample hold the full trace, or only the
regression key and the `trace_sha256` of the trace?

**Status.** Open. The owner asked on 2026-12-18 that this be left as an open
question for now.

**Options.**

| Option | What is kept in the repository | Where the trace is |
|---|---|---|
| (a) The full trace | the key and the trace in its canonical form, as [[D-071-evidence-is-kept-by-approval-state-in-approved-and-unreviewed]] decides | in the kept file |
| (b) Key and hash for every check | the regression key and `trace_sha256` | a CI run artefact uploaded on failure (`upload-artifact` with `if: failure()`), and reproduced by running the check again |
| (c) As (b), with the scenario kept for a check that declares `project` | as (b), and the projected scenario that D-071 publishes | as (b) |

**For (b) and (c).** TLC runs with `-fp 1 -seed 1` and Quint's simulator
with a seed, so running a check again gives the same trace; an Apalache
counterexample is already compared by its regression key alone
([[D-065-check-exits-69-when-a-judged-run-fails-and-an-apalache-kept-counterexample-is-compared-by-its-regression-key-only]]).

**Against (b) and (c).** A run artefact expires and lives outside the
repository; a reader without the tool and the image sees only a hash. A
comparison of traces is reduced to a comparison of hashes, which says that
two traces differ but not where.

**What will resolve it.** The owner's choice among the options, recorded as
a decision note that keeps or supersedes D-071.
