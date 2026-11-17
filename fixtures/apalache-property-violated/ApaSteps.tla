---- MODULE ApaSteps ----
\* A counter from zero to three that then stays at three, so no state
\* deadlocks, with one property of each kind Apalache reports apart from a
\* state invariant: an action invariant, a trace invariant and a temporal
\* property, each violated.
EXTENDS Integers, Sequences

VARIABLE
    \* @type: Int;
    x

Init == x = 0

Next == IF x < 3 THEN x' = x + 1 ELSE x' = x

\* Action invariant: no step changes x.
NeverMoves == x' = x

\* Trace invariant: every behaviour is shorter than three states.
\* @type: Seq({ x: Int }) => Bool;
ShortHistory(hist) == Len(hist) < 3

\* Temporal property: x is never three.
NeverThree == [](x /= 3)

====
