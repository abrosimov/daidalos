------------------------------ MODULE Counter ------------------------------
(***************************************************************************)
(* Processes increment a shared counter. An increment takes two steps: it  *)
(* reads the counter, then writes the value read plus one, so two          *)
(* processes inside it at once can lose an increment. A lock keeps them    *)
(* apart. UseLock = FALSE models the algorithm with the lock removed.      *)
(***************************************************************************)
EXTENDS Naturals

CONSTANTS
    Procs,       \* the processes
    Increments,  \* how many increments each process makes
    UseLock      \* whether a process waits for the lock before it enters

ASSUME CounterAssumption == Increments \in Nat /\ UseLock \in BOOLEAN

(* --algorithm Counter
variables
    counter = 0,
    lock = FALSE;

process worker \in Procs
variables
    tmp = 0,
    done = 0;
begin
  Loop:
    while done < Increments do
      Acquire:
        await UseLock => ~lock;
        lock := TRUE;
      Read:
        tmp := counter;
      Write:
        counter := tmp + 1;
        done := done + 1;
        lock := FALSE;
    end while;
    goto Done;
end process;
end algorithm; *)

\* BEGIN TRANSLATION
VARIABLES pc, counter, lock, tmp, done

vars == << pc, counter, lock, tmp, done >>

ProcSet == (Procs)

Init == (* Global variables *)
        /\ counter = 0
        /\ lock = FALSE
        (* Process worker *)
        /\ tmp = [self \in Procs |-> 0]
        /\ done = [self \in Procs |-> 0]
        /\ pc = [self \in ProcSet |-> "Loop"]

Loop(self) == /\ pc[self] = "Loop"
              /\ IF done[self] < Increments
                    THEN /\ pc' = [pc EXCEPT ![self] = "Acquire"]
                    ELSE /\ pc' = [pc EXCEPT ![self] = "Done"]
              /\ UNCHANGED << counter, lock, tmp, done >>

Acquire(self) == /\ pc[self] = "Acquire"
                 /\ UseLock => ~lock
                 /\ lock' = TRUE
                 /\ pc' = [pc EXCEPT ![self] = "Read"]
                 /\ UNCHANGED << counter, tmp, done >>

Read(self) == /\ pc[self] = "Read"
              /\ tmp' = [tmp EXCEPT ![self] = counter]
              /\ pc' = [pc EXCEPT ![self] = "Write"]
              /\ UNCHANGED << counter, lock, done >>

Write(self) == /\ pc[self] = "Write"
               /\ counter' = tmp[self] + 1
               /\ done' = [done EXCEPT ![self] = done[self] + 1]
               /\ lock' = FALSE
               /\ pc' = [pc EXCEPT ![self] = "Loop"]
               /\ tmp' = tmp

worker(self) == Loop(self) \/ Acquire(self) \/ Read(self) \/ Write(self)

(* Allow infinite stuttering to prevent deadlock on termination. *)
Terminating == /\ \A self \in ProcSet: pc[self] = "Done"
               /\ UNCHANGED vars

Next == (\E self \in Procs: worker(self))
           \/ Terminating

Spec == Init /\ [][Next]_vars

Termination == <>(\A self \in ProcSet: pc[self] = "Done")

\* END TRANSLATION

TypeOK ==
    /\ counter \in Nat
    /\ lock \in BOOLEAN
    /\ tmp \in [Procs -> Nat]
    /\ done \in [Procs -> 0..Increments]
    /\ pc \in [Procs -> {"Loop", "Acquire", "Read", "Write", "Done"}]

\* The labels between taking the lock and giving it back.
CriticalSection == {"Read", "Write"}

\* Mutation: MutualExclusion renamed to Mutex; the check still names MutualExclusion.
Mutex ==
    \A p, q \in Procs :
        pc[p] \in CriticalSection /\ pc[q] \in CriticalSection => p = q

\* Some process is always unfinished. Counter_done.cfg checks it so that TLC
\* reports it violated: the trace is the witness that every process can finish.
NeverAllDone == \E p \in Procs : pc[p] /= "Done"

=============================================================================
