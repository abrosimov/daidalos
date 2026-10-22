---
note_id: 20261022213002
created: 2026-10-22
language: en
type: note
subtype: open-question
retention: active
aliases:
  - "OQ-00002"
status: open
blocks:
  - "[[standard-and-schema-stage]]"
---
# Which licence the repository carries

**Question.** daidalos is public ([[the-repository-is-public]]) and has no
licence file. Which licence does it carry?

- Apache License 2.0: permissive, with an explicit patent grant and a
  contribution clause; the licence of Apalache and of most Go tooling in the
  ecosystem, so a consumer that already carries Apache notices adds nothing.
- MIT: shortest, permissive, no patent grant.
- Mozilla Public License 2.0: file-level copyleft; changes to the tool's own
  files must be published, which the owner may want for a standard other
  repositories build on.

The vendored and fetched tools keep their own licences and are not
redistributed in the repository; the Docker image redistributes them, so its
documentation must name each tool's licence whatever daidalos chooses. The
FPF bundle read for this plan is CC BY 4.0 and nothing of it is copied into
daidalos.

**Recommendation.** Apache License 2.0, for the patent grant and because the
image and the packages will sit beside Apache-licensed tools.

**What will resolve it.** The owner's word; the first stage adds the file.

## Evidence

- `apalache-mc/apalache`, `LICENSE` on `main`, fetched 2026-10-22: Apache
  License, Version 2.0.
- `tlaplus/tlaplus`, `LICENSE` on `master`, fetched 2026-10-22: MIT License.
- `tlaplus/tlapm`, `LICENSE` on `main`, fetched 2026-10-22: a two-clause BSD
  text, copyright INRIA and Microsoft Corporation.

## Answered so far

<!-- Append-only. One entry per settled part, newest last, each linking the
research note or decision that settled it. Never rewrite an entry. When the
whole question is settled, set `status: resolved` and `resolved_by`. -->
