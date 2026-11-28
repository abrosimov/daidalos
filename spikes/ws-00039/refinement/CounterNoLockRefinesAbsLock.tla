--------------------- MODULE CounterNoLockRefinesAbsLock ---------------------
(***************************************************************************)
(* Written by hand: the concrete specification is the TLA+ that `quint    *)
(* compile --target tlaplus --main counterNoLock` generated from            *)
(* quint/counter.qnt, extended unchanged. Every name below that starts    *)
(* with counterNoLock_counter_ or q_ is a name the generator chose; the     *)
(* mapping depends on them, and on nothing else in the generated module.  *)
(***************************************************************************)
EXTENDS counterNoLock

cvars == << counterNoLock_counter_pc, counterNoLock_counter_counter,
            counterNoLock_counter_lock, counterNoLock_counter_tmp,
            counterNoLock_counter_done >>

\* The generator writes no Spec: it emits q_init and q_step only.
ConcreteSpec == q_init /\ [][q_step]_cvars

\* The labels are written out rather than taken from the generated
\* CriticalSection, which the generator keeps only while an invariant passed
\* to `quint compile` uses it.
InCS == { p \in counterNoLock_counter_Procs :
            counterNoLock_counter_pc[p] \in {"Read", "Write"} }

ownerBar == IF InCS = {} THEN "none" ELSE CHOOSE p \in InCS : TRUE

Abs == INSTANCE AbsLock WITH Procs <- counterNoLock_counter_Procs,
                             None <- "none",
                             owner <- ownerBar,
                             count <- counterNoLock_counter_counter

AbsSpec == Abs!Spec
=============================================================================
