------------------------------ MODULE AbsLock ------------------------------
(***************************************************************************)
(* The abstract specification, written by hand in TLA+: at most one       *)
(* process owns the lock, and the count goes up by one exactly when the    *)
(* owner gives the lock back.                                              *)
(***************************************************************************)
EXTENDS Integers

CONSTANTS Procs, None

VARIABLES owner, count

vars == << owner, count >>

Init == owner = None /\ count = 0

Take(p) == owner = None /\ owner' = p /\ UNCHANGED count

Give(p) == owner = p /\ owner' = None /\ count' = count + 1

Next == \E p \in Procs : Take(p) \/ Give(p)

Spec == Init /\ [][Next]_vars

OneOwner == owner \in Procs \cup {None}
=============================================================================
