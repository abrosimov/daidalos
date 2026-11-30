# WS-00039 — Quint beside the pinned TLA+ tools

The recorded result of a time-boxed spike: does Quint fit daidalos as a
second specification language for safety-only state-machine models, with
native TLA+ kept for liveness under fairness, refinement and TLAPS? Each of
the questions Q1 to Q8 gets a verdict, the run that produced it and what it
implies for daidalos. The concept lists "Quint and other languages" as a
no-go; this spike only gathers facts for a decision record and decides
nothing.

The work stream is
[WS-00039](../../docs/workstreams/2026/11/WS-00039-spike-quint-beside-the-pinned-tla-tools.md).
Only this report is kept in the tree. The scripts `q1.sh` to `q7.sh`, the
outputs `q1.txt` to `q7.txt`, the Quint model, the generated TLA+ and the
trace files it cites are in this directory at commit `3a08f2a`.

## What is here

| Path | What it is |
| --- | --- |
| `quint/counter.qnt` | The algorithm of `template/Counter.tla` written by hand in Quint: a parameterised module `counter`, the instance `counterLock` of `Counter.cfg` and `counterNoLock` of `Counter_nolock.cfg`, two tests, `MutualExclusion`, the deliberately broken `CounterBelowTotal`, and the liveness properties `Termination` and `FairTermination` |
| `generated/counterLock.tla`, `generated/counterNoLock.tla` | The TLA+ `quint compile --target tlaplus` generated from it, as generated |
| `generated/*.cfg` | TLC configurations written by hand for the generated modules: `quint compile` writes none |
| `refinement/` | Q7: the abstract `AbsLock.tla`, written by hand, and the refinement modules over the generated TLA+ |
| `itf/` | Every trace file the routes produced, read by `probe/main.go` |
| `probe/main.go` | Q5: feeds each trace file to daidalos's `traceconv.FromITF` or `traceconv.FromTLCDumpJSON` |
| `bin/setup.sh` | Downloads and digest-checks every tool into `$TOOLS`, outside the repository |
| `bin/offline` | Runs a command in a new network namespace with only loopback, up |
| `bin/compile-tla` | `quint compile --target tlaplus` against an Apalache server it starts first (see Q3) |
| `bin/env.sh` | Sourced by every script; each run happens in a scratch copy under `$TOOLS` |
| `q1.sh` … `q7.sh`, `q1.txt` … `q7.txt` | One script per question and its output as printed |

## How the probes ran

On 2026-11-28, in a cloud container (linux/amd64, Ubuntu 24.04, no Docker),
from the repository root at commit `e0e374f`:

```sh
TOOLS=/some/dir/outside/the/repo bash spikes/ws-00039/bin/setup.sh
for q in q1 q2 q3 q6 q4 q5 q7; do
  TOOLS=/some/dir/outside/the/repo bash spikes/ws-00039/$q.sh > spikes/ws-00039/$q.txt 2>&1
done
```

`setup.sh` is the only step with network access. Every run in `q1.sh` to
`q7.sh` goes through `bin/offline`: `unshare -n` gives the command a fresh
network namespace with no route and no DNS, `python3` brings loopback up (the
container has no `ip`), and the proxy variables are cleared. That is the
network Docker's `--network none` gives daidalos. `q2.txt` shows the
namespace: an empty routing table and `curl: (6) Could not resolve host`.
`q5.sh` alone runs `go tool buf generate` and `go run`, outside the namespace,
because the Go module cache may need the network; it reads the trace files
and starts no tool.

Tools, as `setup.sh` checks them:

| Tool | Version | Bytes |
| --- | --- | --- |
| JDK | Temurin 25.0.5+8 | the `pins.env` digest |
| Apalache | 0.62.4, build `7954daf` | the `pins.env` digest |
| Community Modules | 202610262215 | the `pins.env` digest (not used by any probe) |
| tla2tools.jar | **not the pinned build**: `TLC2 Version 2026.11.28.004411 (rev: 40a7882)`, sha256 `df7cef5d…2469` | see below |
| Quint | 0.35.0 from npm (`@informalsystems/quint`), Node 22.23.5 | npm's integrity check |
| Quint Rust evaluator | v0.8.0, `quint_evaluator-{x86_64,aarch64}-unknown-linux-gnu.tar.gz` | sha256 recorded in `setup.sh` |
| Quint standalone | `quint-linux-{amd64,arm64}` of release v0.35.0 | sha256 recorded in `setup.sh` |

**tla2tools.jar.** `v1.8.0/tla2tools.jar` is a rolling build, and upstream
again serves other bytes than the pin, which was refreshed on 2026-11-27: the
pinned `67f9575c…9928` is no longer served under the moving tag, the CalVer
tag `2026.11.26.020825` and the mirror release `mirror-2026-11-20` both answer
404. Every manual TLC run below therefore used the build of 2026-11-28
(commit `40a7882`). No probe reads a behaviour that build is known to change,
but the TLC results are for that build, not the pinned one.

## Results

| Q | Verdict | In one line |
| --- | --- | --- |
| Q1 | **Works, with caveats** | typecheck, test and the simulator work offline once the Rust evaluator is installed by hand; Quint downloads it through the GitHub API otherwise |
| Q2 | **Works, with caveats** | the pinned Apalache 0.62.4 is exactly the version Quint 0.35.0 asks for; it is found by directory layout under `QUINT_HOME`, or reached as a running server; nothing else touches the network |
| Q3 | **Works, with caveats** | `--backend tlc` exists, but it is Apalache transpiling to TLA+ and the unversioned TLC inside `apalache.jar` running it; `quint compile` plus the pinned TLC by hand works and needs Apalache's two modules on `TLA-Library` |
| Q4 | **Works via TLC only** | weak fairness can be written in Quint and is checked by TLC in both routes with no edit of the generated TLA+; Apalache refuses fairness, and without fairness it reported a liveness property violated by TLC as holding |
| Q5 | **Works, with caveats** | the simulator and Apalache write ADR-015 ITF that daidalos's reader accepts; `--mbt` traces are refused; the TLC backend writes no trace; names differ between the ITF and TLC routes |
| Q6 | **Works, with caveats** | npm package (Node ≥ 18, 79 packages, 44 MB) plus a 2.2 MB Rust evaluator, or a 135 MB standalone binary per platform that needs no Node; both platforms; Apache-2.0 |
| Q7 | **Works, fragile** | a hand-written refinement module over the generated TLA+ is checked by TLC; it depends on generator-chosen names that change with the Quint module and instance names |
| Q8 | **Facts only** | both projects released within the last three weeks; Quint is now under `quint-co`, Apalache under the TLA+ Foundation |

### Q1 — typecheck, test, simulator

**Verdict: works, with caveats.** Verified by running (`q1.sh`, `q1.txt`).

- `quint typecheck counter.qnt`: exit 0 in 0.8 s.
- `quint test --main counterLock`: both tests pass 10 000 samples each,
  exit 0 in 2.5 s.
- `quint run --main counterLock --invariant MutualExclusion --max-steps 30
  --max-samples 10000`: no violation in 10 000 runs, exit 0 in 4.1 s on the
  default Rust evaluator; the same on `--backend typescript` takes 23.1 s.
- A violation (`--invariant CounterBelowTotal`) is printed as the trace from
  `[State 0]` to the violating state, then

  ```
  [violation] Found an issue (20ms at 50 traces/second).
    ❌ CounterBelowTotal
  Use --verbosity=3 to show executions.
  Use --seed=0x13528fd --backend=rust to reproduce.
  error: Invariant violated
  ```

  with exit 1. The no-lock contrast fails `MutualExclusion` the same way. A
  holding run and a violation are told apart by the exit code (0 or 1) and
  the `[ok]` / `[violation]` line; Quint has no separate code for an error of
  its own: a missing evaluator or a crash is also exit 1.
- Variables of an instantiated module are printed and written fully
  qualified: `counterLock::counter::pc`, not `pc`.
- `--out-itf` into a directory that does not exist crashes the CLI with a
  Node stack trace (`Failed to parse data from Rust evaluator: Error: ENOENT`).
- **The Rust evaluator is a download.** `run` and `test` default to
  `--backend rust`, a separate binary `quint_evaluator` v0.8.0 that Quint
  fetches on first use from the release `evaluator/v0.8.0` of `quint-co/quint`,
  looked up through `https://api.github.com/repos/quint-co/quint/releases/tags/evaluator/v0.8.0`
  (`dist/src/rust/binaryManager.js`). In this container that API is blocked,
  so the first attempt failed with `[QNT516] Release v0.8.0 not found: Error:
  Failed to fetch from GitHub: Forbidden`; offline it fails with `TypeError:
  fetch failed` (`q2.txt`). The asset itself downloads directly from
  `github.com/quint-co/quint/releases/download/evaluator/v0.8.0/…`, and
  Quint uses it without any network once it sits at
  `$QUINT_HOME/rust-evaluator-v0.8.0/quint_evaluator`. No variable points at
  another path; `--backend typescript` avoids the binary at about five times
  the time.

For daidalos: the evaluator is a third Quint artefact to pin per platform
(its version is a constant of the Quint release, `QUINT_EVALUATOR_VERSION`),
installed under the image's `QUINT_HOME`. The reader of a simulation outcome
has only the exit code and the text to go by. A manifest would need a Quint
tool with typecheck, test and simulate modes; `test` maps on Quint `run`
definitions named `…Test`, `--match` selects them.

### Q2 — `quint verify` against the pinned Apalache, offline

**Verdict: works, with caveats.** Verified by running (`q2.sh`, `q2.txt`);
the mechanism read in `dist/src/apalache.js` and `dist/src/config.js` of the
installed package.

- **Version.** Quint 0.35.0's `--apalache-version` defaults to `0.62.4`, the
  version `pins.env` pins (the default was raised to 0.62.4 by the Quint
  commit "upgrade to 0.62.4" of 2026-10-12). With the pinned distribution in
  place, `quint verify --main counterLock --invariant MutualExclusion
  --max-steps 18` gives `The outcome is: NoError` and `[ok] No violation found
  (28310ms).`, exit 0 in 29.3 s; the no-lock contrast to 10 steps gives `[violation]
  Found an issue` and `error: found a counterexample`, exit 1.
  Ad hoc (not in a script): Quint 0.35.0 with
  `--apalache-version 0.63.0` and Apalache 0.63.0 (`apalache.tgz`, sha256
  `0d135c7a…4da8`) found the same contrast and ran the TLC backend; the help
  warns that another version "may result in incompatibility".
- **How Quint finds Apalache.** First it tries a running server at
  `--server-endpoint` (default `localhost:8822`) over gRPC. If none answers it
  looks for `$QUINT_HOME/apalache-dist-<version>/apalache/bin/apalache-mc`
  (`QUINT_HOME` defaults to `~/.quint`), and if that is missing it downloads
  `https://github.com/apalache-mc/apalache/releases/download/v<version>/apalache.tgz`
  there. It then starts `apalache-mc server --port=<port>` itself, and stops it
  when it exits. There is no variable or flag naming a distribution
  directory; `QUINT_HOME` plus the layout is the only way.
- **The pinned archive fits.** The asset Quint downloads, `apalache.tgz`
  (sha256 `8ac84884…abb2`), is not the asset `pins.env` names,
  `apalache-0.62.4.tgz` (`b781b53b…2ef4`), but the four files inside are
  byte-identical; only the top directory differs (`apalache/` against
  `apalache-0.62.4/`). A symlink
  `$QUINT_HOME/apalache-dist-0.62.4/apalache -> <pinned Apalache>` is enough.
- **Server mode.** With `apalache-mc server --port=9911` started beforehand
  in the same namespace, `quint verify --server-endpoint localhost:9911`
  used it and found the contrast (exit 1, 5.2 s). It needs loopback, which
  `--network none` keeps.
- **Nothing else reaches out** in any run of `q1.sh` to `q7.sh`: every
  verify, compile and TLC run completes in the namespace. With an empty
  `QUINT_HOME` the only attempts are the two downloads above, each failing
  with `TypeError: fetch failed` and exit 1 (the Apalache one after printing
  `Downloading Apalache distribution 0.62.4... done.`, and leaving an empty
  `apalache-dist-0.62.4/` behind). Apalache prints `Usage statistics is OFF`.
  Asked for a version that is not installed (`--apalache-version 0.63.0`), it
  tries the download and fails the same way.
- Quint's Apalache backend writes `_apalache-out/` into the **working
  directory** (the first run of this spike wrote one into the repository and
  it was removed): with daidalos, the working directory must be the scratch
  directory, or a running server must be used.

For daidalos: `quint verify` fits the offline constraint with
`QUINT_HOME=/opt/daidalos/quint` holding `apalache-dist-<APALACHE_VERSION>/apalache`
as a link to the pinned Apalache and `rust-evaluator-v0.8.0/`. A Quint pin
then constrains the Apalache pin: the Quint release states the Apalache
version it expects, and Renovate moving one without the other breaks the
layout (the directory name carries the version).

### Q3 — Quint to TLC

**Verdict: works, with caveats.** Verified by running (`q3.sh`, `q3.txt`);
the mechanism read in `dist/src/tlc.js`.

Both claims under test are partly right: Quint 0.35.0 has `quint verify
--backend tlc` (added in v0.31.0, 2026-02-27, per its CHANGELOG), and that
backend works by transpiling to TLA+ through Apalache. What it does:

1. starts or connects to the Apalache server (`[TLC] Compiling to TLA+ (via
   Apalache)...`) and has it print the flattened module;
2. writes it with a generated `INIT q_init`, `NEXT q_step`,
   `INVARIANT <name>` / `PROPERTY q_temporalProps` configuration into a fresh
   temporary directory;
3. runs `java -Xmx8G -Xss515m -cp <QUINT_HOME>/apalache-dist-<v>/apalache/lib/apalache.jar
   tlc2.TLC -deadlock -workers auto -metadir <tmp> <module>.tla`, and deletes
   the directory afterwards.

Consequences, all observed:

- The TLC it runs is the copy **bundled inside `apalache.jar`**, not
  `tla2tools.jar`. Its banner carries no build: it prints the time of the run
  (`TLC2 Version 2026.11.28.191055`, then `…191057` for the run two
  seconds later; `q3.txt`).
- `-deadlock` turns TLC's deadlock check off for every run.
- `-workers auto`, an 8 GB heap, no `-fp` or `-seed`: TLC's run is not
  pinned the way `judging/command.go` pins it. `--tlc-config <json>` can set
  `maxHeap`, `stackSize` and `workers`, nothing else.
- Every invariant is checked as one `q_inv`; the violation reads
  `Error: Invariant q_inv is violated.` and Quint's own summary does not name
  the invariant. TLC's exit code (12, 13) becomes Quint's 1.
- `--out-itf` is accepted and ignored: no file is written. The
  `Trace exploration spec path` TLC prints is inside the deleted directory.
- The holding run gives 211 states generated, 136 distinct, depth 19, the
  same numbers as TLC on the native `template/Counter.cfg` (WS-00028, P7).

**The manual route.** `quint compile --target tlaplus --main counterLock
--invariant MutualExclusion --temporal Termination,FairTermination` prints the
module (`generated/counterLock.tla`, 240 lines, 6 633 bytes, for a Quint file of
129 lines holding the parameterised module and both instances). What it looks like:

- every name is prefixed with the module path, `::` turned into `_`:
  `counterLock_counter_pc`, `counterLock_counter_acquire(counterLock_counter_self_123)`;
  bound variables get numeric suffixes (`counterLock_counter_quintTupledLambdaParam302_311`);
- constants become operators with their instance's value
  (`counterLock_counter_Procs == { "p1", "p2" }`): the instance is fixed in the
  module, there is no `CONSTANTS` and no `.cfg` to vary it, and `Procs` are
  strings, not model values;
- every definition carries an Apalache `@type` comment; actions assign with
  Apalache's `:=`; the module `EXTENDS Integers, Sequences, FiniteSets, TLC,
  Apalache, Variants`;
- only what `init`, `step`, the named invariants and temporal properties
  reach is kept (`TypeOK` and `NeverAllDone` are gone), plus `q_init`,
  `q_step`, `q_inv`, `q_temporalProps`; there is no `vars`, no `Spec` and no
  fairness;
- the text is readable, the structure follows the Quint actions one to one.

Running it with the pinned TLC:

- `tla2tools.jar` alone: exit 150, `Cannot find source file for module
  Apalache imported in module counterLock`. Neither `tla2tools.jar` nor
  `CommunityModules-deps.jar` carries `Apalache.tla` or `Variants.tla`; only
  `apalache.jar` does.
- With the two modules extracted from the pinned `apalache.jar` onto
  `-DTLA-Library`: exit 0, `211 states generated, 136 distinct states
  found`; the contrast exits 12 with
  `Error: Invariant counterNoLock_counter_MutualExclusion is violated.`
- The counterexample, in TLC's own form, names Quint's variables and actions
  through the prefix, and functions over strings print as records:

  ```
  State 3: <counterNoLock_counter_acquire("p1") line 96, col 3 to line 106, col 64 of module counterNoLock>
  /\ counterNoLock_counter_pc = [p1 |-> "Read", p2 |-> "Loop"]
  ```

- With daidalos's own TLC arguments (`-tool -dumpTrace json … -workers 1
  -fp 1 -seed 0`) the run behaves the same and writes the dump Q5 reads.

**The compile output is polluted** when Quint starts the Apalache server
itself: the server's log lines (paths, timestamps, random bytes) go to the
same stdout, above the `MODULE` line, so two compiles of the same model are
not byte-identical; SANY ignores text before the module, which hides it.
`--out` does not help: it writes Quint's JSON intermediate form, not the TLA+.
Against a server started beforehand (`bin/compile-tla`), stdout is only the
module and two compiles are byte-identical.

For daidalos: the strategy note's "Quint → TLC natively supported" holds
only as "Quint drives the TLC copy inside Apalache, on TLA+ Apalache
generates". Taking the backend as is would bring an unversioned TLC, no
deadlock check, unpinned workers and seed, no trace file and one exit code,
none of which daidalos's TLC outcome reading accepts. The route that keeps
daidalos's TLC discipline is two steps: `quint compile` (needing the
Apalache server) to a committed `.tla`, then the existing `TOOL_TLC` checks on
it with Apalache's two modules on `TLA-Library` and a `.cfg` written by hand.
That makes the generated module an artefact whose currency must be checked,
as `MODE_TRANSLATION_CURRENT` checks PlusCal's.

### Q4 — liveness under weak fairness

**Verdict: works through TLC only, without hand edits.** Verified by running
(`q4.sh`, `q4.txt`).

The property needs fairness: `Termination = eventually(allDone)` fails when
the system may stutter for ever, and holds when every enabled `step` is
eventually taken. Quint expresses fairness only as a temporal formula,
`weakFair(step, (pc, counter, lock, tmp, done))`, so it is written as the
antecedent of the property:

```quint
temporal FairTermination =
  weakFair(step, (pc, counter, lock, tmp, done)) implies eventually(allDone)
```

The generator turns it into `WF_(<< … >>)(counterLock_counter_step) =>
<>counterLock_counter_allDone`, which SANY and TLC accept; nothing in the
generated TLA+ had to be edited. A `Spec == Init /\ [][Next]_vars /\ WF_vars(Next)`
is never generated: fairness lives in the property, so a `.cfg` uses
`INIT`/`NEXT`/`PROPERTY`.

| Route | `FairTermination` | `Termination` |
| --- | --- | --- |
| `quint verify --backend tlc` | holds, exit 0 | violated, exit 1: `Temporal property q_temporalProps was violated.`, 18 states then `State 19: Stuttering` |
| pinned TLC on `generated/counterLock.tla` | holds, exit 0 (`counterLock_fair_termination.cfg`) | exit 13, `Temporal property counterLock_counter_Termination was violated.`, the same lasso ending in stuttering |
| Apalache via `quint verify` | **refused**: `error: Handling fairness is not supported yet!`, exit 1 | **reported holding**: `The outcome is: NoError`, `[ok] No violation found`, exit 0, after 454 s to 20 steps (7 min 38 s in the first, ad hoc run) |

The Apalache row needs care:

- Before any temporal property, Quint asks on stdin: `WARNING: Apalache has
  experimental support for temporal properties and might give incorrect
  results. … Do you want to proceed with Apalache anyway? (y/N)`. Answered
  `n`, it exits 1 (`Aborted`). **With stdin at end of file it exits 0 having
  checked nothing**, and only the prompt is printed. There is no flag to answer
  it.
- The `NoError` for `Termination` is wrong in TLA+'s semantics: TLC finds the
  violating behaviour, which ends by stuttering in a state where `p2` has not
  finished. Apalache searches for a lasso only among the transitions `step`
  defines, and `step` has no stuttering transition except `terminating`, which
  needs every process done.
- With an explicit stuttering transition (`--step stepOrStutter`), Apalache
  finds the lasso in 6.8 s at length 2 (stutter in the initial state). Its
  ITF carries the loop in auxiliary variables (`__InLoop`, `__saved_*`,
  `__temporal_*`), not in `loop`.

For daidalos: Quint can state liveness under weak fairness and only TLC
checks it, through the compile-then-TLC route of Q3 or the backend. A Quint
liveness check run through Apalache is to be refused, not read: one answer is
an error, another a holding verdict TLC contradicts, and the prompt makes a
silent exit 0 possible. This supports the split the strategy note proposes
(Quint for safety, native TLA+ for liveness), but for a different reason: the
liveness path works, it just goes through TLC on generated TLA+ either way.

### Q5 — trace format

**Verdict: works, with caveats.** Verified by running (`q5.sh`, `q5.txt`):
`probe/main.go` passes every file under `itf/` to daidalos's own readers at
commit `e0e374f`.

| File | Written by | daidalos's reader |
| --- | --- | --- |
| `quint-run-violation.itf.json` | `quint run --out-itf` (Rust evaluator) | accepted, 18 states |
| `quint-run-mbt.itf.json` | `quint run --mbt --out-itf` | **refused**: `"mbt::actionTaken" is listed twice among the variables and parameters` |
| `quint-verify-apalache-violation.itf.json` | `quint verify --out-itf` | accepted, 5 states |
| `apalache-own-violation1.itf.json` | Apalache, in `_apalache-out/` of the same run | accepted, 5 states; the same document as Quint's apart from `#meta.description` |
| `quint-verify-apalache-lasso.itf.json` | `quint verify --temporal --out-itf` (Q4) | accepted, 2 states, `loop_to` unset: the lasso is in `__InLoop`, as in the fixture `fixtures/apalache-property-violated` |
| `counterNoLock_mutex.dump.json` | pinned TLC `-dumpTrace json` on generated TLA+ | accepted by `FromTLCDumpJSON`, 5 states, actions named |
| `counterLock_termination.dump.json` | the same, liveness | accepted, 18 states, `stuttering` true |

- Both Quint's simulator and its verify write ADR-015 ITF
  (`"format": "ITF"`, `format-description` the ADR-015 URL). The verify file
  is Apalache's, passed through (`description: Created by Apalache …`, with
  `varTypes`); the simulator's is Quint's own (`description: Created by
  Quint …`, `source`, `status`, `timestamp`, no `varTypes`). The reader
  takes both.
- With `--mbt`, Quint adds `mbt::actionTaken` and `mbt::nondetPicks` to every
  state and lists each twice in `vars`; the strict reader rightly refuses the
  duplicate. Without `--mbt` no trace names the action taken.
- Names differ by route. The same variable is `counterLock::counter::pc` in
  every ITF and `counterLock_counter_pc` in TLC's output; neither is `pc`.
  Traces of one model from Apalache and from TLC are not comparable without a
  renaming, and an instance module or `--main` change renames everything.
- The TLC backend writes no trace at all (Q3).

For daidalos: no change to the trace protos is needed to read these files.
What a Quint integration needs on top is a rule for names (strip the
`<main>::<module>::` prefix or keep it), and a refusal of `--mbt`, or a
de-duplication, which the strict reader does not do.

### Q6 — footprint

**Verdict: works, with caveats.** Verified by running (`q6.sh`, `q6.txt`),
except where marked.

- **npm package** `@informalsystems/quint` 0.35.0: licence `Apache 2.0`,
  `engines: node >=18`, 79 packages as npm counts them (97 `package.json`
  directories with the nested ones), `node_modules` 44 MB, the
  package itself 6.2 MB. Licences in the tree: MIT, ISC, BSD-3-Clause,
  Apache-2.0, BlueOak-1.0.0 (counts in `q6.txt`). Node 22 as installed in
  this container is 202 MB; the image carries no Node today.
- **Rust evaluator** v0.8.0 (needed by `run` and `test` unless
  `--backend typescript`): 0.98 MB / 0.92 MB archives for x86_64 / aarch64, a
  dynamically linked executable of 2.2 MB / 1.9 MB, highest glibc symbol 2.30
  on both
  (`release-evaluator.yml` builds against glibc 2.31; read, not run).
- **Standalone binaries**: each Quint release carries `quint-linux-amd64`
  (135 MB) and `quint-linux-arm64` (136 MB), produced by `deno compile` of the
  npm package (`.github/upload-binaries.sh`, read); the amd64 one needs
  glibc 2.27 at most. The amd64 binary ran
  offline with no `node` on `PATH`: typecheck, both tests (still through the
  downloaded Rust evaluator) and `verify --backend tlc`. The arm64 binary was
  downloaded and identified as an aarch64 ELF but not run: no arm64 host.
- Apalache and the JDK, which Quint's verify and TLC backend need, are
  already in the image at the pinned versions.

For daidalos: two ways in, each adding a pinned artefact per platform: Node
plus the npm tree (about 250 MB, many packages to pin and licence) or the
standalone binary (135 MB, one file, but a Deno-compiled bundle whose
contents are the npm tree again). Either way the Rust evaluator is a further
pin, and Apalache stays required for `verify` and for every TLA+ compile.

### Q7 — refinement over generated TLA+

**Verdict: works, fragile.** Verified by running (`q7.sh`, `q7.txt`).

`refinement/CounterLockRefinesAbsLock.tla` extends the generated
`counterLock` module unchanged, defines `ConcreteSpec == q_init /\
[][q_step]_cvars` (the generator writes no `Spec` or `vars`) and instantiates
the hand-written `AbsLock` with a refinement mapping (`owner` from the
processes in `Read`/`Write`, `count` from the counter). TLC, `SPECIFICATION
ConcreteSpec`, `PROPERTY AbsSpec`: exit 0 over 136 distinct states. The same
mapping over `counterNoLock` fails, exit 13, `Action property … of module
AbsLock is violated.` after 5 states.

Across regeneration (`q7.txt`):

- compiled without `--invariant`/`--temporal`, the module loses `q_inv`,
  `q_temporalProps` and every definition only they reached (the generated
  `CriticalSection` among them); the mapping names the labels itself and
  still holds;
- with the Quint instance module renamed (`counterLock` → `lockedCounter`)
  every name changes (`lockedCounter_counter_pc`) and the refinement module no
  longer parses: exit 150, `Unknown operator: `counterLock_counter_pc'`;
- with a Quint variable renamed (`lock` → `held`), likewise: exit 150,
  `Unknown operator: `counterLock_counter_lock'`, though the mapping never
  reads the lock except to list it among the variables.

For daidalos: a TLA+ refinement over a Quint model is possible but binds a
hand-written module to generator-chosen names (`<main>_<module>_<name>`,
`q_init`, `q_step`), to the set of definitions the compile flags keep, and to
Apalache's printer. Any rename in Quint breaks it at parse time, which is at
least loud. A refinement worth keeping is easier to keep in native TLA+.

### Q8 — maintenance status

Read from the projects' git repositories (anonymous blobless clones of
`github.com/quint-co/quint` and `github.com/apalache-mc/apalache`, 2026-11-28)
and their READMEs and CHANGELOG at the HEADs named. Not run. The GitHub API
could not be used from this session for either repository.

| | Quint | Apalache |
| --- | --- | --- |
| Repository | `quint-co/quint` (the npm package names it; `informalsystems/quint` answers with the same HEAD) | `apalache-mc/apalache` |
| npm / release name | `@informalsystems/quint` | release assets on GitHub |
| HEAD | `42c827c`, 2026-11-27 | `78b8e72`, 2026-11-18 |
| Latest releases (tag dates) | v0.35.0 2026-11-27, v0.34.0 2026-11-22, v0.33.1 2026-10-28, v0.33.0 2026-09-28, v0.32.0 2026-03-31; evaluator/v0.8.0 2026-11-22 | v0.63.0 2026-11-10 (newer than the pin), v0.62.4 2026-10-12, v0.62.3 2026-10-01, v0.62.0 2026-08-18 |
| Commits on the default branch since 2026-05-28 | 176 (163 since 2026-08-28) | 262 (67 since 2026-08-28) |
| Main authors since 2026-05-28 | Gabriela Moreira (about 130 of 176), then about ten others | Igor Konnov (about 220 of 262, under three identities), then a handful of others |
| Who maintains it | the README and the package point to `quint-co`; the npm scope and the VS Code extension still carry Informal Systems' names | README: "Apalache has moved to TLA+ Foundation, under the Linux Foundation"; Informal Systems funded it 2020–2024 |
| Licence | Apache-2.0 | Apache-2.0 |

Both are active, and each is carried mainly by one person. Quint moves fast:
three releases in the last two months, the TLC backend new in 2026, and a
Veil (Lean) backend in v0.34.0/v0.35.0.

## What the results change

None of this is a decision; these are the facts a decision record on Quint
would rest on.

- **The TLC route is compile-then-TLC, not a Quint backend.** If Quint is
  admitted, the checks daidalos can read with its existing outcome and trace
  readers are `quint compile` to a committed `.tla` (generated against a
  started Apalache server) and `TOOL_TLC` on it with Apalache's `Apalache.tla`
  and `Variants.tla` on `TLA-Library`, plus Quint's own typecheck, test and
  simulate, and `quint verify` on Apalache for bounded safety. Quint's
  `--backend tlc` does not fit (Q3).
- **A Quint pin brings three to four artefacts and couples two pins**: the
  npm tree or the standalone binary, the Rust evaluator per platform, and an
  Apalache version Quint states; the `QUINT_HOME` layout carries that
  version. Offline works, by layout, with nothing else reaching the network
  (Q1, Q2, Q6).
- **Liveness under fairness from Quint works only through TLC**; Apalache
  refuses fairness and, without it, gave a false holding verdict. A Quint
  temporal check on Apalache would have to be refused by the manifest reader,
  and the stdin prompt makes an unattended exit 0 possible (Q4).
- **Traces read as they are**, with two gaps: qualified and route-dependent
  names, and `--mbt` output the strict reader refuses (Q5).
- **The pinned tla2tools build is again not served upstream** (`df7cef5d…`
  served on 2026-11-28 against the `67f9575c…` pinned on 2026-11-27), and the
  mirror release still does not exist. This is outside the spike's question
  but blocks a reproducible image build as pinned.
