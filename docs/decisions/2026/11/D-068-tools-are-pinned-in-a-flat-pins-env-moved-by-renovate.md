---
note_id: "20261120040000068"
created: 2026-11-20
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-068"
status: accepted
supersedes:
  - "[[D-023-tools-are-pinned-in-one-file-and-mirrored]]"
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# D-068: Tools are pinned in a flat pins.env that Renovate moves

## Decision

- The pins live in `pins.env` at the repository root: flat `KEY=value`
  lines, the convention of the owner's other repositories. A value is the
  rest of its line, unquoted and unexpanded; blank lines and `#` comments are
  ignored; a malformed line, a duplicate key or a key nothing reads is an
  error. `PINS` names the pins in report order; every other key is the pin's
  name in upper case followed by the field, with `_<os>_<arch>` for a
  per-platform value, and `BASE_IMAGE_*` for the base image.
- The file carries what the text-protobuf pins file carried, value for
  value: version, build identity, per-platform URL, mirror URL, sha256 and
  origin, banner, licence and licence texts, the bundled components, and the
  base image by index and platform digests.
- `toolchain/pins.txtpb` and the `daidalos.pins.v0` package are removed.
  The types the tools report and the evidence package share with the pins
  (`Platform`, `BuildIdentity`, `Component`, `LicenceText`) move to
  `daidalos.tools.v0` with names and numbers unchanged, so neither output
  changes on the wire or in JSON.
- Renovate moves the pins it can track through regex managers on
  `pins.env`; after a move, `go run ./cmd/checkpins -online -write` rewrites
  the digests and commits from what each publisher states. A pin no
  datasource names (tla2tools and tlapm, rolling builds) is moved by hand,
  as the file says beside it.
- Unchanged from the decision this replaces: the image build verifies every
  artefact against its sha256 in Go on every platform and fails on a
  mismatch; a build reads upstream first and the mirror when upstream no
  longer serves the pinned bytes.

## Consequences

- [[D-023-tools-are-pinned-in-one-file-and-mirrored]] is superseded. Its
  format came from apme's pins file, and the owner removed what the pins had
  carried over from apme; nothing else apme-derived changes.
- The pins file is the one format of this repository not declared in
  protobuf, an exception to
  [[D-002-every-format-is-declared-in-protobuf]] for an input the image
  build and Renovate read.
- [[REQ-00025-every-artefact-is-verified-by-sha256]] and
  [[INV-00008-every-external-artefact-matches-its-pinned-sha256]] hold as
  before.
- Notes that name `toolchain/pins.txtpb` keep their landed bodies; the file
  they name is replaced by `pins.env`.

## Evidence

- The owner's instruction of 2026-11-20 (Russian; rendered here in English):
  the pins are `pins.env` everywhere else; what was carried over from apme is
  to be removed, limited to the pins on the owner's choice of scope.
- The convention read in the owner's repositories `go-core` and `proj`:
  `pins.env`, its Go parser, `cmd/checkpins` and the Renovate regex managers
  with `postUpgradeTasks`.
- `go run ./cmd/checkpins -online` on 2026-11-20: ten values held to their
  publishers.
