---
note_id: "20261031150000328"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00028"
kind: quality
serves:
  - "[[formal-verifier#Petra the outside adopter]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "licence-directory"
  - "licence-directory-lists-every-pin"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00028 — Anyone can pull the image, and its licences travel with it

## Need

The repository is public so that people outside the owner's projects can use
the standard ([[D-011-the-repository-is-public]]).

## Requirement

Availability: the image is pullable from its public registry without an
account; it carries, at a documented path, the licence text of every bundled
tool and of this repository ([[OQ-002-the-licence]]).

## Acceptance

- Threshold: an anonymous pull of a published version tag succeeds on both
  platforms; every bundled tool's licence file is present in the image.
- Measurement: the release pipeline pulls the published tag without
  credentials and lists the licence directory.

## Anchors

- [[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]]
