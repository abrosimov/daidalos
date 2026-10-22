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

Every command takes `--dir` (default: current), reads the manifest through
generated types and refuses an undeclared field. Exit status as apme: 1 a
check, parse or tier failed; 2 bad manifest or arguments; 3 a pinned tool
missing or mismatched.

| Command | Runs | Writes |
| --- | --- | --- |
| `validate` | schema, base chain, vocabularies, files declared ⇔ present, constants assigned, `violates` on must-violate checks, one worker on kept kinds | findings; exit 2 |
| `fmt` | the formatter | canonical layout; `--check` exits 1 |
| `convert apme` / `convert nomos` | reads `catalogue.txtpb` + `pins.txtpb` / `manifest.txtpb` + `tla2tools.env` | a manifest and pins in the standard |
| `render` | nothing | one `.cfg` per TLC check |
| `tools fetch` | download, hash, refuse a mismatch leaving nothing | tools by digest under `.daidalos/tools/` |
| `tools upgrade <tool> <version>` | download, hash, read banner or calver | the pin file only |
| `doctor` | the host ([[doctor-checks-the-host-against-the-pins]]) | a report; exit 1 when a needed tool is missing |
| `parse` | SANY per module, private scratch and `java.io.tmpdir` | `PARSE` lines |
| `translate` | `pcal.trans -nocfg -unixEOL` on a copy | `--check`: byte-for-byte comparison, exit 1 if stale; `--write`: the module |
| `typecheck` | `apalache-mc typecheck` | findings |
| `simulate` | TLC `-simulate num=N -depth D` | records; a violation is never `holds` |
| `coverage` | TLC `-coverage 1` | counts per action; zero is a dead action |
| `graph` | TLC `-dump dot` | one `dot` per check |
| `tier cheap` | `validate`, then the five above | records |
| `check [<patterns>]` | selected checks, `--jobs` at a time, on a snapshot; TLC `-tool -fp 7 -workers N -cleanup -metadir`, `-deadlock` only when declared; Apalache `check --init --next --inv --length --cinit --no-deadlock`, all conjuncts of a step at once | records; package comparison under the policy; `--results FILE`; `--update-packages` is the only package writer |
| `trace <id>` | the one check | its canonical trace |
| `prove [<patterns>]` | `tlapm` with the named back ends | records; a failed obligation named |
| `tier full` | `validate`, cheap tier, `check`, `prove`, stale-package and uncovered-construct checks | `N problem(s)` or `verified` |
| `profile [<patterns>]` | checks with timing, Apalache `--profiling`, `--smtprof`, TLC statistics | a profile per check |
| `compare <old> <new>` | two results files (`tlam` or nomos logs via `convert`) | the migration table |

Not commands: writing a model from a template (the devbox skill), fetching a
library by name (the registry), `skip`, `xfail`.

## Evidence

apme `cmd/tlam/*.go`, `tlc.go`, `apalache.go`; nomos `tla/scripts/*.sh`;
devbox `SKILL.md` § 5–6.
