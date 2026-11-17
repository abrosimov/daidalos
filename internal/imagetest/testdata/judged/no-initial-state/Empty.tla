---- MODULE Empty ----
\* A counter that starts at any value of Start. Empty.cfg makes Start empty, so
\* TLC checks no state and still reports that no error has been found.
EXTENDS Naturals

CONSTANT Start

VARIABLE x

Init == x \in Start

Next == x' = x + 1

Spec == Init /\ [][Next]_x

TypeOK == x \in Nat

====
