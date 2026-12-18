---- MODULE Counter_TTrace_1794895761 ----
EXTENDS Sequences, TLCExt, Counter, Toolbox, Naturals, TLC, Counter_TEConstants

_expression ==
    LET Counter_TEExpression == INSTANCE Counter_TEExpression
    IN Counter_TEExpression!expression
----

_trace ==
    LET Counter_TETrace == INSTANCE Counter_TETrace
    IN Counter_TETrace!trace
----

_prop ==
    ~<>[](
        pc = ((p1 :> "Loop" @@ p2 :> "Done"))
        /\
        tmp = ((p1 :> 3 @@ p2 :> 1))
        /\
        lock = (FALSE)
        /\
        counter = (4)
        /\
        done = ((p1 :> 2 @@ p2 :> 2))
    )
----

_init ==
    /\ counter = _TETrace[1].counter
    /\ done = _TETrace[1].done
    /\ lock = _TETrace[1].lock
    /\ pc = _TETrace[1].pc
    /\ tmp = _TETrace[1].tmp
----

_next ==
    /\ \E i,j \in DOMAIN _TETrace:
        /\ \/ /\ j = i + 1
              /\ i = TLCGet("level")
        /\ counter  = _TETrace[i].counter
        /\ counter' = _TETrace[j].counter
        /\ done  = _TETrace[i].done
        /\ done' = _TETrace[j].done
        /\ lock  = _TETrace[i].lock
        /\ lock' = _TETrace[j].lock
        /\ pc  = _TETrace[i].pc
        /\ pc' = _TETrace[j].pc
        /\ tmp  = _TETrace[i].tmp
        /\ tmp' = _TETrace[j].tmp

\* Uncomment the ASSUME below to write the states of the error trace
\* to the given file in Json format. Note that you can pass any tuple
\* to `JsonSerialize`. For example, a sub-sequence of _TETrace.
    \* ASSUME
    \*     LET J == INSTANCE Json
    \*         IN J!JsonSerialize("Counter_TTrace_1794895761.json", _TETrace)

=============================================================================

 Note that you can extract this module `Counter_TEExpression`
  to a dedicated file to reuse `expression` (the module in the 
  dedicated `Counter_TEExpression.tla` file takes precedence 
  over the module `Counter_TEExpression` below).

---- MODULE Counter_TEExpression ----
EXTENDS Sequences, TLCExt, Counter, Toolbox, Naturals, TLC, Counter_TEConstants

expression == 
    [
        \* To hide variables of the `Counter` spec from the error trace,
        \* remove the variables below.  The trace will be written in the order
        \* of the fields of this record.
        counter |-> counter
        ,done |-> done
        ,lock |-> lock
        ,pc |-> pc
        ,tmp |-> tmp
        
        \* Put additional constant-, state-, and action-level expressions here:
        \* ,_stateNumber |-> _TEPosition
        \* ,_counterUnchanged |-> counter = counter'
        
        \* Format the `counter` variable as Json value.
        \* ,_counterJson |->
        \*     LET J == INSTANCE Json
        \*     IN J!ToJson(counter)
        
        \* Lastly, you may build expressions over arbitrary sets of states by
        \* leveraging the _TETrace operator.  For example, this is how to
        \* count the number of times a spec variable changed up to the current
        \* state in the trace.
        \* ,_counterModCount |->
        \*     LET F[s \in DOMAIN _TETrace] ==
        \*         IF s = 1 THEN 0
        \*         ELSE IF _TETrace[s].counter # _TETrace[s-1].counter
        \*             THEN 1 + F[s-1] ELSE F[s-1]
        \*     IN F[_TEPosition - 1]
    ]

=============================================================================



Parsing and semantic processing can take forever if the trace below is long.
 In this case, it is advised to uncomment the module below to deserialize the
 trace from a generated binary file.

\*
\*---- MODULE Counter_TETrace ----
\*EXTENDS IOUtils, Counter, TLC, Counter_TEConstants
\*
\*trace == IODeserialize("Counter_TTrace_1794895761.bin", TRUE)
\*
\*=============================================================================
\*

---- MODULE Counter_TETrace ----
EXTENDS Counter, TLC, Counter_TEConstants

trace == 
    <<
    ([pc |-> (p1 :> "Loop" @@ p2 :> "Loop"),tmp |-> (p1 :> 0 @@ p2 :> 0),lock |-> FALSE,counter |-> 0,done |-> (p1 :> 0 @@ p2 :> 0)]),
    ([pc |-> (p1 :> "Loop" @@ p2 :> "Acquire"),tmp |-> (p1 :> 0 @@ p2 :> 0),lock |-> FALSE,counter |-> 0,done |-> (p1 :> 0 @@ p2 :> 0)]),
    ([pc |-> (p1 :> "Acquire" @@ p2 :> "Acquire"),tmp |-> (p1 :> 0 @@ p2 :> 0),lock |-> FALSE,counter |-> 0,done |-> (p1 :> 0 @@ p2 :> 0)]),
    ([pc |-> (p1 :> "Acquire" @@ p2 :> "Read"),tmp |-> (p1 :> 0 @@ p2 :> 0),lock |-> TRUE,counter |-> 0,done |-> (p1 :> 0 @@ p2 :> 0)]),
    ([pc |-> (p1 :> "Acquire" @@ p2 :> "Write"),tmp |-> (p1 :> 0 @@ p2 :> 0),lock |-> TRUE,counter |-> 0,done |-> (p1 :> 0 @@ p2 :> 0)]),
    ([pc |-> (p1 :> "Acquire" @@ p2 :> "Loop"),tmp |-> (p1 :> 0 @@ p2 :> 0),lock |-> FALSE,counter |-> 1,done |-> (p1 :> 0 @@ p2 :> 1)]),
    ([pc |-> (p1 :> "Acquire" @@ p2 :> "Acquire"),tmp |-> (p1 :> 0 @@ p2 :> 0),lock |-> FALSE,counter |-> 1,done |-> (p1 :> 0 @@ p2 :> 1)]),
    ([pc |-> (p1 :> "Acquire" @@ p2 :> "Read"),tmp |-> (p1 :> 0 @@ p2 :> 0),lock |-> TRUE,counter |-> 1,done |-> (p1 :> 0 @@ p2 :> 1)]),
    ([pc |-> (p1 :> "Acquire" @@ p2 :> "Write"),tmp |-> (p1 :> 0 @@ p2 :> 1),lock |-> TRUE,counter |-> 1,done |-> (p1 :> 0 @@ p2 :> 1)]),
    ([pc |-> (p1 :> "Acquire" @@ p2 :> "Loop"),tmp |-> (p1 :> 0 @@ p2 :> 1),lock |-> FALSE,counter |-> 2,done |-> (p1 :> 0 @@ p2 :> 2)]),
    ([pc |-> (p1 :> "Read" @@ p2 :> "Loop"),tmp |-> (p1 :> 0 @@ p2 :> 1),lock |-> TRUE,counter |-> 2,done |-> (p1 :> 0 @@ p2 :> 2)]),
    ([pc |-> (p1 :> "Write" @@ p2 :> "Loop"),tmp |-> (p1 :> 2 @@ p2 :> 1),lock |-> TRUE,counter |-> 2,done |-> (p1 :> 0 @@ p2 :> 2)]),
    ([pc |-> (p1 :> "Loop" @@ p2 :> "Loop"),tmp |-> (p1 :> 2 @@ p2 :> 1),lock |-> FALSE,counter |-> 3,done |-> (p1 :> 1 @@ p2 :> 2)]),
    ([pc |-> (p1 :> "Loop" @@ p2 :> "Done"),tmp |-> (p1 :> 2 @@ p2 :> 1),lock |-> FALSE,counter |-> 3,done |-> (p1 :> 1 @@ p2 :> 2)]),
    ([pc |-> (p1 :> "Acquire" @@ p2 :> "Done"),tmp |-> (p1 :> 2 @@ p2 :> 1),lock |-> FALSE,counter |-> 3,done |-> (p1 :> 1 @@ p2 :> 2)]),
    ([pc |-> (p1 :> "Read" @@ p2 :> "Done"),tmp |-> (p1 :> 2 @@ p2 :> 1),lock |-> TRUE,counter |-> 3,done |-> (p1 :> 1 @@ p2 :> 2)]),
    ([pc |-> (p1 :> "Write" @@ p2 :> "Done"),tmp |-> (p1 :> 3 @@ p2 :> 1),lock |-> TRUE,counter |-> 3,done |-> (p1 :> 1 @@ p2 :> 2)]),
    ([pc |-> (p1 :> "Loop" @@ p2 :> "Done"),tmp |-> (p1 :> 3 @@ p2 :> 1),lock |-> FALSE,counter |-> 4,done |-> (p1 :> 2 @@ p2 :> 2)])
    >>
----


=============================================================================

---- MODULE Counter_TEConstants ----
EXTENDS Counter

CONSTANTS p1, p2

=============================================================================

---- CONFIG Counter_TTrace_1794895761 ----
CONSTANTS
    Procs = { p1 , p2 }
    Increments = 2
    UseLock = TRUE
    p1 = p1
    p2 = p2

PROPERTY
    _prop

CHECK_DEADLOCK
    \* CHECK_DEADLOCK off because of PROPERTY or INVARIANT above.
    FALSE

INIT
    _init

NEXT
    _next

CONSTANT
    _TETrace <- _trace

ALIAS
    _expression
=============================================================================
\* Generated on Tue Nov 17 06:09:22 GMT 2026