# WS-00028 — the libraries and tools under the model directory layout

The recorded result of the spike WS-00028: one yes-or-no answer to each of
the probes P1 to P7, with the program or script that produced it and its
output, kept beside this file. The probes are not tests; the later streams'
tests cover the behaviour they rely on.

## How the probes ran

- P1 to P3: `probe/main.go` (build tag `ignore`), run on 2026-11-27 from the
  repository root at commit `7572546` with
  `go get github.com/tailscale/hujson@v0.0.0-20260727124030-b80ff77dac4f`
  and `go run spikes/ws-00028/probe/main.go`, against the generated
  `daidalos.model.v0` of that commit and `google.golang.org/protobuf`
  `v1.36.13-0.20261016172727-e9ee2a76ab8e` (the version `go.mod` pins).
  `go.mod` and `go.sum` were restored afterwards. Output: `probe/output.txt`.
- P4 to P7: `image/p4.sh` to `image/p7.sh`, run on 2026-11-27 inside an
  image built for `linux/amd64` from the `Dockerfile` of commit `7572546`
  (`sha256:878d5159…e2a7`), on a copy of the template laid out by hand as
  `tla/Counter/` (its `.tla` and `.cfg` files; no manifest) for P4, P5 and
  P7, and on the modules under `image/p6/tla/` for P6, each mounted at
  `/work` as the comment at the top of each script shows. Outputs:
  `image/p4.out` to `image/p7.out`.

### Where the probe image differs from today's `master`

The image of `master` could not be built as pinned, and the probe image
differs from it in two pins:

- No release of `abrosimov/daidalos` exists (`list_releases` returned none
  on 2026-11-27), so the mirror URLs of `pins.env` (`mirror-2026-11-20`)
  answer 404, and upstream no longer serves the pinned bytes of the two
  rolling builds: `tla2tools.jar` of `v1.8.0` now has sha256
  `67f9575c…9928` (manifest `X-Git-Revision 1138302`, built
  2026-11-26T02:08:25Z) against the pinned `fdffef24…6713`, and
  `tlapm-1.6.0-pre-x86_64-linux-gnu.tar.gz` has `334536e1…dd56` against the
  pinned `d9c06a04…c1f0`. `supply install` refused both, as it must.
- The probe image was therefore built with `--build-context pins=<dir>` and
  a copy of `pins.env` in which only those two sha256 values were replaced
  by the bytes upstream served on 2026-11-27. Every other pin was verified
  as pinned. The image's labels and `daidalos tools` still name the
  pinned builds, which the replaced bytes are not.
- The base and Go images were pulled from `mirror.gcr.io` by the pinned
  digests, since Docker Hub answered 429; the bytes are the pinned ones.

None of the probes reads a behaviour that the newer TLC or tlapm build is
known to change, but P4, P6 and P7 should be read as answers for these two
builds, not for the pinned ones.

## Results

| Probe | Answer | What was observed |
| --- | --- | --- |
| P1 | **Yes.** | `hujson.Format` keeps every comment of the sample: at the top of the file, at the end of a line, directly above a `checks` element, before a closing brace, and a block comment before an element. Formatting the formatted text again gives the same bytes. A comment directly above an element of the array is that element's `BeforeExtra` (`"\n\t\t// ariadne-kadmou[…]\n\t\t"`), so an anchor above a check is attributable to that check; a comment before the closing `]` is the array's `AfterExtra`. |
| P2 | **Yes.** | `hujson.Standardize` gives text of the same length with every newline at the same offset. The protobuf JSON reader reports positions as `(line L:C)` (`proto: (line 10:18): invalid value for bool field dumpDot: "yes"`), which is the line and column in the author's file (offset 336, line 10, column 18). A JWCC syntax error is reported by hujson as `hujson: line 5, column 24: …`. |
| P3 | **Yes, with three gaps.** | The reader accepts the lowerCamelCase key of every field tried (`dumpDot`, `deadlockReason`, `sourceDependencies`). It **also accepts the snake_case field name** (`dump_dot`, `deadlock_reason`, `source_dependencies`), and both spellings in one object are a `duplicate field` error. With unknown fields discarded it **drops an unknown enum name without an error** (`"status":"MODEL_STATUS_NOPE"` reads as an unset status). With unknown fields refused it **accepts an enum value given as a number, even one no value has** (`"status":7` reads as status 7), and it **accepts `null` for a scalar or a message** as if the key were absent. A duplicate key and both members of a `oneof` are refused with a position. |
| P4 | **Yes.** | With the repository root mounted, the unit `tla/Counter/`, the snapshot at `tla/Counter/.daidalos/snapshot/tla/Counter/` and every home, temporary, state and output directory under `tla/Counter/.daidalos/`, SANY parses (exit 0), the PlusCal translator reproduces the committed translation, TLC holds on `Counter.cfg` (exit 0) and finds the contrast on `Counter_nolock.cfg` (exit 12), Apalache's `typecheck`, `check` and `test` pass (exit 0), and tlapm proves all 35 obligations. Nothing is written outside `.daidalos/`. **tlapm's cache** is `.tlacache` in its working directory, here the snapshot's copy of the unit; `--cache-dir <dir>` or the variable `TLAPM_CACHE_DIR` moves it, and with `--cache-dir tla/Counter/.daidalos/tlacache` the snapshot is left untouched. |
| P5 | **No.** | Apalache 0.62.4 does not read `<Module>.cfg` by itself. With `ApaCounterMin.cfg` beside the module naming the invariant `NeverStarts == FALSE`, `check` without `--config` exits 0 and its configuration pass sets only `Init` and `Next`; the same run with `--config=ApaCounterMin.cfg` reports "found INVARIANTS: NeverStarts" and exits 12 at state 0. The naming rule may put `Counter.cfg` beside `Counter.tla` without an Apalache check of that module taking it. |
| P6 | **No, as stated.** | TLC accepts a module with no variables, but a specification `Init /\ [][Next]_<<>>` with `Init == TRUE` reports "No error has been found" over **0 states generated, 0 distinct** — a holding result about nothing. With `INIT Init` and `NEXT Next` and both defined as `TRUE`, TLC exits 151: "The initial predicate Init cannot be a constant." A module with one variable, `Init == x = 0`, `Next == UNCHANGED x` and `SPECIFICATION Spec`, holds over 1 distinct state with no deadlock reported (exit 0). |
| P7 | **Yes.** | With the repository mounted read-only and the repository root as the working directory, `daidalos sany tla/Counter/Counter.tla` exits 0 and `daidalos tlc -config tla/Counter/Counter.cfg tla/Counter/Counter.tla` holds (211 states generated, 136 distinct), as it does from the unit directory; no scratch directory is left in `/tmp` and the mount is unchanged. |

## What the results change

- P3 changes the reading rule of WS-00030: the reader cannot rely on the
  protobuf JSON reader to refuse a number or a `null` where the schema
  names an enum or a value, nor on discarding unknown fields to keep an
  unknown enum name an error. Proposed as D-074.
- P6 changes the module `daidalos init` writes (WS-00035): an "empty `Init`
  and `Next`" either holds over no state or is refused. Proposed as D-075.
- P1, P2, P4, P5 and P7 confirm the premises of WS-00030, WS-00031,
  WS-00032 and WS-00033 as written; WS-00033 passes tlapm `--cache-dir`
  (or `TLAPM_CACHE_DIR`) to put the cache under `.daidalos/`.
- The snake_case half of P3 is already a rule of WS-00030 (a finding
  naming the lowerCamelCase spelling).
