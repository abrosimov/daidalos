# Counter — the template model

## What the model is for

Several processes add to one shared counter, each a fixed number of times.
Adding takes two steps: a process reads the counter, then writes back the
value it read plus one. If two processes are between those two steps at the
same time, both write the same value and one increment is lost. A lock
prevents this: a process takes the lock before it reads and gives it back
when it writes.

The model states one property, `MutualExclusion`: at most one process is ever
between reading and writing (the critical section). The same algorithm is
also written in Quint, in `counter.qnt`. The directory shows five things:

- with the lock, `MutualExclusion` holds: TLC checks every reachable state
  of a small instance, Apalache and `quint verify` check every behaviour of
  the same instance up to its full length, TLC samples random behaviours of
  a larger instance, and a TLAPS proof covers every instance;
- without the lock, `MutualExclusion` fails: TLC, Apalache and Quint each
  find the execution in which both processes enter the critical section;
- with the lock, every process can still finish its increments, so the lock
  does not keep processes apart by stopping them;
- one step of the algorithm, tested on its own: while a process holds the
  lock and is about to write, the next step is its write;
- with weak fairness, every process finishes, and without it, one need not:
  TLC checks both on `counterLock.tla`, the module `quint compile` generates
  from `counter.qnt`.

The directory is also a working example of a model directory: copy it and
replace the algorithm with your own.

## What it does not claim

- It is not about any real lock. The lock here is one indivisible step that
  waits until the lock is free and takes it; how a lock is built, and the
  memory model of any language, are left out.
- It does not claim that the counter ends at the right value: no property
  about the final count is stated, although the lost update is what
  `MutualExclusion` prevents.
- It does not claim liveness of `Counter.tla`: liveness is checked only on
  the module generated from `counter.qnt`, by TLC, and only under the weak
  fairness of the step that `counterLock.cfg` states. The TLA+ witness shows
  only that one behaviour exists in which every process finishes.
- The TLC and Apalache results are for two processes making two increments
  each. The simulation samples three processes making three increments each
  and is not exhaustive. The proof is for any set of processes and any number
  of increments, but only with the lock, and only for `MutualExclusion`.

## Why PlusCal

The algorithm is a loop around a lock, which an engineer reads more easily
as code than as a set of TLA+ actions. PlusCal lets it be written as code in
the comment at the top of `Counter.tla`; the translator writes the TLA+
specification that TLC, Apalache and TLAPS check into the same module,
between `BEGIN TRANSLATION` and `END TRANSLATION`. One module therefore holds
both the algorithm people read and the specification the tools check,
instead of an action written by hand for every step. Each label (`Loop`,
`Acquire`, `Read`, `Write`) is one indivisible step, which is why `Read` and
`Write` are separate labels: the execution that loses an increment needs
another process to run between them.

## Why Apalache has its own entry module

Apalache needs a type annotation on every constant and variable. The PlusCal
translator erases any annotation written inside the algorithm and rewrites
the `VARIABLES` line between the markers at every translation, so no type
written in `Counter.tla` survives. `ApaCounterMin.tla` therefore declares the
constants and variables with their types and instantiates `Counter`
unchanged; `Counter.tla` stays exactly as the translator writes it. A
variable added to the algorithm and not declared in the entry module makes
that module fail to parse, so the two cannot drift apart unnoticed.

Apalache's `test` command reads no configuration file, so the entry module
also states the instance its checks use: `CInit` is the instance of
`Counter.cfg` and `CInitNoLock` that of `Counter_nolock.cfg`. When you change
the constants of a configuration, change the matching operator too. The
operators `TestBefore`, `TestAction` and `TestAssertion` are the Apalache
test: the state it starts from, the step it takes and what must hold after
it.

## The Quint model

`counter.qnt` is the same algorithm written by hand in Quint, with the PlusCal
labels as the values of `pc` so that a trace reads the same in both
languages. Its module `counterLock` is the instance of `Counter.cfg`, and
`counterNoLock` the same instance without the lock. Quint checks only safety
here: its simulator samples runs and `quint verify` checks every behaviour up
to a bound on Apalache. A temporal property is never checked by Apalache; it
is checked by TLC on `counterLock.tla`, the module `quint compile` generates
from `counter.qnt`, which `counter.quint.translation` keeps identical to what
the pinned Quint generates. `counterLock.cfg` checks `FairTermination` (every
process finishes under weak fairness of the step) and `counterLock_unfair.cfg`
checks `Termination` without fairness, which fails.

## Files

| File | What it is |
|---|---|
| `manifest.txtpb` | the manifest: the model, its modules and every check with the outcome it must report |
| `Counter.tla` | the algorithm in PlusCal, its translation, `TypeOK`, `MutualExclusion` and `NeverAllDone` |
| `ApaCounterMin.tla` | the Apalache entry module: types, the instances as constant operators, and the test |
| `Counter_proof.tla` | the TLAPS proof that, with the lock, `MutualExclusion` holds in every reachable state |
| `Counter.cfg` | two processes, two increments each, with the lock: `MutualExclusion` holds |
| `Counter_nolock.cfg` | the same instance with the lock removed (`UseLock = FALSE`): `MutualExclusion` fails |
| `Counter_done.cfg` | the instance of `Counter.cfg` checking `NeverAllDone`, which fails: every process can finish |
| `Counter_sim.cfg` | three processes, three increments each, with the lock, for simulation |
| `counter.qnt` | the algorithm in Quint, `TypeOK`, `MutualExclusion`, `NeverAllDone`, the two temporal properties and the Quint tests |
| `counterLock.tla` | the module `quint compile` generates from `counterLock`; regenerated, never edited |
| `counterLock.cfg` | TLC on the generated module: `MutualExclusion` and `FairTermination` hold |
| `counterLock_unfair.cfg` | TLC on the generated module: `Termination`, without fairness, fails |
| `counterexamples/` | the kept counterexample of each check that expects a violation, with the tool's own document it was converted from, written by `check --update-kept` |
| `.gitignore` | keeps the tools' scratch out of version control |
| `.gitattributes` | keeps git from changing the line ends of the tools' own documents |

The constant `UseLock` says whether a process waits for the lock before it
enters. `Counter_nolock.cfg` changes only that constant, so the algorithm
with the lock removed is checked without editing it. `NeverAllDone` says that
some process is always unfinished; it is false, and its violation is the
witness that every process can finish.

## The checks

Every check declares the one outcome it must report. A check that expects a
violation passes only when the tool reports that violation of that property;
a contrast is a rejected rival that must keep failing, and a witness shows
that a case is reachable, so a check that holds is not vacuous.

| Check | Tool and mode | Expected outcome |
|---|---|---|
| `counter.parse` | SANY parse of `Counter.tla` | parses |
| `counter.translation` | PlusCal translation of `Counter.tla` | current |
| `counter.mutex` | TLC exhaustive, `Counter.cfg` | holds |
| `counter.mutex.no-lock` | TLC exhaustive, `Counter_nolock.cfg` | `MutualExclusion` violated (contrast) |
| `counter.done.reachable` | TLC exhaustive, `Counter_done.cfg` | `NeverAllDone` violated (witness) |
| `counter.mutex.simulate` | TLC simulate, `Counter_sim.cfg`, 1000 behaviours of depth 50, seed 20261117 | holds |
| `counter.apalache.typecheck` | Apalache typecheck of `ApaCounterMin.tla` | typechecks |
| `counter.apalache.mutex` | Apalache check, `CInit`, `MutualExclusion`, length 18 | holds |
| `counter.apalache.mutex.no-lock` | Apalache check, `CInitNoLock`, `MutualExclusion`, length 10 | `MutualExclusion` violated (contrast) |
| `counter.apalache.write` | Apalache test, `CInit`, `TestBefore`, `TestAction`, `TestAssertion` | holds |
| `counter.proof` | TLAPS proof of `Counter_proof.tla` | proved |
| `counter.quint.typecheck` | Quint typecheck of `counter.qnt` | typechecks |
| `counter.quint.tests` | Quint test, `counterLock`, 100 samples, seed 20261207 | holds |
| `counter.quint.mutex` | Quint check (`quint verify`), `counterLock`, `MutualExclusion` and `TypeOK`, 18 steps | holds |
| `counter.quint.mutex.no-lock` | Quint check, `counterNoLock`, `MutualExclusion`, 10 steps | `MutualExclusion` violated (contrast) |
| `counter.quint.done.reachable` | Quint simulate, `counterLock`, `NeverAllDone`, 100 runs of up to 30 steps, seed 20261207 | `NeverAllDone` violated (witness) |
| `counter.quint.translation` | Quint compile of `counterLock` to TLA+ | current |
| `counter.quint.termination` | TLC exhaustive, `counterLock.tla`, `counterLock.cfg` | holds |
| `counter.quint.termination.unfair` | TLC exhaustive, `counterLock.tla`, `counterLock_unfair.cfg` | `counterLock_counter_Termination` violated (contrast) |

Length 18 is one less than the depth of TLC's search of the same instance,
so the bounded Apalache check reaches every reachable state. The template
has no TLC coverage check, because coverage admits no expected outcome yet,
and no Apalache simulation, because the pinned Apalache cannot repeat a
simulation from a seed.

Every check that expects a violation keeps its counterexample in
`counterexamples/<check id>.json`: what the tool reported (the violation, the
property it names, the state counts and the trace's length) and the trace
itself. `check` compares each run's counterexample with the kept one and
fails the check when the file is missing or differs, naming what differs;
whitespace and key order do not count. For the Apalache contrast and the
`quint verify` contrast only the violation, the property and the length are
compared, because Apalache can return a different trace of the same length on
every run.

Beside each stands the tool's own document the trace was converted from, byte
for byte: `<check id>.native.tlc.txt`, TLC's output, or
`<check id>.native.itf.json`, the trace file of Apalache or Quint. `check`
converts it again and fails the check when it is missing, was changed or gives
another trace. Two runs are not compared by it, because it carries the times
and paths of its run.

The files are written by the tool, never by hand: after a change that moves a
counterexample on purpose, run `check --update-kept <check id>`, which
rewrites the kept files of the selected checks whose outcome matched and
nothing else, and commit the result. If a check that expects its property to
hold is violated, the run fails and writes that trace to
`counterexamples/<check id>.json`, with the tool's own document beside it;
`validate` and `check` then refuse the
directory until you either change the check to expect the violation, as a
`KIND_FINDING` whose `notes` name where the finding is recorded, or repair the
model and delete both files.

The witness `counter.done.reachable` also declares `project`, which turns its
trace into a vector: a scenario an implementation can be driven through and
compared with. `event_var: "pc"` gives each step's event, where every process
is after the step, so the one whose label changed is the one that acted;
`observation_var: "counter"` gives what is observable after it, the counter's
value; `hide` names `lock`, `tmp` and `done`, which no vector carries. Each
passing judged run of the witness writes the vector to
`.build/vectors/counter.done.reachable.json` as `daidalos.vector.v0.Vector`:
the counter in the initial state, then one step for every later state of the
trace. Vectors are scratch like the rest of `.build/` and are not committed.

## Running the tools

Run from this directory:

```sh
docker run --rm --platform linux/amd64 --network none -v "$PWD":/work -w /work daidalos:dev <command> <arguments>
```

`validate` checks the directory against the manifest and prints nothing when
it finds nothing; `list` prints the checks.

Each tool can also be run by name, which is how each check's outcome can be
seen directly:

| Check | `<command> <arguments>` | What the tool reports |
|---|---|---|
| `counter.parse` | `sany Counter.tla` | exit 0 |
| `counter.translation` | `pcal Counter.tla` | `Counter.tla` is rewritten with the same bytes; under git, `git diff --exit-code -- Counter.tla` shows nothing |
| `counter.mutex` | `tlc -config Counter.cfg Counter.tla` | `Model checking completed. No error has been found.`, 136 distinct states, exit 0 |
| `counter.mutex.no-lock` | `tlc -config Counter_nolock.cfg Counter.tla` | `Error: Invariant MutualExclusion is violated.` with a five-state trace, exit 12 |
| `counter.done.reachable` | `tlc -config Counter_done.cfg Counter.tla` | `Error: Invariant NeverAllDone is violated.` with a nineteen-state trace, exit 12 |
| `counter.mutex.simulate` | `tlc -simulate num=1000 -depth 50 -seed 20261117 -workers 1 -config Counter_sim.cfg Counter.tla` | 1000 traces generated, no error, exit 0 |
| `counter.apalache.typecheck` | `apalache typecheck ApaCounterMin.tla` | `Type checker [OK]`, exit 0 |
| `counter.apalache.mutex` | `apalache check --cinit=CInit --inv=MutualExclusion --length=18 ApaCounterMin.tla` | `The outcome is: NoError`, exit 0 |
| `counter.apalache.mutex.no-lock` | `apalache check --cinit=CInitNoLock --inv=MutualExclusion --length=10 ApaCounterMin.tla` | `State 4: state invariant 0 violated.`, `EXITCODE: ERROR (12)` |
| `counter.apalache.write` | `apalache test --cinit=CInit ApaCounterMin.tla TestBefore TestAction TestAssertion` | `The outcome is: NoError`, exit 0 |
| `counter.proof` | `tlapm Counter_proof.tla` | `All 35 obligations proved.`, exit 0 |
| `counter.quint.mutex` | `quint verify counter.qnt --main=counterLock --max-steps=18 --verbosity=1 --invariants MutualExclusion TypeOK` | `[ok] No violation found`, exit 0 |
| `counter.quint.translation` | `quint compile counter.qnt --target=tlaplus --main=counterLock --invariant=MutualExclusion --temporal=FairTermination,Termination` | the module, byte for byte `counterLock.tla` |

The trace of the contrast: the first process takes the lock and enters the
critical section; the second, which no longer waits for the lock, enters it
too.

## Changing the model

- Edit the algorithm in the comment, then run `pcal Counter.tla`. Never edit
  the text between the translation markers by hand: the next translation
  replaces it.
- Definitions that read the translation's variables, such as `pc`, go after
  `END TRANSLATION`, as `TypeOK`, `MutualExclusion` and `NeverAllDone` do.
- Constants are set in the `.cfg` files for TLC and in `CInit` and
  `CInitNoLock` of `ApaCounterMin.tla` for Apalache, never in `Counter.tla`.
- A variable added to the algorithm is declared, with its type, in
  `ApaCounterMin.tla` too.
- After editing `counter.qnt`, regenerate `counterLock.tla` with the
  `quint compile` command above, redirected to the file.
- Every `.tla`, `.qnt` and `.cfg` file of the directory is named by the manifest;
  add a check, or a module entry, for every file you add.

## Scratch the tools write

- `.build/`: TLC's `states/`, Apalache's output and every tool's temporary
  files.
- `.tlacache/`: tlapm's fingerprints and Isabelle theories, beside the proof
  module.

Both are ignored by `.gitignore` and can be deleted at any time.
