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
    /\ pc = SetAsFun({ <<"p1", "Loop">>, <<"p2", "Acquire">> })
    /\ tmp = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })

(* State2 [_transition(1)] *)
State2 ==
  Increments = 2
    /\ Procs = { "p1", "p2" }
    /\ UseLock = FALSE
    /\ counter = 0
    /\ done = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })
    /\ lock = FALSE
    /\ pc = SetAsFun({ <<"p1", "Acquire">>, <<"p2", "Acquire">> })
    /\ tmp = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })

(* State3 [_transition(3)] *)
State3 ==
  Increments = 2
    /\ Procs = { "p1", "p2" }
    /\ UseLock = FALSE
    /\ counter = 0
    /\ done = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })
    /\ lock = TRUE
    /\ pc = SetAsFun({ <<"p1", "Acquire">>, <<"p2", "Read">> })
    /\ tmp = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })

(* State4 [_transition(4)] *)
State4 ==
  Increments = 2
    /\ Procs = { "p1", "p2" }
    /\ UseLock = FALSE
    /\ counter = 0
    /\ done = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })
    /\ lock = TRUE
    /\ pc = SetAsFun({ <<"p1", "Acquire">>, <<"p2", "Write">> })
    /\ tmp = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })

(* State5 [_transition(3)] *)
State5 ==
  Increments = 2
    /\ Procs = { "p1", "p2" }
    /\ UseLock = FALSE
    /\ counter = 0
    /\ done = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })
    /\ lock = TRUE
    /\ pc = SetAsFun({ <<"p1", "Read">>, <<"p2", "Write">> })
    /\ tmp = SetAsFun({ <<"p1", 0>>, <<"p2", 0>> })

(* The following formula holds true in the last state and violates the invariant *)
InvariantViolation ==
  Skolem((\E p_2 \in Procs:
    Skolem((\E q_2 \in Procs:
      (pc[p_2] \in { "Read", "Write" } /\ pc[q_2] \in { "Read", "Write" })
        /\ ~(p_2 = q_2)))))

================================================================================
(* Created by Apalache on Mon Dec 07 20:10:08 GMT 2026 *)
(* https://github.com/apalache-mc/apalache *)
