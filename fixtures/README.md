# Fixtures captured from the pinned builds

Each directory here is one fixture: a small model and what the pinned tools
in the image printed, exited with and wrote when they ran it. They are the
inputs the outcome readers of the judge are tested against, and they are
rerun on every pin change, because a tool release that changes a message the
readers parse would otherwise flip judged outcomes silently (risk R2 of the
domain analysis). [index.md](index.md) lists every fixture and run, and the comparison of every message the verifier-behaviour
note quotes from source with what the pinned build printed.

## Layout

| Path | What it is |
|---|---|
| `<fixture>/fixture.json` | what the fixture shows (suite, tool, mode, observed class, violated properties, purpose) and its runs: arguments, deadline, expected exit status, key report lines |
| `<fixture>/*.tla`, `*.cfg` | the model; every top-level file except `fixture.json` is copied into each run's working directory |
| `<fixture>/captured/<run>/stdout.txt`, `stderr.txt` | the tool's two streams, byte for byte |
| `<fixture>/captured/<run>/run.json` | the full `docker` command, image id, start time, wall time, exit status, whether the deadline stopped it, inputs the tool changed or removed, and every file the run left in its working directory with size and sha256 |
| `<fixture>/captured/<run>/files/` | the files the run created or changed: TLC's `-dumpTrace json` output and `*_TTrace_*` files, Apalache's out-dir (`detailed.log`, `run.txt`, `violation*.tla`, `*.itf.json`, `*.json`, `MCviolation*.out`, `log0.smt`), a rewritten module |
| `comparison.json` | one row per message or exit code the note quotes, its status and the evidence in the captures |
| `image.json` | every image a capture came from: its name, id and platform, the commit its revision label names, and its tools report |
| `tools-<id>.json` | `tools --json` of one image of `image.json`, named by the first 12 hex digits of its id |
| `index.md` | written by the capture program; never edited by hand. For each image it lists the fixtures captured from it and every tool of its tools report whose version or sha256 differs from `../pins.env` for the platform, so a capture from an image built from other pins says so |
| `capture/` | the capture program |

The scratch a run leaves under `.build/home/`, `.build/tmp/`,
`.build/states/`, `states/` and `.tlacache/` is listed in `run.json` but not
copied; Apalache's per-run directory `<out-dir>/<Module>.tla/<timestamp>/` is
flattened to `apalache-out/` (or `_apalache-out/` for the raw run), and the
leading `.build/` is dropped, so a file keeps its name from one capture to
the next. The captured outputs are never edited.

## Suites and classes

- `vocabulary`: one fixture per pair of a tool and an outcome of D-028's
  vocabulary that one of the tool's modes can report.
- `outside`: the outcomes outside it, per tool: parse, semantic and
  configuration errors, evaluation failures, postconditions, `_POSSIBLE`,
  proofs that fail or are incomplete, timeouts, a report its exit status
  contradicts.

`class` is the observed class a reader must produce from the capture: a
value of the vocabulary, `UNREAD` where the exit status and the report
disagree, `ERROR` for an outcome outside the vocabulary, or `TIMED_OUT` for a
run stopped at its deadline (the glossary's `e.timedOut`). The class and the
violated properties belong to the fixture, so every run of a fixture shows
the same outcome; a run that shows another is its own fixture.

A run with an `entrypoint` is *raw*: the image's entrypoint is replaced by the
tool itself, so the tool runs without the injected defaults (`-error-codes`,
`-nocfg`, `-noold`, `-metadir`, `-noGenerateSpecTE`, `--config-file`,
`--out-dir`, `--strict`). Raw runs exist only to confirm what the note says a
tool does without those defaults; they are not pass-through captures.

## Capturing

Run from the repository root, with Docker running and the image built:

```sh
task image:build
go run ./fixtures/capture run
```

`run` writes the image's tools report and adds the image to `image.json`, or
replaces its entry there, then, for every fixture in name
order and every run in order, copies the fixture's model files into a new
temporary directory, runs

```sh
docker run --rm --name <unique> --platform linux/amd64 --network none -v <copy>:/work -w /work [--entrypoint <tool>] daidalos:dev <arguments>
```

records both streams, the exit status and the wall time, stops the container
with `docker stop --time 10` when the run's `timeout_seconds` passes, copies
what the run wrote, and replaces the fixture's `captured/` directory. It then
writes `index.md`. `go run ./fixtures/capture run <fixture> ...` captures only
the fixtures named; `go run ./fixtures/capture index` rewrites the index from
the captures present. Flags: `-image`, `-platform`, `-root` (default
`fixtures`) and `-work-root` (default the system temporary directory, which
Docker Desktop must be able to mount).

Both commands exit 1 after writing the index when anything does not hold: a
run captured from an image `image.json` does not list, an image it lists that
no run is captured from, an exit status other
than `fixture.json` expects, a key line missing, a deadline that did not stop
the run, or a piece of the comparison's evidence not found in its capture.
The index lists each such problem.

## On a pin change

1. Build the image with the new pins and run `go run ./fixtures/capture run`.
2. Every problem the index lists is a difference between the old build and
   the new one. Read the new capture; if the tool now reports differently,
   that is a finding for the outcome readers and for the decision that reads
   outcomes (D-028), not something to edit away. Update the fixture's
   expected exit and key lines, and the comparison's rows and evidence, only
   to what the new capture shows.
3. Commit the fixtures, the captures, the tools report, `image.json` and the
   index together. A fixture whose captures did not change keeps the image it
   was captured from; remove an image from `image.json`, with its tools
   report, once no capture comes from it.

## Adding a fixture

Create `fixtures/<id>/` with the model files and a `fixture.json` (the
capture program refuses unknown keys and a mode the tool does not have),
then run
`go run ./fixtures/capture run <id>`. A model several fixtures share lives
once under `fixtures/models/` (or is the template's own file) and is named in
`fixture.json` under `models`, as a path from the repository root; the run
copies it beside the fixture's own files under its base name. Take each key
line from the capture,
never from the documentation.

Wall times are those of `linux/amd64` under Docker Desktop's emulation on an
arm64 Mac; they are recorded, not checked.
