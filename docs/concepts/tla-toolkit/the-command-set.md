---
note_id: 20261022215003
created: 2026-10-22
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[tla-toolkit]]"
status: wip
authorship: agent
assistant: claude
source_refs: []
fpf_patterns:
  - "SYSE.31"
---
# The command set

This note settles the commands of daidalos, with what each reads, runs and
writes. The set is a **Proposal**; the tools it drives and the two tiers
are **Agreed** ([[the-tools-inside-are-sany-tlc-pluscal-apalache-tlaps-and-the-community-modules]],
[[a-cheap-tier-per-pull-request-and-a-full-tier-weekly]]). Every command
takes the model directory as `--dir`, the current directory by default
([[the-tool-works-on-a-directory-and-sets-the-standard-for-its-layout]]),
reads the manifest through the generated types, and refuses a manifest with
an undeclared field, as apme's runner does. Exit status is apme's
vocabulary: 1 when a check, a parse or the tier failed; 2 when the manifest
is inconsistent or the arguments are wrong; 3 when a pinned tool is missing
or does not match its digest.

## Files and format

| Command | Reads | Runs | Writes |
| --- | --- | --- | --- |
| `validate` | the manifest, the pin file, the registry, every module and configuration on disk | nothing external | findings to stderr; exit 2 on any. Checks the schema, the base chain, the closed vocabularies, that every declared property, invariant and configuration exists on disk and every file on disk is declared, that every constant of the module closure is assigned, that a check that must be violated names what it violates, that a kept kind runs with one worker |
| `fmt` | the manifest, the pin file, the registry | the text-protobuf formatter | the same files in canonical layout; `--check` exits 1 on a difference |
| `convert apme` / `convert nomos` | `catalogue.txtpb` and `pins.txtpb`; `manifest.txtpb` and `tla2tools.env` | nothing external | a manifest and a pin file in the standard; used once per migration and kept as a fixture test |
| `render` | the manifest | nothing external | one TLC `.cfg` per TLC check, for running TLC by hand; the manifest stays the source |

## Tools and host

| Command | Reads | Runs | Writes |
| --- | --- | --- | --- |
| `tools fetch` | the pin file | downloads to a temporary file, hashes, refuses a mismatch leaving nothing behind | the tools under the directory's cache (`.daidalos/tools/` or the environment's override), each under its digest |
| `tools upgrade <tool> <version>` | the pin file, the upstream release | downloads the new asset, hashes it, reads the banner or calver the tool reports | the pin file with the new version, url, sha256 and banner; nothing else |
| `doctor` | the pin file | the host: Java and its version, each pinned tool present and matching, the TLAPS back ends found, cores and memory | a report; exit 1 if a tool the manifest needs is missing ([[doctor-checks-the-host-against-the-pins]]) |

## The cheap tier

| Command | Reads | Runs | Writes |
| --- | --- | --- | --- |
| `parse` | every module the manifest lists | SANY per module in a private scratch directory with a private `java.io.tmpdir` | `PARSE` lines and a count; exit 1 on a problem |
| `translate` | every module with a PlusCal algorithm | `pcal.trans -nocfg -unixEOL` on a copy | with `--check` (the default in a tier): a byte-for-byte comparison with the committed module, exit 1 on a stale translation; with `--write`: the module in place |
| `typecheck` | every Apalache module | `apalache-mc typecheck` | findings; exit 1 on a type error |
| `simulate` | the checks the manifest marks for simulation | TLC `-simulate num=N -depth D` per check, N and D from the manifest | a run record per check with the outcome under simulation; a violation found is reported as a violation, never as `holds` |
| `coverage` | the checks the manifest marks for coverage | TLC `-coverage 1` | per action the count of times it fired; an action with zero coverage is a dead action, exit 1 |
| `graph` | the checks the manifest marks for graphs | TLC `-dump dot` | one `dot` file per check for the release to publish |
| `tier cheap` | the manifest | the five commands above in order, then `validate` first of all | the tier's run records; exit 1 on any failure |

## The full tier

| Command | Reads | Runs | Writes |
| --- | --- | --- | --- |
| `check [<patterns>]` | the manifest, the pin file; shell wildcards select checks by id | every selected check, `--jobs` at a time, on a snapshot of the modules; TLC with `-tool -fp 7 -workers N -cleanup -metadir` and `-deadlock` only when the check says so; Apalache `check` with `--init --next --inv --length --cinit --no-deadlock` and all conjuncts of an induction step in one run ([[performance-by-design]]) | a run record per check; the comparison with a kept package under the directory's policy; `--results FILE` for CI; `--update-packages` as the only writer of a package ([[counterexamples]]) |
| `trace <id>` | the manifest | the one check | the trace in the canonical form, for any kind |
| `prove [<patterns>]` | the checks whose tool is TLAPS | `tlapm` with the back ends the manifest names | a run record per obligation set; a failed obligation is named |
| `tier full` | the manifest | `validate`, the cheap tier, `check`, `prove`, then the stale-package and uncovered-construct checks apme's `verify` performs | the tier's run records; `N problem(s)` or `verified`; exit 1 on any problem |
| `profile [<patterns>]` | the manifest | the selected checks with timing, Apalache's profiling options where the pinned version gives them, TLC's statistics | a profile per check: wall time, states, depth, and for Apalache the rule profile |
| `compare <old-results> <new-results>` | two results files, one of them possibly from `tlam` or from nomos's logs via `convert` | nothing external | the migration comparison table ([[migration-of-apme-and-nomos]]) |

## What is deliberately not a command

- Writing a model, a configuration or a manifest from a template: the
  devbox skill's job, which an agent performs with the skill; the tool
  only validates the result.
- Fetching the Community Modules or any library by name from the network:
  the registry names where each library comes from, and `tools fetch`
  brings it by pin like any tool.
- A `skip` or `xfail`: there is none
  ([[every-check-declares-the-outcome-it-must-report]]).

## Evidence

- apme `cmd/tlam/main.go`, `cmd/tlam/run.go`, `cmd/tlam/tools.go`,
  `internal/tlamodels/tlc/tlc.go`, `internal/tlamodels/apalache/apalache.go`
  at `32563c1`: the commands `tools`, `parse`, `list`, `coverage`, `check`,
  `trace`, `verify`, `render`, their flags, the command lines built and the
  exit codes.
- nomos `tla/scripts/run-models.sh`, `check-translations.sh`,
  `validate-models.sh`, `setup.sh` at `73ce4f8`: `check`,
  `check-expected-violations`, `translate`, the translation comparison, the
  manifest validation and the tool download.
- devbox-setup `skills/tla-plus/SKILL.md` § 5 and § 6: the TLC flags
  `-simulate num= -depth`, `-coverage 1`, `-dump dot`, `-deadlock`; the
  Apalache commands and output directory.
