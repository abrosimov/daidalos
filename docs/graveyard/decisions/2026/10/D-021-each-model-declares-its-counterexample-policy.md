---
note_id: "20261031150000121"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-021"
status: superseded
supersedes: []
superseded_by:
  - "[[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-021: Each model declares its counterexample policy; the tool has no default

## Decision

- A model with any expected violation declares a `counterexamples` policy;
  the values are the four rivals of apme's OQ-00032: kept byte for byte, kept
  after a canonical form, a record and a digest, or derived.
- The first product implements "kept byte for byte" and "derived"; the two
  canonical forms are declared in the schema and refused by the first
  product with a clear message until a canonical form of values exists.
- A kept trace is written only by the tool, on an explicit request, as
  apme's package under `counterexamples/<check id>.json`.

## Rationale

The owner asked that the tool not decide OQ-00032 by default. Making the
policy a required, declared fact lets apme keep what it does (byte for byte)
and nomos keep what it does (derived) with no change to either, and lets the
owner change one model's policy when OQ-00032 is answered. Rivals
considered: a tool-wide default (decides OQ-00032 for every model); a
per-check policy (no source needs that granularity). The design favours the
record-and-digest option, for the reason stated in
[[product-specification-model-rules]], without making it a default. What
would overturn it: the owner settling OQ-00032 for every repository at once,
when a default would cost nothing.

## Consequences

- Rules R23 and R24 of [[product-specification-model-rules]].
- [[REQ-00021-keep-or-derive-counterexamples-by-declared-policy]].
- apme's OQ-00032 stays open in apme's vault.

## Sources

- apme `master` `8f3a049`,
  `docs/open_questions/whether-a-counterexamples-trace-is-kept-or-derived.md`
  and `proto/apme/tlamodels/v1/counterexample.proto`.
- nomos `51455e1`, `tla/.gitignore` (`*_TTrace_*.tla` ignored).
- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), "What the plan must settle", item 4.
