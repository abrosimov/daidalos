---
note_id: "20261031180000002"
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
  - "tlaplus/tlaplus master 090e85c: tlc2/output/EC.java, tlc2/output/MP.java, tla2sany/drivers/SANY.java, SanyExitCode.java, pcal/trans.java, .github/workflows/main.yml, general/docs/current-tools.md (fetched 2026-10-31)"
  - "apalache-mc/apalache main: ExitCodes.scala, docs/src/apalache/running.md, src/universal/bin/apalache-mc, project/Dependencies.scala, CHANGES.md (fetched 2026-10-31)"
  - "tlaplus/tlapm main: deps/z3/Makefile, deps/isabelle/dune.mk, rolling-prerelease.yml, issue #287; proofs.tlapl.us Advanced options (fetched 2026-10-31)"
  - "abrosimov/apme master 8f3a049: internal/tlamodels/"
  - "abrosimov/nomos 51455e1: tla/scripts/, scripts/hosting_vectors.py"
fpf_patterns: []
---
# Domain analysis — what each verifier reports

This facet of [[domain-analysis]] records, per bundled verifier, the exit
codes and messages that the expected-outcome discipline
([[D-008-every-check-declares-its-expected-outcome]]) has to read, and what
each finding means for judging, for pass-through and for the entrypoint. It
is the evidence behind
[[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]],
[[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]] and
[[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]]. All of it is
read from source or documentation; nothing was executed, so a fixture per
outcome from the pinned builds is still owed (open challenge 2 of the main
note).

## TLC

**Exit codes** (`EC.ExitStatus`, master): 0 success; 10 assumption
violation; 11 deadlock; 12 safety; 13 liveness; 14 assertion; 75, 76, 77
evaluation failures of the specification, of safety and of liveness; 150
specification parse error; 151 configuration error; 152 state space too
large; 153 system error; 255 anything else.

**Mapping from message to code** (`errorConstantToExitStatus`, master):

| What happened | Message (MP.java) | Exit |
|---|---|---|
| state invariant violated | `Invariant X is violated.` (or `... by the initial state`) | 12 |
| action property violated | `Action property X is violated.` | 13 |
| temporal property violated | `Temporal property X was violated.`; several at once: `Temporal properties X and Y were violated.` | 13 |
| property violated in the initial state | `Property X is violated by the initial state` | 13 |
| deadlock | `Deadlock reached.` | 11 |
| `ASSUME` false | `Assumption X is false.` | 10 |
| postcondition false; `_POSSIBLE` predicate never witnessed | `Postcondition X at L is false.`; `The _POSSIBLE predicate X at L was never witnessed.` | 10 |
| `Assert` false (PlusCal `assert`) | `The first argument of Assert evaluated to FALSE; ...` | 14 |
| mixed-type comparison and other evaluation errors | various | 75–77 |

What follows:

- **The exit code alone does not give the class.** 13 covers action and
  temporal properties; 10 covers assumptions, postconditions and
  `_POSSIBLE`. The class is the pair of exit code and message.
- **Temporal properties are named only in the 1.8.0 line.** apme's fixture
  from TLC 2.19 (release 1.7.4) prints `Temporal properties were violated.`
  with no name (`internal/tlamodels/tlc/testdata/tool_temporal.log:35-36`),
  and apme's `Judge` checks the violated name only for invariants
  (`internal/tlamodels/check/outcome.go`). nomos, on the 1.8.0 build, greps
  `Temporal property X was violated.` (`tla/scripts/run-models.sh`).
- **apme's class for action properties may change at migration.** apme's
  runner reads `Action property X is violated` as an invariant-class result
  (`tlc.go`, message 2112 and exit 12); on master the code is 13. Whether
  1.7.4 used 12 was not verified.
- **Assertion failures have no value in D-018's vocabulary**, although
  PlusCal's `assert` is first-class under
  [[D-005-pluscal-is-first-class]].
- **Implicit output.** Without `-metadir`, TLC stores `states/` in the
  directory containing the specification (current-tools.md). On a violation
  the 1.8.0 build writes `<Spec>_TTrace_<n>.tla` and `.bin` beside the
  module: the nomos working copy holds dozens of them, ignored by
  `tla/.gitignore`; nomos's own exporter passes `-noGenerateSpecTE` to
  avoid them.
- **Reproducibility.** apme runs `-workers 1 -fp 7 -cleanup -metadir` with a
  per-run `java.io.tmpdir` (`tlc.go:194-212`); nomos's vector export runs
  `-workers 1 -fp 0 -seed 1`. One worker is TLC's default.

## SANY

`SANYmain` exits with `SanyExitCode`: 0 OK; 2 syntax failure; 4 semantic or
level-checking failure; −1 (255) other errors. The parse method returns OK
"regardless of errors" unless `-error-codes` is given. **A pass-through parse
that fails therefore exits 0**, and REQ-00002's second acceptance row cannot
hold without that flag.

## The PlusCal translator

`pcal.trans` (master) renames the module to `<Spec>.old` before writing the
translation unless `-noold` is given; writes or overwrites `<Spec>.cfg`
unless `-nocfg` is given; `-unixEOL` forces Unix line ends. Its statuses are
0 and −1. nomos runs `-nocfg -unixEOL` and then strips trailing whitespace
with `perl` (`tla/scripts/check-translations.sh`); two `.old` files sit
untracked in its working copy (`idempotent_receiver/`, `outbox_pipeline/`).
The translator's source writes a checksum template into the `BEGIN
TRANSLATION` line; nomos's committed translations carry none, so when it
does so was not established.

What follows: pass-through without `-nocfg` overwrites the configuration a
check names; without `-noold` it leaves a file in the model directory. A
staleness check can normalise both sides of the comparison instead of
rewriting the translator's output.

## Apalache

**Exit codes** (`ExitCodes.scala`, main): 0 no error; 12 a counterexample of
any kind ("we do not distinguish between different kinds of
counterexamples"); 75 evaluation failure; 120 typecheck error; 150 parse
error; 255 other errors.

- **Deadlock, invariant, temporal property and a failed `test` assertion all
  exit 12.** apme's constant `ExitDeadlock = 13` (`apalache.go`) matches no
  current code; apme always passes `--no-deadlock`, so it never mattered.
  The class must come from the report.
- **The violated invariant is numbered, not named.** The report reads
  `State N: state invariant K violated.`; action and trace invariants are
  counted separately (Apalache tutorial, via search). apme names the
  invariant only when one is listed (`InvariantName` in `apalache.go`), and
  PC-00011 records that the runner splits the kernel's invariant into 17
  runs because it "cannot tell apart the violations of several `--inv`
  arguments".
- **Deadlock checking.** "`--no-deadlock` disables deadlock-checking, when
  `--discard-disabled=false` is on. When `--discard-disabled=true`, deadlocks
  are found in any case" (running.md). Whether apme's flag has effect under
  the default was not checked.
- **Configuration and output.** Without `--config-file`, `.apalache.json` in
  the working directory and `~/.tlaplus/apalache.json` are read; the default
  output directory is `_apalache-out` in the working directory (running.md).
- **Module lookup is fixed**: working directory, the main file's directory,
  Apalache's own library, the standard modules of `tla2tools.jar`
  (running.md). `TLA_PATH` was dropped in 0.23.0; Community Modules are
  supported by rewiring selected modules (CHANGES.md, 0.22.3 and 0.23.0).
- **Launcher.** `bin/apalache-mc` is a bash script: it adds `-Xmx4096m`
  when `JVM_ARGS` sets no heap, sets GC and compatibility flags and
  `java.io.tmpdir`, then `exec java ... -jar apalache.jar`.
- **Z3 on linux/arm64.** Apalache depends on `tools.aqua:z3-turnkey:4.14.1`
  (Dependencies.scala). The z3-turnkey README's table marks Linux AARCH64
  unsupported; Apalache's CHANGES.md at 0.47.3 says "Upgrade Z3 to 4.13.4
  (restores linux/arm64 support)". The evidence conflicts; only a run on
  arm64 settles it. Apalache also ships cvc5 1.3.4 with `linux-aarch_64`
  natives, "experimental" since 0.58.0, which would change the solver.

## TLAPS (tlapm)

- **Exit status.** "By default `tlapm` exits 0 on a completed run. Under
  `--strict` it exits with the most severe condition": 10 a proof obligation
  failed; 11 incomplete proof (missing or omitted steps); 12 an explicit
  target selected no obligation; 3 internal error, reported regardless
  (proofs.tlapl.us, Advanced options). Issue #287 ("tlapm exits 0 when proof
  obligations fail") was closed on 2026-10-17; the pinned build is of
  2026-10-30, so `--strict` is probably in it — inference, to be checked at
  image build.
- **Implicit output.** Fingerprints and back-end files live under
  `.tlacache/<Module>.tlaps/` (issue reports, via search); no option to move
  it was found.
- **Back ends on arm64.** `deps/z3/Makefile` downloads Z3 4.8.9 for
  `x64-ubuntu-16.04`, `x64-osx-10.14.6` and `x86-win` only, with no sha256;
  the macOS archive is x64 even though the release workflow builds on
  `macos-latest`, so the published `arm64-darwin` archive presumably runs its
  Z3 under Rosetta (inference). `deps/isabelle/dune.mk` pins Isabelle2025 for
  Linux, macOS and Cygwin with no Linux arm case, and strips it to Poly/ML
  and the Pure and TLA+ heaps. The release workflow retries the build up to
  five times ("Workaround for #88") and deletes and re-uploads its assets.
- **Isabelle needs bash and a home.** Isabelle's settings are bash scripts
  and `ISABELLE_HOME_USER` defaults to `$USER_HOME/.isabelle/<identifier>`
  (Isabelle System Manual). A container user with no writable home cannot
  run it.
- **Z3 versions.** Z3's newest releases are `z3-5.3.3` (2026-10-29) with
  `arm64-glibc-2.38` builds. Using it on arm64 while amd64 runs upstream's
  4.8.9 changes the SMT back end between platforms.

## The container

- **PID 1.** A process that is PID 1 in its namespace receives no default
  action for signals it does not handle, and it inherits orphaned
  descendants. The JVM installs handlers for SIGTERM, SIGINT and SIGHUP;
  tlapm's handling of these was not checked, and tlapm starts back-end
  processes (Zenon, Isabelle, Z3, LS4).
- **Ownership.** On a Linux host, files a container writes to a bind mount
  carry the container user's uid. Docker Desktop on macOS maps them to the
  host user whatever the container uid (Docker documentation on file
  sharing, and third-party reports via search), so a defect here appears
  first on Linux CI.
- **Exit codes in use.** The union of tool codes is 0, 2, 3, 4, 10–14,
  75–77, 120, 150–153, 255, and the JVM launcher exits 1 on an uncaught
  exception or a missing main class. Docker uses 125–127 and reports
  128+N for a process killed by signal N (137, 143). apme's runner uses 1,
  2 and 3 (`cmd/tlam/main.go`), each of which a bundled tool also uses.

## Evidence

- `tlaplus/tlaplus` at master `090e85c` (2026-10-30, "Reject models that
  define more than 32768 model values."), fetched 2026-10-31:
  `tlatools/org.lamport.tlatools/src/tlc2/output/EC.java`, `MP.java`,
  `src/tla2sany/drivers/SANY.java`, `SanyExitCode.java`,
  `src/pcal/trans.java`, `general/docs/current-tools.md`.
- `apalache-mc/apalache` main, fetched 2026-10-31:
  `mod-infra/src/main/scala/at/forsyte/apalache/infra/ExitCodes.scala`,
  `docs/src/apalache/running.md`, `src/universal/bin/apalache-mc`,
  `project/Dependencies.scala`, `CHANGES.md` (newest entry 0.62.4,
  2026-10-12). Tutorial output format:
  <https://apalache-mc.org/docs/tutorials/entry-tutorial.html>, via search.
- `tudo-aqua/z3-turnkey` README, <https://github.com/tudo-aqua/z3-turnkey>,
  fetched 2026-10-31.
- `tlaplus/tlapm` main, fetched 2026-10-31: `deps/z3/Makefile`,
  `deps/isabelle/dune.mk`, `.github/workflows/rolling-prerelease.yml`;
  <https://github.com/tlaplus/tlapm/issues/287>;
  <https://proofs.tlapl.us/doc/web/content/Documentation/Tutorial/Advanced_options.html>.
- Z3 releases, GitHub API `repos/Z3Prover/z3/releases`, fetched 2026-10-31.
- Isabelle System Manual, <https://isabelle.in.tum.de/doc/system.pdf>, via
  search, 2026-10-31.
- Docker file sharing:
  <https://docs.docker.com/desktop/setup/install/mac-permission-requirements/>
  and <https://github.com/docker/for-mac/issues/6243>, via search,
  2026-10-31.
- apme `8f3a049`: `internal/tlamodels/tlc/tlc.go`,
  `internal/tlamodels/tlc/testdata/tool_temporal.log`,
  `internal/tlamodels/apalache/apalache.go`,
  `internal/tlamodels/check/outcome.go`, `cmd/tlam/main.go`,
  `docs/problem-cards/PC-00011/`.
- nomos `51455e1`: `tla/scripts/run-models.sh`,
  `tla/scripts/check-translations.sh`, `scripts/hosting_vectors.py:504-554`,
  working-copy listing of `tla/` on 2026-10-31.
