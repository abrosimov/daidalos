---
note_id: "20261129160000078"
created: 2026-11-29
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-078"
status: accepted
supersedes: []
superseded_by: []
anchored_by:
  - "quint-apalache-server"
  - "quint-outcome-reader"
  - "refuse-a-second-copy-of-the-same-apalache"
  - "a-second-copy-of-the-same-apalache-is-refused"
  - "a-generated-module-is-judged-with-its-translation"
  - "a-tlc-check-on-a-generated-module-runs-its-translation"
authorship: agent
---
# D-078: Quint is carried for safety, and liveness is checked only by TLC on the generated module

## Decision

- The image carries Quint as a second specification language. The no-go
  "Quint and other languages" of the concept is lifted for Quint and stays
  for every other language.
- A model is written in Quint when the properties asked of it are safety
  properties: invariants, deadlock, and a bounded response written as an
  invariant over a step counter. A model that needs liveness under
  fairness, refinement or a TLAPS proof is written in TLA+.
- Quint's checks are `typecheck`, `test`, the simulator, and `verify` on
  Apalache for safety.
- A temporal property is never checked with Apalache, from Quint or from
  TLA+: validation refuses such a check. When a Quint model does need one,
  the TLA+ module that `quint compile --target tlaplus` generates is
  committed and checked by the pinned TLC as any other module, with a
  configuration written by hand.
- The generated module is produced against an Apalache server started
  beforehand, so that two compilations of the same source are identical.
- Quint's own `--backend tlc` is not used.
- No Quint command is run with its standard input at end-of-file where
  Quint may ask a question; daidalos either answers it or refuses the run.
- Quint is one pin with components: the Quint distribution, the Rust
  evaluator, and the Apalache release that Quint version expects. That
  Apalache moves only with Quint; while it equals the image's own Apalache
  pin the build keeps one copy and a link.
- The Quint distribution kept in the image is the standalone binary of
  the release, not the npm tree, so that the image gains no Node.

## Rationale

The owner accepted this on 2026-11-30. The spike `spikes/ws-00039/` ran
each of these offline. Quint's type check,
tests and simulator answer in seconds, and `verify` works against a
pre-installed Apalache. Liveness is where the tools disagree: with fairness
Apalache stops with "Handling fairness is not supported yet!", without it
Apalache reported no violation for a property TLC shows violated, and with
standard input at end-of-file Quint exits 0 having checked nothing. Quint's
TLC back end runs a TLC copy inside `apalache.jar` with no identifiable
build, turns deadlock checking off, reports every invariant as one and
collapses exit codes, so daidalos's reading of TLC does not apply to it;
TLC on the committed generated module gave the same state counts as the
native template. Rivals considered: Quint as the default language for every
model (rests on liveness paths that do not hold); no Quint (keeps the cost
of writing TLA+ where a typed language with a simulator suffices); a second
independent Apalache pin (the owner preferred a component of the Quint
pin). On packaging: the npm tree is 44 MB but needs a Node of about 200 MB
that the image does not carry; the standalone binary is about 135 MB per
platform and ran offline with no Node. What would overturn it: Apalache
gaining sound liveness with fairness, or Quint gaining a TLC route that
reports as TLC does.

## Consequences

- The manifest gains values for Quint's tool and modes, and the reading of
  outcomes gains Quint's: a violation and a Quint error both exit 1 today.
- The pins gain three or four artefacts per platform, and a Quint move may
  force an Apalache component move.
- Names differ between the routes: a variable is `counterLock::counter::pc`
  in Quint's ITF and `counterLock_counter_pc` in TLC's output on the
  generated module. Traces written with `--mbt` are refused by the trace
  reader as they stand.
- A refinement check over the generated module breaks when a Quint module
  or variable is renamed; refinement is
  [[OQ-008-how-refinement-between-models-and-conformance-of-the-implementation-are-kept]]
  and is not offered for Quint models by this decision.
- Checking liveness beyond the instances TLC enumerates is
  [[OQ-009-whether-liveness-is-checked-by-automatic-reduction-to-safety]].
- apme and nomos are not changed by this decision.

## Evidence

- `spikes/ws-00039/README.md` and `q1.txt` to `q7.txt` at commit `3a08f2a`,
  run on Quint 0.35.0, Apalache 0.62.4 and JDK 25.0.5+8 with the network
  blocked.
- Not verified: nothing was run on linux/arm64; Apalache 0.63.0 was tried
  once by hand; the TLC results are for the build upstream served on
  2026-11-28, not the pinned one, which was no longer downloadable.
