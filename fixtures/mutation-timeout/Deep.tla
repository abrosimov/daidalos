---- MODULE Deep ----
\* A counter that violates BelowLimit only after a hundred million steps: the
\* contrast exists, but no deadline a check sets is long enough to reach it.
EXTENDS Naturals

VARIABLE x

Init == x = 0

Next == x' = x + 1

Spec == Init /\ [][Next]_x

BelowLimit == x < 100000000

====
