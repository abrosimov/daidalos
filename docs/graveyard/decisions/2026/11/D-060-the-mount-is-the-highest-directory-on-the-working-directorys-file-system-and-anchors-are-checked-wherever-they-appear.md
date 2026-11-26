---
note_id: "20261118200000060"
created: 2026-11-18
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-060"
status: superseded
supersedes: []
superseded_by:
  - "[[D-073-an-anchor-stands-only-above-a-check-or-a-named-definition-and-the-mount-is-the-highest-directory-on-the-working-directorys-file-system]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-060: The mount is the highest directory on the working directory's file system, and anchors are checked wherever they appear

## Decision

- For [[REQ-00036-resolve-modules-across-listed-directories-and-dependencies]]
  and [[INV-00029-anchor-slugs-are-well-formed-and-unique-within-the-mount]],
  "the mount" is the highest directory above the working directory that
  lies on the same file system; when that walk reaches the root, the
  working directory is its own mount. A source dependency must lie inside
  it (rule R22); anchor slugs must be unique across every `manifest.txtpb`
  and `.tla` in it.
- Module resolution per tool follows
  [[D-034-the-registry-states-which-tools-each-library-serves]]: every
  listed module is resolved for SANY, each check's module for its own tool,
  transitively through `EXTENDS` and `INSTANCE`; a name resolves to exactly
  one listed module or source dependency, or to a registry module whose
  entry lists the tool; the standard modules are the registry's implicit
  library, so the code holds no module list. PlusCal checks resolve
  nothing.
- Every listed module is parsed with the pinned SANY through the
  entrypoint's own runner, with the directories of the listed modules and
  dependencies ahead of the image's library path, under `.build/`; a module
  whose names do not all resolve, or that uses a module that failed to
  parse, is not parsed, so one cause gives one finding.
- Code anchors are checked wherever they appear, in a repository with or
  without a vault, because a vault cannot be detected reliably from inside
  the mount; a slug is lowercase ASCII kebab-case; any line carrying the
  anchor marker is an attempted anchor. Rule R31 covers the manifest only,
  as [[INV-00015-a-held-model-carries-no-evidences-anchor-and-reports-as-held]]
  states.
- Rule names follow
  [[D-059-validate-exits-67-reports-one-finding-per-line-and-names-rules-by-r-number-or-invariant]]:
  R3 for the directory listing and a missing dependency, R4 for a parse
  failure, R20 to R22 for libraries and resolution, R24 for an orphan kept
  file, R26 for a manifest anchor and `INV-00029` for a module anchor, R27
  for the form of `notes`, R31 for a held model's `evidences` anchor,
  `INV-00021` for two modules with one name. The generated directories
  `states/`, `_apalache-out/` and `.tlacache/` are skipped at any depth.

## Rationale

The file-system boundary is the one fact about a bind mount that is
observable from inside the container, and it is what Docker gives a run;
a configured mount path would be a second thing to declare. Taking the
standard modules from the registry keeps one authority for what each tool
resolves. Rivals considered: an explicit `--mount` flag (one more thing to
get wrong); a hard-coded standard-module list (drifts from the pin);
skipping anchor checks when no `docs/` is visible (misses the case where
the vault is above the mount). What would overturn it: a host whose model
and vault lie on different file systems, which would need the flag.

## Consequences

- [[SC-00021-an-undeclared-configuration-is-reported]],
  [[SC-00022-two-listed-modules-with-one-name-are-refused]] and
  [[SC-00023-a-held-model-with-an-evidences-anchor-is-reported]] pass
  against the image; INV-00011, INV-00015, INV-00017, INV-00021, INV-00029
  and INV-00034 carry tests anchored on their statements and move to
  `checked`.
- Rule R12 still counts every `PROPERTY` as liveness; a safety-versus-
  liveness classification needs more than a text scan and is left for a
  later stream.
- The named-`ASSUME` check for `ASSUMPTION_VIOLATED` that D-059 left open
  is implemented under R7.

## Sources

- The executing agent's runs of 2026-11-18: `go test ./...` green;
  `golangci-lint run` with and without the `image` tag clean; `task
  image:test IMAGE=daidalos:ws-00010` with 29 image tests passing, among
  them REQ-00036 rows 3 and 4 (a dependency resolves with the parent
  mounted and is reported outside the mount otherwise) and INV-00011
  (nothing outside `.build/` changed after validation).
- kadmos `standards/code-anchors.md` and its anchor vectors, as read for
  the slug pattern and the invalid forms.
