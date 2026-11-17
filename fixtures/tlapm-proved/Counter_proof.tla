--------------------------- MODULE Counter_proof ---------------------------
(***************************************************************************)
(* A machine-checked proof that, with the lock, MutualExclusion holds in   *)
(* every reachable state, for any set of processes and any number of       *)
(* increments: not only for the instance Counter.cfg checks.               *)
(***************************************************************************)
EXTENDS Counter, TLAPS

\* The proof is about the algorithm with the lock; Counter_nolock.cfg shows
\* that without it the invariant fails.
ASSUME WithLock == UseLock = TRUE

\* MutualExclusion alone is not inductive: a step from a state no execution
\* reaches could break it. These conjuncts exclude such states.
IndInv ==
    /\ TypeOK
    /\ \A p \in Procs : pc[p] \in {"Acquire", "Read", "Write"} => done[p] < Increments
    /\ \A p \in Procs : pc[p] \in CriticalSection => lock
    /\ MutualExclusion

LEMMA InitEstablishesIndInv == Init => IndInv
  BY CounterAssumption DEF Init, IndInv, TypeOK, ProcSet, CriticalSection, MutualExclusion

LEMMA NextPreservesIndInv == IndInv /\ [Next]_vars => IndInv'
<1> SUFFICES ASSUME IndInv, [Next]_vars PROVE IndInv'
  OBVIOUS
<1> USE CounterAssumption, WithLock DEF IndInv, TypeOK, CriticalSection, MutualExclusion
<1>1. ASSUME NEW self \in Procs, Loop(self) PROVE IndInv'
  BY <1>1, SMT DEF Loop
<1>2. ASSUME NEW self \in Procs, Acquire(self) PROVE IndInv'
  BY <1>2, SMT DEF Acquire
<1>3. ASSUME NEW self \in Procs, Read(self) PROVE IndInv'
  BY <1>3, SMT DEF Read
<1>4. ASSUME NEW self \in Procs, Write(self) PROVE IndInv'
  BY <1>4, SMT DEF Write
<1>5. CASE Terminating
  BY <1>5 DEF Terminating, vars
<1>6. CASE UNCHANGED vars
  BY <1>6 DEF vars
<1>7. QED
  BY <1>1, <1>2, <1>3, <1>4, <1>5, <1>6 DEF Next, worker

LEMMA IndInvImpliesMutualExclusion == IndInv => MutualExclusion
  BY Isa DEF IndInv

THEOREM Safety == Spec => []MutualExclusion
  BY InitEstablishesIndInv, NextPreservesIndInv, IndInvImpliesMutualExclusion, PTL DEF Spec

=============================================================================
