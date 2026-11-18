------------------------------ MODULE Grid ------------------------------
\* Stress model for WS-00021: a state (x, y) is reachable by paths of every
\* length from max(x, y) to x + y, so a multi-worker BFS that expands a deeper
\* state before a shallower one can record a larger level for it.
EXTENDS Naturals

CONSTANT N

VARIABLES x, y

vars == << x, y >>

Init == x = 0 /\ y = 0

StepX == x < N /\ x' = x + 1 /\ UNCHANGED y
StepY == y < N /\ y' = y + 1 /\ UNCHANGED x
StepXY == x < N /\ y < N /\ x' = x + 1 /\ y' = y + 1

Next == StepX \/ StepY \/ StepXY

Spec == Init /\ [][Next]_vars

TypeOK == x \in 0..N /\ y \in 0..N

=============================================================================
