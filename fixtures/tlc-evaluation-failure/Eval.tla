---- MODULE Eval ----
\* A counter from zero to two, and one operator per place TLC evaluates an
\* expression. Each compares the integer x with a string, which TLC cannot
\* evaluate; the configurations select one place each.
EXTENDS Naturals

VARIABLE x

Init == x = 0

Next == x < 2 /\ x' = x + 1

BadInit == x = 0 /\ x /= "zero"

BadNext == x < 2 /\ x' = x + 1 /\ x' /= "one"

BadInvariant == x /= "two"

\* The same, evaluated without error in the initial state (x = 0 short-circuits).
BadInvariantLater == x = 0 \/ x /= "two"

BadLiveness == <>(x = "two")

BadLivenessLater == <>(x > 0 /\ x = "two")

BadPostcondition == x = 1

====
