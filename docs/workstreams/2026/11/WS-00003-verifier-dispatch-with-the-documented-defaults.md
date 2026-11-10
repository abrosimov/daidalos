---
note_id: "20261110130000008"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00003"
implements:
  - "[[REQ-00001-run-a-named-verifier-on-a-mounted-directory]]"
  - "[[REQ-00002-parse-with-sany]]"
  - "[[REQ-00003-check-with-tlc]]"
  - "[[REQ-00004-simulate-with-tlc]]"
  - "[[REQ-00006-dump-the-state-graph-as-dot]]"
  - "[[REQ-00008-typecheck-with-apalache]]"
  - "[[REQ-00010-simulate-with-apalache]]"
  - "[[REQ-00011-test-an-action-with-apalache]]"
  - "[[REQ-00012-check-proofs-with-tlaps]]"
  - "[[REQ-00016-set-jvm-options-per-run]]"
  - "[[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]]"
  - "[[REQ-00037-translate-pluscal-without-touching-other-files-and-detect-stale-translations]]"
verifies:
  - "[[SC-00004-a-module-using-registry-libraries-parses-with-no-flags]]"
  - "[[SC-00005-a-sany-parse-error-exits-non-zero-in-pass-through]]"
  - "[[SC-00006-the-pluscal-translator-leaves-the-configuration-and-no-old-file]]"
  - "[[INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give]]"
  - "[[INV-00020-no-run-reads-outside-the-mount-and-the-image]]"
depends_on:
  - "[[WS-00001-pins-and-library-registry-schemas-with-the-first-pins]]"
  - "[[WS-00002-the-linux-amd64-image-and-the-taskfile]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00003 — Verifier dispatch with the documented defaults

Stage: [[stage-01-the-wrapper]].

## Outcome

The image's entrypoint, a Go binary with a Kong command line, maps each
verifier name — SANY, TLC, the PlusCal translator, Apalache, TLAPS — to its
tool's command with the caller's arguments and exactly the defaults of
[[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]], each default
yielding to the caller's own option; puts every registry library on the
search path the registry gives that tool; honours one documented variable
for JVM heap and options; and checks the artefact against its pin before the
tool starts.

## Scope

In:

- the verifier commands of the entrypoint and their default table
- library search paths from the registry
- the JVM options variable
- the pin check before a tool starts (row 6 of
  [[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]])

Out:

- process supervision, user switching, the scratch environment and exit-code
  numbering ([[WS-00004-process-supervision-file-ownership-and-exit-codes]])
- the tools report ([[WS-00005-the-tools-report]])
- every manifest-driven command ([[stage-02-the-standard]],
  [[stage-03-the-judge]])

## Done when

- [[SC-00004-a-module-using-registry-libraries-parses-with-no-flags]],
  [[SC-00005-a-sany-parse-error-exits-non-zero-in-pass-through]] and
  [[SC-00006-the-pluscal-translator-leaves-the-configuration-and-no-old-file]]
  pass.
- A test compares each started command line with the caller's arguments and
  the default table, as the violation signal of
  [[INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give]]
  states it.
- The pass-through rows of the requirements this stream implements pass on
  the template directory of
  [[WS-00006-the-template-directory-without-a-manifest]].

## Notes for the executor

- Defaults and their reasons:
  [[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]] and
  [[domain-analysis-verifier-behaviour]]; tlapm's `.tlacache` is the
  documented exception.
- Libraries per tool:
  [[D-034-the-registry-states-which-tools-each-library-serves]]. Entrypoint
  as parent and runner of shipped launchers:
  [[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]].
- Aggregate: VerifierInvocation in [[domain-model-execution-and-supply]];
  Tool Execution is a package of the one binary
  ([[D-035-the-first-products-domain-is-four-bounded-contexts]]).
- All four are `proposed`; the stage rests on them.
