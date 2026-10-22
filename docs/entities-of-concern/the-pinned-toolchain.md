---
note_id: 20261022212008
created: 2026-10-22
language: en
type: note
subtype: entity-of-concern
retention: active
aliases:
  - "EOC-00008"
nature: system
reference_scheme: "the pin file's digest: one sha256 per tool asset plus the Java required"
status: active
concerned_in:
  - "[[distribution-and-pinning]]"
  - "[[doctor-checks-the-host-against-the-pins]]"
  - "[[a-full-image-and-goreleaser-packages-with-a-doctor-command]]"
authorship: agent
assistant: claude
---
# The pinned toolchain

**Referent.** `tla2tools.jar`, the Community Modules jar, Apalache, TLAPS
with its back ends, and their Java, at the versions the pin file fixes.

**Claim scope.** Which bytes a run used, whether a host has them, whether an
upgrade changed a result. Not the tools' correctness.

Claims: [[distribution-and-pinning]],
[[doctor-checks-the-host-against-the-pins]],
[[a-full-image-and-goreleaser-packages-with-a-doctor-command]].
