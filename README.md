# daidalos

daidalos is a container image that carries the TLA+ tools at pinned versions
— SANY, the PlusCal translator and TLC, the Community Modules, Apalache, and
TLAPS (`tlapm` with its back ends) on one pinned JDK, and Quint with its Rust
evaluator and the Apalache it expects — and a small program in front of them. That program runs any of the tools on the directory you mount,
and it can also check a whole model directory against a manifest that
declares, for every check, the one outcome the check must report.

The image is built for `linux/amd64` and `linux/arm64` with the same tools in
both. It needs no network at run time.

## Pull

```sh
docker pull ghcr.io/abrosimov/daidalos:0.1.0
```

No account is needed. Every release has its own version tag, which is never
moved: a new tool version or a rebuild is a new version. The release notes of
each version give its digest, so you can also pull it by digest:
`docker pull ghcr.io/abrosimov/daidalos@sha256:<digest>`.

## Running it

Run the image in the directory that holds your modules. The directory is
mounted as the working directory, and every file a tool writes belongs to the
directory's owner, not to root:

```sh
docker run --rm --network none -v "$PWD":/work -w /work ghcr.io/abrosimov/daidalos:0.1.0 <command> <arguments>
```

The examples below shorten this to `daidalos`, as with

```sh
alias daidalos='docker run --rm --network none -v "$PWD":/work -w /work ghcr.io/abrosimov/daidalos:0.1.0'
```

`daidalos --help` lists every command and the exit codes.

### The tools

Each tool runs by name, with your arguments passed to it unchanged:

| Command | Runs | Example |
|---|---|---|
| `sany` | SANY, the TLA+ parser | `daidalos sany Counter.tla` |
| `pcal` | the PlusCal translator, which rewrites the module in place | `daidalos pcal Counter.tla` |
| `tlc` | TLC, exhaustive or simulation | `daidalos tlc -config Counter.cfg Counter.tla` |
| `apalache` | Apalache: `typecheck`, `check`, `simulate` or `test` | `daidalos apalache check --cinit=CInit --inv=MutualExclusion --length=18 ApaCounterMin.tla` |
| `tlapm` | TLAPS, the proof manager | `daidalos tlapm Counter_proof.tla` |
| `quint` | Quint: `typecheck`, `test`, `run`, `verify` or `compile` | `daidalos quint verify --main=counterLock --invariant=MutualExclusion counter.qnt` |

Quint's `verify` and `compile` need an Apalache server; the image starts the
Apalache that Quint expects for the length of the command, on a free loopback
port, and stops it afterwards. Quint checks safety only: `quint verify
--temporal` and Quint's own TLC back end (`--backend tlc`) are refused with 64.
A temporal property of a Quint model is checked by TLC on the module `quint
compile --target tlaplus` generates, committed beside the model; the template
shows how.

The image adds a small, fixed set of defaults to each tool, such as keeping
the tools' scratch files under `.build/` in the working directory; an option
you give yourself always wins over the default. `daidalos tools` lists them.
`JVM_ARGS` sets the heap and options of every Java tool:
`docker run -e JVM_ARGS=-Xmx4g …`.

A tool's run exits with the tool's own status, or with 128 plus the signal
number when a signal ended it.

### The model directory

A model directory holds one `manifest.txtpb`, which lists the model's modules
and configurations and every check with the outcome it must report: a
property that holds, or a named violation that must keep occurring.

| Command | Does | Example |
|---|---|---|
| `template` | copies the template model directory into the working directory, or into the directory given | `daidalos template counter` |
| `validate` | checks the directory against its manifest and prints one line per finding; prints nothing when it finds nothing | `daidalos validate` |
| `list` | lists the declared checks, each with its tool, mode and expected outcome | `daidalos list 'counter.mutex*'` |
| `check` | runs the selected checks and judges each against its declared outcome, printing one line per check with its verdict, how far its result reaches (static, exhaustive, bounded, sampled or proved, with the bound) and the reason, and writing the record of the run to `.build/run-record.json` | `daidalos check '*'` |
| `tools` | reports every pinned tool and library with its version and sha256, the image's version and platform, and the defaults each tool gets; `--json` for protobuf JSON | `daidalos tools --json` |

A check pattern is a check id in which `*` stands for any run of id
characters; quote it so that your shell does not expand it.

## Starting from the template

```sh
mkdir counter && cd counter
daidalos template          # copy the template model, a counter guarded by a lock
daidalos validate          # check the directory against its manifest
daidalos list              # the checks and the outcome each must report
daidalos check '*'         # run every check and judge it
```

The template's `README.md` explains the model, every check and how to change
it. A check that expects a violation keeps its counterexample in
`counterexamples/<check id>.json`, and `check` fails the check when the run's
counterexample differs from the kept one. The kept files are written by the
tool, never by hand: after a change that moves a counterexample on purpose,
run

```sh
daidalos check --update-kept counter.mutex.no-lock
```

and commit the rewritten file. `--update-kept` rewrites only the kept files of
the selected checks whose outcome matched.

## Exit codes

Besides the tools' own statuses, the image uses these codes, which no bundled
tool, the JVM or Docker uses:

| Code | Meaning |
|---|---|
| 64 | usage: no command, or an unknown command or option; nothing ran |
| 65 | pin mismatch: a file the tool needs is missing or not as pinned |
| 66 | run failed: the run could not be prepared, or the tool not started or awaited |
| 67 | invalid manifest: `manifest.txtpb` does not read, or validation reported a finding; nothing ran |
| 68 | copy refused: the target of `template` already holds a file the template would write; nothing was written |
| 69 | judged run failed: a selected check was not judged pass, or a pattern selects no check |

## Licences

daidalos is licensed under the Apache License 2.0 ([LICENSE](LICENSE),
[NOTICE](NOTICE)). The image carries the licence text of every bundled tool
and of each part bundled inside one, under
`/opt/daidalos/licenses/<tool>/[<part>/]`, and this repository's own under
`/opt/daidalos/licenses/daidalos/`:

```sh
docker run --rm --entrypoint find ghcr.io/abrosimov/daidalos:0.1.0 /opt/daidalos/licenses -type f
```

## Pins and the mirror

Every external artefact in the image — each tool, the JDK and the base image —
is named in [`pins.env`](pins.env) by version, the
upstream build and commit it comes from, and its sha256 for each platform. The
build verifies every artefact against its sha256 and stops on a mismatch. The
release notes of each version carry the full table of its pins.

Two of the tools are published upstream as rolling builds whose files are
replaced under the same name. Every pinned artefact is therefore also kept,
byte for byte, in a release of this repository (the mirror URL beside each
pin), and the build reads the mirror whenever upstream does not serve the pinned
bytes, so a released version can be rebuilt after upstream has moved on.

## Rebuilding a version

You need Git, Go (the version in `go.mod`), [Task](https://taskfile.dev) and
Docker with Buildx. Check out the version's tag and build one platform:

```sh
git clone https://github.com/abrosimov/daidalos.git
cd daidalos
git checkout v0.1.0
task image:build PLATFORM=linux/amd64 VERSION=0.1.0 IMAGE=daidalos:0.1.0
```

The build takes the same artefacts from the pins, verified against the same
sha256, and gives the image the same labels: the version, the commit, the
base image's digest and every tool's version (`docker image inspect
daidalos:0.1.0`). `task --list` shows the tests the release runs, among them
`task image:test` and `task smoke`.
