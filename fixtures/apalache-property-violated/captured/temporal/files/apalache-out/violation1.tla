---------------------------- MODULE counterexample ----------------------------

EXTENDS ApaSteps

(* Constant initialization state *)
ConstInit == TRUE

(* Initial state [_transition(0)] *)
(* State0 ==
  __InLoop = FALSE
    /\ __NeverThree_init = FALSE
    /\ __saved_□(x ≠ 3) = FALSE
    /\ __saved_x = 0
    /\ □(x ≠ 3) = FALSE
    /\ __temporal_t_1_unroll = TRUE
    /\ __temporal_t_1_unroll_prev = TRUE
    /\ x = 0 *)
State0 ==
  __InLoop = FALSE
    /\ __NeverThree_init = FALSE
    /\ __saved___temporal_t_1 = FALSE
    /\ __saved_x = 0
    /\ __temporal_t_1 = FALSE
    /\ __temporal_t_1_unroll = TRUE
    /\ __temporal_t_1_unroll_prev = TRUE
    /\ x = 0

(* State1 [_transition(0)] *)
(* State1 ==
  __InLoop = FALSE
    /\ __NeverThree_init = FALSE
    /\ __saved_□(x ≠ 3) = FALSE
    /\ __saved_x = 0
    /\ □(x ≠ 3) = FALSE
    /\ __temporal_t_1_unroll = TRUE
    /\ __temporal_t_1_unroll_prev = TRUE
    /\ x = 1 *)
State1 ==
  __InLoop = FALSE
    /\ __NeverThree_init = FALSE
    /\ __saved___temporal_t_1 = FALSE
    /\ __saved_x = 0
    /\ __temporal_t_1 = FALSE
    /\ __temporal_t_1_unroll = TRUE
    /\ __temporal_t_1_unroll_prev = TRUE
    /\ x = 1

(* State2 [_transition(0)] *)
(* State2 ==
  __InLoop = FALSE
    /\ __NeverThree_init = FALSE
    /\ __saved_□(x ≠ 3) = FALSE
    /\ __saved_x = 0
    /\ □(x ≠ 3) = FALSE
    /\ __temporal_t_1_unroll = TRUE
    /\ __temporal_t_1_unroll_prev = TRUE
    /\ x = 2 *)
State2 ==
  __InLoop = FALSE
    /\ __NeverThree_init = FALSE
    /\ __saved___temporal_t_1 = FALSE
    /\ __saved_x = 0
    /\ __temporal_t_1 = FALSE
    /\ __temporal_t_1_unroll = TRUE
    /\ __temporal_t_1_unroll_prev = TRUE
    /\ x = 2

(* State3 [_transition(0)] *)
(* State3 ==
  __InLoop = FALSE
    /\ __NeverThree_init = FALSE
    /\ __saved_□(x ≠ 3) = FALSE
    /\ __saved_x = 0
    /\ □(x ≠ 3) = FALSE
    /\ __temporal_t_1_unroll = FALSE
    /\ __temporal_t_1_unroll_prev = TRUE
    /\ x = 3 *)
State3 ==
  __InLoop = FALSE
    /\ __NeverThree_init = FALSE
    /\ __saved___temporal_t_1 = FALSE
    /\ __saved_x = 0
    /\ __temporal_t_1 = FALSE
    /\ __temporal_t_1_unroll = FALSE
    /\ __temporal_t_1_unroll_prev = TRUE
    /\ x = 3

(* State4 [_transition(3)] *)
(* State4 ==
  __InLoop = TRUE
    /\ __NeverThree_init = FALSE
    /\ __saved_□(x ≠ 3) = FALSE
    /\ __saved_x = 3
    /\ □(x ≠ 3) = FALSE
    /\ __temporal_t_1_unroll = FALSE
    /\ __temporal_t_1_unroll_prev = FALSE
    /\ x = 3 *)
State4 ==
  __InLoop = TRUE
    /\ __NeverThree_init = FALSE
    /\ __saved___temporal_t_1 = FALSE
    /\ __saved_x = 3
    /\ __temporal_t_1 = FALSE
    /\ __temporal_t_1_unroll = FALSE
    /\ __temporal_t_1_unroll_prev = FALSE
    /\ x = 3

(* The following formula holds true in the last state and violates the invariant *)
(* InvariantViolation ==
  (__InLoop
      /\ x = __saved_x
      /\ □(x ≠ 3) = __saved_□(x ≠ 3)
      /\ (~__temporal_t_1_unroll \/ □(x ≠ 3))
      /\ __temporal_t_1_unroll_prev = __temporal_t_1_unroll)
    /\ ~__NeverThree_init *)
InvariantViolation ==
  (__InLoop
      /\ x = __saved_x
      /\ __temporal_t_1 = __saved___temporal_t_1
      /\ (~__temporal_t_1_unroll \/ __temporal_t_1)
      /\ __temporal_t_1_unroll_prev = __temporal_t_1_unroll)
    /\ ~__NeverThree_init

================================================================================
(* Created by Apalache on Mon Dec 07 20:10:00 GMT 2026 *)
(* https://github.com/apalache-mc/apalache *)
