------------------------------ MODULE Counter ------------------------------
EXTENDS Naturals

CONSTANTS Procs, UseLock

VARIABLES pc, lock

vars == <<pc, lock>>

Init == /\ pc = [p \in Procs |-> "idle"]
        /\ lock = FALSE

Enter(p) == /\ pc[p] = "idle"
            /\ UseLock => ~lock
            /\ pc' = [pc EXCEPT ![p] = "critical"]
            /\ lock' = TRUE

Leave(p) == /\ pc[p] = "critical"
            /\ pc' = [pc EXCEPT ![p] = "idle"]
            /\ lock' = FALSE

Next == \E p \in Procs : Enter(p) \/ Leave(p)

Spec == Init /\ [][Next]_vars

MutualExclusion == \A p, q \in Procs : pc[p] = "critical" /\ pc[q] = "critical" => p = q
=============================================================================
