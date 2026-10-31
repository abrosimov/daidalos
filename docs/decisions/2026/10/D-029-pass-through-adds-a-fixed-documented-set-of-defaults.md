---
note_id: "20261031180300029"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-029"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-029: A pass-through run adds a fixed, documented set of defaults to the caller's arguments

## Decision

A pass-through run passes every argument of the caller to the verifier and
adds only the defaults below. A default yields when the caller gives the
same option. The image's tools report lists them per verifier.

| Verifier | Added unless the caller gives it | Why |
|---|---|---|
| every Java tool | the image's JVM, the heap and options of the documented variable, `java.io.tmpdir` under scratch | the tool runs, and SANY's unpacked modules do not race |
| SANY | `-error-codes`; the registry's directories on the library path | a parse error exits non-zero; registry modules resolve |
| TLC | Community Modules on the classpath; the library path; `-metadir` under `.build/`; `-noGenerateSpecTE` | overrides load; no `states/` or `*_TTrace_*` beside the specification |
| PlusCal translator | `-nocfg`, `-noold` | the configuration a check names is not overwritten and no `.old` is left |
| Apalache | `--config-file` naming an empty configuration in the image; `--out-dir` under `.build/` | no `.apalache.json` or `~/.tlaplus` is read; no `_apalache-out/` in the working directory |
| TLAPS | `--strict` | a failed or incomplete proof exits non-zero |

Outputs the caller names (`-dump dot FILE`, `-dumpTrace json FILE`,
`--out-dir DIR`) go where named. tlapm's `.tlacache` beside the module has no
option to move it and is the documented exception for pass-through; judged
runs stage the module under `.build/`.

## Rationale

Unchanged arguments reproduce upstream's defaults, two of which report
success on failure: SANY returns OK on a parse error without `-error-codes`,
and tlapm exits 0 on failed obligations without `--strict`. A CI job built on
the image would then go green on a broken model, which runs against the
owner's discipline ([[D-008-every-check-declares-its-expected-outcome]])
even outside the judged commands. The remaining defaults keep tool litter
out of the model directory and keep user-level configuration out of the
result. Rivals considered: strictly unchanged arguments (the predecessor of
[[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]]; faithful
but falsely green); running every pass-through in a staged copy under
`.build/` (keeps the tree clean but sends the caller's named outputs to the
wrong place); adding defaults silently (a caller cannot tell why a command
behaves differently from the same command outside the image). What would
overturn it: an upstream default changing to a strict one, which removes
that row.

## Consequences

- [[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]],
  [[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]]
  and
  [[REQ-00037-translate-pluscal-without-touching-other-files-and-detect-stale-translations]]
  rest on this table.
- A caller who wants the translator to write a `.cfg` or a backup runs the
  translator outside the image; the flags have no negative form.
- A pin change re-checks each row against the new version's options.

## Sources

- `tlaplus/tlaplus` master `090e85c`, `tla2sany/drivers/SANY.java`,
  `src/pcal/trans.java`, `general/docs/current-tools.md` (`-metadir`),
  fetched 2026-10-31.
- nomos `51455e1`, `scripts/hosting_vectors.py` (`-noGenerateSpecTE` with the
  1.8.0 build).
- Apalache `docs/src/apalache/running.md`, fetched 2026-10-31.
- <https://proofs.tlapl.us/doc/web/content/Documentation/Tutorial/Advanced_options.html>,
  fetched 2026-10-31.
