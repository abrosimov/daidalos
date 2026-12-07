---------------------------- MODULE counterexample ----------------------------

EXTENDS ApaSteps

(* Constant initialization state *)
ConstInit == TRUE

(* Initial state [_transition(0)] *)
State0 == x = 0

(* State1 [_transition(0)] *)
State1 == x = 1

(* The following formula holds true in the last state and violates the invariant *)
InvariantViolation == ~(x' = x)

================================================================================
(* Created by Apalache on Mon Dec 07 20:09:54 GMT 2026 *)
(* https://github.com/apalache-mc/apalache *)
