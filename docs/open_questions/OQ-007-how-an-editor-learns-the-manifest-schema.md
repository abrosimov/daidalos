---
note_id: "20261126120000107"
created: 2026-11-26
language: en
type: note
subtype: open-question
retention: active
aliases:
  - "OQ-007"
status: open
supersedes: []
blocks: []
authorship: agent
assistant: claude-opus-5-5
---
# OQ-007: How an editor learns the schema of daidalos.jsonc

**Question.** Should the protobuf schema of the manifest
([[D-069-every-format-is-declared-in-protobuf-and-a-file-whose-comments-must-survive-is-jwcc]])
also be published in a form an editor understands, so that `daidalos.jsonc`
gets validation, key completion and field descriptions while it is typed,
and if so, how is it generated and how does the editor find it?

**Status.** Deferred. The question is recorded so that it is not lost; it
blocks nothing in the plan of the model directory layout, and nothing is
decided until the owner takes it up.

**Options for generating it.**

| Option | What it gives | Against |
|---|---|---|
| `protoc-gen-jsonschema` of `bufbuild/protoschema-plugins`, <https://github.com/bufbuild/protoschema-plugins>, one more entry in `buf.gen.yaml` | JSON Schema (Draft 2020-12) with the fields' JSON names, a strict bundle in one file, protovalidate rules as constraints | whether it carries the proto comments as descriptions is not checked |
| Another `protoc-gen-jsonschema` (`chrusty`, `pubg`, `dfjay`) | the same kind of output; `dfjay` states that proto comments become descriptions | smaller projects |
| A plugin of our own on `google.golang.org/protobuf/compiler/protogen` | exactly the output wanted, including a commented `.jsonc` sample with one comment per field taken from the proto | code to keep |

**Options for the editor to find it.**

| Option | For | Against |
|---|---|---|
| Register the schema in SchemaStore, <https://www.schemastore.org/>, for the file name `daidalos.jsonc` | VS Code and JetBrains pick it up with nothing in the file | publishing outside the repository |
| A `"$schema"` key in the file | the usual JSON way | an unknown key at the reader's revision is refused ([[D-072-the-manifest-declares-only-what-the-files-cannot-tell-and-unknown-keys-are-judged-by-revision]]), so the key would need its own exception |

**What will resolve it.** The owner's decision, recorded as a decision note,
once the manifest reader of the layout plan has landed.
