------------------------------ MODULE MCCounter ------------------------------
\* The template's Counter with a second temporal property, which the same
\* stuttering behaviour violates as it violates Termination.
EXTENDS Counter

EveryProcessFinishes == <>(\A p \in Procs : done[p] = Increments)

=============================================================================
