# Counter — the template model

## What the model is for

Several processes add to one shared counter, each a fixed number of times.
Adding takes two steps: a process reads the counter, then writes back the
value it read plus one. If two processes are between those two steps at the
same time, both write the same value and one increment is lost. A lock
prevents this: a process takes the lock before it reads and gives it back
when it writes.

The model states one property, `MutualExclusion`: at most one process is ever
between reading and writing (the critical section). It shows two things:

- with the lock, `MutualExclusion` holds: TLC checks every reachable state
  of a small instance, and a TLAPS proof covers every instance;
- without the lock, `MutualExclusion` fails: TLC finds the execution in
  which both processes enter the critical section.

The directory is also a working example of a model directory: copy it and
replace the algorithm with your own.

## What it does not claim

- It is not about any real lock. The lock here is one indivisible step that
  waits until the lock is free and takes it; how a lock is built, and the
  memory model of any language, are left out.
- It does not claim that the counter ends at the right value: no property
  about the final count is stated, although the lost update is what
  `MutualExclusion` prevents.
- It does not claim that processes finish or that the lock is fair to them:
  no liveness property is checked and no fairness is assumed.
- The TLC result is for two processes making two increments each. The proof
  is for any set of processes and any number of increments, but only with
  the lock, and only for `MutualExclusion`.

## Why PlusCal

The algorithm is a loop around a lock, which an engineer reads more easily
as code than as a set of TLA+ actions. PlusCal lets it be written as code in
the comment at the top of `Counter.tla`; the translator writes the TLA+
specification that TLC and TLAPS check into the same module, between
`BEGIN TRANSLATION` and `END TRANSLATION`. One module therefore holds both
the algorithm people read and the specification the tools check, instead of
an action written by hand for every step. Each label (`Loop`, `Acquire`,
`Read`, `Write`) is one indivisible step, which is why `Read` and `Write`
are separate labels: the execution that loses an increment needs another
process to run between them.

## Files

| File | What it is |
|---|---|
| `Counter.tla` | the algorithm in PlusCal, its translation, `TypeOK` and `MutualExclusion` |
| `Counter.cfg` | two processes, two increments each, with the lock: `MutualExclusion` holds |
| `Counter_nolock.cfg` | the same instance with the lock removed (`UseLock = FALSE`): `MutualExclusion` fails |
| `Counter_proof.tla` | the TLAPS proof that, with the lock, `MutualExclusion` holds in every reachable state |
| `.gitignore` | keeps the tools' scratch out of version control |

The constant `UseLock` says whether a process waits for the lock before it
enters. `Counter_nolock.cfg` changes only that constant, so the algorithm
with the lock removed is checked without editing it.

## Running the tools

This form of the template has no manifest: run each tool by name through the
image, from this directory.

```sh
docker run --rm --platform linux/amd64 --network none -v "$PWD":/work -w /work daidalos:dev <tool> <arguments>
```

| Check | `<tool> <arguments>` | Expected outcome |
|---|---|---|
| every module parses | `sany Counter.tla`, then `sany Counter_proof.tla` | exit 0 for each |
| the translation is current | `pcal Counter.tla` | `Counter.tla` is rewritten with the same bytes; under git, `git diff --exit-code -- Counter.tla` shows nothing |
| `MutualExclusion` holds | `tlc -config Counter.cfg Counter.tla` | `Model checking completed. No error has been found.`, 136 distinct states, exit 0 |
| `MutualExclusion` fails without the lock | `tlc -config Counter_nolock.cfg Counter.tla` | `Error: Invariant MutualExclusion is violated.` with a five-state trace, exit 12 |
| the proof is complete | `tlapm Counter_proof.tla` | `All 35 obligations proved.`, exit 0 |

The trace of the contrast: the first process takes the lock and enters the
critical section; the second, which no longer waits for the lock, enters it
too.

## Changing the model

- Edit the algorithm in the comment, then run `pcal Counter.tla`. Never edit
  the text between the translation markers by hand: the next translation
  replaces it.
- Definitions that read the translation's variables, such as `pc`, go after
  `END TRANSLATION`, as `TypeOK` and `MutualExclusion` do.
- Constants are set in the `.cfg` files, never in the module.

## Scratch the tools write

- `.build/`: TLC's `states/` and every tool's temporary files.
- `.tlacache/`: tlapm's fingerprints and Isabelle theories, beside the proof
  module.

Both are ignored by `.gitignore` and can be deleted at any time.
