---------------------------- MODULE counterexample ----------------------------

EXTENDS ApaDeadlock

(* Constant initialization state *)
ConstInit == TRUE

(* Initial state [_transition(0)] *)
State0 == x = 0

(* State1 [_transition(0)] *)
State1 == x = 1

(* State2 [_transition(0)] *)
State2 == x = 2

(* The following formula holds true in the last state and violates the invariant *)
InvariantViolation == TRUE

================================================================================
(* Created by Apalache on Mon Dec 07 20:08:56 GMT 2026 *)
(* https://github.com/apalache-mc/apalache *)
