---- MODULE Possible ----
\* A counter from zero to three; Reached claims that seven is reachable.
EXTENDS Naturals

VARIABLE x

Init == x = 0

Next == x < 3 /\ x' = x + 1

Spec == Init /\ [][Next]_x

Reached == x = 7

====
