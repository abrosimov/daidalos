---
note_id: "20261129140000111"
created: 2026-11-29
language: en
type: note
subtype: open-question
retention: active
aliases:
  - "OQ-011"
status: open
supersedes: []
blocks: []
authorship: agent
---
# OQ-011: Whether Soufflé replaces or accompanies Mangle as the engine

**Question.** Should Soufflé later replace Mangle as the engine that derives
findings, or run beside it, and what would have to be built for that?

**Status.** Open. The owner chose Mangle
([[D-077-findings-over-facts-about-the-artefacts-are-derived-with-mangle]])
and kept Soufflé as a question, not a rejection.

**For Soufflé.** In the spike it refused four of five deliberate mistakes
in a rule before running, the only engine to catch a wrong type; at 1.1
million facts it took 1.3 s and 110 MB against Mangle's 24.1 s and 2.1 GB;
its output order is stable on one thread.

**Against it today.** It is a separate process, with no release asset for
linux/arm64, and its explanation of a finding is not usable as printed.
The picture is the explanation `souffle -t explain` gave for one real
finding of this repository, rule R06, an anchor that names a replaced
invariant; the text is lines 3 to 9 of `spikes/ws-00040/q3.txt` at commit `80a5e70`, unchanged:

![The derivation tree Soufflé printed for finding R06](attachments/souffle-explain-f1.png)

- The tree is complete, but it is a drawing laid out across the page: the
  lines are up to 416 columns wide, and a reader or a program has to
  recover the structure from positions.
- The inequalities of the rule are printed as symbol-table numbers:
  `909 != 204`, and `794 != 794`, which reads as false.
- `(R1)` and `(R6)` are Soufflé's clause numbers, not the identifiers of
  the rules.
- `explainnegation`, the question why a fact was not derived, printed
  `stoi` and exited 1.

**Options.**

| Option | For | Against |
|---|---|---|
| Stay with Mangle alone | one engine, in the program | the risk D-077 names |
| Soufflé beside Mangle, running the rule tests | a second reader of every rule, and its type check | two rule texts to keep in step, or a translator |
| Soufflé as the engine, with our own explanation layer | speed, memory, strictness | a separate process, an arm64 build from source that was not tried, and the layer to write |

**What will resolve it.** Evidence that the Mangle risk has come true or
that rule volumes need Soufflé's speed; or a spike showing that Soufflé's
provenance can be read as data and turned into an explanation an agent can
act on. Then the owner's decision, recorded as a decision note.
