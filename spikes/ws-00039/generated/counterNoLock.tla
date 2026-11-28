----------------------------- MODULE counterNoLock -----------------------------

EXTENDS Integers, Sequences, FiniteSets, TLC, Apalache, Variants

VARIABLE
  (*
    @type: Int;
  *)
  counterNoLock_counter_counter

VARIABLE
  (*
    @type: Bool;
  *)
  counterNoLock_counter_lock

VARIABLE
  (*
    @type: (Str -> Int);
  *)
  counterNoLock_counter_tmp

(*
  @type: (() => Set(Str));
*)
counterNoLock_counter_Procs == { "p1", "p2" }

VARIABLE
  (*
    @type: (Str -> Int);
  *)
  counterNoLock_counter_done

VARIABLE
  (*
    @type: (Str -> Str);
  *)
  counterNoLock_counter_pc

(*
  @type: (() => Int);
*)
counterNoLock_counter_Increments == 2

(*
  @type: (() => Bool);
*)
counterNoLock_counter_UseLock == FALSE

(*
  @type: (() => Set(Str));
*)
counterNoLock_counter_CriticalSection == { "Read", "Write" }

(*
  @type: (() => Bool);
*)
counterNoLock_counter_init ==
  counterNoLock_counter_counter = 0
    /\ counterNoLock_counter_lock = FALSE
    /\ counterNoLock_counter_tmp
      = [ counterNoLock_counter___33 \in counterNoLock_counter_Procs |-> 0 ]
    /\ counterNoLock_counter_done
      = [ counterNoLock_counter___40 \in counterNoLock_counter_Procs |-> 0 ]
    /\ counterNoLock_counter_pc
      = [
        counterNoLock_counter___47 \in counterNoLock_counter_Procs |->
          "Loop"
      ]

(*
  @type: ((Str) => Bool);
*)
counterNoLock_counter_loopStep(counterNoLock_counter_self_90) ==
  counterNoLock_counter_pc[counterNoLock_counter_self_90] = "Loop"
    /\ counterNoLock_counter_pc'
      := (IF counterNoLock_counter_done[counterNoLock_counter_self_90]
        < counterNoLock_counter_Increments
      THEN [
        counterNoLock_counter_pc EXCEPT
          ![counterNoLock_counter_self_90] = "Acquire"
      ]
      ELSE [
        counterNoLock_counter_pc EXCEPT
          ![counterNoLock_counter_self_90] = "Done"
      ])
    /\ counterNoLock_counter_counter' := counterNoLock_counter_counter
    /\ counterNoLock_counter_lock' := counterNoLock_counter_lock
    /\ counterNoLock_counter_tmp' := counterNoLock_counter_tmp
    /\ counterNoLock_counter_done' := counterNoLock_counter_done

(*
  @type: ((Str) => Bool);
*)
counterNoLock_counter_acquire(counterNoLock_counter_self_123) ==
  counterNoLock_counter_pc[counterNoLock_counter_self_123] = "Acquire"
    /\ (counterNoLock_counter_UseLock => ~counterNoLock_counter_lock)
    /\ counterNoLock_counter_lock' := TRUE
    /\ counterNoLock_counter_pc'
      := [
        counterNoLock_counter_pc EXCEPT
          ![counterNoLock_counter_self_123] = "Read"
      ]
    /\ counterNoLock_counter_counter' := counterNoLock_counter_counter
    /\ counterNoLock_counter_tmp' := counterNoLock_counter_tmp
    /\ counterNoLock_counter_done' := counterNoLock_counter_done

(*
  @type: ((Str) => Bool);
*)
counterNoLock_counter_readStep(counterNoLock_counter_self_155) ==
  counterNoLock_counter_pc[counterNoLock_counter_self_155] = "Read"
    /\ counterNoLock_counter_tmp'
      := [
        counterNoLock_counter_tmp EXCEPT
          ![counterNoLock_counter_self_155] = counterNoLock_counter_counter
      ]
    /\ counterNoLock_counter_pc'
      := [
        counterNoLock_counter_pc EXCEPT
          ![counterNoLock_counter_self_155] = "Write"
      ]
    /\ counterNoLock_counter_counter' := counterNoLock_counter_counter
    /\ counterNoLock_counter_lock' := counterNoLock_counter_lock
    /\ counterNoLock_counter_done' := counterNoLock_counter_done

(*
  @type: ((Str) => Bool);
*)
counterNoLock_counter_writeStep(counterNoLock_counter_self_195) ==
  counterNoLock_counter_pc[counterNoLock_counter_self_195] = "Write"
    /\ counterNoLock_counter_counter'
      := counterNoLock_counter_tmp[counterNoLock_counter_self_195] + 1
    /\ counterNoLock_counter_done'
      := [
        counterNoLock_counter_done EXCEPT
          ![counterNoLock_counter_self_195] =
            counterNoLock_counter_done[counterNoLock_counter_self_195] + 1
      ]
    /\ counterNoLock_counter_lock' := FALSE
    /\ counterNoLock_counter_pc'
      := [
        counterNoLock_counter_pc EXCEPT
          ![counterNoLock_counter_self_195] = "Loop"
      ]
    /\ counterNoLock_counter_tmp' := counterNoLock_counter_tmp

(*
  @type: (() => Bool);
*)
counterNoLock_counter_allDone ==
  \A counterNoLock_counter_p_218 \in counterNoLock_counter_Procs:
    counterNoLock_counter_pc[counterNoLock_counter_p_218] = "Done"

(*
  @type: (() => Bool);
*)
counterNoLock_counter_MutualExclusion ==
  \A counterNoLock_counter_quintTupledLambdaParam323_332 \in counterNoLock_counter_Procs
    \X counterNoLock_counter_Procs:
    LET (*
      @type: (() => Str);
    *)
    counterNoLock_counter_q ==
      counterNoLock_counter_quintTupledLambdaParam323_332[2]
    IN
    LET (*
      @type: (() => Str);
    *)
    counterNoLock_counter_p ==
      counterNoLock_counter_quintTupledLambdaParam323_332[1]
    IN
    counterNoLock_counter_pc[(counterNoLock_counter_p)]
        \in counterNoLock_counter_CriticalSection
      /\ counterNoLock_counter_pc[(counterNoLock_counter_q)]
        \in counterNoLock_counter_CriticalSection
      => counterNoLock_counter_p = counterNoLock_counter_q

(*
  @type: (() => Bool);
*)
q_init == counterNoLock_counter_init

(*
  @type: ((Str) => Bool);
*)
counterNoLock_counter_worker(counterNoLock_counter_self_209) ==
  counterNoLock_counter_loopStep(counterNoLock_counter_self_209)
    \/ counterNoLock_counter_acquire(counterNoLock_counter_self_209)
    \/ counterNoLock_counter_readStep(counterNoLock_counter_self_209)
    \/ counterNoLock_counter_writeStep(counterNoLock_counter_self_209)

(*
  @type: (() => Bool);
*)
counterNoLock_counter_terminating ==
  counterNoLock_counter_allDone
    /\ counterNoLock_counter_pc' := counterNoLock_counter_pc
    /\ counterNoLock_counter_counter' := counterNoLock_counter_counter
    /\ counterNoLock_counter_lock' := counterNoLock_counter_lock
    /\ counterNoLock_counter_tmp' := counterNoLock_counter_tmp
    /\ counterNoLock_counter_done' := counterNoLock_counter_done

(*
  @type: (() => Bool);
*)
q_inv == counterNoLock_counter_MutualExclusion

(*
  @type: (() => Bool);
*)
counterNoLock_counter_step ==
  (\E counterNoLock_counter_self \in counterNoLock_counter_Procs:
      counterNoLock_counter_worker(counterNoLock_counter_self))
    \/ counterNoLock_counter_terminating

(*
  @type: (() => Bool);
*)
q_step == counterNoLock_counter_step

================================================================================
