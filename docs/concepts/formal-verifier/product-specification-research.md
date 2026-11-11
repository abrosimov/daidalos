---
note_id: "20261031150000002"
created: 2026-10-31
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[formal-verifier]]"
status: wip
authorship: agent
assistant: claude-fable-5-1
source_refs:
  - "abrosimov/apme master 8f3a049"
  - "abrosimov/nomos 51455e1"
  - "abrosimov/devbox-setup e098863"
  - "abrosimov/kadmos 09e0352"
  - "abrosimov/go-kdl2 e17dbf1"
  - "GitHub releases API and documentation fetched 2026-10-31"
fpf_patterns: []
---
# Product specification — research findings

This note records what was read and fetched for the product specification of
[[formal-verifier]], what each source shows, and which decision it informs.
It is the evidence base; the comparison of practices is
[[product-specification-practice-comparison]].

## Sources read in the owner's repositories

### apme

Edition: `master` at `8f3a049` (committed 2026-10-30T21:58:23Z, "Update
actions/upload-artifact action to v7 (#14)"), read from the fresh snapshot
`/tmp/claude-501/sources/apme/`. The snapshot carries no `.git`; the edition
is inferred from the GitHub API's `master` head, whose time and last change
match the snapshot's file times and its workflow pins. Pull request #19
(`model-toolchain-go`) was merged on 2026-10-22 as `9343560`.

- `tla-models/README.md`: one directory holds TLA+ and data, no code; layout
  `spec/` (one module per layer), `configs/` (`MC_<id>.tla`), `kernel/`,
  `probes/`, `catalogue.txtpb`, `pins.txtpb`, `counterexamples/`. TLC
  configurations are rendered from the catalogue, not kept on disk.
- `tla-models/catalogue.txtpb` (2,871 lines): `construct` entries (name,
  claim), `base` entries that partial configurations extend, and `check`
  entries: 157 TLC checks and 22 Apalache checks; kinds counted in the file:
  20 `contrast`, 14 `finding`, 48 `witness`, 7 `probe`, the rest `property`.
  Code anchors are comment lines above checks
  (`# ariadne-kadmou[...|evidences|kadmos://oikos/decisions/...]`); `covers`
  lists vault handles such as `OQ-00017` and `D-00059`.
- `proto/apme/tlamodels/v1/catalogue.proto`: `Check` has `id`, `tool`
  (`tlc`, `apalache`), `base`, `module`, `spec`, `expect` (`holds`,
  `invariant`, `deadlock`, `temporal`), `kind`, `violates`, `constants`,
  `invariants`, `properties`, `constructs`, `covers`, `deadlock` with
  `deadlock_reason`, `timeout` (900 s default), `workers`, `heap`,
  `apalache {init next inv length cinit}`, `claim`. `Names` wraps a list so
  that an explicitly empty list differs from an absent one.
- `proto/apme/tlamodels/v1/pins.proto` and `tla-models/pins.txtpb`: TLC
  `1.7.4` and Apalache `0.62.4`, each with `url`, `sha256` and the tool's
  `banner`; the file explains that `v1.8.0` "is rebuilt from master on every
  commit" and cannot be pinned; no Community Modules jar is pinned.
- `proto/apme/tlamodels/v1/counterexample.proto` and `results.proto`: a kept
  package is the run record (id, kind, claim, tool banner, flags, violated
  property) and the trace (first state in full, then changed variables); a
  results record lists `status` (`pass`, `fail`, `inconclusive`, `notRun`),
  `expect`, `observed`, the violated property and state counts, ordered by
  id and with no times "so that two runs of one commit compare equal".
- `cmd/tlam/main.go`: Kong commands `tools`, `parse`, `list`, `coverage`,
  `check`, `trace`, `verify`, `render`; exit codes 1 (failed), 2 (invalid
  catalogue or arguments), 3 (tool missing or not matching its pin).
- `internal/tlamodels/tlc/tlc.go:194-212`: TLC runs with
  `-XX:+UseParallelGC`, a per-run `java.io.tmpdir` (SANY unpacks the standard
  modules there), `-tool -fp 7 -workers N -cleanup -metadir`.
  `internal/tlamodels/apalache/apalache.go:99-106`: Apalache runs `check`
  with `--out-dir`, `--inv` joined by commas, `--cinit`, `--no-deadlock`.
- `Taskfile.yml`: `model:*` tasks call `go run ./cmd/tlam`; formatting by
  `go tool txtpbfmt`; `proto` and `proto:check` regenerate and compare the Go
  types.
- `.github/workflows/tla-models.yml`: job `runner` on pull requests (tests,
  `proto:check`, `model:fmt:check`, fetch TLC, `model:parse`); job `verify`
  weekly (`cron: "17 3 * * 1"`) and by dispatch with a runner input, timeout
  340 minutes, uploading `results.json`.
- `AGENTS.md`: rivals, findings and witnesses must be violated; a run that
  does not violate is a deviation, never a pass; nothing is skipped, weakened
  or listed; a counterexample lands in a commit of its own before the change
  that answers it; only `--update-packages` rewrites one.
- `docs/decisions/2026/10/`: D-00061 (every data format declared in protobuf;
  `.txtpb` for files people edit, laid out by `txtpbfmt`; protobuf JSON in a
  stable writer-owned layout; presence declared), D-00062 (Go, TLA+ and a
  Taskfile; Kong; no tooling in another language), D-00064 (the full gate
  weekly or by hand), D-00051 (`proposed`: layers switched by constants; TLC
  first, Apalache where unbounded; TLAPS held; PlusCal not used).
- `docs/problem-cards/PC-00011/`: the full gate took about 82 minutes on
  four cores, about 79% of 9,400 check-seconds in the 17 `kernel.L.step.*`
  Apalache runs, which differ only in the conjunct they prove; the runner
  splits the invariant because it "cannot tell apart the violations of
  several `--inv` arguments".
- `docs/open_questions/whether-a-counterexamples-trace-is-kept-or-derived.md`
  (OQ-00032, open): rivals (a) full trace compared byte for byte, (b) full
  trace compared after a canonical form, (c) run record and digest of the
  canonical trace, trace derived on demand, (d) keep nothing; one unrelated
  model change rewrote 25 packages whose states and actions were identical.

### nomos

Edition: `51455e1` (2026-10-30, "Merge master into the portable-contract
branch and refresh TLA+ tools"), working copy
`/Users/kirillabrosimov/Projects/nomos/base`.

- `tla/`: fourteen model directories, each with `manifest.txtpb`, one or
  more modules, one `.cfg` per variant and a `README.md`; `tla/.gitignore`
  ignores `tla2tools.jar`, `states/` and `*_TTrace_*.tla`, and no TTrace file
  is tracked, so traces are derived, never kept.
- `proto/nomos/tla/v1/model_manifest.proto`: `ModelManifest` with `model`,
  `status` (`MODEL_STATUS_ACTIVE`, `MODEL_STATUS_HELD`), `spec_doc`,
  `spec_version_source`, `reviewed_against_spec_version`,
  `contract_profile`, `semantic_contract`, `qualification`, `assumptions`,
  `properties {safety liveness}`, `obligations`, `relations` (`VERIFIES`,
  `ASSUMES`, `SCOPED_BY`, `EXPLORES`, each with `claim_refs`, `subject`,
  `qualification`), `variants` (`config`, `policy`, `ttl`,
  `expected_violation`, `checks`, `notes`, `relations`, `purpose`
  `VERIFICATION` or `TRACE_WITNESS`, `module`, `witness_operator`,
  `scenario`), `references`, `source_dependencies`.
- `tla/skeleton/manifest.txtpb.template`: a held model has
  `semantic_contract: "pending"`, `EXPLORES` relations only and no spec
  version attestation; an active model needs at least one `VERIFIES`.
- `tla/skeleton/CHECKLIST.md`: traps with symptom and fix — `§property` (a
  property no configuration names is not checked; the cause of a false
  record on 2026-09-03), `§deadlock` (deadlock checking on by default and
  undeclared), `§lanes` (an expected violation named in the manifest and
  declared in the configuration), `§configs` (declared configurations equal
  the files on disk), `§translation` (the committed translation regenerates
  byte for byte), `§symmetry` (unsound with liveness), `§size` (a lane over a
  minute on two workers is too big).
- `tla/scripts/check-translations.sh`: a model is PlusCal when its module
  contains `(* --algorithm `; `pcal.trans -nocfg -unixEOL`, then `perl`
  strips trailing whitespace, then `cmp` against the committed file.
- `tla/scripts/run-models.sh`: stages each variant with its
  `source_dependencies` into a scratch directory; workers from
  `NOMOS_TLC_WORKERS` (default 1). `process_hosting/manifest.txtpb:891-894`
  depends on four sibling models' modules.
- `tla/tla2tools.env`: `TLA2TOOLS_VERSION=1.8.0`,
  `TLA2TOOLS_BUILD=2026.10.30.154139`, sha256 `011267fc...7e10cd`.
- `.github/workflows/tla-check.yml`: one job on push and pull request with
  Java 17; translation freshness, active models, expected violations, held
  model integrity; the validator is Python (`validate-models.py`).

### devbox-setup prototype

Edition: `e098863` (2026-10-31). Ideas only; no authority.

- `roles/devbox/files/dot_ai/skills/tla-plus/SKILL.md`: a layout of
  `<Spec>.tla`, `MC<Spec>.tla` + `.cfg`, `Apa<Spec>.tla` (kept out of TLC
  files because SANY cannot resolve the `Apalache` module there),
  `Trace<Spec>.tla`; properties tied to invariant notes by an `evidences`
  anchor on the line above; a table of Apalache constructs that are
  unsupported; "never edit tool output".
- `.../tla-plus/proto/apalache/itf/v1/itf.proto`: a typed target for ITF
  traces, with conformance vectors.
- `roles/devbox/defaults/main/packages.yml:235-254`: tla2tools `v1.8.0`,
  Community Modules `202610131629`, Apalache `v0.62.4`, tlapm `1.6.0-pre`
  (`arm64-darwin`), tracked by the digest GitHub reports, because two of them
  are "rolling pre-releases whose assets upstream re-publishes in place".

### kadmos and go-kdl2

- kadmos `09e0352`, `standards/code-anchors.md`: one comment line
  `ariadne-kadmou[<slug>|<relation>|<reference>]`, relations `implements`,
  `tests`, `evidences`; a descendant may add relations, never redefine them;
  `anchored_by` on the note is exact when present; anchors in other
  repositories are never listed. `standards/cross-instance-references.md`:
  `kadmos://oikos/<path>[#<heading>]` names the referring vault itself;
  another vault is named only as a direct dependency.
- go-kdl2 `e17dbf1`, `AGENTS.md`: Task as entry point, hermetic tooling,
  strict `golangci-lint`, testify `require` as the only failure path, rapid
  properties for invariants, a counterexample lands before its fix, defects
  accumulate only inside a declared window.

## Sources fetched outside (2026-10-31)

- `tlaplus/Examples`, <https://github.com/tlaplus/Examples> and
  <https://raw.githubusercontent.com/tlaplus/Examples/master/manifest-schema.json>:
  one `manifest.json` per directory under `specifications/`; required
  `sources`, `authors`, `tags`, `modules`; each module has `path`,
  `features` (`pluscal`, `action composition`), optional
  `proof {maxRuntimeMinutes}` and `models`; each model has `path` (a
  `.cfg`), `runtime`, `mode` (`exhaustive search`, `generate`, `symbolic`,
  or `simulate {traceCount}`), `result` (`success`, `assumption failure`,
  `deadlock failure`, `safety failure`, `liveness failure`, `unknown`),
  optional `distinctStates`, `totalStates`, `stateDepth`, `workers`.
  Example read: `specifications/ewd998/manifest.json`.
- `tlaplus/Examples` CI, `.github/workflows/CI.yml` and
  `.github/scripts/`: Python scripts `parse_modules.py`,
  `translate_pluscal.py`, `check_small_models.py` (models whose recorded
  runtime is at most 30 s; compares the result class from TLC's exit code
  and the recorded state counts), `smoke_test_large_models.py`, proofs with
  `tlapm --strict`; `linux-setup.sh` fetches tla2tools from the `rolling`
  release, Apalache `latest` with a fallback, Community Modules `latest`,
  tlapm `1.6.0-pre`.
- `tlaplus/tlaplus` releases, GitHub API: `v1.8.0` ("The Clarke release") is
  marked pre-release, its `tla2tools.jar` was updated 2026-10-30T15:45:52Z
  with digest `sha256:011267fc...7e10cd`, the same as the `rolling`
  pre-release; `v1.7.4` (2024-08-05) is the latest non-pre-release and its
  assets carry no digest. <https://github.com/tlaplus/tlaplus/releases>.
- TLC options, `general/docs/current-tools.md` of `tlaplus/tlaplus`:
  `-coverage <minutes>`, `-dump dot,colorize,actionlabels file.dot`,
  `-dumpTrace tla|json file`, `-simulate file=...,num=...,stats=...`.
- `tlaplus/tlaplus` issue #1467
  (<https://github.com/tlaplus/tlaplus/issues/1467>): ITF output for TLC
  closed on 2026-10-13 in favour of a CBOR module in Community Modules first;
  TLC's JSON trace "loses type information".
- `tlaplus/CommunityModules` releases, GitHub API: timestamp tags, latest
  `202610262215`, assets `CommunityModules.jar` and
  `CommunityModules-deps.jar` with digests; the README: put the jar on TLC's
  classpath or use `-DTLA-Library`; most modules have Java overrides.
- Apalache, `docs/src/apalache/running.md`, `config.md`,
  `installation/jvm.md`, `installation/docker.md`, `project/Dependencies.scala`
  and `test/tla/cli-integration-tests.md` of `apalache-mc/apalache`: modes
  `parse`, `typecheck`, `check`, `simulate` (`--max-run`), `test`
  (`apalache-mc test Spec.tla Before Action Assertion`); options `--init`,
  `--next`, `--cinit`, `--inv`, `--length`, `--temporal`, `--max-error`,
  `--view`, `--out-dir`, `--run-dir`, `--profiling`, `--config-file` (strict
  JSON; without it `.apalache.json` in the working directory and
  `~/.tlaplus/apalache.json` are read); module lookup order: working
  directory, the spec's directory, Apalache's `src/tla`, then the standard
  modules of `tla2tools.jar`; a server mode with `server-type` `checker` or
  `explorer` on port 8822; Java 25 recommended, 21 accepted; Z3 from
  `tools.aqua:z3-turnkey:4.14.1`, cvc5 1.3.4 with native jars for
  `linux-aarch_64` and `linux-x86_64`; the published image
  `ghcr.io/apalache-mc/apalache` mounts the spec at `/var/apalache`; a
  violation exits with code 12. Release `v0.62.4` (2026-10-12) publishes a
  `sha256sum.txt`.
- ITF, ADR-015 (<https://apalache-mc.org/docs/adr/015adr-trace.html>, via
  search): `#meta`, `params`, `vars`, `states`, `loop`; values `#bigint`,
  `#set`, `#tup`, `#map`.
- `tlaplus/tlapm` releases, GitHub API: `1.6.0-pre` is a pre-release whose
  only assets are `x86_64-linux-gnu` and `arm64-darwin`, both updated
  2026-10-30; the last full release `202210041448` (TLAPS 1.5.0) has no
  arm64 Linux build either. `DEVELOPING.md`: OCaml via opam, `make opam-deps`,
  `make`, `make release`. `.github/workflows/rolling-prerelease.yml`: matrix
  `ubuntu-latest`, `macos-latest`; the build is retried up to five times
  ("workaround for #88"). `deps/`: `isabelle` (Isabelle2025, sha256 pinned
  per OS), `z3` (Z3 4.8.9 `x64-ubuntu-16.04` only), `zenon`, `ls4`.
- Isabelle2025 distribution
  (<https://isabelle.in.tum.de/website-Isabelle2025/dist/>): includes
  `Isabelle2025_linux_arm.tar.gz`.
- Z3 releases, GitHub API: `z3-5.3.3` publishes `arm64-glibc-2.38` builds.
- Official TLA+ images (web search): none found; the tools are distributed
  as a jar; community images such as `maxdiefenbach/tlaplus` are years old.
  Apalache's own image is the only maintained one.
- GitHub-hosted arm64 runners
  (<https://github.blog/changelog/2025-08-07-arm64-hosted-runners-for-public-repositories-are-now-generally-available/>,
  <https://docs.docker.com/build/ci/github-actions/multi-platform/>): free
  `ubuntu-24.04-arm` runners for public repositories; a multi-platform image
  can be built natively per platform and merged by digest.
- Licences, GitHub API: `tlaplus/tlaplus` MIT, `apalache-mc/apalache`
  Apache-2.0, `tlaplus/tlapm` BSD-2-Clause, `tlaplus/CommunityModules` MIT,
  `tlaplus/Examples` not asserted.

## What the findings settle

- **No official image exists**, so the image is new practice; Apalache's
  image and its `/var/apalache` mount are the only precedent
  ([[D-014-the-image-entrypoint-is-a-small-go-binary]]).
- **A per-directory manifest is common practice** in both `tlaplus/Examples`
  and nomos; apme's single catalogue is the outlier
  ([[D-015-one-text-protobuf-manifest-per-model-directory]]).
- **Configurations on disk are common practice** (Examples, nomos); apme
  renders its 157 from bases
  ([[D-017-a-check-names-a-configuration-file-on-disk]]).
- **Only apme and nomos name the property that must fail**; Examples records
  the class alone ([[D-018-the-expected-outcome-vocabulary]]).
- **Two of the four upstream sources re-publish assets in place**
  ([[D-023-tools-are-pinned-in-one-file-and-mirrored]]).
- **No upstream TLAPS build exists for Linux arm64**
  ([[D-025-tlaps-for-arm64-is-built-from-source]]).

## Evidence gaps

- That Apalache's bundled Z3 runs on `linux/arm64` is not verified.
- That tlapm builds on `linux/arm64` with Isabelle2025's arm archive and an
  arm64 Z3 is not verified.
- The exact list of standard modules inside the pinned `tla2tools.jar` was
  not enumerated in this session; the registry enumerates it from the jar
  ([[product-specification-libraries]]).
- No container image was pulled or run in this session.
