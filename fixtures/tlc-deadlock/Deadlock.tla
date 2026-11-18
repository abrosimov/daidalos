---- MODULE Deadlock ----
\* A counter that stops at two: the state x = 2 has no successor.
EXTENDS Naturals

VARIABLE x

Init == x = 0

Next == x < 2 /\ x' = x + 1

Spec == Init /\ [][Next]_x

====
