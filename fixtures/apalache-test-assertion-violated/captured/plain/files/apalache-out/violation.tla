---------------------------- MODULE counterexample ----------------------------

EXTENDS ApaCounterTest

(* Constant initialization state *)
ConstInit == Increments = 2 /\ Procs = { "p1", "p2" } /\ UseLock = TRUE

(* Initial state [_transition(0)] *)
State0 ==
  Increments = 2
    /\ Procs = { "p1", "p2" }
    /\ UseLock = TRUE
    /\ counter = 0
    /\ done = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })
    /\ lock = TRUE
    /\ pc = SetAsFun({ <<"p1", "Acquire">>, <<"p2", "Write">> })
    /\ tmp = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })

(* State1 [_transition(5)] *)
State1 ==
  Increments = 2
    /\ Procs = { "p1", "p2" }
    /\ UseLock = TRUE
    /\ counter = 1
    /\ done = SetAsFun({ <<"p1", 0>>, <<"p2", 1>> })
    /\ lock = FALSE
    /\ pc = SetAsFun({ <<"p1", "Acquire">>, <<"p2", "Loop">> })
    /\ tmp = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })

(* The following formula holds true in the last state and violates the invariant *)
InvariantViolation == ~(counter' = counter + 2)

================================================================================
(* Created by Apalache on Mon Dec 07 20:10:12 GMT 2026 *)
(* https://github.com/apalache-mc/apalache *)
