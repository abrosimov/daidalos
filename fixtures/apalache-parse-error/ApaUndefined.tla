---- MODULE ApaUndefined ----
EXTENDS Integers

VARIABLE
    \* @type: Int;
    x

Init == x = 0

Next == x' = y + 1

====
