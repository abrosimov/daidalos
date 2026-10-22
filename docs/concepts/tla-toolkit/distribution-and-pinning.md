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

Decisions [[the-image-and-the-packages-are-built-by-goreleaser-from-one-pin-file]],
[[doctor-checks-the-host-against-the-pins]].

**Pins.** `pins.txtpb` (`daidalos.tools.v1.Pins`): per tool `version`,
`url`, `sha256`, reported identity (TLC banner, tla2tools calver, tlapm
commit); Java version required. Embedded in the binary; a directory may
carry its own. Today: tla2tools `v1.7.4` (latest fixed; `v1.8.0` rolling,
needed by nomos), Community Modules `202610131629`, Apalache `v0.62.4` (Java
21 minimum, 25 recommended, 4 GB heap), tlapm `1.6.0-pre` (rolling).

**Image.** `full`, `linux/amd64` and `linux/arm64`, GoReleaser `dockers_v2`
with buildx: Temurin 21, the binary, `tools fetch` against the embedded pins
at build time. Tag is the daidalos version; release notes list the pins.
tlapm publishes only `x86_64-linux-gnu` and `arm64-darwin`; the `arm64`
image builds TLAPS from source (OCaml, dune) or ships without it and says so
in `doctor`. Recommendation: build from source; the owner decides at the
entry of [[distribution-stage]].

**Packages.** GoReleaser, `linux` and `darwin`, `amd64` and `arm64`,
`CGO_ENABLED=0`, `-trimpath`, commit-derived `mod_timestamp`, sha256
checksums. Cosign and Homebrew are available, not asked for. The CLI fetches
tools on first use and refuses a mismatch leaving nothing behind; Apalache
(192 MB) and tlapm (47 MB) only when a check needs them.

**Versions.** Semantic tags, `v0.x` until the owner declares `v1`; the
manifest schema has its own package version. `tools upgrade` records
version, url, sha256, identity; both gates are the test before the pin
lands. Renovate opens the pull request and never automerges.

**doctor.** Java version; each tool's sha256 and identity; TLAPS back ends
from `tlapm --config` (Z3, Zenon, Isabelle, LS4); cores, memory against 4 GB,
disk, temporary directory; for a directory, the manifest and every needed
tool. Exit 1 when a needed tool is missing or mismatched.

## Evidence

apme `pins.txtpb`, `pins.go`; nomos `tla2tools.env`, `setup.sh`; devbox
`packages.yml` 234–253; tlapm `1.6.0-pre` assets (HEAD 2026-10-22),
`Makefile`, `DEVELOPING.md`, `params.ml`; Apalache `jvm.md`,
`installation/index.md`, `running.md`, `CHANGES.md`; GoReleaser `go.md`,
`dockers_v2.md`, `checksum.md`, release `v2.18.3`; CommunityModules release
`202610131629`.
