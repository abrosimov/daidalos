---
note_id: "20261031180100020"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00020"
predicate: '∀ x ∈ Runs: NetworkUse(x) = {} ∧ ConfigReads(x) ⊆ (Mount ∪ Image) \ UserConfig ∧ (x ∈ R ⇒ ConfigReads(x) ∩ Stray(x.workdir) = {})'
severity: medium
status: formal
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# INV-00020 — No run depends on anything outside the mount and the image

## Statement

No run uses the network, and no tool reads configuration from outside the
mounted directory and the image: no user-level file such as
`~/.tlaplus/apalache.json`, and in a judged run no stray configuration in the
working directory either.

## Why it must hold

A result that depends on a file the record does not mention cannot be
reproduced, and agent sandboxes deny network access
([[REQ-00027-runs-without-network]]).

## Violation signals

A judged Apalache run changes its outcome when a `.apalache.json` is placed
in the working directory; any run fails with `--network none` that succeeds
with a network.

## Evidence

- Apalache `docs/src/apalache/running.md` (fetched 2026-10-31): without
  `--config-file`, `.apalache.json` in the working directory and
  `~/.tlaplus/apalache.json` are read.
