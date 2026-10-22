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
([[how-the-tool-keeps-derives-or-compares-counterexamples]]); the tool
supports every answer.

- **Run record** per check: id, kind, declared and observed outcome,
  violated property, tool banner and digest, flags, states, depth.
- **Canonical trace**, declared in protobuf, from TLC's text and from
  Apalache's ITF alike: states numbered from one, action name where given,
  the full first state then changed variables, values in one layout so that
  print order is no difference. It lets a TLC and an Apalache trace of one
  check be compared.
- **Keep policy** per directory: `full` compares the canonical trace with
  the kept package on every pass; `digest` keeps the record and a digest and
  derives the trace on demand; `none` keeps the record only.
- **One writer**: a package is written only by `--update-packages`, in a
  commit of its own.
- `trace <id>` derives any check's trace on demand.
