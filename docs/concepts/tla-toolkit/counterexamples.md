---
note_id: 20261022215005
created: 2026-10-22
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[tla-toolkit]]"
status: wip
authorship: agent
assistant: claude
source_refs: []
fpf_patterns:
  - "C.11"
---
# Counterexamples

Whether a trace is kept, digested or derived is the owner's
([[how-the-tool-keeps-derives-or-compares-counterexamples]]). The tool
supports every answer.

Today: apme keeps 34 packages under `tla-models/counterexamples/`, one per
rival and finding, compared byte for byte on every pass, written only by
`--update-packages`. nomos keeps nothing; the exact TLC message in the CI
log confirms a violation. devbox attaches a recording to a finding and
declares a typed ITF contract with vectors.

The tool provides:

- a **run record** per check: id, kind, declared and observed outcome,
  violated property, tool banner and digest, flags, states, depth, no times;
- a **canonical trace**, declared in protobuf, from TLC's text and from
  Apalache's ITF alike: states from one, action name where given, the full
  first state then changed variables, values in one layout so that print
  order is not a difference; it is what lets a TLC and an Apalache trace of
  one check be compared;
- a **keep policy** per directory: `full` (compare the canonical trace),
  `digest` (keep the record and a digest, derive on demand, CI attaches the
  trace), `none`; the default awaits OQ-00001; apme says `full` with its
  present packages until it answers OQ-00032;
- **one writer**: a package is written only by an explicit flag, in a commit
  of its own;
- `trace <id>` derives any check's trace on demand.

## Evidence

apme `counterexample.go` lines 26–157, `counterexample.proto`, OQ-00032;
nomos `tla/.gitignore`, `run-models.sh` lines 78–110; devbox
`proto/apalache/itf/v1/itf.proto` and vectors.
