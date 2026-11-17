---- MODULE Initial ----
\* A counter that starts at zero; Positive, which says it is above zero, is
\* false in the initial state, checked as an invariant or as a property.
EXTENDS Naturals

VARIABLE x

Init == x = 0

Next == x < 2 /\ x' = x + 1

Spec == Init /\ [][Next]_x

Positive == x > 0

====
