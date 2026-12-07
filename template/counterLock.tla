------------------------------ MODULE counterLock ------------------------------

EXTENDS Integers, Sequences, FiniteSets, TLC, Apalache, Variants

VARIABLE
  (*
    @type: Int;
  *)
  counterLock_counter_counter

VARIABLE
  (*
    @type: Bool;
  *)
  counterLock_counter_lock

VARIABLE
  (*
    @type: (Str -> Int);
  *)
  counterLock_counter_tmp

(*
  @type: (() => Set(Str));
*)
counterLock_counter_Procs == { "p1", "p2" }

VARIABLE
  (*
    @type: (Str -> Int);
  *)
  counterLock_counter_done

VARIABLE
  (*
    @type: (Str -> Str);
  *)
  counterLock_counter_pc

(*
  @type: (() => Int);
*)
counterLock_counter_Increments == 2

(*
  @type: (() => Bool);
*)
counterLock_counter_UseLock == TRUE

(*
  @type: (() => Set(Str));
*)
counterLock_counter_CriticalSection == { "Read", "Write" }

(*
  @type: (() => Bool);
*)
counterLock_counter_init ==
  counterLock_counter_counter = 0
    /\ counterLock_counter_lock = FALSE
    /\ counterLock_counter_tmp
      = [ counterLock_counter___33 \in counterLock_counter_Procs |-> 0 ]
    /\ counterLock_counter_done
      = [ counterLock_counter___40 \in counterLock_counter_Procs |-> 0 ]
    /\ counterLock_counter_pc
      = [ counterLock_counter___47 \in counterLock_counter_Procs |-> "Loop" ]

(*
  @type: ((Str) => Bool);
*)
counterLock_counter_loopStep(counterLock_counter_self_90) ==
  counterLock_counter_pc[counterLock_counter_self_90] = "Loop"
    /\ counterLock_counter_pc'
      := (IF counterLock_counter_done[counterLock_counter_self_90]
        < counterLock_counter_Increments
      THEN [
        counterLock_counter_pc EXCEPT
          ![counterLock_counter_self_90] = "Acquire"
      ]
      ELSE [
        counterLock_counter_pc EXCEPT
          ![counterLock_counter_self_90] = "Done"
      ])
    /\ counterLock_counter_counter' := counterLock_counter_counter
    /\ counterLock_counter_lock' := counterLock_counter_lock
    /\ counterLock_counter_tmp' := counterLock_counter_tmp
    /\ counterLock_counter_done' := counterLock_counter_done

(*
  @type: ((Str) => Bool);
*)
counterLock_counter_acquire(counterLock_counter_self_123) ==
  counterLock_counter_pc[counterLock_counter_self_123] = "Acquire"
    /\ (counterLock_counter_UseLock => ~counterLock_counter_lock)
    /\ counterLock_counter_lock' := TRUE
    /\ counterLock_counter_pc'
      := [
        counterLock_counter_pc EXCEPT
          ![counterLock_counter_self_123] = "Read"
      ]
    /\ counterLock_counter_counter' := counterLock_counter_counter
    /\ counterLock_counter_tmp' := counterLock_counter_tmp
    /\ counterLock_counter_done' := counterLock_counter_done

(*
  @type: ((Str) => Bool);
*)
counterLock_counter_readStep(counterLock_counter_self_155) ==
  counterLock_counter_pc[counterLock_counter_self_155] = "Read"
    /\ counterLock_counter_tmp'
      := [
        counterLock_counter_tmp EXCEPT
          ![counterLock_counter_self_155] = counterLock_counter_counter
      ]
    /\ counterLock_counter_pc'
      := [
        counterLock_counter_pc EXCEPT
          ![counterLock_counter_self_155] = "Write"
      ]
    /\ counterLock_counter_counter' := counterLock_counter_counter
    /\ counterLock_counter_lock' := counterLock_counter_lock
    /\ counterLock_counter_done' := counterLock_counter_done

(*
  @type: ((Str) => Bool);
*)
counterLock_counter_writeStep(counterLock_counter_self_195) ==
  counterLock_counter_pc[counterLock_counter_self_195] = "Write"
    /\ counterLock_counter_counter'
      := counterLock_counter_tmp[counterLock_counter_self_195] + 1
    /\ counterLock_counter_done'
      := [
        counterLock_counter_done EXCEPT
          ![counterLock_counter_self_195] =
            counterLock_counter_done[counterLock_counter_self_195] + 1
      ]
    /\ counterLock_counter_lock' := FALSE
    /\ counterLock_counter_pc'
      := [
        counterLock_counter_pc EXCEPT
          ![counterLock_counter_self_195] = "Loop"
      ]
    /\ counterLock_counter_tmp' := counterLock_counter_tmp

(*
  @type: (() => Bool);
*)
counterLock_counter_allDone ==
  \A counterLock_counter_p_218 \in counterLock_counter_Procs:
    counterLock_counter_pc[counterLock_counter_p_218] = "Done"

(*
  @type: (() => Bool);
*)
counterLock_counter_MutualExclusion ==
  \A counterLock_counter_quintTupledLambdaParam302_311 \in counterLock_counter_Procs
    \X counterLock_counter_Procs:
    LET (*
      @type: (() => Str);
    *)
    counterLock_counter_q ==
      counterLock_counter_quintTupledLambdaParam302_311[2]
    IN
    LET (*
      @type: (() => Str);
    *)
    counterLock_counter_p ==
      counterLock_counter_quintTupledLambdaParam302_311[1]
    IN
    counterLock_counter_pc[(counterLock_counter_p)]
        \in counterLock_counter_CriticalSection
      /\ counterLock_counter_pc[(counterLock_counter_q)]
        \in counterLock_counter_CriticalSection
      => counterLock_counter_p = counterLock_counter_q

(*
  @type: ((Str) => Bool);
*)
counterLock_counter_worker(counterLock_counter_self_209) ==
  counterLock_counter_loopStep(counterLock_counter_self_209)
    \/ counterLock_counter_acquire(counterLock_counter_self_209)
    \/ counterLock_counter_readStep(counterLock_counter_self_209)
    \/ counterLock_counter_writeStep(counterLock_counter_self_209)

(*
  @type: (() => Bool);
*)
counterLock_counter_terminating ==
  counterLock_counter_allDone
    /\ counterLock_counter_pc' := counterLock_counter_pc
    /\ counterLock_counter_counter' := counterLock_counter_counter
    /\ counterLock_counter_lock' := counterLock_counter_lock
    /\ counterLock_counter_tmp' := counterLock_counter_tmp
    /\ counterLock_counter_done' := counterLock_counter_done

(*
  @type: (() => Bool);
*)
q_init == counterLock_counter_init

(*
  @type: (() => Bool);
*)
q_inv == counterLock_counter_MutualExclusion

(*
  @type: (() => Bool);
*)
counterLock_counter_Termination == <>counterLock_counter_allDone

(*
  @type: (() => Bool);
*)
counterLock_counter_step ==
  (\E counterLock_counter_self \in counterLock_counter_Procs:
      counterLock_counter_worker(counterLock_counter_self))
    \/ counterLock_counter_terminating

(*
  @type: (() => Bool);
*)
q_step == counterLock_counter_step

(*
  @type: (() => Bool);
*)
counterLock_counter_FairTermination ==
  WF_(<<
    counterLock_counter_pc, counterLock_counter_counter, counterLock_counter_lock,
    counterLock_counter_tmp, counterLock_counter_done
  >>)(counterLock_counter_step)
    => <>counterLock_counter_allDone

(*
  @type: (() => Bool);
*)
q_temporalProps ==
  counterLock_counter_FairTermination /\ counterLock_counter_Termination

================================================================================
