---- MODULE ApaBroken ----
EXTENDS Integers

VARIABLE
    \* @type: Int;
    x

Init == x = 0

Next == x' = x + 1

Bad == x + )

====
