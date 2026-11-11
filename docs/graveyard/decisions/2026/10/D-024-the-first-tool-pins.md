---
note_id: "20261031150000124"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-024"
status: superseded
supersedes: []
superseded_by:
  - "[[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-024: The first tool pins

## Decision

The first image pins:

| Tool | Version | Artefact | sha256 (GitHub API, 2026-10-31) |
|---|---|---|---|
| tla2tools (SANY, TLC, PlusCal) | `v1.8.0`, build of 2026-10-30 | `tla2tools.jar` | `011267fca25d0752cf18894dd585cd28b96960c112ea8a20b823ea770e7e10cd` |
| Apalache | `0.62.4` | `apalache-0.62.4.tgz` | `b781b53bba32fac14ac2e02b0332e1dc2edc64cb7b850c0608d8142cc7aa2ef4` |
| Community Modules | `202610262215` | `CommunityModules-deps-202610262215.jar` | `1c77d512e73ae9fde27103bee9115898fc9d62bea3a99313aeb5eb14c6284af6` |
| TLAPS, amd64 | `1.6.0-pre`, build of 2026-10-30 | `tlapm-1.6.0-pre-x86_64-linux-gnu.tar.gz` | `e3e0732108a409f3a1643d3e47508da9181fa4df8f47fe8dec346035308f0744` |
| TLAPS, arm64 | built from the source of the same build | per [[D-025-tlaps-for-arm64-is-built-from-source]] | recorded at build |
| JDK | one Temurin release meeting Apalache's recommendation (Java 25) | chosen by the engineers | recorded in the pins |

## Rationale

The newest of each, so that a new standard does not start behind: TLC
`v1.8.0` is the build nomos already pins, byte for byte; Apalache `0.62.4` is
what apme and the prototype pin; Community Modules' timestamp release is
current and its asset is versioned by name; tlapm `1.6.0-pre` is the only
TLAPS build newer than 2022. Rival considered: TLC `v1.7.4` as apme pins it
(a fixed release, but two years older and not the version nomos uses). What
would overturn it: a check of apme or nomos whose result differs under these
pins, found at migration — that is the migration's question, not this
product's.

## Consequences

- apme pins TLC `1.7.4` today; its migration compares its results under this
  pin first.
- Mirrored per [[D-023-tools-are-pinned-in-one-file-and-mirrored]].

## Sources

- GitHub releases API, 2026-10-31 (see
  [[product-specification-research]]).
- nomos `51455e1`, `tla/tla2tools.env`; apme `master` `8f3a049`,
  `tla-models/pins.txtpb`.
- Apalache `docs/src/apalache/installation/jvm.md`, fetched 2026-10-31.
