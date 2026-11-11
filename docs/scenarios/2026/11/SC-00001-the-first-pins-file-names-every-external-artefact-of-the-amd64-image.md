---
note_id: "20261110130000033"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00001"
covers:
  - "[[REQ-00025-every-artefact-is-verified-by-sha256]]"
exercises:
  - "[[INV-00008-every-external-artefact-matches-its-pinned-sha256]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# SC-00001 — The first pins file names every external artefact of the amd64 image

**Given** the first pins file, and the external artefacts the `linux/amd64`
image of [[stage-01-the-wrapper]] contains: `tla2tools.jar`, the Apalache
archive, the tlapm archive from the release of the owner's fork, the
Community Modules jar and the JDK

**When** the image build reads the pins file through its generated types

**Then** every one of those artefacts has an entry with its version, its
source, its sha256 for `linux/amd64` and its banner; an artefact without an
entry, or an entry without a sha256, stops the build before any image is
produced

## Notes

The entries for `linux/arm64` arrive with [[stage-04-the-release]].