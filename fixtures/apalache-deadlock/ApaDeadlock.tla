---- MODULE ApaDeadlock ----
\* A counter that stops at two: the state x = 2 has no successor.
EXTENDS Integers

VARIABLE
    \* @type: Int;
    x

Init == x = 0

Next == x < 2 /\ x' = x + 1

====
