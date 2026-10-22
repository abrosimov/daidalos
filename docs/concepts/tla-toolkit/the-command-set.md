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

Every command takes `--dir` (default: current), runs over every manifest at
or below it, reads each through generated types and refuses an undeclared
field. Exit status: 1 a check,
parse or tier failed; 2 bad manifest or arguments; 3 a pinned tool missing
or mismatched.

| Command | Runs | Writes |
| --- | --- | --- |
| `validate` | the checks of [[layout-and-manifest]] | findings; exit 2 |
| `fmt` | the formatter | canonical layout; `--check` exits 1 |
| `import <format>` | reads a known foreign catalogue or manifest | a manifest and pins in the standard |
| `render` | nothing | one `.cfg` per TLC check, for hand runs |
| `tools fetch` | download, hash, refuse a mismatch leaving nothing | tools by digest under `.daidalos/tools/` |
| `tools upgrade <tool> <version>` | download, hash, read the reported identity | the pin file only |
| `doctor` | the host ([[doctor-checks-the-host-against-the-pins]]) | a report; exit 1 when a needed tool is missing |
| `parse` | SANY per module in a private scratch directory | `PARSE` lines |
| `translate` | `pcal.trans -nocfg -unixEOL` on a copy | `--check`: byte-for-byte comparison, exit 1 if stale; `--write`: the module |
| `typecheck` | `apalache-mc typecheck` | findings |
| `simulate` | TLC `-simulate num=N -depth D` | records; a violation is never `holds` |
| `coverage` | TLC `-coverage 1` | counts per action; zero is a dead action |
| `graph` | TLC `-dump dot` per marked check; SANY's module graph and the declared relations across every manifest below the node | one `dot` per check; one `dot` for the tree |
| `tier cheap` | `validate`, then the five above | records |
| `check [<patterns>]` | selected checks, `--jobs` at a time, on a snapshot of the modules; TLC with a fixed fingerprint seed, `-cleanup`, a private `-metadir`, `-deadlock` only when declared; Apalache `check --init --next --inv --length --cinit --no-deadlock`, all conjuncts of a step in one run | records; package comparison under the policy; `--results FILE`; `--update-packages`, the only package writer |
| `trace <id>` | the one check | its canonical trace |
| `prove [<patterns>]` | `tlapm` with the named back ends | records; a failed obligation named |
| `tier full` | `validate`, the cheap tier, `check`, `prove`, stale-package and uncovered-construct checks | `N problem(s)` or `verified` |
| `profile [<patterns>]` | checks with timing and the tools' profiling options | a profile per check |
| `compare <old> <new>` | two results files, one possibly imported from a foreign runner | the equivalence table ([[adopting-the-tool]]) |

Not commands: writing a model from a template, fetching a library by name,
`skip`, `xfail`.
