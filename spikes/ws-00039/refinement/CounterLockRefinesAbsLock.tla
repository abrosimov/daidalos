--------------------- MODULE CounterLockRefinesAbsLock ---------------------
(***************************************************************************)
(* Written by hand: the concrete specification is the TLA+ that `quint    *)
(* compile --target tlaplus --main counterLock` generated from            *)
(* quint/counter.qnt, extended unchanged. Every name below that starts    *)
(* with counterLock_counter_ or q_ is a name the generator chose; the     *)
(* mapping depends on them, and on nothing else in the generated module.  *)
(***************************************************************************)
EXTENDS counterLock

cvars == << counterLock_counter_pc, counterLock_counter_counter,
            counterLock_counter_lock, counterLock_counter_tmp,
            counterLock_counter_done >>

\* The generator writes no Spec: it emits q_init and q_step only.
ConcreteSpec == q_init /\ [][q_step]_cvars

\* The labels are written out rather than taken from the generated
\* CriticalSection, which the generator keeps only while an invariant passed
\* to `quint compile` uses it.
InCS == { p \in counterLock_counter_Procs :
            counterLock_counter_pc[p] \in {"Read", "Write"} }

ownerBar == IF InCS = {} THEN "none" ELSE CHOOSE p \in InCS : TRUE

Abs == INSTANCE AbsLock WITH Procs <- counterLock_counter_Procs,
                             None <- "none",
                             owner <- ownerBar,
                             count <- counterLock_counter_counter

AbsSpec == Abs!Spec
=============================================================================
