--------------------------- MODULE ApaCounterMin ---------------------------
(***************************************************************************)
(* The entry module Apalache reads. Apalache needs a type on every         *)
(* constant and variable, and the PlusCal translator erases any type       *)
(* written inside the algorithm, so the types are declared here and        *)
(* Counter is instantiated unchanged. A variable added to the algorithm    *)
(* and not declared here makes this module fail to parse.                  *)
(***************************************************************************)
CONSTANTS
    \* @type: Set(Str);
    Procs,
    \* @type: Int;
    Increments,
    \* @type: Bool;
    UseLock

VARIABLES
    \* @type: Str -> Str;
    pc,
    \* @type: Int;
    counter,
    \* @type: Bool;
    lock,
    \* @type: Str -> Int;
    tmp,
    \* @type: Str -> Int;
    done

INSTANCE Counter

\* The instance of Counter.cfg: two processes, two increments each, with the
\* lock. Apalache's test command reads no configuration file, so every
\* Apalache check takes its constants from an operator of this module.
CInit ==
    /\ Procs = {"p1", "p2"}
    /\ Increments = 2
    /\ UseLock = TRUE

\* Mutation: a second invariant, violated as soon as a process takes the lock.
LockNeverTaken == ~lock

\* The instance of Counter_nolock.cfg: the same, with the lock removed.
CInitNoLock ==
    /\ Procs = {"p1", "p2"}
    /\ Increments = 2
    /\ UseLock = FALSE

\* One process holds the lock, has read the counter and is about to write;
\* every other process waits for the lock.
TestBefore ==
    /\ counter \in 0..Increments
    /\ lock = TRUE
    /\ done = [p \in Procs |-> 0]
    /\ \E w \in Procs :
        /\ pc = [p \in Procs |-> IF p = w THEN "Write" ELSE "Acquire"]
        /\ tmp = [p \in Procs |-> IF p = w THEN counter ELSE 0]

\* Whichever step the system takes next.
TestAction == Next

\* The step was the holder's write: the counter went up by exactly one and
\* the lock is free.
TestAssertion == counter' = counter + 1 /\ ~lock'

=============================================================================
