---------------------------- MODULE counterexample ----------------------------

EXTENDS ApaCounterMin

(* Constant initialization state *)
ConstInit == Increments = 2 /\ Procs = { "p1", "p2" } /\ UseLock = FALSE

(* Initial state [_transition(0)] *)
State0 ==
  Increments = 2
    /\ Procs = { "p1", "p2" }
    /\ UseLock = FALSE
    /\ counter = 0
    /\ done = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })
    /\ lock = FALSE
    /\ pc = SetAsFun({ <<"p1", "Loop">>, <<"p2", "Loop">> })
    /\ tmp = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })

(* State1 [_transition(1)] *)
State1 ==
  Increments = 2
    /\ Procs = { "p1", "p2" }
    /\ UseLock = FALSE
    /\ counter = 0
    /\ done = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })
    /\ lock = FALSE
    /\ pc = SetAsFun({ <<"p1", "Acquire">>, <<"p2", "Loop">> })
    /\ tmp = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })

(* State2 [_transition(3)] *)
State2 ==
  Increments = 2
    /\ Procs = { "p1", "p2" }
    /\ UseLock = FALSE
    /\ counter = 0
    /\ done = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })
    /\ lock = TRUE
    /\ pc = SetAsFun({ <<"p1", "Read">>, <<"p2", "Loop">> })
    /\ tmp = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })

(* The following formula holds true in the last state and violates the invariant *)
InvariantViolation == lock

================================================================================
(* Created by Apalache on Mon Dec 07 20:09:46 GMT 2026 *)
(* https://github.com/apalache-mc/apalache *)
