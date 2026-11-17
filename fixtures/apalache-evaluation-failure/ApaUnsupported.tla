---- MODULE ApaUnsupported ----
\* Two invariants Apalache cannot evaluate: one uses ENABLED, which Apalache
\* does not support, the other filters an infinite set.
EXTENDS Integers

VARIABLE
    \* @type: Int;
    x

Init == x = 0

Next == x < 2 /\ x' = x + 1

CanStep == ENABLED Next

ChosenAboveTwo == x /= CHOOSE n \in Nat : n > 2

====
