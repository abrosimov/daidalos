---
note_id: "20261031200300039"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-039"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-039: A missing kept counterexample fails its check, and a kept file no check owns is a validation finding

## Decision

- Under a policy that keeps traces, a contrast or a finding whose outcome
  matched is compared with its kept file; the check fails when the file
  differs or does not exist, unless the run carries the update request.
- The comparison happens only after the outcome matched; a check whose
  outcome did not match fails for that reason and its kept file is neither
  compared nor rewritten.
- A file under `counterexamples/` that is not named after a contrast or a
  finding of the manifest whose trace the policy keeps — including every
  file under a `DERIVED` policy — is a validation finding. The tool never
  deletes it.

## Rationale

[[REQ-00021-keep-or-derive-counterexamples-by-declared-policy]] states the
"differs" case and leaves the missing one open. apme fails it ("is not kept
… restate it with --update-packages"), and a pass with no evidence would let
a policy that promises kept evidence hold none. An orphaned file is what a
renamed check id leaves behind
([[INV-00024-check-ids-are-unique-and-stable]]); left unreported it reads
as evidence that nothing compares. Rivals considered: a missing file is
written on the first run (a write without the explicit request, against
[[INV-00013-a-kept-counterexample-is-written-only-on-explicit-request]]);
orphans deleted by the update request (a deletion of committed evidence by
a side effect). What would overturn it: the owner deciding apme's OQ-00032
for a policy that keeps no file.

## Consequences

- [[INV-00030-a-kept-counterexample-must-match-the-run-unless-it-is-rewritten]].
- The KeptCounterexample state machine of [[domain-model-judging]].

## Sources

- apme `master` `8f3a049`,
  `internal/tlamodels/counterexample/counterexample.go:131-154` and
  `internal/tlamodels/check/run.go:79-87`.
