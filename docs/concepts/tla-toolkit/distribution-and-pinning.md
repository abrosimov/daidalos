---
note_id: 20261022215006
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
  - "SYSE.30"
---
# Distribution and pinning

Decisions: [[the-image-and-the-packages-are-built-by-goreleaser-from-one-pin-file]],
[[doctor-checks-the-host-against-the-pins]].

**Pins.** `pins.txtpb` (`daidalos.tools.v1.Pins`): per tool `version`,
`url`, `sha256` and the identity it reports (a banner, a build calver, a
commit), plus the Java version required. A default pin file is embedded in
the binary; a directory may carry its own. A tool whose upstream republishes
an asset under one tag is pinned by digest and identity, never by tag.

**Image.** `full`, `linux/amd64` and `linux/arm64`: a Java runtime, the
binary, and the tools fetched against the embedded pins at build time, so
the image holds what a package would fetch. Tag is the daidalos version;
release notes list the pins. TLAPS has no upstream `linux/arm64` binary: the
`arm64` image builds it from source, or ships without it and says so in
`doctor`. Recommendation: build from source; the owner decides at the entry
of [[distribution-stage]].

**Packages.** The CLI for `linux` and `darwin`, `amd64` and `arm64`, built
reproducibly with sha256 checksums. It fetches tools on first use, verifies
by sha256 and refuses a mismatch leaving nothing behind; the large tools
only when a check needs them.

**Versions.** Semantic tags, `v0.x` until the owner declares `v1`; the
manifest schema has its own package version. `tools upgrade` records
version, url, sha256 and identity; the adopters' gates are the test before a
pin lands. An automated upgrade pull request is never automerged.

**doctor.** Java version; each tool's sha256 and identity; TLAPS back ends,
found or missing; cores, memory, disk, a writable temporary directory; for a
directory, the manifest and every needed tool. Exit 1 when a needed tool is
missing or mismatched.
