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
reference_scheme: "the pin file's digest: one sha256 per tool asset, plus the Java it requires"
status: active
concerned_in:
  - "[[distribution-and-pinning]]"
  - "[[doctor-checks-the-host-against-the-pins]]"
  - "[[a-full-image-and-goreleaser-packages-with-a-doctor-command]]"
authorship: agent
assistant: claude
---
# The pinned toolchain

**Referent.** The set of external tools daidalos drives at one version each:
`tla2tools.jar`, the Community Modules jar, Apalache, TLAPS with its back
ends, and the Java they run on, as the pin file fixes them.

**Reference scheme.** The digest of the pin file, which carries one sha256
per tool asset and the Java version required; an image carries the same pin
file.

**Claim scope.** Claims about which bytes a run used, whether a host has
them and whether an upgrade changed a result. Not claims about the tools'
own correctness.

## Claims about it live in

- [[distribution-and-pinning]], [[doctor-checks-the-host-against-the-pins]],
  [[a-full-image-and-goreleaser-packages-with-a-doctor-command]].
