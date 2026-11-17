---
note_id: "20261119090000061"
created: 2026-11-19
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-061"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-061: A refused template copy exits 68, and a check pattern is an id with `*` wildcards

## Decision

- The exit-code table of
  [[D-055-the-entrypoints-exit-codes-are-64-usage-65-pin-mismatch-and-66-run-failed]]
  gains 68, `copy refused`: the target of `template` already holds a file
  the template would write, and nothing was written. A target outside the
  mount is a usage error (64); any other failure of the copy is 66 and
  removes what was written so far.
- A check pattern, shared by `list` and the later `check`
  ([[REQ-00018-list-the-declared-checks]]), is an exact id or an id in which
  `*` stands for any run of id characters (letters, digits, `.`, `-`, `_`),
  anchored at both ends and case-sensitive; several patterns select every
  check any of them matches, once each, in manifest order; a malformed
  pattern is a usage error at argument parsing, and a pattern that matches
  no check is a usage error after validation, naming the pattern.
- The listing is the message `daidalos.model.v0.CheckListing {model,
  status, check[] {id, tool, mode, expect, claim}}`, a backward-compatible
  addition to the manifest package; its text form opens with one sentence
  naming the model active or held
  ([[INV-00015-a-held-model-carries-no-evidences-anchor-and-reports-as-held]]),
  then one row per check with the enum prefixes removed.
- The template baked into the image is `template/` of the repository at
  `/opt/daidalos/template`, copied without the tools' scratch; `template
  [<dir>]` copies it into the working directory or a directory inside the
  mount, owned by the caller through the identity switch
  ([[INV-00012-files-a-run-creates-belong-to-the-directorys-owner]]).

## Rationale

A script that prepares a directory must tell "refused, nothing changed"
from "failed part way", which one code cannot. `*` over id characters is
the smallest pattern language that covers the use `check` needs (a check
and its contrasts by prefix) without importing shell glob semantics. Rivals
considered: 66 for the refusal (loses the distinction); full glob syntax
with `?` and `[...]` (ids never need it and `[` is ambiguous in shells);
re-using `Manifest` as the listing message (carries far more than the
listing shows). What would overturn it: the owner wanting `--all` or a
pattern that selects every check.

## Consequences

- [[SC-00024-a-pattern-lists-only-the-checks-it-matches]],
  [[SC-00025-a-listing-names-the-model-status]] and
  [[SC-00026-the-image-copies-the-template-into-an-empty-directory]] pass
  against the image; the copy refusal (DM-13 of [[domain-model]]) is
  tested.
- [[WS-00018-the-check-command-and-the-run-record]] takes its patterns from
  the same package.
- The `list` image tests use a fixture manifest beside a copy of the
  template until [[WS-00012-the-template-with-its-manifest]] lands the real
  one; that stream points them at the template and removes the fixture.
- No `format` command exists yet; an author whose `txtpbfmt` version
  differs from the pinned one may get an R1 finding
  ([[D-059-validate-exits-67-reports-one-finding-per-line-and-names-rules-by-r-number-or-invariant]]).

## Sources

- The executing agent's runs of 2026-11-18: `go test ./...` and
  `golangci-lint run` with and without the `image` tag clean; `buf
  breaking` against the branch's own schema clean after adding
  `listing.proto`; `task image:test IMAGE=daidalos:ws-00011` with 39 image
  tests passing; the SC-00026 volume mounted with `volume-nocopy` because
  Docker refills an empty named volume from the image and resets its root
  to root's ownership.
