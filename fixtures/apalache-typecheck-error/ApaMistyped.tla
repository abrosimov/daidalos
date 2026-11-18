---- MODULE ApaMistyped ----
\* An integer variable compared with a string.
EXTENDS Integers

VARIABLE
    \* @type: Int;
    x

Init == x = 0

Next == x' = x + 1

Mistyped == x = "zero"

====
