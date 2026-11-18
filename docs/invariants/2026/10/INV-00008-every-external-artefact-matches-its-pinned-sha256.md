---
note_id: "20261031180100008"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00008"
predicate: '∀ img ∈ I, p ∈ img.platforms, f ∈ External(img, p): ∃ pin ∈ Pins(img): f ∈ pin.files ∧ sha256(f) = pin.digest[p]'
severity: critical
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "tools-report-entries-carry-a-sha256"
  - "image-takes-external-bytes-from-the-pins"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00008 — Every external artefact in the image matches its pinned sha256

## Statement

Every file in a published image that does not come from this repository's
source — tool archives, jars, back ends, the JDK, and artefacts this
repository builds from upstream source — is named by a pin, and its bytes
match the pin's sha256 for that platform.

## Why it must hold

Two upstream sources replace assets under a fixed name; an artefact that is
not checked can change a verdict with nobody changing anything
([[REQ-00025-every-artefact-is-verified-by-sha256]],
[[D-023-tools-are-pinned-in-one-file-and-mirrored]]).

## Violation signals

An image build that completes with an artefact whose digest differs from
its pin; a tools report entry without a sha256.

## Evidence

- `tlaplus/tlaplus` `.github/workflows/main.yml` (fetched 2026-10-31):
  every push to master force-moves `v1.8.0` and deletes and re-uploads its
  assets.
- `tlaplus/tlapm` `rolling-prerelease.yml` (fetched 2026-10-31): assets
  deleted and recreated per build.
