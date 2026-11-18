---- MODULE Endless ----
\* A counter with no bound: TLC's search never ends.
EXTENDS Naturals

VARIABLE x

Init == x = 0

Next == x' = x + 1

Spec == Init /\ [][Next]_x

====
