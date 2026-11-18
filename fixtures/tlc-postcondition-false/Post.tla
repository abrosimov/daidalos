---- MODULE Post ----
\* A counter from zero to three: four distinct states. The postcondition,
\* evaluated once the search ends, claims five.
EXTENDS Naturals, TLC

VARIABLE x

Init == x = 0

Next == x < 3 /\ x' = x + 1

Spec == Init /\ [][Next]_x

FiveStates == TLCGet("stats").distinct = 5

====
