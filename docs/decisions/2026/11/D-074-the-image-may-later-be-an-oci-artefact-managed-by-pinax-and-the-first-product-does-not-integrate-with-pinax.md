---
note_id: "20261126120000074"
created: 2026-11-26
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-074"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# D-074: The image may later be an OCI artefact managed by pinax, and the first product does not integrate with pinax

## Decision

- A later horizon: the daidalos image becomes an OCI artefact that
  [pinax](https://github.com/abrosimov/pinax) manages. A consumer declares
  it as a pinax dependency, and pinax pins it by digest in
  `pinax.lock.json`.
- The first product does not integrate with pinax. Nothing in it reads
  `pinax.json` or `pinax.lock.json`, and nothing depends on pinax being
  installed.

## Rationale

The owner's decision: the horizon is to be recorded now, while integration
is not required yet.

## Consequences

- A later horizon outside the first product, beside
  [[D-010-goreleaser-packages-fetch-pinned-tools-and-doctor-checks-the-host]]
  ([[D-013-the-first-product-is-the-image-the-template-and-the-rules]]).
- The image keeps the publication of
  [[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]]:
  immutable version tags and a digest per release, which is what a pinax
  lock records.
- Concern raised: pinax, at commit
  [`44166cf`](https://github.com/abrosimov/pinax/tree/44166cfa8292932b59bcb1f8c76dc24a57db585c),
  transports data rather than runnable images. Its README says it validates
  every fetched OCI document against a pinax OCI profile, its components
  carry a pinax config media type
  ([`internal/ocilayout/build.go`](https://github.com/abrosimov/pinax/blob/44166cfa8292932b59bcb1f8c76dc24a57db585c/internal/ocilayout/build.go#L343)),
  and its producer packing discards executable bits
  ([`docs/specs/pinax/product_discovery.md`](https://github.com/abrosimov/pinax/blob/44166cfa8292932b59bcb1f8c76dc24a57db585c/docs/specs/pinax/product_discovery.md#L415)).
  Whether pinax can consume a container image as published is not
  established; the integration settles it on the pinax side.

## Evidence

- The owner's decision of 2026-11-26 (Russian; rendered here in English):
  suppose that in the future this image is an OCI artefact managed by
  pinax; integration of daidalos and pinax is not required yet, but it is
  worth recording.
