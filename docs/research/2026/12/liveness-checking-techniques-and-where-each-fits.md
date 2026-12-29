---
note_id: "20261229120000001"
created: 2026-12-29
language: en
type: note
subtype: agent-artifact
retention: active
note_role: artifact
artifact_kind: research
publication_status: published
published_at: 2026-12-29
status: active
authorship: agent
assistant: claude-opus-5-5
source_refs:
  - "[[OQ-009-whether-liveness-is-checked-by-automatic-reduction-to-safety]]"
  - "[[D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module]]"
  - "[[WS-00039-spike-quint-beside-the-pinned-tla-tools]]"
related:
  - "[[OQ-009-whether-liveness-is-checked-by-automatic-reduction-to-safety]]"
---
# Research — Liveness checking techniques and where each fits

## Objective

[[OQ-009-whether-liveness-is-checked-by-automatic-reduction-to-safety]]
asks whether liveness is checked by an automatic reduction to safety. The
working hypothesis examined here is that there is no single answer: several
techniques exist, each sound under its own assumptions and useful in a
different situation. A useful answer names, for each technique, what a
result proves and under which assumptions, which tool of the image runs it
and what it would need that the image does not ship, its cost, how it fails,
and the situations it fits. The situations are those daidalos's models meet:
finite small models; models with crash and restart loops, such as a
journalled transaction; models with a legitimate environment loop; unbounded
or symbolic models; real-time requirements; and implementation traces.

The worked context is the pinax TLA+ models at pinax commit `7aa33fa`,
`models/tla/`: `SyncTransaction.tla` (a journalled two-destination
transaction with `ProcessCrash`, `BeginRecovery`, `ResumeWithoutJournal` and
reverse-order recovery), `Publish.tla` (with `ExternalMove`, which toggles a
mutable tag while the publisher runs), and `Build.tla` and `Sync.tla`, whose
runs are finite.

## Output

### Finding 01 — TLC's native liveness check is the baseline, and it is exact for one finite instance

TLC checks a temporal property by building the graph of reachable states and
searching it, in product with a tableau of the property, for a fair cycle
that violates it. Weak and strong fairness per action are honoured, written
in the specification or as the antecedent of the property. A pass proves the
property for every behaviour of the instance the configuration fixes, and
for nothing else.

Situations. Every finite model: `Build` and `Sync` (finite runs, so
termination needs only fairness of the process), `Publish` and
`SyncTransaction` at their configured constants. For `SyncTransaction`,
termination holds only under the assumption that crashes eventually stop,
`<>[][~ProcessCrash]_vars`, with weak fairness on the process and on
restart; it fits TLC as the antecedent of the property. The pinax practice
of an expected-red configuration is the guard against vacuity here: the same
property without the crash assumption must be violated, otherwise the
assumption is not doing the work it is believed to do.

Failure modes. Symmetry sets make the liveness check unsound in both
directions; state constraints and `VIEW` hide behaviours from it; a
fairness antecedent that no behaviour satisfies makes the property hold
vacuously, and TLC does not warn. The cost is the state graph kept for the
temporal search, on disk, and a tableau that grows with the property.

### Evidence

- **Claim:** TLC with weak fairness verified `FairTermination` and refuted
  `Termination` with a lasso ending in stuttering, on the same 136-state
  instance.
- **Proof:** `spikes/ws-00039/README.md`, section "Q4 — liveness under weak
  fairness", and `spikes/ws-00039/q4.txt` at commit `3a08f2a` (both the
  Quint TLC back end and the pinned-TLC route on the generated module).
- **What this proves:** the pinned route checks liveness under per-action
  weak fairness and reports the violating lasso; nothing about instances
  outside the configuration.
- **Claim:** symmetry and liveness do not combine.
- **Proof:** TLA+ Toolbox help, "Model Values and Symmetry"
  (<https://tla.msr-inria.inria.fr/tlatoolbox/doc/model/model-values.html>,
  fetched 2026-12-29): "Symmetry sets should not be used when checking
  liveness properties."
- **What this proves:** a model that needs `SYMMETRY` to fit in memory
  cannot have its liveness checked natively under it.

### Finding 02 — Liveness-to-safety by state recording is complete only for finite systems, and adds nothing over TLC there

Biere, Artho and Schuppan (FMICS 2002, ENTCS 66(2), §2.2 "State Recording
Translation", §2.3 and §4.3 on fairness and LTL, §4.2 "Complexity") add a
copy of every state variable, a nondeterministic oracle that saves the
current state, and flags that record whether each fairness condition and the
violation have been seen since the save. The safety property is "the
current state never equals the saved one with every flag set". A reachable
violation is a fair lasso. Weak fairness per action survives as a flag
("the action was taken, or was disabled, somewhere on the loop"); strong
fairness as "if enabled anywhere on the loop, taken somewhere on it". The
construction is complete for finite-state systems; for infinite-state ones
Schuppan and Biere (INFINITY 2005) give a sound but incomplete variant.
nuXmv implements it (labelled L2S in Griggio et al., CAV 2024); Apalache's
temporal mode is a bounded form of it (Finding 06).

In the image the construction can only be written by hand in TLA+, as extra
variables and an invariant, and checked by TLC or Apalache. On a finite
model that is strictly worse than Finding 01: TLC already finds the same
lassos, and the copy squares the reachable state space in the worst case.
The hand encoding has its own failure modes: a loop that can close only on
`Next` steps misses stuttering lassos, which is exactly how Apalache
reported a violated property as holding (Finding 06); a fairness flag that
reads an `ENABLED` condition written by hand is wrong when the hand-written
condition is; a variable left out of the saved copy closes loops that are
not loops.

### Evidence

- **Claim:** the paper's structure and scope as stated.
- **Proof:** abstract and table of contents of
  <https://cca.informatik.uni-freiburg.de/papers/BiereArthoSchuppan-FMICS02.pdf>,
  fetched 2026-12-29; DOI 10.1016/S1571-0661(04)80410-9.
- **What this proves:** the construction handles fairness and full LTL; the
  details of §4.2 were not read in full text (see Sources And Limits).

### Finding 03 — k-liveness proves liveness by unbounded safety checks, in tools the image does not carry

Claessen and Sörensson ("A liveness checking algorithm that counts", FMCAD
2012, pp. 52–59) bring the property and its fairness to the form `FG ~q` and
prove, for growing `k`, the safety property "`q` holds at most `k` times".
With IC3 as the safety engine a proof holds for every behaviour, not up to a
bound; a counterexample comes from bounded model checking run alongside.
nuXmv offers it as `check_ltlspec_klive`. No route from TLA+ or from the TLA+
that `quint compile` generates into nuXmv, ABC or another k-liveness engine
was found. Ivy (Padon et al., "Reducing liveness to safety in first-order
logic", POPL 2018) reduces liveness to safety for infinite-state systems in
first-order logic and needs its own input language.

The idea transfers to TLA+ by hand in one useful case: "crashes eventually
stop" read as "at most `k` crashes" is a counter with a budget, and the
budget is what makes the rank of Finding 04 decrease across a crash.

### Evidence

- **Claim:** the algorithm and its nuXmv command.
- **Proof:** dblp `conf/fmcad/ClaessenS12`; nuXmv user manual, command list
  (`check_ltlspec_klive`, "K-Liveness algorithm ... with the ic3 engines");
  Griggio et al., CAV 2024, benchmark configurations "nuXmv -L2S" and
  "nuXmv -k-Liveness". Fetched 2026-12-29.
- **What this proves:** the technique and its availability outside the
  image; that no TLA+ front end exists is a search result, not a proof of
  absence.

### Finding 04 — A ranking function checked as safety reduces liveness to step obligations every checker in the image can discharge

The rank argument is Lamport's lattice rule with WF1 ("The Temporal Logic of
Actions", TOPLAS 16(3), 1994, Figure 5, "Additional Rules"): if every
progress step of the fair action decreases a well-founded rank, no other
step increases it, and the fair action is enabled whenever the goal does not
hold, then under weak fairness the goal is reached. The temporal rule is
proved once; what varies per model are safety obligations:

- a range invariant, `Rank \in 0..B` (or a lexicographic tuple over bounded
  components);
- an action property, `[][Progress => Rank' < Rank]_vars`;
- an action property, `[][Other => Rank' <= Rank]_vars`, for every other
  step, environment steps included;
- an enabledness invariant, `~Goal => ENABLED Progress`, written with the
  action's guard spelled out.

TLC checks the action properties as `PROPERTY [][A]_vars` and the rest as
invariants; Apalache checks all four as `--inv` (action invariants take
primed variables). Because the obligations are safety, they are compatible
with `SYMMETRY` and state constraints, and D-078 permits them on Apalache and
in Quint. Apalache can discharge them for every state of an inductive
invariant in one step (`--init=IndInv --length=1`), which covers every
reachable state of the fixed instance without enumerating it.

Crash and restart. In `SyncTransaction`, a crash followed by `BeginRecovery`
in recovery mode leaves `phase`, `applied` and the destinations as they
were, so no rank over them decreases; and `BeginRecovery` from the commit
mode turns forward progress into rollback, which a distance-to-`done-new`
rank sees as an increase. Two encodings are sound:

- exclude `ProcessCrash` and the restart actions from `Progress`, require
  only `Rank' <= Rank` of them, make the mode the first component of a
  lexicographic rank (commit above recover, which never returns to commit),
  and let the assumption `<>[][~ProcessCrash]_vars` with weak fairness on
  restart close the argument: after the last crash there is at most one
  restart, then only decreasing steps;
- or bound crashes by a model constant and a counter, and put the remaining
  budget first in the rank, so that a crash decreases it. That checks
  termination under at most that many crashes, a weaker claim than "crashes
  eventually stop", and the counter multiplies the state space.

Failure modes. A rank over the wrong variables: `ExternalInterferenceAfterCrash`
sets `unknownSnapshot` and so changes the route to `failed`, and a rank that
ignores it sees an increase or a false decrease; a crash in `failed`
re-enters recovery (`BeginRecovery` sets `phase` to `recovering` when the
mode is not `recover`), so `failed` is terminal only once crashes stop.
Vacuity: an action property over `Progress` holds trivially if no progress
step is ever taken, so the coverage check pinax already runs is required. An
enabledness invariant that is too weak lets a disabled process sit forever
in a non-goal state, and weak fairness then promises nothing. Environment
loops are harmless only if the rank does not read the variables they change:
`ExternalMove` in `Publish` toggles `tags`, and a rank that depends on the
tag state rises and falls with it.

### Evidence

- **Claim:** the rules WF1, SF1 and the lattice rule are in Figure 5 of the
  TLA paper.
- **Proof:** <https://lamport.azurewebsites.net/pubs/lamport-actions.pdf>,
  Figure 5 "Additional Rules", as indexed by a search on 2026-12-29; the
  full text was not read.
- **Claim:** Apalache checks action invariants passed with `--inv`.
- **Proof:** Apalache manual, "Invariants: State, Action, Trace"
  (<https://apalache-mc.org/docs/apalache/principles/invariants.html>),
  fetched through a search summary on 2026-12-29.
- **Claim:** the crash, recovery and interference behaviour described.
- **Proof:** pinax commit `7aa33fa`, `models/tla/SyncTransaction.tla`,
  actions `ProcessCrash`, `BeginRecovery`, `ExternalInterferenceAfterCrash`,
  `DetectUnknownSnapshot`; `models/tla/Publish.tla`, action `ExternalMove`.
  Read, not run: the committed models carry no liveness property
  (`models/tla/README.md`, first paragraph).

### Finding 05 — Bounded response with a step counter is safety, and stronger than liveness

"Done within `N` steps" is an invariant over a counter that counts steps
since the trigger: `~Done => steps <= N`. D-078 already lists it among the
properties a Quint model may carry. It proves a bound, which implies
termination only when the counted steps are guaranteed to happen, so the
counter must count the steps of the fair actor (process steps), not every
step: `Publish`'s `ExternalMove` and the reader actions of
`SyncTransaction` can be taken without bound and would exhaust any `N`.
Apalache's `--length` and the simulator's `--max-steps` set the same `N`
naturally.

Situations. `Build` and `Sync`, whose runs are finite and whose longest run
is a property of the model. Not `SyncTransaction` under unbounded crashes,
where no `N` exists; with a crash budget, `N` is a function of the budget.

Failure modes. A wrong bound: too small gives a false violation, one read
off the longest observed run gives no margin and breaks silently when the
model grows. The counter separates states TLC would otherwise merge and
multiplies the state space by up to `N`. A counter that is not reset at the
trigger, or that also counts stuttering, measures something else.

### Evidence

- **Claim:** D-078 admits bounded response as an invariant over a step
  counter for Quint models.
- **Proof:**
  [[D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module]],
  section "Decision", second item.
- **What this proves:** the technique is already agreed for Quint; its use
  for TLA+ models is not decided.

### Finding 06 — Apalache's temporal mode and Quint's route to it are bounded, refuse fairness, and have been seen to give a false "holds"

Apalache checks a temporal property by a bounded lasso encoding: one
variable `InLoop`, a saved copy of every variable at the loop's start, and a
tableau of the property; the loop closes when the variables equal the saved
copy (PDR-017, "Checking temporal properties"). Lasso detection is complete
only for finite-state systems, and only up to the length searched. `WF`,
`SF` and `ENABLED` are unsupported and "have to be specified manually"
(Apalache manual, supported features). The loop can close only on steps of
the transition relation it is given; with a `step` that has no stuttering
transition, Apalache 0.62.4 reported `Termination` as holding where TLC
showed it violated by a lasso ending in stuttering, and with an explicit
stuttering step it found the lasso at length 2. Quint's `verify --temporal`
goes through the same encoding, refuses `weakFair` ("Handling fairness is
not supported yet!") and, with standard input at end of file, exits 0
having checked nothing.

Situations. None under D-078, which refuses any temporal check on Apalache.
A hand-written liveness-to-safety monitor (Finding 02) checked as an
invariant on Apalache is not a temporal check and is not caught by that
refusal; its result is bounded by `--length` and carries every failure mode
of Finding 02.

### Evidence

- **Claim:** the encoding and its limits.
- **Proof:** <https://apalache-mc.org/docs/adr/017pdr-temporal.html> and
  <https://apalache-mc.org/docs/apalache/features.html>, fetched 2026-12-29.
- **Claim:** the false "holds", the refusal of fairness and the silent
  exit 0.
- **Proof:** `spikes/ws-00039/README.md`, section "Q4 — liveness under weak
  fairness", table and the paragraphs after it, at commit `3a08f2a`.
- **What this proves:** the behaviour of Apalache 0.62.4 and Quint 0.35.0;
  the image now pins Apalache 0.63.0 (`pins.env`, `APALACHE_VERSION`), which
  was tried once by hand only.

### Finding 07 — TLAPS proves WF-based liveness for every instance, with the temporal prover the image already carries

TLAPS proves a liveness property through WF1, SF1 and the lattice rule; the
temporal steps go to the propositional temporal logic back end (`BY PTL`),
which runs `ptl_to_trp` and LS4, and `ENABLED` is handled through the
`ENABLEDaxioms` and `ExpandENABLED` hints. The image's TLAPS pin carries LS4
and `ptl_to_trp` as components (`pins.env`, `TLAPM_COMPONENT_LS4_*`,
`TLAPM_COMPONENT_PTL_TO_TRP_*`). A proof holds for every value of the
constants and every reachable state, which no checker gives.

The cost is expert time. The step that most often fails is the enabledness
side condition of WF1. The economical shape is a combination with Finding
04: the model checkers discharge the rank obligations on instances, and
TLAPS proves, once per model, the lemma that the obligations plus fairness
plus `<>[][~ProcessCrash]_vars` imply termination, then the obligations
themselves where an inductive invariant is available.

### Evidence

- **Claim:** the image ships the temporal back end.
- **Proof:** `pins.env` in this repository, the `TLAPM_COMPONENTS` line and
  the `TLAPM_COMPONENT_LS4_*` and `TLAPM_COMPONENT_PTL_TO_TRP_*` entries.
- **Claim:** `BY PTL`, the `ENABLED` hints and the enabledness side
  condition as the usual difficulty.
- **Proof:** secondary sources found on 2026-12-29: Thomas Leonard,
  "Proving liveness with TLA" (2026-01-01); TLAPS-Bench, arXiv 2611.02849.
  The TLAPS manual was not read.
- **What this proves:** availability, not that a proof of any pinax model
  goes through.

### Finding 08 — On a finite implementation trace, liveness is inconclusive unless it is turned into a deadline or a final state

Under the three-valued semantics LTL3 (Bauer, Leucker and Schallhart,
"Runtime Verification for LTL and TLTL", TOSEM 20(4), 2011), a finite prefix
satisfies, violates, or is inconclusive for a property. `<>Done` on a prefix
without `Done` is inconclusive, and `[](Req => <>Resp)` can never be
violated by a prefix. A trace of an implementation is a prefix, so checking
it against liveness gives a definite answer only in two forms: a deadline
(bounded response, Finding 05, or a timer, Finding 09), whose violation a
prefix can show; or, for a run that ended, the safety check that its last
state is terminal (`done-old`, `done-new` or `failed` for a sync). A trace
with crashes and restarts is inconclusive about "crashes eventually stop"
however long it is.

Situations. The conformance of implementation traces, which
[[OQ-008-how-refinement-between-models-and-conformance-of-the-implementation-are-kept]]
asks about.

### Evidence

- **Claim:** the three verdicts.
- **Proof:** abstract of TOSEM 20(4), article 14, DOI 10.1145/2000799.2000800,
  fetched 2026-12-29.

### Finding 09 — Timers turn real-time deadlines into safety, at the price of a non-Zeno assumption

Abadi and Lamport ("An old-fashioned recipe for real time", TOPLAS 16(5),
1994, §3.1 "Time and Timers") represent time by a variable `now` and bound
an action's delay with a timer: `MaxTime(t)` stops `now` from passing `t`,
`VTimer` sets `t` when the action becomes enabled. "Completes within
`delta`" then is a safety property, and the only liveness left is that time
advances without bound (non-Zeno). Lamport's "Real-time model checking is
really simple" (CHARME 2005) checks such specifications with TLC by a
`Tick` action on explicit time.

Situations. A requirement stated in time: a lock lease, a registry timeout,
a deadline in a service-level objective. None of the pinax models states
one today.

Failure modes. Without the non-Zeno condition, a behaviour in which time
stops satisfies every deadline vacuously; an unbounded `now` makes the state
space infinite unless time is taken modulo a period or abstracted by a view.

### Evidence

- **Claim:** the timer definitions and the section.
- **Proof:** abstract and search index of
  <https://lamport.azurewebsites.net/pubs/lamport-old-fashioned.pdf>,
  DOI 10.1145/186025.186058, fetched 2026-12-29; the full text was not read.

### Interpretation

- There is no single reduction to choose. Within the image, the reduction
  that matters is not the automatic one of Findings 02, 03 and 06 but the
  hand-written one of Finding 04: liveness split into a temporal lemma proved
  once and safety obligations checked per model. Automatic reductions need
  tools without a TLA+ front end or are bounded.
- What each result is evidence of differs: TLC's native check covers one
  instance exactly; rank obligations cover one instance (TLC), every state of
  an inductive invariant for fixed constants (Apalache, length 1), or every
  instance (TLAPS); a step counter or a lasso search covers a bound.
- Fairness per action survives every technique listed, but only as a
  hand-written enabledness condition outside TLC's native check and TLAPS.

### Proposal

Per situation, the technique that fits, with the baseline first:

1. **Finite small models with finite runs (`Build`, `Sync`).** TLC's native
   check under weak fairness of the process; bounded response over process
   steps where a numeric bound is itself a requirement.
   - Pros: exact for the instance; no extra variables.
   - Cons: the instance only.
2. **Models with crash and restart loops (`SyncTransaction`).** TLC's native
   check with `<>[][~ProcessCrash]_vars` and weak fairness on the process
   and on restart as the antecedent, beside an expected-red configuration
   without the crash assumption; rank obligations with the crash and restart
   steps exempt from decrease, checked by TLC and by Apalache on an inductive
   invariant; a TLAPS proof of the temporal lemma when the claim must hold
   for every instance.
   - Pros: the rank explains why termination holds and survives `SYMMETRY`.
   - Cons: a rank and an inductive invariant to write and keep.
3. **Models with a legitimate environment loop (`Publish` with mutable
   tags).** TLC's native check with fairness on the publisher only; a rank
   that does not read the variables the environment changes, or a bounded
   response that counts publisher steps. Whether weak fairness suffices or
   the publisher needs strong fairness is a property of each model.
   - Pros: the environment loop stays a legitimate behaviour.
   - Cons: a rank that ignores the environment may not exist.
4. **Unbounded or symbolic models.** Rank obligations on Apalache over an
   inductive invariant, and TLAPS for every instance. Liveness-to-safety,
   k-liveness and Ivy only if a tool and a front end from TLA+ are added.
5. **Real-time requirements.** Timers and a non-Zeno check, on TLC.
6. **Implementation traces.** Deadlines and final-state checks; never a bare
   `<>` on a prefix.

Not recommended: Apalache's temporal mode and Quint's `verify --temporal`
(refused by D-078, and Finding 06 shows why); a hand-written
liveness-to-safety monitor on a model TLC can check natively.

What would settle the question: a spike that writes the rank obligations
for `SyncTransaction` at its stable configuration and checks them with TLC
and with Apalache over an inductive invariant, beside TLC's native check of
termination under the crash assumption, with the expected-red configuration
that drops the assumption; then the owner's decision, recorded as a
decision note, on which of the situations above daidalos supports and how a
model declares which technique a check uses.

## Sources And Limits

- Repository evidence: `spikes/ws-00039/README.md` and `q4.txt` at commit
  `3a08f2a`; `pins.env` in this repository; pinax commit `7aa33fa`,
  `models/tla/*.tla` and `models/tla/README.md`, read and not run.
- The termination result for `SyncTransaction` under
  `<>[][~ProcessCrash]_vars`, and the rejection of strong fairness for it,
  were reported by the owner; the committed pinax models carry no liveness
  property, so the result was not reproduced here.
- Read through abstracts, tables of contents or search indexes only, not in
  full text: Biere, Artho and Schuppan 2002; Claessen and Sörensson 2012;
  Lamport's TLA paper; Abadi and Lamport 1994; Lamport 2005; Bauer, Leucker
  and Schallhart 2011; Padon et al. 2018. Section numbers come from those
  tables of contents.
- Not verified: ABC's liveness commands (no documentation was found);
  whether any maintained translator from TLA+ to nuXmv, AIGER or Ivy
  exists; Apalache 0.63.0's temporal behaviour; Schuppan's thesis, which was
  not located.
- Nothing in this note was run. Every recommendation above is a proposal for
  the owner.
