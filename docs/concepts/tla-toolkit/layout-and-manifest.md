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

Entity: [[the-layout-and-manifest-standard]]. What existing practices do is
in [[four-practices-compared]].

## The tree is the owner's

daidalos is a runner. It is pointed at a node of a repository and runs every
manifest at or below it. How the tree is organised above a manifest is the
model owner's: by domain, by layer, by the system the models describe. The
standard says nothing about it and the tool imposes nothing.

## A manifest describes one body of specification

A manifest (`daidalos.txtpb`, `daidalos.model.v1.Manifest`) sits in the
directory of one body of specification: modules that extend and instantiate
one another into one spec, the configurations under which that spec is
checked, and the checks. Several bodies that belong together sit under one
parent and share nothing but the tree; what they share in TLA+ is said in
TLA+ (`EXTENDS`, `INSTANCE`) and read by SANY, never copied into a
manifest.

Relations the TLA+ text does not carry are declared once, in the manifest
of the body that depends on the other: `refines` (a refinement mapping that
a check verifies), `probes` (a small specification that preceded this body
and is kept as a cross-check), `supersedes`. `daidalos graph` draws both the
module graph SANY reports and these declared relations for every manifest
below the node, so the tree can be read as the structure it is.

## Inside the directory

```text
<body>/
  daidalos.txtpb              manifest
  <Layer>.tla ...             the specification, one module per layer
  MC<Spec>.tla  MC<Spec>.cfg  a model: constants and the properties checked
  Apa<Spec>.tla               an Apalache entry with CInit, when needed
  evidence/<check-id>.json    kept packages
  .daidalos/                  ignored: tools, rendered cfgs, run records
```

A `.cfg` is named after its module. An Apalache entry is a separate module
because `EXTENDS Apalache` fails under SANY. Subdirectories are allowed when
the manifest declares them.

## The manifest

| Field | Meaning |
| --- | --- |
| `spec.name`, `.description`, `.status` | the body; `active` or `held`, a held body runs and establishes nothing |
| `spec.relations[]` | `refines`, `probes`, `supersedes` another body, by path from the repository root |
| `modules[].path`, `.role`, `.features` | `spec`, `model`, `kernel`, `probe` or `trace`; `pluscal`, `apalache`, `proof` |
| `libraries[]` | registry names the body uses |
| `bases{}` | named partial configurations a check extends |
| `checks[].id`, `.claim`, `.tool`, `.mode` | dotted id; one sentence; `sany`, `tlc`, `apalache`, `tlaps`; `exhaustive`, `simulate`, `generate`, `bounded`, `induction_base`, `induction_step`, `typecheck`, `prove` |
| `checks[].base`, `.config`, `.rendered` | a base, a `.cfg` on disk, or constants, invariants, properties and spec to render |
| `checks[].expect.outcome`, `.violates`, `.kind` | `holds`, `invariant`, `deadlock`, `temporal`, `assumption`; the property; `property`, `rival`, `finding`, `witness`, `probe`, all but `property` must be violated |
| `checks[].tier`, `.timeout`, `.workers`, `.heap`, `.deadlock` | `cheap` or `full`; budgets; a kept kind runs with one worker |
| `checks[].apalache`, `.simulate`, `.coverage`, `.graph`, `.prove` | the tool's options |
| `checks[].covers[]`, `.relations[]` | `kadmos://` references to notes; opaque typed relations an owner attaches |
| `constructs[]` | names a `holds` check may cover; an uncovered one is a problem in the full tier |
| `evidence.policy` | `full`, `digest`, `none` ([[counterexamples]]) |
| `recorded[]` | states, depth, runtime per check, written only by an explicit command |

## The validator

Every declared file is present and every present file is declared. Every
constant of the module closure is assigned. Every property a check names is
defined and is one its configuration runs, both directions. A check that
must be violated names what it violates; a kept kind has one worker. Every
declared relation resolves to a manifest below the repository root. A
canonical round trip reproduces the file.
