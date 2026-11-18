------------------------------ MODULE MCCounter ------------------------------
\* The template's Counter with one action property: no step lowers the
\* counter. Without the lock a lost update lowers it: one process reads,
\* the other increments twice, the first writes back the value it read plus one.
EXTENDS Counter

CounterNeverDecreases == [][counter' >= counter]_counter

=============================================================================
