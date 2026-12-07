---------------------------- MODULE counterexample ----------------------------

EXTENDS ApaSteps

(* Constant initialization state *)
ConstInit == TRUE

(* Initial state [_transition(0)] *)
State0 == x = 0

(* State1 [_transition(0)] *)
State1 == x = 1

(* State2 [_transition(0)] *)
State2 == x = 2

(* The following formula holds true in the last state and violates the invariant *)
InvariantViolation ==
  LET Call_hist == <<[x |-> id_C_5], [x |-> id_C_10], [x |-> id_C_14]>> IN
  Len((Call_hist)) >= 3

================================================================================
(* Created by Apalache on Mon Dec 07 20:09:57 GMT 2026 *)
(* https://github.com/apalache-mc/apalache *)
