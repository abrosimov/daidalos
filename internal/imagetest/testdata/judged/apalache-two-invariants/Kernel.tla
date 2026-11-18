------------------------------- MODULE Kernel -------------------------------
EXTENDS Integers

CONSTANT
    \* @type: Int;
    Bound

VARIABLE
    \* @type: Int;
    filled

CInit == Bound = 3

Init == filled = 0

Next == filled < Bound /\ filled' = filled + 1

Ranges == filled \in 0..Bound

Filled == filled < Bound
=============================================================================
