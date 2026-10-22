---
note_id: 20261022215002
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
  - "NOT.1"
---
# The layout and manifest standard

Entity: [[the-layout-and-manifest-standard]]. What the four existing
practices do is recorded in [[four-practices-compared]]; this note states
only the standard.

## The directory

A directory holds one or more models. A model is a set of modules, the
checks over them, and a status.

```text
<directory>/
  daidalos.txtpb              manifest (daidalos.model.v1.Manifest)
  pins.txtpb                  tool pins, or a reference to a shared file
  <Spec>.tla                  a specification module
  MC<Spec>.tla  MC<Spec>.cfg  a TLC model module and its configuration
  Apa<Spec>.tla               an Apalache entry with CInit, when needed
  evidence/<check-id>.json    kept packages
  .daidalos/                  ignored: tools, rendered cfgs, run records
```

Flat by default; subdirectories are allowed when the manifest declares
them. A `.cfg` is named after its module. An Apalache entry is a separate
module because `EXTENDS Apalache` fails under SANY.

## The manifest

`daidalos.model.v1.Manifest`, text protobuf, one per directory.

| Field | Meaning |
| --- | --- |
| `libraries[]` | registry names the directory uses |
| `evidence.policy` | `full`, `digest` or `none` ([[counterexamples]]) |
| `models[].name`, `.description` | the model |
| `models[].status` | `active` or `held`; a held model runs and establishes nothing |
| `models[].attestation` | an opaque record the adopter uses to tie the model to a specification version |
| `models[].modules[].path`, `.role` | `spec`, `model`, `kernel`, `probe` or `trace` |
| `models[].modules[].features` | `pluscal`, `apalache`, `proof` |
| `models[].bases{}` | named partial configurations a check extends: module, spec, constants, invariants, properties, workers, deadlock, timeout, heap |
| `models[].checks[].id`, `.claim` | dotted id; one sentence |
| `models[].checks[].tool` | `sany`, `tlc`, `apalache`, `tlaps` |
| `models[].checks[].mode` | `exhaustive`, `simulate`, `generate`, `bounded`, `induction_base`, `induction_step`, `typecheck`, `prove` |
| `models[].checks[].base`, `.config`, `.rendered` | a base to extend, a `.cfg` on disk, or constants, invariants, properties and spec to render |
| `models[].checks[].expect.outcome`, `.violates` | `holds`, `invariant`, `deadlock`, `temporal`, `assumption`; the property a violation must name |
| `models[].checks[].kind` | `property`, `rival`, `finding`, `witness`, `probe`; all but `property` must be violated |
| `models[].checks[].tier` | `cheap` or `full` |
| `models[].checks[].timeout`, `.workers`, `.heap`, `.deadlock` | budgets; a kept kind runs with one worker |
| `models[].checks[].apalache`, `.simulate`, `.coverage`, `.graph`, `.prove` | the tool's options |
| `models[].checks[].covers[]` | `kadmos://` references to the notes the check bears on |
| `models[].checks[].relations[]` | opaque typed relations an adopter attaches to a check |
| `models[].constructs[]` | names a `holds` check may cover; an uncovered one is a problem in the full tier |
| `recorded[]` | states, depth, runtime per check, written only by an explicit command |

## The validator

Every declared file is present and every present file is declared. Every
constant of a module's closure is assigned. Every property, invariant and
spec a check names is defined, and is one its configuration runs, in both
directions. A check that must be violated names what it violates. A kept
kind has one worker. A canonical round trip reproduces the file. What is
taken on trust is written in the manifest's header.
