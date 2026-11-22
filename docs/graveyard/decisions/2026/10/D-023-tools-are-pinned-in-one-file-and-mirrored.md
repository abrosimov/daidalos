---
note_id: "20261031150000123"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-023"
status: superseded
supersedes: []
superseded_by:
  - "[[D-068-tools-are-pinned-in-a-flat-pins-env-moved-by-renovate]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-023: Tools are pinned in one text-protobuf file, verified by sha256, and mirrored in this repository's releases

## Decision

- One pins file in this repository names, per tool: version, upstream URL,
  mirror URL, sha256 (per platform where the artefact differs) and the
  tool's banner. It extends apme's `Pin` message.
- The image build verifies every artefact against its sha256, in Go, and
  fails on any mismatch, on every platform.
- Every verified upstream artefact is attached to this repository's own
  release; a build reads upstream first and the mirror when upstream no
  longer serves the pinned bytes.
- An upgrade is a change of the pins file alone, followed by the smoke suite
  on both platforms.

## Rationale

Two of the four upstream sources publish pre-releases whose assets change
under the same URL: `tlaplus/tlaplus` `v1.8.0` (jar updated 2026-10-30,
identical to `rolling`) and `tlaplus/tlapm` `1.6.0-pre` (archives updated
2026-10-30). A sha256 pin on such an asset is correct for integrity and
fatal for a rebuild once upstream moves, which is why apme pins the older
`v1.7.4` and the devbox prototype tracks the moving digest instead. Rivals
considered: pin fixed releases only (TLC 2.19 of 2024 and TLAPS 1.5.0 of
2022, which has no arm64 build either); track moving digests (no
reproducibility); build every tool from source at a commit (TLC and
Apalache builds in Java and Scala inside the image build, for no gain the
mirror does not give). The licences of the mirrored tools (MIT,
Apache-2.0, BSD-2-Clause) permit redistribution. What would overturn it:
upstream publishing immutable releases for every tool.

## Consequences

- [[REQ-00025-every-artefact-is-verified-by-sha256]].
- The future CLI fetches from the same file
  ([[D-010-goreleaser-packages-fetch-pinned-tools-and-doctor-checks-the-host]]).
- The licence texts of the mirrored tools ship with the mirror and the image
  ([[REQ-00028-anyone-can-pull-it]]).

## Sources

- GitHub releases API, 2026-10-31: `tlaplus/tlaplus`, `tlaplus/tlapm`,
  `apalache-mc/apalache`, `tlaplus/CommunityModules`; licences from the
  repository API.
- apme `master` `8f3a049`, `tla-models/pins.txtpb`,
  `proto/apme/tlamodels/v1/pins.proto`.
- devbox-setup `e098863`, `roles/devbox/defaults/main/packages.yml:235-254`.
