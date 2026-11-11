---
note_id: "20261031150000005"
created: 2026-10-31
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[formal-verifier]]"
status: wip
authorship: agent
assistant: claude-fable-5-1
source_refs:
  - "abrosimov/apme master 8f3a049, proto/apme/tlamodels/v1/catalogue.proto"
  - "abrosimov/nomos 51455e1, proto/nomos/tla/v1/model_manifest.proto"
  - "tlaplus/Examples manifest-schema.json, fetched 2026-10-31"
fpf_patterns: []
---
# Product specification — the template model directory and its manifest

This note settles the layout of one model directory and the content of its
manifest: what each field means, whether it is required, and where it came
from. The image reads it ([[product-specification-image]]) and the future
CLI will read it unchanged. The rules a directory must follow are in
[[product-specification-model-rules]]; the comparison that the provenance
column summarises is [[product-specification-practice-comparison]].

All of this note is **Proposal**
([[D-015-one-text-protobuf-manifest-per-model-directory]],
[[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]]) except
where it says **Agreed**.

## Layout

```text
<model>/                      one model; may sit anywhere in a repository
├── manifest.txtpb            required: the manifest
├── README.md                 required: what the model is for, in prose
├── <Spec>.tla                modules, at any path the manifest lists
├── <Spec>_<variant>.cfg      TLC configurations, one per check that needs one
├── MC<Spec>.tla              optional entry modules (constants as operators)
├── counterexamples/          reserved: kept evidence, written only by the tool
└── .build/                   reserved: scratch and results, never committed
```

- The manifest lists every module and every configuration by path relative
  to itself, as `tlaplus/Examples` does, so any arrangement of
  subdirectories works: apme's `spec/`, `configs/`, `kernel/` and `probes/`
  remain valid as paths.
- Two names are reserved because the tool writes there:
  `counterexamples/` (only when the model keeps traces) and `.build/` (always
  ignored by version control).
- The template ships the flat form, which is what nomos and Examples use.

## The manifest

**Agreed** ([[D-002-every-format-is-declared-in-protobuf]]): the manifest is
text protobuf that people edit, opens with the `proto-file` and
`proto-message` comments, and is laid out by a formatter; its schema lives in
this repository under a versioned package (`<name>.model.v1`, the name per
[[OQ-001-the-repository-name]]). The future CLI and the image read it
through the same generated types; a key the schema does not declare is
refused ([[REQ-00029-the-manifest-schema-is-versioned-and-strict]]).

### Model-level fields

| Field | Meaning | Required | Came from |
|---|---|---|---|
| `model` | the model's name, as the main module is named | yes | nomos `model` |
| `status` | `ACTIVE` or `HELD` | yes | nomos `status` |
| `qualification` | what the model is a candidate for and what it is not, in one paragraph | yes | nomos `qualification` |
| `assumptions` | every load-bearing assumption, one per entry | no | nomos `assumptions` |
| `notes` | `kadmos://` references to the notes the model is about (context, not evidence) | no | new; generalises nomos `spec_doc` and `references`, Examples `sources` |
| `libraries` | registry names of the libraries beyond the standard modules | no | new ([[product-specification-libraries]]) |
| `source_dependencies` | modules of other models this one extends, relative to the manifest, inside the mount | no | nomos `source_dependencies` |
| `counterexamples` | the policy for traces of expected violations: one of the options in [[product-specification-model-rules]]; no default | yes when any check expects a violation | new (apme OQ-00032's rivals as values) |
| `constructs` | named claims of the concept that some check which holds must establish (name, claim) | no | apme `construct` |
| `module` | one entry per module: `path`, `role`, `pluscal` | yes, at least one | Examples `modules[].path` and `features`; role new |
| `check` | one entry per check, below | yes, at least one | apme `check`, Examples `models`, nomos `variants` |

`role` is one of: specification, model-checking entry, Apalache entry, proof,
probe, trace witness. It replaces apme's directory convention and the
prototype's `MC`/`Apa` prefixes with a declared fact.

### Check fields

| Field | Meaning | Required | Came from |
|---|---|---|---|
| `id` | unique, dotted, stable; the handle a code anchor and a results record use | yes | apme `id` |
| `tool` | SANY, TLC, PlusCal, Apalache, TLAPS | yes | apme `tool`, extended |
| `mode` | per tool: SANY parse; PlusCal translation current; TLC exhaustive, simulate, coverage; Apalache typecheck, check, simulate, test; TLAPS prove | yes | Examples `mode`, extended to the owner's list |
| `module` | the module the tool is pointed at | yes | apme `module`, Examples `modules[].path` |
| `config` | the TLC configuration file, for TLC checks | for TLC | Examples `models[].path`, nomos `variants.config` |
| `expect` | the outcome the check must report ([[D-018-the-expected-outcome-vocabulary]]) | yes | apme `expect`, Examples `result` |
| `violates` | the property that must be violated, for every expected violation but a deadlock | when `expect` is a violation | apme `violates`, nomos `expected_violation` |
| `kind` | `property` (with `holds`), `contrast`, `finding`, `witness`, `probe` | when `expect` is a violation | apme `kind`; nomos `TRACE_WITNESS` maps to `witness` |
| `claim` | what the check shows, in one sentence | yes | apme `claim`, nomos `notes` |
| `constructs` | names of model-level constructs a check that holds establishes | no | apme `constructs` |
| `simulate` | traces, depth, seed | for simulate modes | Examples `simulate.traceCount`, extended |
| `apalache` | `init`, `next`, `cinit`, `inv` (several allowed), `length`, `max_run`; for test: `before`, `action`, `assertion` | for Apalache checks | apme `apalache`, extended with Apalache `simulate` and `test` |
| `dump_dot` | write the state graph of the run to `.build/` | no | new (owner's `-dump dot`) |
| `deadlock` | check or ignore, with the reason when ignored | no; checked by default | apme `deadlock`, `deadlock_reason` |
| `workers` | TLC workers; 1 by default so that a trace is reproducible | no | apme `workers`, Examples `workers` |
| `timeout` | seconds; a timeout is inconclusive | no; 900 by default | apme `timeout` |
| `heap` | JVM heap for this check | no | apme `heap` |

Fields considered and left out are listed with their reasons in
[[product-specification-practice-comparison]]: nomos's properties list,
obligations, contract-version attestation and typed relations; Examples'
state counts, runtime and authors; apme's `base`, `constants`,
`invariants`, `properties` and `covers`.

### Where a link to a note goes

A code anchor is a comment line, so it sits in the manifest above the check
it is about, or in a module above the property it encodes
([[D-020-models-link-to-notes-by-code-anchor]]). The manifest has no field
for anchors; `notes` holds references for context only.

## An illustrative manifest

Field spellings are the engineers' to settle; the content is what the
template carries.

```text
# proto-file: <name>/model/v1/manifest.proto
# proto-message: <name>.model.v1.Manifest

model: "Counter"
status: ACTIVE
qualification: "Two processes increment a shared counter under a lock. Checks mutual exclusion and termination for two processes and three increments; not a claim about any lock implementation."
assumptions: "the lock is fair to both processes"
notes: "kadmos://oikos/concepts/counter/counter.md"
counterexamples: DERIVED

module { path: "Counter.tla" role: SPECIFICATION pluscal: true }

check {
  id: "counter.parse"
  tool: SANY  mode: PARSE  module: "Counter.tla"
  expect: HOLDS
  claim: "Every module parses."
}

# ariadne-kadmou[counter-mutex|evidences|kadmos://oikos/invariants/2026/10/INV-00001-one-holder.md#Statement]
check {
  id: "counter.mutex"
  tool: TLC  mode: EXHAUSTIVE  module: "Counter.tla"  config: "Counter.cfg"
  expect: HOLDS
  claim: "At most one process is in the critical section."
}

check {
  id: "counter.mutex.no-lock"
  tool: TLC  mode: EXHAUSTIVE  module: "Counter.tla"  config: "Counter_nolock.cfg"
  expect: INVARIANT_VIOLATED  violates: "MutualExclusion"  kind: CONTRAST
  claim: "Without the lock, both processes enter the critical section."
}
```

## Evidence

- apme `8f3a049`: `proto/apme/tlamodels/v1/catalogue.proto`,
  `tla-models/catalogue.txtpb`.
- nomos `51455e1`: `proto/nomos/tla/v1/model_manifest.proto`,
  `tla/skeleton/manifest.txtpb.template`.
- `tlaplus/Examples` `manifest-schema.json` and
  `specifications/ewd998/manifest.json`, fetched 2026-10-31.
